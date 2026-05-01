# Admin ↔ DB via API gateway — implementation tasks

**Rule:** The Next.js app in `admin/` never connects to Postgres. All reads/writes go **Admin → API gateway (`:8080`) → Go services → Postgres**.

**Auth:** JWT Bearer tokens include optional claim `role`. Value `admin` enables:

- `GET /api/v1/admin/users`, `GET /api/v1/admin/users/{id}` (user-service)
- `X-Act-As-User: <numeric_user_id>` on gateway requests so downstream services use that user’s scope (ledger, tax, portfolio, insights, pipeline HTTP).

**Bootstrap admin:** After migration `017_users_role.sql`, promote a user:

```sql
UPDATE users SET role = 'admin' WHERE email = 'your@email.com';
```

---

## Implementation status (last reviewed)

Summary counts:

| Status | Epics | Rough tasks |
|--------|-------|-------------|
| **Done or largely done** | A (mostly), B, C (core), D (read pages), K (MVP) | ~48 |
| **Partially done** | E, F, G, H, J, I (placeholder only) | ~30 |
| **Not started / backlog** | Broader polish (audit log, E2E, production cookie auth), gaps below | ~18 |

### Done (in repo today)

| Area | What shipped |
|------|----------------|
| **Gateway** | CORS via `ADMIN_CORS_ORIGINS`; `POST /internal/ledger/ingest` → ledger; `/api/v1/admin/*` → user-service; `/internal/ledger` rate limits (`api-gateway/internal/app/`). |
| **RBAC + act-as** | Migration `017_users_role.sql`; JWT `role` + `Generate(userID, role)`; `ResolveEffectiveUserID` + `X-Act-As-User` on ledger, tax, portfolio, insights, pipeline; tax **`POST /internal/tax/recompute`** accepts **`user_id`** for admins; CSV upload validates JWT + `user_id` vs effective user; **`POST /internal/price/*`** requires **admin** JWT (`price-service`). |
| **User admin API** | `GET /api/v1/admin/users`, `GET /api/v1/admin/users/{id}`; OpenAPI + regenerated DTOs; middleware protects `/api/v1/admin` (admin role). |
| **Admin UI** | `.env.example` → `NEXT_PUBLIC_API_BASE_URL`; `apiFetch` / `apiJson` + sessionStorage auth; `AuthProvider`; **`/signin`** → gateway login → **`/ops`**; **`/ops`** layout with act-as banner + logout; sidebar **Crypto (gateway)**. |
| **Ledger / books UI** | Timeline → `GET /api/v1/ledger/timeline`; **Books summary** → `GET /api/v1/books/summary`; **Books entries** → `GET /api/v1/books/entries`; **Cashflow** → `GET /api/v1/ledger/cashflow`; **Daily** → `GET /api/v1/ledger/daily`. |
| **Tax UI** | Yearly → `GET /api/v1/tax/summary/yearly`; **Monthly** → `GET /api/v1/tax/summary/monthly`; **Realized** → `GET /api/v1/tax/realized`; **Schedule VDA** → `GET /api/v1/tax/reports/schedule-vda`; **Income events** → `GET /api/v1/tax/income-events`; **Tax Actions** → `POST /internal/tax/recompute` (body does not yet expose optional `user_id` for cross-user recompute). |
| **Pipeline UI** | **Health** → `GET /api/v1/pipeline/health`; **CSV multipart upload** → `POST /internal/pipeline/csv/upload` (`pipeline/upload` page). |
| **Insights UI** | List → `GET /api/v1/insights`; **Mark read** → `POST /api/v1/insights/{id}/read`. |
| **Prices UI** | Batch → `GET /api/v1/prices`; **Price Actions** → `POST /internal/price/reload-scheduler`. |
| **Notifications** | Placeholder **`/ops/notifications`** (backlog copy). |
| **Portfolio / users** | Overview → `GET /api/v1/portfolio`; users list → `GET /api/v1/admin/users?limit=50&offset=0` (fixed query for now). |

### Pending (still to implement)

| Epic | Pending items |
|------|----------------|
| **A** | Production **same-origin** proxy doc/runbook; **Increase gateway `requestTimeout`** (or upload-specific routing) for large CSV via gateway; optional **`ADMIN_CORS_ORIGINS`** value documented next to Grafana vs Next dev **port 3000** clash. |
| **B** | **Central admin audit log**; optional **API keys** for automation; gateway-only validation that **`Authorization`** exists on `/internal/*` (today enforced per service). |
| **C** | **PATCH suspend / ban user**; **password reset / invite**; formal **integration/E2E** checklist vs curls only; **`cursor`-based pagination** if desired beyond offset/limit. |
| **D** | Optional **`POST /internal/ledger/ingest`** form; document query params (offset/limit/year/etc.) in UI copy. |
| **E** | UI for **unmatched**, **raw-records**, **what-if**, **tax health**; **`POST /internal/tax/tds/import`** form; optional **`user_id`** in recompute JSON from Tax Actions; CSV/binary responses; consistent **401/403/429** UX. |
| **F** | UI: **`GET /api/v1/portfolio/history`**, **`/api/v1/portfolio/{asset}`**, **`/api/v1/portfolio/health`**. |
| **G** | Ingest forms: Binance JSON, CSV JSON, normalized **`POST /internal/pipeline/ingest`**; rate-limit (**429**) messaging; payload docs inline (`pipeline-service` README). |
| **H** | **Health** endpoint page; polished empty states. |
| **I** | Backend inbox APIs + gateway routes when ready (placeholder page exists). |
| **J** | UI: **`GET /api/v1/price/{asset}`**, **`/api/v1/price/historical/{asset}`**, **`/api/v1/price/health`**; glitch/rate-limit copy. |
| **K** | **Paginated users table** wired to `limit`/`offset`; shared **loading skeleton / error boundary**; **React Query / SWR**; **`admin/README.md`** dev snippet (or root README section); tighten **sessionStorage → httpOnly** path for production. |

---

## Architecture

```mermaid
flowchart LR
  subgraph browser [Browser]
    AdminNext[admin Next.js]
  end
  subgraph edge [Edge]
    GW[api-gateway :8080]
  end
  subgraph services [Go services]
    US[user-service]
    LS[ledger-service]
    PS[pipeline-service]
    TS[tax-service]
    PF[portfolio-service]
    IS[insights-service]
    NS[notification-service]
    PR[price-service]
  end
  subgraph data [Data]
    PG[(Postgres)]
    RD[(Redis)]
    KP[(Redpanda)]
  end
  AdminNext -->|"Bearer JWT + optional X-Act-As-User"| GW
  GW --> US
  GW --> LS
  GW --> PS
  GW --> TS
  GW --> PF
  GW --> IS
  GW --> NS
  GW --> PR
  US --> PG
  LS --> PG
  PS --> PG
  TS --> PG
  PF --> PG
  IS --> PG
  NS --> PG
```

## Sequence (login → API call)

1. `POST /api/v1/auth/login` with email/password → receive `access_token` (+ optional `role`).
2. Store token (sessionStorage in MVP UI; production should prefer httpOnly cookies).
3. Call domain APIs with `Authorization: Bearer <token>`.
4. To view/act as another user, add header `X-Act-As-User: <id>` (admins only).

---

## Gateway route inventory

| Prefix | Upstream |
|--------|----------|
| `/api/v1/auth/*`, `/api/v1/user/*`, `/api/v1/admin/*` | user-service |
| `/api/v1/books/*`, `/api/v1/ledger/*`, `/internal/ledger/*` | ledger-service |
| `/internal/pipeline/*`, `/api/v1/pipeline/*` | pipeline (+ upload port for CSV) |
| `/api/v1/tax/*`, `/internal/tax/*` | tax-service |
| `/api/v1/portfolio/*` | portfolio-service |
| `/api/v1/insights/*` | insights-service |
| `/api/v1/notifications/*` | notification-service |
| `/api/v1/price/*`, `/api/v1/prices`, `/internal/price/*` | price-service |

---

## Epic A — Platform / gateway (8 tasks)

1. Add configurable **CORS** on api-gateway for admin origin (`ADMIN_CORS_ORIGINS`).
2. Proxy **`POST /internal/ledger/ingest`** → ledger-service (same pattern as other internal routes).
3. Register **`/api/v1/admin/*`** → user-service.
4. Add **`/internal/ledger`** rate-limit bucket if needed (parallel to `/internal/tax`).
5. Document **`NEXT_PUBLIC_API_BASE_URL`** for `admin/` (see `.env.example`).
6. Prefer reverse-proxy **same-origin** in production to reduce CORS exposure.
7. Ensure docker-compose passes **`JWT_SECRET`** consistently across services (already required).
8. Tune gateway timeouts for large CSV uploads vs default `requestTimeout`.

---

## Epic B — RBAC + impersonation (12 tasks)

1. Add DB column **`users.role`** (`user` \| `admin`).
2. Extend JWT **`UserClaims`** with `role` (shared `utils`).
3. **`jwt.Generate(userID, role)`** on login (user-service).
4. Return **`role`** in login JSON (`AuthResponse`).
5. Implement **`ResolveEffectiveUserID(claims, X-Act-As-User)`** — non-admins ignore header.
6. Ledger JWT middleware: set context user = effective ID + store bearer role.
7. Tax JWT middleware: same.
8. Portfolio JWT middleware: same.
9. Insights JWT middleware: same.
10. Pipeline JWT middleware: same (fixes ingest user mismatch for admins).
11. Tax **`POST /internal/tax/recompute`**: admin may supply **`user_id`** JSON for target user.
12. CSV **upload server**: validate JWT + match **`user_id`** query to effective user (admin + act-as).

---

## Epic C — User / identity admin APIs (10 tasks)

1. Sqlc queries: list users (pagination), get user by id (include role).
2. Repository methods **`List`**, expose safe DTO (no password hash).
3. **`GET /api/v1/admin/users?limit=&offset=`** — admin JWT only.
4. **`GET /api/v1/admin/users/{id}`** — admin JWT only.
5. OpenAPI: document admin paths + **`role`** on auth response.
6. Regenerate **`api/dto/types_gen.go`** via `go generate`.
7. Middleware: protect **`/api/v1/admin`** prefix.
8. Integration test or manual curl checklist for admin vs non-admin.
9. Document promoting user to admin (SQL above).
10. (Optional) PATCH suspend / audit log — future.

---

## Epic D — Ledger / books UI (8 tasks)

1. Page: books summary → `GET /api/v1/books/summary`.
2. Page: books entries → `GET /api/v1/books/entries`.
3. Page: ledger timeline → `GET /api/v1/ledger/timeline`.
4. Page: cashflow → `GET /api/v1/ledger/cashflow`.
5. Page: daily → `GET /api/v1/ledger/daily`.
6. Act-as selector wiring for all ledger calls.
7. (Optional) Manual ingest UI → `POST /internal/ledger/ingest` (gateway).
8. Document query params per handler (offset/limit if any).

---

## Epic E — Tax UI (14 tasks)

1. Yearly summary → `GET /api/v1/tax/summary/yearly`.
2. Monthly summary → `GET /api/v1/tax/summary/monthly`.
3. Realized → `GET /api/v1/tax/realized`.
4. Unmatched → `GET /api/v1/tax/unmatched`.
5. Schedule VDA → `GET /api/v1/tax/reports/schedule-vda`.
6. Income events → `GET /api/v1/tax/income-events`.
7. Raw records → `GET /api/v1/tax/raw-records`.
8. What-if → `GET /api/v1/tax/what-if`.
9. Health → `GET /api/v1/tax/health`.
10. Internal: **Recompute** button → `POST /internal/tax/recompute` (+ optional JSON `user_id` for admin).
11. Internal: **Import TDS** form → `POST /internal/tax/tds/import`.
12. Wire act-as for all read endpoints.
13. Handle CSV/download responses where applicable.
14. Surface API errors (401/403/429).

---

## Epic F — Portfolio UI (5 tasks)

1. Overview → `GET /api/v1/portfolio`.
2. History → `GET /api/v1/portfolio/history`.
3. Per asset → `GET /api/v1/portfolio/{asset}`.
4. Act-as wiring.
5. Health → `GET /api/v1/portfolio/health`.

---

## Epic G — Pipeline / uploads UI (8 tasks)

1. Binance JSON ingest form → `POST /internal/pipeline/binance/trade`.
2. CSV JSON ingest → `POST /internal/pipeline/csv/trades`.
3. Normalized ingest → `POST /internal/pipeline/ingest`.
4. Multipart upload UI → `POST /internal/pipeline/csv/upload?user_id=` (+ Bearer + act-as).
5. Pipeline health → `GET /api/v1/pipeline/health`.
6. Show gateway rate-limit behavior (`429`).
7. Validate payload shapes against [`pipeline-service/README.md`](../services/pipeline-service/README.md).
8. Document **`fee_value_in_inr`** requirements for crypto fees.

---

## Epic H — Insights UI (5 tasks)

1. List → `GET /api/v1/insights`.
2. Mark read → `POST /api/v1/insights/{id}/read`.
3. Act-as wiring.
4. Health → `GET /api/v1/insights/health`.
5. Empty-state UX.

---

## Epic I — Notifications (8 tasks)

1. Ack gateway only exposes **open/click** + health mapping.
2. **Future:** list/inbox endpoints in notification-service.
3. **Future:** gateway routes for inbox.
4. Admin UI placeholder page documenting gap.
5. Wire `POST .../notifications/{id}/open` if IDs known from DB (advanced).
6. Document reliance on insights vs notifications tables.
7. Kafka consumer prerequisites for generated notifications.
8. Optional mock notifications for demos.

---

## Epic J — Price / ops (6 tasks)

1. Spot price → `GET /api/v1/price/{asset}`.
2. Batch → `GET /api/v1/prices`.
3. Historical → `GET /api/v1/price/historical/{asset}`.
4. Health → `GET /api/v1/price/health`.
5. Internal **`POST /internal/price/reload-scheduler`** — **admin JWT required** (price-service).
6. Display glitch/rate-limit messaging.

---

## Epic K — Frontend engineering (`admin/`) (12 tasks)

1. **`NEXT_PUBLIC_API_BASE_URL`** env support.
2. Typed **`apiFetch`** wrapper (JSON + bearer + act-as header).
3. **`AuthProvider`** (login/logout/token).
4. Secure route guard — redirect if no token (admin pages).
5. **Act-as user** input stored in context (admins).
6. Sidebar navigation grouped by domain.
7. Shared **loading/error** UI.
8. Tables with pagination where APIs support it.
9. (Optional) React Query / SWR caching layer.
10. ESLint-safe fetch usage in client components.
11. README snippet for local dev (`npm run dev` + gateway URL).
12. Never embed **service ports** in client — only gateway.

---

## Totals

| Epic | Tasks |
|------|------|
| A | 8 |
| B | 12 |
| C | 10 |
| D | 8 |
| E | 14 |
| F | 5 |
| G | 8 |
| H | 5 |
| I | 8 |
| J | 6 |
| K | 12 |
| **Total** | **96** |

---

## Risks

- **OpenAPI drift:** Prefer runtime `app.go` routes over stale YAML when wiring.
- **Token storage:** sessionStorage is XSS-sensitive; upgrade to httpOnly cookies + CSRF for production.
- **Upload server:** Must validate JWT aligned with gateway expectations.
