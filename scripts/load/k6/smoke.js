import http from "k6/http";
import { check, sleep } from "k6";

const BASE_URL = __ENV.GATEWAY_URL || "http://localhost:8080";
const EMAIL = __ENV.EMAIL || "loadtest@example.com";
const PASSWORD = __ENV.PASSWORD || "password123";

// Treat "user already exists" as an expected outcome.
http.setResponseCallback(http.expectedStatuses({ min: 200, max: 399 }, 409));

export const options = {
  scenarios: {
    smoke: {
      executor: "constant-vus",
      vus: Number(__ENV.VUS || 10),
      duration: __ENV.DURATION || "30s",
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

function registerIfNeeded() {
  const payload = JSON.stringify({
    email: EMAIL,
    password: PASSWORD,
    name: "Load Test",
  });
  // Ignore failures here (user may already exist).
  const res = http.post(`${BASE_URL}/api/v1/auth/register`, payload, {
    headers: jsonHeaders(),
    timeout: "10s",
  });
  check(res, { "register 201/409": (r) => r.status === 201 || r.status === 409 });
}

function login() {
  const payload = JSON.stringify({ email: EMAIL, password: PASSWORD });
  const res = http.post(`${BASE_URL}/api/v1/auth/login`, payload, {
    headers: jsonHeaders(),
    timeout: "10s",
  });
  check(res, { "login 200/201": (r) => r.status === 200 || r.status === 201 });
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

export function setup() {
  registerIfNeeded();
  const token = login();
  return { token };
}

export default function (data) {
  const token = data && data.token;
  if (!token) {
    sleep(1);
    return;
  }

  const commonParams = { headers: jsonHeaders(token), timeout: "10s" };

  const r1 = http.get(`${BASE_URL}/api/v1/books/summary?bucket=month`, commonParams);
  check(r1, { "books summary 200": (r) => r.status === 200 });

  const r2 = http.get(`${BASE_URL}/api/v1/tax/summary/yearly?year=2025&basis=fy`, commonParams);
  check(r2, { "tax yearly 200": (r) => r.status === 200 });

  const r3 = http.get(`${BASE_URL}/api/v1/tax/summary/monthly?year=2025&basis=fy`, commonParams);
  check(r3, { "tax monthly 200": (r) => r.status === 200 });

  const r4 = http.get(`${BASE_URL}/api/v1/portfolio`, commonParams);
  check(r4, { "portfolio 200": (r) => r.status === 200 });

  sleep(1);
}

