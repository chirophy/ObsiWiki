"""Optional release smoke test. Requires Python Playwright and Edge or Chromium."""
import base64
from pathlib import Path
import sys
from tempfile import TemporaryDirectory
from playwright.sync_api import sync_playwright
from performance import serve


def run(page, url, root, width):
    page.set_viewport_size({'width': width, 'height': 820})
    page.emulate_media(reduced_motion='reduce' if width < 760 else 'no-preference')
    page.goto(url)
    page.wait_for_selector('.home')
    page.wait_for_selector('html:not([data-move])')

    def layout(selector):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
        return [page.locator(k).bounding_box()['x'] for k in ('.brand', '.theme', selector)]

    home = layout('.home')
    page.click('.primary' if width > 760 else '.hamb')
    page.wait_for_selector('.layout')
    page.wait_for_selector('html:not([data-move])')
    assert home == layout('.layout')
    page.keyboard.press('Control+k')
    page.fill('.bar input', 'jtzw')
    page.wait_for_selector('.hits a')
    assert page.locator('.hits a').count() == 1
    page.fill('.bar input', '共同')
    page.wait_for_selector('.hits mark')
    assert page.locator('.hits a').count() == 2
    page.keyboard.press('ArrowDown')
    assert page.locator('.chosen').inner_text().startswith('硬件')
    page.keyboard.press('ArrowUp')
    page.keyboard.press('Enter')
    page.wait_for_selector('article img.previewable')
    assert page.inner_text('.reader h1') == '家庭组网'
    page.click('article img.previewable')
    page.wait_for_selector('.viewer img')
    assert page.locator('.viewer img').evaluate('i=>i.decode().then(()=>i.naturalWidth>0)')
    page.click('.viewer [aria-label="放大"]')
    assert page.inner_text('.viewer output') == '125%'
    page.keyboard.press('Escape')
    page.wait_for_selector('.viewer', state='hidden')
    page.click('.related a')
    page.wait_for_selector('.related h2:has-text("引用本文")')
    assert page.inner_text('.reader h1') == '硬件'
    if width < 760:
        (root / 'b.md').write_text('# 硬件\n共同 [[a]]', encoding='utf8')
        page.wait_for_selector('.related h2:has-text("互相引用")')
        assert page.locator('.related a').count() == 1
    page.click('.related a')
    page.wait_for_selector('article img.previewable')
    page.click('.brand')
    page.wait_for_selector('.home')
    page.wait_for_selector('html:not([data-move])')
    assert layout('.home') == home
    print(f'{width}px OK')


def main(exe, channel):
    with TemporaryDirectory(prefix='obsiwiki-ui-') as folder:
        root = Path(folder)
        (root / '.obsiwiki.yaml').write_text('sort: name\nbanner: {title: Smoke}', encoding='utf8')
        (root / 'a.md').write_text('# 家庭组网\n共同 [[b]] ![[本地 图.png]]', encoding='utf8')
        (root / 'b.md').write_text('# 硬件\n共同', encoding='utf8')
        (root / 'draft.md').write_text('---\ndraft: true\n---\n共同', encoding='utf8')
        (root / '本地 图.png').write_bytes(base64.b64decode(
            'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII='))
        with serve(exe, root) as (port, _), sync_playwright() as p:
            url = f'http://127.0.0.1:{port}/'
            browser = p.chromium.launch(channel=channel)
            try:
                page = browser.new_page()
                page.set_default_timeout(9000)
                page.route('**/*', lambda route: route.continue_()
                           if route.request.url.startswith(url) else route.abort())
                errors = []
                page.on('pageerror', lambda error: errors.append(str(error)))
                for width in (1440, 390):
                    run(page, url, root, width)
                assert not errors, errors
            finally:
                browser.close()


if __name__ == '__main__':
    if len(sys.argv) not in (2, 3):
        sys.exit('usage: python scripts/browser_smoke.py <binary> [msedge]')
    main(sys.argv[1], sys.argv[2] if len(sys.argv) == 3 else None)
