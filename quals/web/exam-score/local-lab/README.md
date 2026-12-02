# exam-score local lab (no Docker required)

Runs the challenge's **real** `server/*.js` against a mock jsreport that uses the
**real** jsreport 2.9.0 render pipeline (`resolveReferences.js` +
`handlebarsEngine.js`, vendored from npm), so every finding below is reproducible
on a laptop without Docker/Chromium.

Vendored from npm (jsreport 2.9.0 pins these):
`jsreport-core@2.9.0` -> `lib/render/resolveReferences.js`,
`jsreport-handlebars@2.1.0` -> `lib/handlebarsEngine.js` (its
`require(opts.handlebarsModulePath)` was repointed to plain `require('handlebars')`).

## Setup

```bash
npm init -y
npm install handlebars@4.7.6 sanitize-html@2.13.0 express@4.21.2 nodemailer@6.9.16
# better-sqlite3 has no prebuild for recent Node; use the shim instead:
cp -R shim/better-sqlite3 node_modules/
```

## The three PoCs

| file | proves |
|---|---|
| `poc-ssti-rce.js` | `data.name={"$ref":"__proto__"}` + template-content control -> **arbitrary JS in the jsreport render process** (no jsreport store entity needed) |
| `poc-sqlite-template.js` | a SQLite file can **not** be used as the template: Handlebars' lexer rejects NUL |
| `poc-import-sanitizer.js` | a single-quoted Handlebars payload survives `sanitize.js` + `import.js` byte-identically |

```bash
node poc-ssti-rce.js          # expect [[[PWNED:<node version>:<env value>]]]
node poc-import-sanitizer.js
```

## Full app rig

```bash
mkdir -p app && cp -R ../challenge/server ../challenge/templates ../challenge/public app/
mkdir -p app/data app/secretdir
python3 -c "import json,secrets,pathlib;pathlib.Path('app/secretdir/jsreport-pass').write_text(json.dumps({'version':2,'previous':secrets.token_hex(24),'current':secrets.token_hex(24)})+'\n')"
printf 'CSCV2026{local_lfi_proof_do_not_submit}\n' > app/flag.txt

node mock-jsreport.js &                      # 127.0.0.1:5488, emits a real PDF
PORT=3000 DATA_DIR=$PWD/app/data TEMPLATES_DIR=$PWD/app/templates \
  JSREPORT_URL=http://127.0.0.1:5488 JSREPORT_USER=admin \
  JSREPORT_PASS_FILE=$PWD/app/secretdir/jsreport-pass ADMIN_KEY=doi-khoa-nay-di \
  node app/server/index.js &
```

Then, from `exam-score/`:

```bash
python3 -u solve_examscore.py http://127.0.0.1:3000 --rpm 25 \
  --paths "$PWD/local-lab/app/flag.txt" /etc/passwd
# -> FLAG: CSCV2026{local_lfi_proof_do_not_submit}
```

`app/secretdir/` is deliberately named so its path contains the word `secret`:
requesting it returns 404 with the *sanitised* path echoed back
(`/app/dir/jsreport-pass`), which is how `sanitize.js` defeats
`/secret/jsreport-pass`.
