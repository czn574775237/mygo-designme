// 60 Hz computed-style sampling for sub-frame upstream motions.
// Uses rAF in the page (not CDP screencast, which ran at 18-52 fps here).
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
const { chromium } = createRequire(import.meta.url)(process.env.PW || 'playwright');
const ROOT = process.env.UPSTREAM_ROOT || '/tmp/designme-src';
const OUT = 'proof/motion/upstream/60hz';
fs.mkdirSync(OUT, { recursive: true });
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
const jobs = [
  { name: 'status-pill-press', url: 'components/status-pill', selector: '.spl-pill' },
  { name: 'composer-send-press', url: 'components/composer', selector: '.cpx-send', type: '.cpx-ta' },
];
const report = { fps: 60, source: 'bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771', method: 'requestAnimationFrame computed-style sampling', jobs: [] };
for (const job of jobs) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: 'light' });
  await ctx.addInitScript(() => { localStorage.setItem('dmui-style', 'soft'); localStorage.setItem('dmui-theme', 'light'); });
  const page = await ctx.newPage();
  await page.goto(`${base}/${job.url}`, { waitUntil: 'load' });
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(500);
  if (job.type) await page.type(job.type, 'Tighten the spacing on the plan cards', { delay: 10 });
  await page.evaluate(({ selector }) => {
    const el = document.querySelector(selector);
    window.__samples = [];
    const t0 = performance.now();
    window.__phase = 'idle';
    function tick(t) {
      const cs = getComputedStyle(el);
      window.__samples.push({ t: +(t - t0).toFixed(2), phase: window.__phase, transform: cs.transform, boxShadow: cs.boxShadow, background: cs.backgroundColor, radius: cs.borderRadius, width: +el.getBoundingClientRect().width.toFixed(2) });
      if (window.__samples.length < 120) requestAnimationFrame(tick);
    }
    requestAnimationFrame(tick);
  }, { selector: job.selector });
  const box = await page.locator(job.selector).boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.waitForTimeout(170);
  await page.evaluate(() => { window.__phase = 'down'; });
  await page.mouse.down();
  await page.waitForTimeout(100);
  await page.evaluate(() => { window.__phase = 'up'; });
  await page.mouse.up();
  await page.waitForTimeout(300);
  const samples = await page.evaluate(() => { window.__phase = 'done'; return window.__samples.slice(0, 40); });
  report.jobs.push({ name: job.name, samples });
  fs.writeFileSync(path.join(OUT, `${job.name}.json`), JSON.stringify({ fps: 60, samples }, null, 2) + '\n');
  console.log(job.name, samples.length, 'samples');
  await ctx.close();
}
fs.writeFileSync(path.join(OUT, 'report.json'), JSON.stringify(report, null, 2) + '\n');
await browser.close(); server.close();
