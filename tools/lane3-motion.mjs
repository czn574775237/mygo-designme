// Lane-3 upstream motion capture. Records real Chromium frames of the
// designme-dev demo at the pinned commit for every timing.json scenario.
// Run with PW=<path to playwright> node tools/lane3-motion.mjs
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';

const { chromium } = createRequire(import.meta.url)(process.env.PW || 'playwright');
const ROOT = process.env.UPSTREAM_ROOT || '/tmp/designme-src';
const OUT = 'proof/motion/upstream';
const CHROMIUM = process.env.CHROMIUM_PATH || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const CSS = `.pg-top,.dc-bar,.cp-anim,.hand,.dc-side,.pg-nav,.pg-foot,.dc-theme,aside,nav,footer{display:none!important}
html,body{overflow:hidden!important;margin:0!important;height:900px!important;background:var(--dm-page)!important}
.pg-demo{position:fixed!important;inset:0!important;width:1440px!important;height:900px!important;min-height:0!important;margin:0!important;padding:0!important;display:flex!important;align-items:center!important;justify-content:center!important;background:var(--dm-page)!important;border:0!important;box-shadow:none!important}
.cp-demo{width:100%!important;height:100%!important;min-height:0!important;display:flex!important;align-items:center!important;justify-content:center!important;background:none!important;border:0!important;box-shadow:none!important}
.stage-in{width:440px!important;max-width:440px!important;min-height:0!important;height:auto!important;margin:0 auto!important}`;

const clickHidden = (page, sel) => page.evaluate(s => document.querySelector(s)?.click(), sel);
const clickNth = (page, sel, n) => page.evaluate(([s, i]) => document.querySelectorAll(s)[i]?.click(), [sel, n]);
const jobs = [
  { c: 'live-answer', s: 'word-entrance', wait: 1500 },
  { c: 'live-answer', s: 'follow-up-stagger', wait: 12000, at: { 2: p => clickNth(p, '.lva-fu button', 0) } },
  { c: 'live-answer', s: 'shimmer', wait: 3500 },
  { c: 'live-answer', s: 'hover-press', wait: 12000, at: {
    0: async p => { const b = await p.locator('.lva-fu button').first().boundingBox(); if (b) await p.mouse.move(b.x + b.width / 2, b.y + b.height / 2); },
    4: p => p.mouse.down(), 8: p => p.mouse.up(),
  } },
  { c: 'live-answer', s: 'sources-fold', wait: 12000, at: { 2: p => p.click('.lva-sb'), 9: p => p.click('.lva-sb') } },
  { c: 'live-answer', s: 'pin-redirect', wait: 12000, at: { 2: p => clickNth(p, '.cite', 0), 9: p => clickNth(p, '.cite', 1) } },
  { c: 'live-answer', s: 'reduced-motion', wait: 12000, reduce: true, at: { 2: p => clickNth(p, '.lva-fu button', 0) } },
  { c: 'reasoning-trail', s: 'header-fold', wait: 14000, at: { 2: p => p.click('.rtr-h'), 9: p => p.click('.rtr-h') } },
  { c: 'reasoning-trail', s: 'row-entrance', wait: 2500 },
  { c: 'reasoning-trail', s: 'step-done', wait: 9000, at: { 2: p => p.click('.rtr-h'), 7: p => p.click('.rtr-h') } },
  { c: 'reasoning-trail', s: 'view-switch', wait: 14000, at: { 2: p => clickHidden(p, '.demo [data-v="notes"]'), 9: p => clickHidden(p, '.demo [data-v="sources"]') } },
  { c: 'reasoning-trail', s: 'reflow', wait: 14000, at: { 2: p => clickHidden(p, '.demo [data-v="sources"]'), 9: p => clickHidden(p, '.demo [data-v="edits"]') } },
  { c: 'reasoning-trail', s: 'interrupt', wait: 14000, at: { 2: p => clickHidden(p, '.demo [data-v="notes"]'), 5: p => clickHidden(p, '.demo [data-v="edits"]') } },
  { c: 'reasoning-trail', s: 'reduced-motion', wait: 14000, reduce: true, at: { 2: p => clickHidden(p, '.demo [data-v="notes"]') } },
  { c: 'parallel-agents', s: 'badge-breathe', wait: 3000 },
  { c: 'parallel-agents', s: 'step-sheen', wait: 3000 },
  { c: 'parallel-agents', s: 'badge-ping', wait: 16000 },
  { c: 'parallel-agents', s: 'relay-draw', wait: 16000 },
  { c: 'parallel-agents', s: 'handoff-fold', wait: 16000, at: { 2: p => clickNth(p, '.aln-row', 1), 9: p => clickNth(p, '.aln-row', 1) } },
  { c: 'parallel-agents', s: 'pause-switch', wait: 3000, at: { 2: p => clickHidden(p, '.aln-pause'), 9: p => clickHidden(p, '.aln-pause') } },
  { c: 'parallel-agents', s: 'log-fold', wait: 16000, at: { 2: p => clickNth(p, '.aln-row', 0), 9: p => clickNth(p, '.aln-row', 0) } },
  { c: 'parallel-agents', s: 'reduced-motion', wait: 3000, reduce: true, at: { 2: p => clickHidden(p, '.aln-pause') } },

];

const server = http.createServer((q, r) => {
  const p = path.join(ROOT, decodeURIComponent(q.url.split('?')[0]));
  const f = [p, p + '.html', path.join(p, 'index.html')].find(x => x.startsWith(ROOT) && fs.existsSync(x) && fs.statSync(x).isFile());
  if (!f) { r.writeHead(404); return r.end(); }
  const T = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
  r.writeHead(200, { 'Content-Type': T[path.extname(f)] || 'application/octet-stream' });
  fs.createReadStream(f).pipe(r);
});
await new Promise(r => server.listen(0, '127.0.0.1', r));
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await chromium.launch({ executablePath: CHROMIUM, headless: true });

for (const job of jobs) {
  if (process.env.ONLY && !process.env.ONLY.split(',').includes(`${job.c}/${job.s}`)) continue;
  const dir = path.join(OUT, job.c, job.s, 'frames');
  fs.mkdirSync(dir, { recursive: true });
  const ctx = await browser.newContext({
    viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, colorScheme: 'light',
    reducedMotion: job.reduce ? 'reduce' : 'no-preference',
  });
  await ctx.addInitScript(() => { localStorage.setItem('dmui-style', 'soft'); localStorage.setItem('dmui-theme', 'light'); });
  const page = await ctx.newPage();
  await page.goto(`${base}/components/${job.c}`, { waitUntil: 'load' });
  await page.addStyleTag({ content: CSS });
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(job.wait);
  for (let i = 0; i < 16; i++) {
    if (job.at?.[i]) await job.at[i](page);
    await page.screenshot({ path: path.join(dir, `frame-${String(i).padStart(3, '0')}.png`) });
    await page.waitForTimeout(90);
  }
  fs.copyFileSync(path.join(dir, 'frame-005.png'), path.join(dir, 'failure-before.png'));
  fs.copyFileSync(path.join(dir, 'frame-010.png'), path.join(dir, 'failure-after.png'));
  const out = path.dirname(dir);
  execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-i', path.join(dir, 'frame-%03d.png'),
    '-vf', 'scale=360:-1,tile=4x4', '-frames:v', '1', path.join(out, 'strip.png')]);
  execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-framerate', '12', '-i', path.join(dir, 'frame-%03d.png'),
    '-pix_fmt', 'yuv420p', path.join(out, 'video.mp4')]);
  console.log('captured', job.c, job.s);
  await ctx.close();
}
await browser.close();
server.close();
