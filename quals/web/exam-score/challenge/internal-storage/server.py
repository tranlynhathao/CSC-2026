#!/usr/bin/env python3
import hashlib
import hmac
import json
import os
import secrets
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PORT = int(os.environ.get('PORT', '80'))
ASSETS_FILE = os.environ.get('ASSETS_FILE', '/app/assets.txt')
SECRET_FILE = os.environ.get('SECRET_FILE', '/secret/jsreport-pass')
ALLOWED_ORIGIN = os.environ.get('ALLOWED_ORIGIN', 'http://diemthi/')
NONCE_TTL = int(os.environ.get('NONCE_TTL', '30'))

SECURITY_HEADERS = {
    'Cross-Origin-Resource-Policy': 'same-origin',
    'Content-Security-Policy': "default-src 'none'; frame-ancestors 'none'",
    'X-Frame-Options': 'DENY',
    'X-Content-Type-Options': 'nosniff',
    'Cache-Control': 'no-store',
}

_nonces = {}
_nonce_lock = threading.Lock()


def _current_secret():
    with open(SECRET_FILE, 'r', encoding='utf-8') as f:
        record = json.load(f)
    value = record.get('current')
    if not isinstance(value, str) or not value:
        raise ValueError('invalid credential record')
    return value.encode()


def _new_nonce():
    nonce = secrets.token_hex(16)
    now = time.monotonic()
    with _nonce_lock:
        expired = [value for value, deadline in _nonces.items() if deadline <= now]
        for value in expired:
            _nonces.pop(value, None)
        _nonces[nonce] = now + NONCE_TTL
    return nonce


def _consume_nonce(nonce):
    with _nonce_lock:
        deadline = _nonces.pop(nonce, None)
    return deadline is not None and deadline > time.monotonic()


class Handler(BaseHTTPRequestHandler):
    server_version = 'asset-service/2.0'
    sys_version = ''

    def _reply(self, status, body=b'', content_type='text/plain; charset=utf-8'):
        if isinstance(body, str):
            body = body.encode()
        self.send_response(status)
        self.send_header('Content-Type', content_type)
        self.send_header('Content-Length', str(len(body)))
        for name, value in SECURITY_HEADERS.items():
            self.send_header(name, value)
        self.end_headers()
        self.wfile.write(body)

    def _drain_body(self):
        length = int(self.headers.get('Content-Length') or 0)
        if length:
            self.rfile.read(length)

    def do_POST(self):
        self._drain_body()
        if self.path != '/assets/':
            return self._reply(404, b'not found')
        if self.headers.get('Origin', '') != ALLOWED_ORIGIN:
            return self._reply(403, b'forbidden')

        nonce = self.headers.get('X-Asset-Nonce', '')
        proof = self.headers.get('X-Report-Proof', '')
        if not nonce or not proof or not _consume_nonce(nonce):
            return self._reply(403, b'forbidden')

        expected = hmac.new(_current_secret(), nonce.encode(), hashlib.sha256).hexdigest()
        if not hmac.compare_digest(proof, expected):
            return self._reply(403, b'forbidden')

        with open(ASSETS_FILE, 'rb') as f:
            return self._reply(200, f.read())

    def do_GET(self):
        if self.path == '/healthz':
            return self._reply(200, b'ok')
        if self.path == '/challenge':
            body = json.dumps({'nonce': _new_nonce(), 'expiresIn': NONCE_TTL}, separators=(',', ':'))
            return self._reply(200, body, 'application/json; charset=utf-8')
        return self._reply(405, b'method not allowed')

    def log_message(self, fmt, *args):
        sys.stdout.write('%s - %s\n' % (self.address_string(), fmt % args))
        sys.stdout.flush()


if __name__ == '__main__':
    print(f'asset service listening on :{PORT}', flush=True)
    ThreadingHTTPServer(('', PORT), Handler).serve_forever()
