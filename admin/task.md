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

### Pending (still to implement)

| Epic | Pending items |
|------|----------------|
| **A** | Production **same-origin** proxy doc/runbook; **Increase gateway `requestTimeout`** (or upload-specific routing) for large CSV via gateway; optional **`ADMIN_CORS_ORIGINS`** value documented next to Grafana vs Next dev **port 3000** clash. |
| **B** | **Central admin audit log backend** (storage + UI beyond placeholder); optional **API keys** for automation; gateway-only validation that **`Authorization`** exists on `/internal/*` (today enforced per service). |
| **C** | **PATCH suspend / ban user**; **password reset / invite**; formal **integration/E2E** checklist vs curls only; **`cursor`-based pagination** if desired beyond offset/limit. |
| **D** | Document query params (offset/limit/year/etc.) in UI copy; improve ingest UX (schema hints + validation). |
| **E** | Optional **`user_id`** in recompute JSON from Tax Actions; CSV/binary download UX where applicable; consistent **401/403/429** UX. |
| **F** | Add cross-linking from overview → per-asset details; richer history visualization (optional). |
| **G** | Rate-limit (**429**) messaging; payload docs inline (link `pipeline-service` README); better validation for JSON textarea inputs. |
| **H** | Add **Insights health** page (`GET /api/v1/insights/health`) + polished empty states. |
| **I** | Backend inbox APIs + gateway routes when ready (placeholder page exists). |
| **J** | Glitch/rate-limit copy; optional asset picker UI and caching. |
| **K** | Shared **loading skeleton / error boundary**; **React Query / SWR**; add project-specific `admin/README` dev snippet (current README is template); tighten **sessionStorage → httpOnly** path for production. |

### Pending highlights (copy/paste tracker)

- **Ledger (Epic D)**: books summary/entries, cashflow, daily pages; optional ingest UI; ensure act-as applies everywhere.
- **Tax (Epic E)**: monthly/realized/unmatched/schedule-vda/income-events/raw/what-if/health pages; Recompute + TDS import UI; handle downloads and error states cleanly.
- **Portfolio (Epic F)**: history + per-asset + health views.
- **Pipeline (Epic G)**: Binance/CSV/normalized ingest forms; multipart upload UI; health + rate-limit UX; payload validation help.
- **Insights (Epic H)**: “mark read” action UI + health + empty states.
- **Notifications (Epic I)**: backend inbox/list APIs + gateway routes + real UI (currently a documented gap/placeholder).
- **Price (Epic J)**: spot/historical/health pages; reload-scheduler button (admin-only); better rate-limit/glitch messaging.
- **User admin (Epic C expansion)**: suspend/ban, password reset/invite, richer audit trail for admin actions.
- **Hardening / security**: move away from sessionStorage to httpOnly cookies + CSRF, centralize enforcement that /internal/* requires auth/admin at the gateway, add admin+act-as auditing.
- **Docs/quality**: admin dev README snippet, consistent pagination patterns, integration/e2e smoke checklist, and reducing OpenAPI-vs-runtime drift where it exists.

{P}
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

## Ops runbook

See `admin/OPS_RUNBOOK.md` for a production **same-origin proxy** setup,
gateway timeouts, and internal auth/API key notes.

## E2E / integration checklist

See `admin/E2E_CHECKLIST.md`.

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

## Risks

- **OpenAPI drift:** Prefer runtime `app.go` routes over stale YAML when wiring.
- **Token storage:** sessionStorage is XSS-sensitive; upgrade to httpOnly cookies + CSRF for production.
- **Upload server:** Must validate JWT aligned with gateway expectations.
