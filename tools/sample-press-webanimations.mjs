// 60Hz press evidence through the Web Animations API. Computed styles are
// sampled on the actual pressed element at fixed animation times, so a
// sub-frame transition cannot be missed by the screencast frame rate.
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
  { name: 'composer-send-press', url: 'components/composer', selector: '.cpx-send', type: '.cpx-ta' },
  { name: 'status-pill-press', url: 'components/status-pill', selector: '.spl-pill' },
];
const report = {
  source: 'bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771',
  method: 'Web Animations: pause element.getAnimations({subtree:true}), set currentTime, read getComputedStyle on the pressed element',
  timesMs: [0, 16, 32, 48, 60, 160, 220],
  jobs: [],
};
for (const job of jobs) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: 'light' });
  await ctx.addInitScript(() => { localStorage.setItem('dmui-style', 'soft'); localStorage.setItem('dmui-theme', 'light'); });
  const page = await ctx.newPage();
  await page.goto(`${base}/${job.url}`, { waitUntil: 'load' });
  await page.evaluate(() => document.fonts.ready);
  if (job.type) { await page.click(job.type); await page.type(job.type, 'Tighten the spacing on the plan cards', { delay: 5 }); }
  await page.waitForTimeout(300);
  await page.hover(job.selector);
  const box = await page.locator(job.selector).boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  const data = await page.evaluate(({ selector, times }) => {
    const el = document.querySelector(selector);
    const anims = el.getAnimations({ subtree: true });
    anims.forEach(a => a.pause());
    const child = el.querySelector('svg, .spl-g');
    const shimTarget = document.querySelector('.dm-shim, .shim') || el.querySelector('.dm-shim, .shim');
    const samples = times.map(t => {
      anims.forEach(a => { a.currentTime = t; });
      const cs = getComputedStyle(el);
      const cc = child ? getComputedStyle(child) : null;
      return {
        t,
        transform: cs.transform,
        background: cs.backgroundColor,
        boxShadow: cs.boxShadow,
        opacity: cs.opacity,
        childTransform: cc ? cc.transform : null,
        childOpacity: cc ? cc.opacity : null,
        shimPosition: shimTarget ? getComputedStyle(shimTarget).backgroundPosition : null,
        shimFilter: shimTarget ? getComputedStyle(shimTarget).filter : null,
      };
    });
    return {
      active: el.matches(':active'),
      animations: anims.map(a => ({
        property: a.transitionProperty || a.animationName || a.constructor.name,
        duration: a.effect?.getTiming?.().duration ?? null,
        easing: a.effect?.getTiming?.().easing ?? null,
      })),
      samples,
    };
  }, { selector: job.selector, times: report.timesMs });
  await page.mouse.up();
  report.jobs.push({ name: job.name, ...data });
  fs.writeFileSync(path.join(OUT, `${job.name}-webanimations.json`), JSON.stringify({ name: job.name, ...data }, null, 2) + '\n');
  console.log(job.name, data.animations.length, 'animations', data.samples.length, 'samples');
  await ctx.close();
}
fs.writeFileSync(path.join(OUT, 'press-webanimations.json'), JSON.stringify(report, null, 2) + '\n');
await browser.close(); server.close();
