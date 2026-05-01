# Customer web (`web`)

Next.js app for **end users**: portfolio, tax summaries, inbox, CSV upload, profile/security, and help/export.

## Run

```bash
cd web
copy .env.example .env.local   # Windows
# NEXT_PUBLIC_API_BASE_URL=http://localhost:8080

npm install
npm run dev   # http://localhost:3001
```

Sign in with a normal user created via `/api/v1/auth/register`. This app does **not** use `/ops` (admin stays on port 3000 by default).

## Notes

- **Notifications**: requires notification-service with `GET /api/v1/notifications` (proxied by gateway).
- **CSV upload** uses `/internal/pipeline/csv/upload` with your JWT; gateway must accept your token on internal routes.
- Tax copy includes **mandatory disclaimers** in the UI.
