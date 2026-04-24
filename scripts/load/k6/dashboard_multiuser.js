import http from "k6/http";
import { check, sleep } from "k6";
import { Counter } from "k6/metrics";

// ---------------- ENV ----------------
const BASE_URL = __ENV.GATEWAY_URL || "http://localhost:8080";
const PASSWORD = __ENV.PASSWORD || "password123";
const EMAIL_PREFIX = __ENV.EMAIL_PREFIX || "loadtest";
const DOMAIN = __ENV.EMAIL_DOMAIN || "example.com";

const USERS = Number(__ENV.USERS || 100);
const WARMUP_VUS = Number(__ENV.WARMUP_VUS || 20);
const STEADY_VUS = Number(__ENV.VUS || 50);
const SPIKE_VUS = Number(__ENV.SPIKE_VUS || 100);
const DURATION = __ENV.DURATION || "1m";

const MAX_STRESS =
  String(__ENV.MAX_STRESS || "").toLowerCase() === "true" ||
  String(__ENV.MAX_STRESS || "") === "1";

// Treat 409 + 429 as expected (we still track separately)
http.setResponseCallback(http.expectedStatuses({ min: 200, max: 399 }, 409, 429));

// ---------------- OPTIONS ----------------
export const options = {
  userAgent: "k6-load-test",
  scenarios: {
    dashboard: {
      executor: "ramping-vus",
      startVUs: 0,
      stages: [
        { duration: "30s", target: WARMUP_VUS },
        { duration: DURATION, target: STEADY_VUS },
        { duration: "30s", target: SPIKE_VUS },
        { duration: DURATION, target: STEADY_VUS },
        { duration: "30s", target: 0 },
      ],
    },
  },

  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<100"],

    "http_req_duration{endpoint:books_summary}": ["p(95)<50"],
    "http_req_duration{endpoint:tax_yearly}": ["p(95)<70"],
    "http_req_duration{endpoint:tax_monthly}": ["p(95)<70"],
    "http_req_duration{endpoint:portfolio}": ["p(95)<80"],
  },

  summaryTrendStats: ["avg", "min", "med", "p(90)", "p(95)", "p(99)"],
};

// ---------------- METRICS ----------------
const errors = new Counter("errors_total");
const errors4xx = new Counter("errors_4xx_total");
const errors5xx = new Counter("errors_5xx_total");
const errorsNetwork = new Counter("errors_network_total");

const status2xx = new Counter("status_2xx_total");
const status4xx = new Counter("status_4xx_total");
const status5xx = new Counter("status_5xx_total");
const status429 = new Counter("status_429_total");

// ---------------- HELPERS ----------------
function jsonHeaders(token) {
  const h = { "Content-Type": "application/json" };
  if (token) h.Authorization = `Bearer ${token}`;
  return h;
}

function debugResponse(res, name) {
  if (!res) return;

  const status = res.status || 0;

  if (status >= 200 && status < 300) status2xx.add(1);
  if (status >= 400 && status < 500) status4xx.add(1);
  if (status >= 500) status5xx.add(1);
  if (status === 429) status429.add(1);

  if (status >= 400 && status < 500) errors4xx.add(1);
  if (status >= 500) errors5xx.add(1);
  if (status === 0) errorsNetwork.add(1);

  if (status >= 400 || status === 0) {
    errors.add(1);

    if (Math.random() < 0.02) {
      const errCode = res.error_code ? String(res.error_code) : "";
      const errMsg = res.error ? String(res.error) : "";
      const extra =
        status === 0 ? ` (network error_code=${errCode} error=${errMsg})` : "";
      console.log(
        `${name} failed: ${status}${extra} - ${(res.body || "").slice(0, 200)}`,
      );
    }
  }
}

function retrySleep(attempt) {
  const base = Math.min(5, 0.5 * Math.pow(2, attempt));
  sleep(base + Math.random() * 0.3);
}

function emailForIndex(i) {
  return `${EMAIL_PREFIX}+u${i}@${DOMAIN}`;
}

// ---------------- AUTH ----------------
function registerIfNeeded(email) {
  const res = http.post(
    `${BASE_URL}/api/v1/auth/register`,
    JSON.stringify({ email, password: PASSWORD, name: email }),
    { headers: jsonHeaders() }
  );

  return res.status === 201 || res.status === 409;
}

function login(email) {
  for (let attempt = 0; attempt < 5; attempt++) {
    const res = http.post(
      `${BASE_URL}/api/v1/auth/login`,
      JSON.stringify({ email, password: PASSWORD }),
      { headers: jsonHeaders() }
    );

    if (res.status === 200 || res.status === 201) {
      const body = res.json();
      return (
        body?.token ||
        body?.access_token ||
        body?.data?.token ||
        body?.data?.access_token
      );
    }

    if (res.status !== 429) return null;
    retrySleep(attempt);
  }
  return null;
}

// ---------------- SETUP ----------------
export function setup() {
  const tokens = [];

  for (let i = 0; i < USERS; i++) {
    const email = emailForIndex(i);
    registerIfNeeded(email);
    const token = login(email);

    if (token) tokens.push(token);

    sleep(0.1); // prevent auth overload
  }

  if (tokens.length === 0) {
    throw new Error("No tokens generated in setup()");
  }

  return { tokens };
}

// ---------------- MAIN ----------------
export default function (data) {
  const tokens = data.tokens;

  // Map VU → user (important improvement)
  const token = tokens[__VU % tokens.length];

  const params = {
    headers: jsonHeaders(token),
    timeout: "10s",
  };

  const r1 = http.get(`${BASE_URL}/api/v1/books/summary?bucket=month`, {
    ...params,
    tags: { endpoint: "books_summary" },
  });
  debugResponse(r1, "books_summary");
  check(r1, { "books 200": (r) => r.status === 200 });

  const r2 = http.get(`${BASE_URL}/api/v1/tax/summary/yearly?year=2025&basis=fy`, {
    ...params,
    tags: { endpoint: "tax_yearly" },
  });
  debugResponse(r2, "tax_yearly");
  check(r2, { "tax yearly 200": (r) => r.status === 200 });

  const r3 = http.get(`${BASE_URL}/api/v1/tax/summary/monthly?year=2025&basis=fy`, {
    ...params,
    tags: { endpoint: "tax_monthly" },
  });
  debugResponse(r3, "tax_monthly");
  check(r3, { "tax monthly 200": (r) => r.status === 200 });

  const r4 = http.get(`${BASE_URL}/api/v1/portfolio`, {
    ...params,
    tags: { endpoint: "portfolio" },
  });
  debugResponse(r4, "portfolio");
  check(r4, { "portfolio 200": (r) => r.status === 200 });

  // Realistic vs stress mode
  if (!MAX_STRESS) {
    sleep(Math.random() * 1.5);
  }
}