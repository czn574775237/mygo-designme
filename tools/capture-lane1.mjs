// Lane 1 static baseline capture. Read-only copy of the frozen
// tools/capture-upstream.mjs adapted to this lane's three components.
// It serves the upstream tree at the pinned commit from /tmp/designme-src,
// freezes the demo stories at their initial state, and captures stage-only
// 1440×900 frames. Per-component provenance is written next to the PNGs.
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { createRequire } from 'node:module';
const { chromium } = createRequire(import.meta.url)(process.env.PW || 'playwright');
const ROOT = process.env.UPSTREAM_ROOT || '/tmp/designme-src';
const OUT = 'reference/upstream';
const COMMIT = '4af23ba27e97c8df09dd8acde2e8dd5f71e11771';
const EXPECT = {
  'approval-queue': ['Publish the pricing page', 'Waiting for your approval', 'Needs you', 'Running', 'Done'],
  'permission-gate': ['Allow the agent to edit Figma?', 'Read frames', 'Publish library', 'Allow 2 scopes'],
  'plan-review': ['Plan: redesign the pricing page', 'Click a step to edit it', 'Approve plan', 'About 4 min'],
};
const CSS = `.pg-top,.dc-bar,.cp-anim,.hand,.dc-side,.pg-nav,.pg-foot,.dc-theme,aside,nav,footer,.stage-in .demo{display:none!important}
html,body{overflow:hidden!important;margin:0!important;height:900px!important;background:var(--dm-page)!important}
.pg-demo{position:fixed!important;inset:0!important;width:1440px!important;height:900px!important;min-height:0!important;margin:0!important;padding:0!important;display:flex!important;align-items:center!important;justify-content:center!important;background:var(--dm-page)!important;border:0!important;box-shadow:none!important}
.cp-demo{width:100%!important;height:100%!important;min-height:0!important;display:flex!important;align-items:center!important;justify-content:center!important;background:none!important;border:0!important;box-shadow:none!important}
.stage-in{width:440px!important;max-width:440px!important;min-height:0!important;height:auto!important;margin:0 auto!important}`;
const server = http.createServer((q, r) => {
  const p = path.join(ROOT, decodeURIComponent(q.url.split('?')[0]));
  const f = [p, p + '.html', path.join(p, 'index.html')].find(x => x.startsWith(ROOT) && fs.existsSync(x) && fs.statSync(x).isFile());
  if (!f) { r.writeHead(404); return r.end(); }
  const T = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.webp': 'image/webp', '.woff2': 'font/woff2' };
  r.writeHead(200, { 'Content-Type': T[path.extname(f)] || 'application/octet-stream' });
  fs.createReadStream(f).pipe(r);
});
await new Promise(r => server.listen(0, '127.0.0.1', r));
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH || undefined });
const probe = () => {
  const e = document.querySelector('.stage-in');
  if (!e) return { text: '', truncated: ['no stage'], blurred: [], width: 0, painted: false };
  const txt = e.innerText.replace(/\s+/g, ' ').trim();
  const truncated = [], blurred = [];
  for (const x of e.querySelectorAll('*')) {
    const cs = getComputedStyle(x);
    if (!x.textContent || !x.textContent.trim()) continue;
    if ((cs.overflowX === 'hidden' || cs.textOverflow === 'ellipsis') && x.clientWidth > 0 && x.scrollWidth > x.clientWidth + 1)
      truncated.push((x.className || x.tagName) + ':' + x.textContent.trim().slice(0, 24));
    if (cs.visibility === 'visible' && x.getBoundingClientRect().width > 0 && cs.filter && cs.filter.includes('blur(') && !/blur\(0(px)?\)/.test(cs.filter))
      blurred.push((x.className || x.tagName) + ':' + cs.filter);
  }
  const root = e.firstElementChild;
  const painted = !!root && parseFloat(getComputedStyle(root).opacity) > 0.95 && root.getBoundingClientRect().height > 80;
  return { text: txt, truncated, blurred, width: Math.round(e.getBoundingClientRect().width * 100) / 100, painted };
};
for (const name of Object.keys(EXPECT)) {
  const files = [];
  for (const style of ['blueprint', 'soft', 'studio']) {
    for (const theme of ['light', 'dark']) {
      const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: theme, deviceScaleFactor: 1 });
      await ctx.addInitScript(([s, t]) => {
        localStorage.setItem('dmui-style', s); localStorage.setItem('dmui-theme', t);
        // Freeze the scripted demo at its initial, settled state: the story
        // uses setTimeout for every wait, so defer all waits >= 400ms.
        const real = window.setTimeout;
        window.setTimeout = function (fn, ms, ...rest) {
          return real.call(window, fn, typeof ms === 'number' && ms >= 400 ? 3600000 : ms, ...rest);
        };
      }, [style, theme]);
      const page = await ctx.newPage();
      await page.goto(`${base}/components/${name}`, { waitUntil: 'load' });
      await page.addStyleTag({ content: CSS });
      await page.evaluate(() => document.fonts.ready);
      const start = Date.now(); let prev = null, ok = false, last = null;
      while (Date.now() - start < 20000) {
        last = await page.evaluate(probe);
        if (Date.now() - start >= 900 && EXPECT[name].every(s => last.text.includes(s)) && last.painted && last.truncated.length === 0 && last.blurred.length === 0 && prev && prev.width === last.width) { ok = true; break; }
        prev = last; await page.waitForTimeout(50);
      }
      if (!ok) throw new Error(`${name}/${style}-${theme} never reached a validated state: ${JSON.stringify(last)}`);
      const dir = path.join(OUT, name);
      fs.mkdirSync(dir, { recursive: true });
      const file = path.join(dir, `${style}-${theme}.png`);
      const buf = await page.screenshot({ path: file });
      files.push({ component: name, style, theme, url: `${base}/components/${name} (local static serve of ${COMMIT})`, file: `reference/upstream/${name}/${style}-${theme}.png`, sha256: crypto.createHash('sha256').update(buf).digest('hex'), bytes: buf.length, text: last.text, expectedText: EXPECT[name], validated: true, truncated: last.truncated, blurred: last.blurred, stageWidth: last.width, waitMs: Date.now() - start });
      process.stdout.write(`ok ${name}/${style}-${theme} ${buf.length} wait=${Date.now() - start}ms width=${last.width}\n`);
      await page.close(); await ctx.close();
    }
  }
  const provenance = { commit: COMMIT, sourceRepo: 'https://github.com/bydesignme/designme-dev', capturedAt: new Date().toISOString(), tool: 'tools/capture-lane1.mjs (Playwright chromium_headless_shell-1255)', viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, capture: 'stage only, site chrome and demo switcher hidden, scripted story frozen at its initial state', validation: 'expected text present, no clipped text, no active blur animation, width stable across two samples', files };
  fs.writeFileSync(path.join(OUT, name, 'provenance.json'), JSON.stringify(provenance, null, 2) + '\n');
  console.log('wrote', `reference/upstream/${name}/provenance.json`);
}
await browser.close(); server.close();
console.log('DONE lane1 validated 18 baselines');
