## Admin / gateway E2E checklist

### Prereqs

- Docker Desktop running
- From repo root: `docker compose ps` shows containers can start
- Migrations apply cleanly: `make migrate`

### Automated

- Run the main PowerShell E2E script:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-e2e.ps1
```

What it covers (high level):
- Spins up infra + services
- Creates a user and logs in
- Promotes user to admin in Postgres
- Exercises admin APIs:
  - list users
  - create password reset token → reset password
  - suspend/unsuspend user and verify login behavior
- Runs the existing pipeline→ledger→tax “books check” flow

### Manual smoke (curl/Invoke-RestMethod)

- **Internal route auth guard**:
  - Expect `401` if calling `/internal/*` without `Authorization` or `X-API-Key`.
- **API key automation**:
  - Set `INTERNAL_API_KEYS=key1,key2` on gateway.
  - Call internal endpoint with `X-API-Key: key1` and confirm success.
- **Audit logs**:
  - Set `AUDIT_LOG_DB_URL` on gateway.
  - Call a couple `/internal/*` endpoints.
  - `GET /api/v1/admin/audit-logs?limit=50&offset=0` should show entries.

### Common failures

- **Containers exit immediately / dependency failed to start**:
  - `docker compose down -v` then rerun
  - Check Docker Desktop resources (RAM/CPU)
  - Inspect failing container logs: `docker compose logs -n 200 postgres redis redpanda`

