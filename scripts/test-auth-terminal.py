#!/usr/bin/env python3
"""Verify secret input and terminal restoration against an isolated CLI build."""
import json
import os
from pathlib import Path
import pty
import select
import subprocess
import tempfile
import termios
import time
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

ROOT = Path(__file__).resolve().parent.parent


def check_delete_prompt(binary, scratch, probe_url, closed):
    env = {k: v for k, v in os.environ.items() if not k.startswith('TODOIST_')}
    env.update(HOME=str(scratch), XDG_CONFIG_HOME=str(scratch),
               TODOIST_BASE_URL=probe_url, TODOIST_TOKEN='synthetic-terminal-token')
    master, slave = pty.openpty()
    read_fd, write_fd = os.pipe()
    os.close(read_fd)
    try:
        # Even a queued confirmation must not authorize an invisible prompt.
        os.write(master, b'yes\n')
        result = subprocess.run(
            [str(binary), '--config', str(scratch / 'config.json'), '--base-url', probe_url, 'label', 'delete', '--id', '123'],
            stdin=slave, stderr=write_fd if closed else subprocess.PIPE, stdout=subprocess.PIPE,
            cwd=scratch, env=env, timeout=10)
        if closed:
            if result.returncode != 1 or result.stdout:
                raise AssertionError(result)
            if AuthProbe.deletes:
                raise AssertionError('command mutated after losing the prompt')
        else:
            if result.returncode != 0 or b'Delete label' not in result.stderr:
                raise AssertionError(result)
            if AuthProbe.deletes != ['/labels/123']:
                raise AssertionError('control did not delete the fixture label')
    finally:
        os.close(write_fd)
        os.close(master)
        os.close(slave)


def check_login(binary, scratch, probe_url, name, token, input_bytes):
    config = scratch / name / 'config.json'
    config.parent.mkdir()
    env = {k: v for k, v in os.environ.items() if not k.startswith('TODOIST_')}
    env.update(HOME=str(scratch), XDG_CONFIG_HOME=str(scratch), NO_COLOR='1', TODOIST_BASE_URL=probe_url)
    master, slave = pty.openpty()
    initial = termios.tcgetattr(slave)
    process = subprocess.Popen(
        [str(binary), '--config', str(config), 'auth', 'login', '--credential-store=file'],
        stdin=slave, stdout=slave, stderr=slave, cwd=scratch, env=env,
    )
    captured = b''
    sent = False
    try:
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            if select.select([master], [], [], 0.05)[0]:
                captured += os.read(master, 65536)
            if b'Todoist API token:' in captured and not sent:
                # Wait for the terminal reader to disable echo before simulating typing.
                # Still send on older builds so the regression fails on visible input.
                for _ in range(20):
                    if not termios.tcgetattr(slave)[3] & termios.ECHO:
                        break
                    time.sleep(0.01)
                os.write(master, input_bytes)
                sent = True
            if process.poll() is not None:
                while select.select([master], [], [], 0)[0]:
                    captured += os.read(master, 65536)
                break
        if process.poll() is None:
            raise AssertionError('login did not finish')
        if not sent:
            raise AssertionError('login did not prompt')
        restored = termios.tcgetattr(slave)
        # macOS may set its transient pending-input flag when canonical mode resumes.
        initial[3] &= ~getattr(termios, 'PENDIN', 0)
        restored[3] &= ~getattr(termios, 'PENDIN', 0)
        if restored != initial:
            raise AssertionError('terminal settings were not restored')
        credential_path = config.parent / 'credentials.json'
        if token:
            if token in captured:
                raise AssertionError('login echoed the secret')
            if process.returncode != 0:
                raise AssertionError('login failed')
            credential = json.loads(credential_path.read_text())['profiles']['default']
            if credential['token'] != token.decode():
                raise AssertionError('login did not store the supplied token')
        else:
            if process.returncode == 0:
                raise AssertionError('empty terminal input unexpectedly succeeded')
            if credential_path.exists():
                raise AssertionError('empty input created credentials')
    finally:
        if process.poll() is None:
            process.kill()
        process.wait()
        os.close(master)
        os.close(slave)


with tempfile.TemporaryDirectory(prefix='todoist-terminal-test-') as directory:
    scratch = Path(directory)
    binary = scratch / 'todoist'
    subprocess.run(['go', 'build', '-o', str(binary), './cmd/todoist'],
                   cwd=ROOT, env=dict(os.environ, CGO_ENABLED='0'), check=True)
    class AuthProbe(BaseHTTPRequestHandler):
        deletes = []

        def do_DELETE(self):
            self.deletes.append(self.path)
            self.send_response(204)
            self.end_headers()

        def log_message(self, *args):
            pass

        def do_GET(self):
            if self.path != '/projects?limit=1':
                self.send_error(404)
                return
            self.send_response(200)
            self.end_headers()
            self.wfile.write(b'{"results":[],"next_cursor":null}')

    server = ThreadingHTTPServer(('127.0.0.1', 0), AuthProbe)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    probe_url = f'http://127.0.0.1:{server.server_port}'
    try:
        check_delete_prompt(binary, scratch, probe_url, closed=True)
        check_delete_prompt(binary, scratch, probe_url, closed=False)
        check_login(binary, scratch, probe_url, 'success', b'synthetic-terminal-test-token', b'synthetic-terminal-test-token\r')
        check_login(binary, scratch, probe_url, 'paste', b'synthetic-pasted-token', b'\x1b[200~synthetic-pasted-token\x1b[201~\r')
        check_login(binary, scratch, probe_url, 'spaces', b'', b'not a valid token\r')
        check_login(binary, scratch, probe_url, 'empty', b'', b'\r')
        check_login(binary, scratch, probe_url, 'eof', b'', b'\x04')
        check_login(binary, scratch, probe_url, 'cancel', b'', b'\x03')
    finally:
        server.shutdown()
        server.server_close()
print('auth terminal checks passed')
