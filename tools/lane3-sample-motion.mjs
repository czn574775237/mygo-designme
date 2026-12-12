// Lane-local 60Hz computed-style sampling for the three lane-3 components.
// Uses requestAnimationFrame in the page, not CDP screencast (18-52fps here).
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { createRequire } from 'node:module';

const { chromium } = createRequire(import.meta.url)(process.env.PW || 'playwright');
const ROOT = process.env.UPSTREAM_ROOT || '/tmp/designme-src';
const OUT = 'proof/motion/upstream';
const COMMIT = '4af23ba27e97c8df09dd8acde2e8dd5f71e11771';
const server = http.createServer((q, r) => {
  const p = path.join(ROOT, decodeURIComponent(q.url.split('?')[0]));
  const f = [p, p + '.html', path.join(p, 'index.html')]
    .find(x => x.startsWith(ROOT) && fs.existsSync(x) && fs.statSync(x).isFile());
  if (!f) { r.writeHead(404); return r.end(); }
  const T = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.webp': 'image/webp', '.woff2': 'font/woff2' };
  r.writeHead(200, { 'Content-Type': T[path.extname(f)] || 'application/octet-stream' });
  fs.createReadStream(f).pipe(r);
});
await new Promise(r => server.listen(0, '127.0.0.1', r));
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH || undefined });

const jobs = [
  { component: 'live-answer', scenario: 'word-entrance', url: 'components/live-answer', selector: '.lva-p .w', props: ['opacity', 'filter'], settle: 1800, sample: 700 },
  { component: 'reasoning-trail', scenario: 'header-fold', url: 'components/reasoning-trail', selector: '.rtr-chev', props: ['transform'], settle: 8000, click: '.rtr-h', sample: 600 },
  { component: 'parallel-agents', scenario: 'badge-breathe', url: 'components/parallel-agents', selector: '.aln-av', props: ['boxShadow'], settle: 900, sample: 2600 },
];

for (const job of jobs) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: 'light' });
  await ctx.addInitScript(() => { localStorage.setItem('dmui-style', 'soft'); localStorage.setItem('dmui-theme', 'light'); });
  const page = await ctx.newPage();
  await page.goto(`${base}/${job.url}`, { waitUntil: 'load' });
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(job.settle);
  if (job.click) await page.click(job.click);
  const samples = await page.evaluate(async ({ selector, props, ms }) => {
    const el = document.querySelector(selector);
    const out = [];
    if (!el) return out;
    await new Promise(resolve => {
      const t0 = performance.now();
      function tick(t) {
        const cs = getComputedStyle(el);
        out.push({ t: Math.round((t - t0) * 100) / 100, values: Object.fromEntries(props.map(p => [p, cs[p]])) });
        if (t - t0 < ms) requestAnimationFrame(tick); else resolve();
      }
      requestAnimationFrame(tick);
    });
    return out;
  }, { selector: job.selector, props: job.props, ms: job.sample });
  const dir = path.join(OUT, job.component, job.scenario);
  fs.mkdirSync(dir, { recursive: true });
  const times = samples.map(s => s.t);
  const fps = times.length > 1 ? Math.round((times.length - 1) / ((times[times.length - 1] - times[0]) / 1000)) : 0;
  const report = {
    component: job.component, scenario: job.scenario, side: 'upstream', source: COMMIT,
    method: 'requestAnimationFrame computed-style sampling (not screencast)',
    selector: job.selector, properties: job.props, fps, frameCount: samples.length,
    elapsedMs: times.length ? times[times.length - 1] : 0, samples,
    sha256: crypto.createHash('sha256').update(JSON.stringify(samples)).digest('hex'),
  };
  fs.writeFileSync(path.join(dir, 'samples.json'), JSON.stringify(report, null, 2) + '\n');
  console.log(`ok ${job.component}/${job.scenario} frames=${samples.length} fps=${fps}`);
  await page.close();
  await ctx.close();
}
await browser.close();
server.close();
