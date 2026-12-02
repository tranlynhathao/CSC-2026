#!/usr/bin/env python3
"""Create local runtime credentials. Generated files must never be distributed."""

import argparse
import json
import os
import secrets
from pathlib import Path

ROOT = Path(__file__).resolve().parent
RUNTIME = ROOT / 'runtime'
CREDENTIAL = RUNTIME / 'jsreport-pass'
ENV_FILE = RUNTIME / 'jsreport.env'


def secure_write(path, content):
    temporary = path.with_suffix(path.suffix + '.tmp')
    temporary.write_text(content, encoding='utf-8')
    try:
        os.chmod(temporary, 0o600)
    except OSError:
        pass
    temporary.replace(path)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--force', action='store_true', help='replace existing credentials')
    args = parser.parse_args()

    if CREDENTIAL.exists() and ENV_FILE.exists() and not args.force:
        print(f'using existing runtime credentials in {RUNTIME}')
        return

    RUNTIME.mkdir(mode=0o700, parents=True, exist_ok=True)
    current = secrets.token_hex(24)
    record = json.dumps({
        'version': 2,
        'previous': secrets.token_hex(24),
        'current': current,
    }, separators=(',', ':'))
    secure_write(CREDENTIAL, record + '\n')
    secure_write(
        ENV_FILE,
        f'extensions_authentication_admin_password={current}\n',
    )
    print(f'generated runtime credentials in {RUNTIME}')


if __name__ == '__main__':
    main()
