"""Sync reviewed public ObsiWiki files to GitHub main and publish releases via gh."""
import argparse
import base64
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
BINARY_SUFFIXES = {'.png', '.jpg', '.jpeg', '.webp', '.avif', '.gif', '.ico', '.zip', '.woff', '.woff2', '.ttf'}


def find_gh(explicit: str | None) -> str:
    if explicit:
        return explicit
    env_gh = os.environ.get('GH_CLI')
    if env_gh:
        return env_gh
    found = shutil.which('gh')
    if not found:
        sys.exit('gh CLI not found on PATH; pass --gh or set GH_CLI')
    return found


def run_gh(gh: str, args: list[str], stdin_data: bytes | None = None) -> str:
    proc = subprocess.run([gh, *args], input=stdin_data, capture_output=True, check=False)
    if proc.returncode != 0:
        err = proc.stderr.decode('utf-8', 'replace').strip()
        out = proc.stdout.decode('utf-8', 'replace').strip()
        raise RuntimeError(f'gh {" ".join(args[:3])} failed: {err or out}')
    return proc.stdout.decode('utf-8')


def gh_api(gh: str, endpoint: str, method: str = 'GET', payload: dict | None = None) -> dict:
    args = ['api', endpoint, '-X', method]
    stdin_data = None
    if payload is not None:
        args += ['--input', '-']
        stdin_data = json.dumps(payload, ensure_ascii=False).encode('utf-8')
    return json.loads(run_gh(gh, args, stdin_data))


def git_blob_sha(data: bytes) -> str:
    header = f'blob {len(data)}\0'.encode('ascii')
    return hashlib.sha1(header + data).hexdigest()


def collect_public_files() -> dict[str, bytes]:
    subprocess.run([sys.executable, str(ROOT / 'scripts' / 'release.py'), '--check'], cwd=ROOT, check=True)
    manifest = json.loads((ROOT / 'scripts' / 'release-files.json').read_text('utf-8'))
    paths = list(manifest.keys())
    workflows = ROOT / '.github' / 'workflows'
    if workflows.is_dir():
        for wf in sorted(workflows.glob('*.yml')):
            paths.append(wf.relative_to(ROOT).as_posix())
    files: dict[str, bytes] = {}
    for rel in sorted(set(paths)):
        p = ROOT / rel
        raw = p.read_bytes()
        if p.suffix.lower() not in BINARY_SUFFIXES:
            raw = raw.replace(b'\r\n', b'\n')
        files[rel] = raw
    return files


def remote_tree_map(gh: str, repo: str, branch: str) -> tuple[str, str, dict[str, str]]:
    ref = gh_api(gh, f'repos/{repo}/git/ref/heads/{branch}')
    commit_sha = ref['object']['sha']
    commit = gh_api(gh, f'repos/{repo}/git/commits/{commit_sha}')
    tree_sha = commit['tree']['sha']
    tree = gh_api(gh, f'repos/{repo}/git/trees/{tree_sha}?recursive=1')
    blobs = {entry['path']: entry['sha'] for entry in tree['tree'] if entry['type'] == 'blob'}
    return commit_sha, tree_sha, blobs


def compute_diff(local_files: dict[str, bytes], remote_blobs: dict[str, str]):
    added, modified, deleted = [], [], []
    for path, data in sorted(local_files.items()):
        sha = git_blob_sha(data)
        if path not in remote_blobs:
            added.append(path)
        elif remote_blobs[path] != sha:
            modified.append(path)
    for path in sorted(remote_blobs):
        if path not in local_files:
            deleted.append(path)
    return added, modified, deleted


def changelog_section(version: str) -> str:
    text = (ROOT / 'CHANGELOG.md').read_text('utf-8').replace('\r\n', '\n')
    pattern = rf'^## {re.escape(version)}\s*\n([\s\S]*?)(?=^## |\Z)'
    m = re.search(pattern, text, re.MULTILINE)
    return m.group(1).strip() if m else ''


def build_release_notes(version: str, assets: list[Path], repo: str) -> str:
    section = changelog_section(version)
    lines = [f'## ObsiWiki {version}', '']
    if section:
        lines += ['### 本次更新', section, '']
    lines += [
        '### 安装与升级',
        f'Windows x64 下载 `ObsiWiki-{version}-windows-amd64.zip`，Docker Compose 本地构建下载 `ObsiWiki-{version}-source.zip`，容器部署可直接拉取 `chirophy/obsiwiki:{version}` 或 `latest`。详见[使用说明](https://github.com/{repo}/blob/v{version}/README.md)。',
        '',
        '## SHA-256',
        '',
        '```text',
    ]
    for asset in assets:
        digest = hashlib.sha256(asset.read_bytes()).hexdigest()
        lines.append(f'{digest}  {asset.name}')
    lines.append('```')
    return '\n'.join(lines) + '\n'


def push_changes(gh: str, repo: str, branch: str, message: str, local_files: dict[str, bytes]):
    parent_sha, base_tree, remote_blobs = remote_tree_map(gh, repo, branch)
    added, modified, deleted = compute_diff(local_files, remote_blobs)
    if not (added or modified or deleted):
        print(f'GitHub {repo}@{branch} is already up to date ({parent_sha[:10]}).')
        return parent_sha
    entries = []
    for rel in added + modified:
        data = local_files[rel]
        if Path(rel).suffix.lower() in BINARY_SUFFIXES:
            blob = gh_api(gh, f'repos/{repo}/git/blobs', 'POST', {
                'content': base64.b64encode(data).decode('ascii'),
                'encoding': 'base64',
            })
            entries.append({'path': rel, 'mode': '100644', 'type': 'blob', 'sha': blob['sha']})
        else:
            entries.append({'path': rel, 'mode': '100644', 'type': 'blob', 'content': data.decode('utf-8')})
    for rel in deleted:
        entries.append({'path': rel, 'mode': '100644', 'type': 'blob', 'sha': None})
    new_tree = gh_api(gh, f'repos/{repo}/git/trees', 'POST', {'base_tree': base_tree, 'tree': entries})
    new_commit = gh_api(gh, f'repos/{repo}/git/commits', 'POST', {
        'message': message,
        'tree': new_tree['sha'],
        'parents': [parent_sha],
    })
    commit_sha = new_commit['sha']
    gh_api(gh, f'repos/{repo}/git/refs/heads/{branch}', 'PATCH', {'sha': commit_sha, 'force': False})
    print(f'Pushed {len(added)} added, {len(modified)} modified, {len(deleted)} deleted -> {commit_sha}')
    return commit_sha


def publish_release(gh: str, repo: str, branch: str, assets_dir: Path, notes_file: Path | None):
    version = json.loads((ROOT / 'package.json').read_text('utf-8'))['version']
    candidate = assets_dir / f'v{version}'
    folder = candidate if candidate.is_dir() else assets_dir
    assets = [
        folder / f'ObsiWiki-{version}-source.zip',
        folder / f'ObsiWiki-{version}-windows-amd64.zip',
    ]
    for asset in assets:
        if not asset.is_file():
            sys.exit(f'Missing release asset: {asset}')
    with TemporaryDirectory(prefix='obsiwiki-notes-') as tmp:
        notes_path = notes_file
        if notes_path is None:
            notes_path = Path(tmp) / f'release-notes-{version}.md'
            notes_path.write_text(build_release_notes(version, assets, repo), encoding='utf-8')
        out = run_gh(gh, [
            'release', 'create', f'v{version}',
            '-R', repo,
            '--target', branch,
            '--title', f'ObsiWiki v{version}',
            '--notes-file', str(notes_path),
            *(str(a) for a in assets),
        ])
        print(out.strip())


def main():
    parser = argparse.ArgumentParser(description='Compare and sync reviewed ObsiWiki public files to GitHub.')
    parser.add_argument('--repo', default='chirophy/ObsiWiki')
    parser.add_argument('--branch', default='main')
    parser.add_argument('--gh', help='Explicit path to gh executable')
    parser.add_argument('--push', action='store_true', help='Create an atomic public commit on GitHub')
    parser.add_argument('--message', help='Commit message when using --push')
    parser.add_argument('--release', action='store_true', help='Publish GitHub Release for package.json version')
    parser.add_argument('--assets-dir', type=Path, default=ROOT.parent / 'Releases')
    parser.add_argument('--notes-file', type=Path)
    args = parser.parse_args()

    gh = find_gh(args.gh)
    local_files = collect_public_files()
    if not args.push and not args.release:
        commit_sha, _, remote_blobs = remote_tree_map(gh, args.repo, args.branch)
        added, modified, deleted = compute_diff(local_files, remote_blobs)
        print(f'Remote {args.repo}@{args.branch} = {commit_sha[:10]} ({len(local_files)} public files)')
        for label, items in (('ADD', added), ('MOD', modified), ('DEL', deleted)):
            for item in items:
                print(f'  {label} {item}')
        if not (added or modified or deleted):
            print('  (no differences)')
        return
    if args.push:
        version = json.loads((ROOT / 'package.json').read_text('utf-8'))['version']
        msg = args.message or f'Release ObsiWiki {version}'
        push_changes(gh, args.repo, args.branch, msg, local_files)
    if args.release:
        publish_release(gh, args.repo, args.branch, args.assets_dir, args.notes_file)


if __name__ == '__main__':
    main()
