"""Build from reviewed inputs only. Requires Python 3.12+, npm and Go."""
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZIP_DEFLATED
import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess

root = Path(__file__).resolve().parents[1]
version = json.loads((root / 'package.json').read_text('utf8'))['version']
if not re.fullmatch(r'\d+\.\d+\.\d+', version):
    raise ValueError('Unexpected version')

def check(condition, message):
    if not condition:
        raise ValueError(message)

def inputs():
    manifest = json.loads((root / 'scripts/release-files.json').read_text('utf8'))
    files = {}
    for name, expected in manifest.items():
        path = root / name
        check(path.resolve().is_relative_to(root) and path.is_file() and not path.is_symlink(), name)
        data = path.read_bytes()
        if expected:
            normalized = data.replace(b'\r\n', b'\n')
            check(hashlib.sha256(normalized).hexdigest() == expected, 'Review changed sample: ' + name)
        if not name.endswith('.png'):
            text = data.decode('utf8')
            for pattern in (r'(?i)[a-z]:[\\/]+Users[\\/]+', r'-----BEGIN (?:RSA |OPENSSH |EC )?PRIVATE KEY-----',
                            r'(?:ghp_|github_pat_|sk-live-)[A-Za-z0-9_]{20,}'):
                check(not re.search(pattern, text), 'Possible private data: ' + name)
        files[name] = data
    for directory in ['web', 'public', 'example', 'scripts']:
        for p in (root / directory).rglob('*'):
            check(not p.is_symlink() and not p.is_junction(), str(p))
            # Importing the smoke-test helper creates bytecode outside the manifest.
            if p.parent == root / 'scripts' / '__pycache__' and p.suffix == '.pyc':
                continue
            if p.is_file():
                check(p.relative_to(root).as_posix() in files, 'Unreviewed file: ' + p.name)
    check(sum(k.startswith('example/') and k.endswith('.md') for k in files) == 5, 'Unexpected sample count')
    return files

def archive(target, entries):
    with ZipFile(target, 'x', ZIP_DEFLATED) as z:
        for name, data in entries.items():
            z.writestr(name, data)
    with ZipFile(target) as z:
        check(set(z.namelist()) == set(entries), 'Unexpected archive entries')
        for name, data in entries.items():
            check(z.read(name) == data, name)

def release(files, output):
    dest = output / ('v' + version)
    dest.mkdir(parents=True, exist_ok=True)
    names = ['ObsiWiki-' + version + '-' + kind + '.zip' for kind in ['source', 'windows-amd64']]
    check(not any((dest / n).exists() for n in names), 'Version already exists. Choose a fresh output folder.')
    with TemporaryDirectory(prefix='obsiwiki-') as folder:
        stage = Path(folder)
        for name, data in files.items():
            path = stage / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)
        def run(*args, **extra):
            subprocess.run(args, cwd=stage, check=True, env={**os.environ, **extra})
        npm = shutil.which('npm.cmd' if os.name == 'nt' else 'npm')
        check(npm, 'npm not found')
        run(npm, 'ci', '--ignore-scripts', '--prefer-offline', '--no-audit', '--no-fund')
        run(npm, 'test')
        run(npm, 'run', 'build')
        run('go', 'test', '-count=1', '.')
        run('go', 'vet', '.')
        run('go', 'build', '-trimpath', '-ldflags=-s -w', '-o', 'ObsiWiki.exe', '.',
            GOOS='windows', GOARCH='amd64', CGO_ENABLED='0')
        win = {k:v for k,v in files.items() if k.startswith(('example/', 'licenses/')) or k in ('LICENSE','README.md','CHANGELOG.md','CONFIG.md','DOCKER.md','compose.hub.yaml','manage.ps1')}
        win['ObsiWiki.exe'] = (stage / 'ObsiWiki.exe').read_bytes()
        for name, entries in zip(names, [files, win]):
            archive(stage / name, entries)
        for name in names:
            data = (stage / name).read_bytes()
            with (dest / name).open('xb') as f:
                f.write(data)
            check((dest / name).read_bytes() == data, name)
            print(hashlib.sha256(data).hexdigest(), dest / name)

if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--check', action='store_true')
    parser.add_argument('--output', type=Path, default=root / 'releases')
    args = parser.parse_args()
    files = inputs()
    print('Checked', len(files), 'release inputs')
    if not args.check:
        release(files, args.output.resolve())
