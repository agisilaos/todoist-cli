"""Run selected trusted README examples with a recording CLI, then focused Go tests."""
import os
from pathlib import Path
import re
import shlex
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
API = 'https://api.todoist.com/api/v1'
PROFILE = "Alex's team"
RECOVERY = 'other profile'


def examples(heading):
    section = (ROOT / 'README.md').read_text().split('### ' + heading + '\n', 1)[1]
    section = re.split(r'^#{1,3} ', section, maxsplit=1, flags=re.M)[0]
    return re.findall(r'^```(?:sh|bash)\n(.*?)^```$', section, re.M | re.S)


class SetupExamples(unittest.TestCase):
    def setUp(self):
        scratch = tempfile.TemporaryDirectory(prefix='todoist-setup-')
        self.addCleanup(scratch.cleanup)
        self.home = Path(scratch.name)
        self.config = str(self.home / 'custom directory' / 'config.json')
        self.env = dict(HOME=str(self.home), PATH=str(self.home),
                        TODOIST_CONFIG=self.config, TODOIST_PROFILE='previous',
                        TODOIST_BASE_URL='https://unused.invalid', TODOIST_TOKEN='synthetic')
        # Record what an external CLI would receive, including argument boundaries.
        cli = self.home / 'todoist'
        cli.write_text(r"""#!/bin/sh
for arg do
    if [ "$arg" = "--token-stdin" ]; then
        read -r token && [ "$token" = synthetic ] || exit 1
    fi
done
{
    printf '%s\t' "$TODOIST_TOKEN" "$TODOIST_CONFIG" "$TODOIST_PROFILE" "$TODOIST_BASE_URL"
    printf '%s\t' "$@"
    printf '\n'
} >> "$HOME/calls"
if [ "$1 $2" = "auth status" ] && [ -n "$VERIFIED_PROFILE$VERIFIED_CONFIG" ]; then
    exit 1
fi
if [ "$1 $2" = "profile current" ] && [ -f "$HOME/new" ]; then
    exec "$HOME/real-cli" profile current --profile "$TODOIST_PROFILE"
fi
if [ "$1 $2" = "auth status" ] && [ -f "$HOME/new" ]; then
    exec "$HOME/real-cli" "$@"
fi
if [ "$1 $2" = "auth login" ]; then
    [ -f "$HOME/new" ] || exit 1
    /bin/rm "$HOME/new"
fi
""")
        cli.chmod(0o700)
        token_file = self.home / "Robin's token.txt"
        token_file.write_text('synthetic\n')
        token_file.chmod(0o600)
        self.env['TOKEN_FILE'] = str(token_file)

    def check_shell(self, source, success=True, env=None):
        trace = self.home / 'calls'
        trace.write_text('')
        result = subprocess.run(['/bin/sh', '-ec', source], cwd=self.home, env=env or self.env,
                                stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=10)
        self.assertEqual(result.returncode == 0, success, result.stderr)
        return [line.split('\t')[:-1] for line in trace.read_text().splitlines()]

    def test_quickstart_and_child_script(self):
        resolve, listing, select, inspect, login, check, export, inbox = examples('Quickstart')
        subprocess.run(['go', 'build', '-o', str(self.home / 'real-cli'), './cmd/todoist'],
                       cwd=ROOT, check=True)
        select = select.replace("'personal'", shlex.quote(PROFILE))
        portable = examples('Credential storage and recovery')[0]
        script, = examples('Read tasks from a script')
        # Change the inherited defaults after verification, before launching a child.
        child = ('TODOIST_TOKEN=synthetic TODOIST_PROFILE=other TODOIST_CONFIG=/other '
                 'TODOIST_BASE_URL=https://unused.invalid /bin/sh -ec ' + shlex.quote(script))
        xdg = str(self.home / 'xdg directory')
        portable_flags = ['--credential-store=file', '--no-input', '--token-stdin', '--json']
        for mode, command, extra, config in [
            ('existing', '', [], self.config),
            ('new', login, ['--credential-store=native'], str(self.home / '.config/todoist/config.json')),
            ('portable', portable, portable_flags, xdg + '/todoist/config.json'),
        ]:
            with self.subTest(mode=mode):
                env = self.env.copy()
                if mode != 'existing':
                    del env['TODOIST_CONFIG']
                if mode != 'new':
                    env['XDG_CONFIG_HOME'] = xdg
                selection = select.rstrip()
                if command:
                    (self.home / 'new').touch()
                    selection += ' >diagnostic && exit 1 || [ "$?" = 4 ]\n'
                    selection += '''found=no
while read -r code message; do
    if [ "$code" = PROFILE_NOT_FOUND: ]; then found=yes; fi
done < diagnostic
[ "$found" = yes ] || exit 1'''
                    selection += '\n' + inspect.rstrip() + ' >status.json\n'
                    selection += shlex.join([sys.executable, '-I', '-c', '''
import json, os
with open('status.json') as f:
    s = json.load(f)
if not (s['profile'] == os.environ['TODOIST_PROFILE'] and s['configured'] is False
        and s['backend'] == 'none' and s['recovery'] == ''
        and isinstance(s.get('login_storage'), dict)):
    raise SystemExit('unexpected login destination or pending recovery')
'''])
                source = '\n'.join([resolve, listing, selection, command, check, export, inbox, child])
                calls = self.check_shell(source, env=env)
                selected = ['', config, PROFILE, API]
                expected = [
                    ['', config, 'previous', API, 'profile', 'list'],
                    [*selected, 'profile', 'current', '--profile', PROFILE],
                ]
                if command:
                    expected.append([*selected, 'auth', 'status', '--profile', PROFILE, '--json'])
                    expected.append([*selected, 'auth', 'login', '--profile', PROFILE, *extra])
                expected.extend([[*selected, 'profile', 'current'], [*selected, 'auth', 'status'],
                                 [*selected, 'inbox']])
                self.assertEqual(calls[:-1], expected)
                self.assertEqual(calls[-1][0], '', 'child retained environment token')
                self.assertEqual(calls[-1][4:], ['task', 'list', '--config', config, '--profile', PROFILE,
                                                '--base-url', API, '--all-projects', '--all', '--no-input', '--json'])

    def test_portable_login_requires_token_file(self):
        login = examples('Credential storage and recovery')[0]
        del self.env['TOKEN_FILE']
        self.assertEqual(self.check_shell(login, success=False), [])

    def test_script_requires_verified_selection(self):
        script, = examples('Read tasks from a script')
        for config, profile in [('', PROFILE), ('relative', PROFILE), (self.config, '')]:
            with self.subTest(config=config, profile=profile):
                self.env.update(VERIFIED_CONFIG=config, VERIFIED_PROFILE=profile)
                self.assertEqual(self.check_shell(script, success=False), [])

    def test_repair_uses_interrupted_profile(self):
        _, _, inspect, repair, confirm = examples('Credential storage and recovery')
        del self.env['TODOIST_TOKEN']
        self.env.update(RECOVERY_PROFILE=RECOVERY, AFFECTED_PROFILE='different')
        calls = self.check_shell('\n'.join([inspect, repair, confirm]))
        commands = [('profile', 'current'), ('auth', 'repair'), ('profile', 'current'), ('auth', 'status')]
        self.assertEqual([call[4:] for call in calls],
                         [[*cmd, '--config', self.config, '--profile', RECOVERY] for cmd in commands])
        for key in ('TODOIST_CONFIG', 'RECOVERY_PROFILE'):
            with self.subTest(missing=key):
                env = self.env.copy()
                del env[key]
                self.assertEqual(self.check_shell(repair, success=False, env=env), [])


if __name__ == '__main__':
    if not unittest.main(exit=False).result.wasSuccessful():
        raise SystemExit(1)
    env = {k: v for k, v in os.environ.items() if not k.startswith('TODOIST_')}
    subprocess.run(['go', 'test', './internal/cli', './internal/credentials', '-run',
                    '^Test(Profile|ManualLogin|Login|NoActiveBackend|StatusExplainsLoginStorage|StatusOmitsLoginStorage|'
                    'CredentialCLI|NativeStatus|Interrupted|ReplacementAndLogout|FailedRollback|Recovery|'
                    'MissingToken|AuthSetup|FileDescriptorWithoutToken)'],
                   cwd=ROOT, env=env, check=True)
