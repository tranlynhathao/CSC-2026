# Tra cứu điểm thi

A Vietnamese score-lookup application with PDF export and optional email delivery.

## Run

```bash
python init-runtime.py
docker compose up -d --build
```

Open <http://localhost:3000>. Sample candidate IDs are `10001` through `10005`.

## Public API

- `GET /api/score/:id?type=mock|graduation` returns a score record.
- `POST /api/export` accepts form fields `template` and `data` and returns a PDF.
- `POST /api/email` accepts the export fields plus `name` and `email`.
- `POST /api/admin/import?type=mock|graduation` imports CSV data when a valid
  `x-admin-key` is supplied.
- `GET /api/health` reports application health.

Two export templates are available:

- `score-report`
- `graduation-report`

The application limits repeated lookups and exports from the same client. PDF generation can take several seconds on the first request while Chromium starts.

## Configuration

Deployment values are configured in `docker-compose.yml`. `init-runtime.py` generates local report credentials under `runtime/`; never distribute that directory. Change administrative keys and session secrets before exposing an instance. Configure `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, and `MAIL_FROM` to enable email delivery.

The SQLite database is persisted at `data/scores.db`. Delete it and restart the application to regenerate sample data, or use the admin import page to replace records.

