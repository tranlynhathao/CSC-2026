#!/bin/bash
set -e

if [ -z "${extensions_authentication_admin_password:-}" ]; then
  echo 'missing runtime jsreport password' >&2
  exit 1
fi

# The credential is deliberately environment-only in this container. Chromium
# must not have a plaintext /secret/jsreport-pass file to navigate to.
exec bash /app/run.sh
