import http from "k6/http";
import { check, sleep } from "k6";

const BASE_URL = __ENV.GATEWAY_URL || "http://localhost:8080";
const PASSWORD = __ENV.PASSWORD || "password123";
const EMAIL_PREFIX = __ENV.EMAIL_PREFIX || "loadtest";
const DOMAIN = __ENV.EMAIL_DOMAIN || "example.com";
const TARGET_VUS = Number(__ENV.VUS || 20);
const HOLD = __ENV.DURATION || "30s";

// Treat "user already exists" as an expected outcome.
http.setResponseCallback(http.expectedStatuses({ min: 200, max: 399 }, 409));

export const options = {
  scenarios: {
    multiuser: {
      // Ramp up prevents auth-rate-limit spikes at t=0.
      executor: "ramping-vus",
      startVUs: 0,
      stages: [
        { duration: "10s", target: TARGET_VUS },
        { duration: HOLD, target: TARGET_VUS },
        { duration: "5s", target: 0 },
      ],
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<800"],
  },
};

function jsonHeaders(token) {
  const h = { "Content-Type": "application/json" };
  if (token) h.Authorization = `Bearer ${token}`;
  return h;
}

function emailForVu() {
  // Each VU gets its own user identity.
  return `${EMAIL_PREFIX}+vu${__VU}@${DOMAIN}`;
}

function retrySleep(attempt) {
  const base = Math.min(2, 0.25 * Math.pow(2, attempt));
  const jitter = Math.random() * 0.2;
  sleep(base + jitter);
}

function registerIfNeeded(email) {
  const payload = JSON.stringify({
    email,
    password: PASSWORD,
    name: `Load Test VU ${__VU}`,
  });
  for (let attempt = 0; attempt < 6; attempt += 1) {
    const res = http.post(`${BASE_URL}/api/v1/auth/register`, payload, {
      headers: jsonHeaders(),
      timeout: "10s",
    });
    const ok = res.status === 201 || res.status === 409;
    if (ok) {
      check(res, { "register 201/409": () => true });
      return true;
    }
    if (res.status !== 429) {
      check(res, { "register 201/409": () => false });
      return false;
    }
    retrySleep(attempt);
  }
  return false;
}

function login(email) {
  const payload = JSON.stringify({ email, password: PASSWORD });
  for (let attempt = 0; attempt < 6; attempt += 1) {
    const res = http.post(`${BASE_URL}/api/v1/auth/login`, payload, {
      headers: jsonHeaders(),
      timeout: "10s",
    });
    if (res.status === 200 || res.status === 201) {
      check(res, { "login 200/201": () => true });
      const body = res.json();
      return (
        body &&
        (body.token ||
          body.jwt ||
          body.access_token ||
          body.accessToken ||
      body.data?.token ||
      body.data?.access_token)
      );
    }
    if (res.status !== 429) {
      check(res, { "login 200/201": () => false });
      return null;
    }
    retrySleep(attempt);
  }
  return null;
}

// Per-VU state (each VU has its own JS runtime).
let token = null;

export default function () {
  if (!token) {
    // Add jitter to avoid stampeding auth at t=0.
    sleep(Math.random() * 2);
    const email = emailForVu();
    registerIfNeeded(email);
    token = login(email);
    if (!token) {
      sleep(1);
      return;
    }
  }

  const commonParams = { headers: jsonHeaders(token), timeout: "10s" };

  const r1 = http.get(
    `${BASE_URL}/api/v1/books/summary?bucket=month`,
    commonParams,
  );
  check(r1, { "books summary 200": (r) => r.status === 200 });

  const r2 = http.get(
    `${BASE_URL}/api/v1/tax/summary/yearly?year=2025&basis=fy`,
    commonParams,
  );
  check(r2, { "tax yearly 200": (r) => r.status === 200 });

  const r3 = http.get(
    `${BASE_URL}/api/v1/tax/summary/monthly?year=2025&basis=fy`,
    commonParams,
  );
  check(r3, { "tax monthly 200": (r) => r.status === 200 });

  const r4 = http.get(`${BASE_URL}/api/v1/portfolio`, commonParams);
  check(r4, { "portfolio 200": (r) => r.status === 200 });

  sleep(1);
}

