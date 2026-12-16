"""Local HTTP measurements against disposable, deterministic vaults. Python 3.12+."""
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
from http.client import HTTPConnection
from pathlib import Path
from tempfile import TemporaryDirectory
from time import perf_counter, sleep
from urllib.parse import quote
import json
import math
import os
import socket
import subprocess
import sys


@contextmanager
def serve(exe, root):
    with socket.socket() as port:
        port.bind(('127.0.0.1', 0))
        number = port.getsockname()[1]
    env = dict(os.environ, HOST='127.0.0.1', PORT=str(number),
               VAULT_DIR=str(root), SITE_TITLE='Performance')
    start = perf_counter()
    process = subprocess.Popen([str(Path(exe).resolve())], env=env, stdout=subprocess.PIPE)
    try:
        # The server prints its URL after indexing, immediately before binding.
        if not process.stdout.readline().startswith(b'ObsiWiki http://'):
            raise RuntimeError('index build failed')
        wait = perf_counter()
        while process.poll() is None and perf_counter() - wait < 10:
            try:
                with socket.create_connection(('127.0.0.1', number), timeout=.05):
                    break
            except OSError:
                sleep(.01)
        else:
            raise RuntimeError('server unavailable')
        yield number, round(1000 * (perf_counter() - start), 2)
    finally:
        if process.poll() is None:
            process.terminate()
        process.wait(timeout=10)
        process.stdout.close()


def request(conn, url):
    start = perf_counter()
    conn.request('GET', url)
    response = conn.getresponse()
    body = response.read()
    ms = (perf_counter() - start) * 1000
    if response.status != 200:
        raise RuntimeError((url, response.status))
    return ms, body


def stats(values):
    ordered = sorted(values)
    return {f'p{p}_ms': round(ordered[math.ceil(len(values) * p / 100) - 1], 3)
            for p in (50, 95, 100)}


def run(exe, root, count):
    for i in range(count):
        folder = root / f'group{i % 20}'
        folder.mkdir(exist_ok=True)
        body = (f'# 家庭网络 {i}\n\n[[note{(i + 1) % count}]]\n\n## 设置\n\n'
                + '家庭网络安装记录 测试设备 Ethernet 交换机设置。\n' * 24
                + f'\n唯一编号 KEY{i:06d}X\n')
        (folder / f'note{i}.md').write_bytes(body.encode())
    result = {'notes': count, 'sample_bytes': len(body.encode())}
    with serve(exe, root) as (port, result['startup_ms']):
        def client():
            return HTTPConnection('127.0.0.1', port, timeout=15)
        conn = client()
        index = '/api/index'
        broad = '/api/search?q=' + quote('家庭网络')
        narrow = f'/api/search?q=KEY{count-1:06d}X'
        note = '/api/note?note=group0%2Fnote0.md'
        raw = request(conn, index)[1]
        result['index_bytes'] = len(raw)
        assert len(json.loads(raw)['list']) == count
        assert len(json.loads(request(conn, broad)[1])) == min(count, 60)
        assert len(json.loads(request(conn, narrow)[1])) == 1
        for name, url in [('index', index), ('broad', broad), ('narrow', narrow), ('note', note)]:
            result[name] = stats([request(conn, url)[0] for _ in range(50)])

        def worker(_):
            c = client()
            try:
                return [request(c, url)[0] for url in [broad, narrow, note, index] * 10]
            finally:
                c.close()

        with ThreadPoolExecutor(max_workers=6) as pool:
            start = perf_counter()
            samples = sum(pool.map(worker, range(6)), [])
            result['mixed_rps'] = round(len(samples) / (perf_counter() - start), 1)
            result['mixed'] = stats(samples)
        marker = 'hot-reload-check'
        start = perf_counter()
        (root / 'group0/note0.md').write_text(marker, encoding='utf8')
        while marker.encode() not in request(conn, note)[1]:
            if perf_counter() - start > 15:
                raise TimeoutError('note not reloaded')
            sleep(.05)
        result['refresh_ms'] = round((perf_counter() - start) * 1000)
        conn.close()
    return result


if __name__ == '__main__':
    if len(sys.argv) < 2:
        sys.exit('usage: python scripts/performance.py <binary> [100 1000 5000]')
    for size in map(int, sys.argv[2:] or [100, 1000, 5000]):
        with TemporaryDirectory(prefix='obsiwiki-bench-') as folder:
            print(json.dumps(run(sys.argv[1], Path(folder), size)), flush=True)
