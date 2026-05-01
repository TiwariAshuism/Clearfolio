## Admin ops runbook (production)

### Goal

Run `admin/` behind a **same-origin** reverse proxy so browser requests are:

- `https://your-domain.example/ops` (Next.js)
- `https://your-domain.example/api/...` (api-gateway)

This avoids CORS in production and ensures cookies/headers behave predictably.

### Recommended topology

- **Edge proxy** (Nginx/Caddy/Traefik/Cloudflare) terminates TLS
- Proxy routes:
  - `/` → Next.js `admin` (Node)
  - `/api/`, `/internal/` → `api-gateway` (Go)

### Example (Nginx)

```nginx
server {
  listen 443 ssl;
  server_name your-domain.example;

  # Next.js admin UI
  location / {
    proxy_pass http://admin:3000;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  }

  # Public APIs
  location /api/ {
    proxy_pass http://api-gateway:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  }

  # Internal APIs (admin-only)
  location /internal/ {
    proxy_pass http://api-gateway:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  }
}
```

### CORS notes (dev)

- In dev, admin UI usually runs at `http://localhost:3000` and gateway at
  `http://localhost:8080`.
- Configure gateway CORS with `ADMIN_CORS_ORIGINS=http://localhost:3000`.
- If Grafana is also on port 3000, change either Grafana or Next dev port.

### Gateway timeouts (uploads / long requests)

Gateway defaults are intentionally conservative. You can tune with:

- `GATEWAY_REQUEST_TIMEOUT_SECONDS` (middleware context timeout)
- `GATEWAY_WRITE_TIMEOUT_SECONDS` (server write timeout)

For large CSV uploads, increase both.

### Internal auth guard + API keys (automation)

Gateway requires auth on `/internal/*`:

- **Preferred**: `Authorization: Bearer <jwt>`
- **Automation**: set `INTERNAL_API_KEYS` (comma-separated) and send
  `X-API-Key: <key>`

### Central audit logs

If you set `AUDIT_LOG_DB_URL`, gateway writes `admin_audit_logs` and exposes:

- `GET /api/v1/admin/audit-logs?limit=&offset=` (admin JWT required)

