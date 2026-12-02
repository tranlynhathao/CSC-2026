# Payslip portal (attack-defence service)

A Go payroll portal: employees sign in, read pay statements and download PDFs, and an HR account edits the PDF template. It keeps two flags: `/etc/payslip/flag1`, served behind the HR role, and `/etc/payslip/flag2`, which no route serves. A chain of three bugs reaches both. Each bug supplies exactly what the next one needs.

| Stage | Bug | Where | Gives |
|---|---|---|---|
| 1 | Session cookie is AES-CBC with no MAC, and bad padding (400) and bad JSON (401) return different statuses: a padding oracle | `internal/portal/session.go` | Decrypt your own cookie, forge `"role":"hr"`, read `flag1` from `GET /api/hr/template` |
| 2 | The HR template preview (`html/template`) receives the live `wkhtmltopdf.PDFGenerator` as `.Document.Renderer.PDF` | `internal/portal/preview.go`, `internal/payslip/render.go` | `{{.Document.Renderer.PDF.Buffer.WriteString "..."}}{{.Document.Renderer.PDF.WriteFile "<path>"}}` writes any file the app user can write |
| 3 | `rules/current.go` is evaluated by yaegi with `Unrestricted: true` on every payroll calculation, and the file is owned by the app user | `internal/payroll/payroll.go`, `Dockerfile` | Overwrite the rule with Go that reads `/etc/payslip/flag2`; the next calculation runs it |

The whole chain in one sentence: the only file the application may write is the only file it executes.

## Files

- [`service/`](service/): the service exactly as handed out (`give_to_player.zip`): Go source, Dockerfile, `compose.yaml`, and the stock rule file.
- [`exploit.py`](exploit.py): the exploit used in the A/D round. For each target it registers an employee, forges an HR cookie through the padding oracle (or logs in as HR if `--hr-password` is given), writes a payload rule with the template preview, triggers a calculation, collects both flags, and then writes the stock rule back. The SHA-256 of the restored `rules/current.go` matches the original's `org_hash` in the finals inventory. Without `--dry-run` it submits new flags to the A/D API with the team token from `--token` / `$CSCV_TEAM_TOKEN`. Its default targets are the contest network, which no longer exists.

## Running it against a local build

The handout's Dockerfile writes placeholder flags (`000…1`, `000…2`), which the exploit's `CSCV2026{...}` filter discards. For a local test, put flag-shaped values into the two `printf` lines first. Then:

```sh
cd service && docker compose up -d --build        # portal on :8888, Postgres alongside
python3 ../exploit.py --hosts 127.0.0.1 --teams 1 --exclude '' --port 8888 --dry-run
```

`--dry-run` collects flags and submits nothing. The blog post shows a run against such a build: six cookie blocks decrypted, seven forged blocks, both flags out in about five seconds.

## Fixes

- Authenticate the session token (HMAC or an AEAD such as AES-GCM), and make every rejection look the same from outside.
- Give user-authored templates a flat struct of finished strings, never objects with methods that reach the disk or the renderer.
- A file the service executes must not be writable by the service. Run the interpreter restricted, or express rules as data.
