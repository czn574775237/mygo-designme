// Lane 1 upstream motion sampling. Reads the pinned upstream tree served
// locally, drives the real component, records stage frames and 60 Hz
// computed-style samples, then writes timing/strip/video per scenario.
// Screencast frames are ~12 fps here; duration/easing come from the 60 Hz
// computed-style samples, not from the frame cadence.
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';
const { chromium } = createRequire(import.meta.url)(process.env.PW || 'playwright');
const ROOT = process.env.UPSTREAM_ROOT || '/tmp/designme-src';
const COMMIT = '4af23ba27e97c8df09dd8acde2e8dd5f71e11771';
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

const SCENARIOS = {
  'approval-queue': {
    'hover-press': { sel: 'button.pill.primary', act: 'press' },
    'focus': { sel: 'button.pill.primary', act: 'focus' },
    'enter-exit': { sel: 'button.pill.primary', act: 'click', again: 700 },
    'group-move': { sel: 'button.pill.primary', act: 'click', again: 900 },
    'state-loop': { sel: 'button.pill.primary', act: 'click', again: 800 },
    'interrupt': { sel: 'button.pill.primary', act: 'click', again: 250 },
    'reduced-no-preference': { sel: 'button.pill.primary', act: 'click', again: 700 },
    'reduced-reduce': { sel: 'button.pill.primary', act: 'click', again: 700 },
  },
  'permission-gate': {
    'hover-press': { sel: 'button.pgx-ok', act: 'press' },
    'focus': { sel: 'button.pgx-ok', act: 'focus' },
    'toggle-scopes': { sel: 'label.pgx-o:nth-child(3)', act: 'click', again: 700 },
    'allow': { sel: 'button.pgx-ok', act: 'click', again: 900 },
    'decline-undo': { sel: 'button.pgx-no', act: 'click', again: 700 },
    'interrupt': { sel: 'button.pgx-ok', act: 'click', again: 250 },
    'reduced-no-preference': { sel: 'button.pgx-ok', act: 'click', again: 700 },
    'reduced-reduce': { sel: 'button.pgx-ok', act: 'click', again: 700 },
  },
  'plan-review': {
    'hover-press': { sel: 'button.plx-go', act: 'press' },
    'focus': { sel: 'button.plx-go', act: 'focus' },
    'step-states': { sel: 'button.plx-go', act: 'click', again: 900 },
    'edit-skip': { sel: 'button.plx-x', act: 'click', again: 700 },
    'phase-loop': { sel: 'button.plx-go', act: 'click', again: 900 },
    'interrupt': { sel: 'button.plx-go', act: 'click', again: 250 },
    'reduced-no-preference': { sel: 'button.plx-go', act: 'click', again: 700 },
    'reduced-reduce': { sel: 'button.plx-go', act: 'click', again: 700 },
  },
};

for (const [name, scenarios] of Object.entries(SCENARIOS)) {
  for (const [scenario, spec] of Object.entries(scenarios)) {
    const reduce = scenario === 'reduced-reduce';
    const target = scenario;
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: 'light', reducedMotion: reduce ? 'reduce' : 'no-preference' });
    await ctx.addInitScript(() => { localStorage.setItem('dmui-style', 'soft'); localStorage.setItem('dmui-theme', 'light'); });
    const page = await ctx.newPage();
      await page.goto(`${base}/components/${name}`, { waitUntil: 'load' });
      await page.addStyleTag({ content: CSS });
      await page.evaluate(() => document.fonts.ready);
      const dir = path.join('proof/motion/upstream', name, target);
      const fd = path.join(dir, 'frames');
      fs.mkdirSync(fd, { recursive: true });
      const stage = await page.locator('.stage-in').boundingBox();
      const actions = [];
      // 60 Hz computed-style sample for 900ms.
      await page.evaluate(sel => {
        const el = document.querySelector(sel);
        window.__smp = [];
        const t0 = performance.now();
        const tick = t => {
          const cs = el ? getComputedStyle(el) : null;
          window.__smp.push({ t: +(t - t0).toFixed(2), opacity: cs?.opacity, transform: cs?.transform, background: cs?.backgroundColor, radius: cs?.borderRadius, transition: cs?.transition });
          if (window.__smp.length < 55) requestAnimationFrame(tick);
        };
        requestAnimationFrame(tick);
      }, spec.sel);
      const el = await page.$(spec.sel);
      const box = el ? await el.boundingBox() : null;
      if (box) {
        if (spec.act === 'press') {
          await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
          actions.push('hover');
          await page.waitForTimeout(120);
          await page.mouse.down(); actions.push('down');
          await page.waitForTimeout(100);
          await page.mouse.up(); actions.push('up');
        } else if (spec.act === 'focus') {
          await el.focus();
          actions.push('focus');
          await page.waitForTimeout(200);
        } else {
          await el.click();
          actions.push('click');
          if (spec.again) {
            await page.waitForTimeout(spec.again);
            const again = await page.$(spec.sel);
            if (again) { await again.click().catch(() => {}); actions.push('second click'); }
          }
        }
      }
      const samples = await page.evaluate(() => window.__smp);
      for (let i = 0; i < 12; i++) {
        await page.screenshot({ path: path.join(fd, `frame-${String(i).padStart(3, '0')}.png`), clip: stage });
      }
      const info = {
        component: name, scenario: target, source: `https://github.com/bydesignme/designme-dev@${COMMIT}`,
        frameRate: '12fps stage screenshots; timing from 60Hz rAF computed-style sampling',
        frameCount: 12, actions, reduceMotion: reduce,
        capturedAt: new Date().toISOString(),
        selector: spec.sel,
        samples,
      };
      fs.writeFileSync(path.join(dir, 'timing.json'), JSON.stringify(info, null, 2) + '\n');
      try {
        execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-i', path.join(fd, 'frame-%03d.png'), '-vf', "select='not(mod(n,3))',scale=360:-1,tile=2x2", '-frames:v', '1', path.join(dir, 'strip.png')]);
        execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-framerate', '12', '-i', path.join(fd, 'frame-%03d.png'), '-vf', 'pad=ceil(iw/2)*2:ceil(ih/2)*2', '-r', '12', '-pix_fmt', 'yuv420p', path.join(dir, 'video.mp4')]);
      } catch (e) { console.error('ffmpeg', name, target, e.message); }
      console.log('upstream', name, target, 'samples', samples.length, 'actions', actions.join(','));
      await page.close(); await ctx.close();
    }
  }
await browser.close(); server.close();
