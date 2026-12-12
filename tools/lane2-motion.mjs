// Lane 2 upstream motion proof: CDP frame capture at the fixed commit.
// Screencast runs at whatever rate Chromium delivers (recorded in timing.json);
// the 60Hz sampling companion in tools/sample-short-motion.mjs covers sub-frame
// pressed-state checks. No claim of 60fps is made for these videos.
import http from 'node:http';import fs from 'node:fs';import path from 'node:path';import {createRequire} from 'node:module';
const {chromium}=createRequire(import.meta.url)(process.env.PW || 'playwright');
const ROOT=process.env.UPSTREAM_ROOT || '/tmp/designme-src';
const OUT='proof/motion/upstream';
const COMMIT='4af23ba27e97c8df09dd8acde2e8dd5f71e11771';
const CSS=`.pg-top,.dc-bar,.cp-anim,.hand,.dc-side,.pg-nav,.pg-foot,.dc-theme,aside,nav,footer,.stage-in .demo{display:none!important}
html,body{overflow:hidden!important;margin:0!important;height:900px!important;background:var(--dm-page)!important}
.pg-demo{position:fixed!important;inset:0!important;width:1440px!important;height:900px!important;min-height:0!important;margin:0!important;padding:0!important;display:flex!important;align-items:center!important;justify-content:center!important;background:var(--dm-page)!important;border:0!important;box-shadow:none!important}
.cp-demo{width:100%!important;height:100%!important;min-height:0!important;display:flex!important;align-items:center!important;justify-content:center!important;background:none!important;border:0!important;box-shadow:none!important}
.stage-in{width:440px!important;max-width:440px!important;min-height:0!important;height:auto!important;margin:0 auto!important}`;
const EXPECT={
 'attachment-tray':['brief.pdf','Pricing.fig','signups.csv','The agent can read 3 files now'],
 'answer-action-bar':['2 / 2','Fixes the saving: 21%, not 15%'],
 'response-versions':['2 / 2','One plan per stage of your team.'],
};
const SPECS={
 'attachment-tray':{
  hover:{sel:'.atx-it .ib',kind:'hover'},focus:{sel:'.atx-it .ib',kind:'focus'},
  'enter-exit':[{at:250,click:'.atx-sample'},{at:1400,click:'.atx-it .ib'}],
  'state-loop':[{at:250,click:'.atx-sample'},{at:1100,click:'.atx-it .ib'}],
  interrupt:[{at:250,click:'.atx-sample'},{at:600,click:'.atx-it .ib'},{at:900,click:'.atx-it .ib'}],
 },
 'answer-action-bar':{
  hover:{sel:'.aab-cp',kind:'hover'},focus:{sel:'.aab-cp',kind:'focus'},
  collapse:[{at:250,click:'.aab-dn'}],
  'enter-exit':[{at:250,click:'.aab-re'},{at:1800,click:'.aab-prev'}],
  'state-loop':[{at:250,click:'.aab-next'},{at:900,click:'.aab-re'},{at:1800,click:'.aab-prev'}],
  interrupt:[{at:250,click:'.aab-re'},{at:500,click:'.aab-prev'},{at:900,click:'.aab-re'}],
 },
 'response-versions':{
  hover:{sel:'.rvx-cp',kind:'hover'},focus:{sel:'.rvx-cp',kind:'focus'},
  collapse:[{at:250,click:'.rvx-re'},{at:1600,click:'.rvx-prev'}],
  'enter-exit':[{at:250,click:'.rvx-re'},{at:1600,click:'.rvx-next'}],
  'state-loop':[{at:250,click:'.rvx-next'},{at:900,click:'.rvx-re'},{at:1800,click:'.rvx-prev'}],
  interrupt:[{at:250,click:'.rvx-re'},{at:500,click:'.rvx-prev'},{at:900,click:'.rvx-re'}],
 },
};
const server=http.createServer((q,r)=>{const p=path.join(ROOT,decodeURIComponent(q.url.split('?')[0]));const f=[p,p+'.html',path.join(p,'index.html')].find(x=>x.startsWith(ROOT)&&fs.existsSync(x)&&fs.statSync(x).isFile());if(!f){r.writeHead(404);return r.end()}const T={'.html':'text/html','.js':'text/javascript','.css':'text/css','.json':'application/json','.svg':'image/svg+xml','.png':'image/png','.webp':'image/webp','.woff2':'font/woff2'};r.writeHead(200,{'Content-Type':T[path.extname(f)]||'application/octet-stream'});fs.createReadStream(f).pipe(r)});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const base=`http://127.0.0.1:${server.address().port}`;
const browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined});
const exec=await import('node:child_process');
const run=(...args)=>{const r=exec.spawnSync(args[0],args.slice(1),{encoding:'utf8'});if(r.status)throw new Error(r.stderr||r.stdout)};
for(const [name,spec] of Object.entries(SPECS)){
 for(const [key,value] of Object.entries(spec)){
  const variants=key==='hover'?[{name:'hover-press',reduce:false},{name:'reduced-no-preference',reduce:false},{name:'reduced-reduce',reduce:true}]:[{name:key,reduce:false}];
  for(const v of variants){
   const scenario=v.name,reduce=v.reduce;
   const dir=path.join(OUT,name,scenario,'frames');fs.mkdirSync(dir,{recursive:true});
   const ctx=await browser.newContext({viewport:{width:1440,height:900},colorScheme:'light',deviceScaleFactor:1,reducedMotion:reduce?'reduce':'no-preference'});
   await ctx.addInitScript(()=>{localStorage.setItem('dmui-style','soft');localStorage.setItem('dmui-theme','light')});
   const page=await ctx.newPage();await page.goto(`${base}/components/${name}`,{waitUntil:'load'});
   await page.addStyleTag({content:CSS});await page.evaluate(()=>document.fonts.ready);
   const t0=Date.now();let text='';while(Date.now()-t0<40000){text=await page.evaluate(()=>document.querySelector('.stage-in')?.innerText.replace(/\s+/g,' ').trim()||'');if(EXPECT[name].every(s=>text.includes(s)))break;await page.waitForTimeout(100)}
   if(!EXPECT[name].every(s=>text.includes(s)))throw new Error(`${name} never settled: ${text}`);
   const cdp=await ctx.newCDPSession(page);const frames=[];
   cdp.on('Page.screencastFrame',async ({data,sessionId,metadata})=>{frames.push({data:Buffer.from(data,'base64'),t:metadata.timestamp});try{await cdp.send('Page.screencastFrameAck',{sessionId})}catch(e){}});
   const actions=[];
   await cdp.send('Page.startScreencast',{format:'png',everyNthFrame:1,maxWidth:1440,maxHeight:900});
   if(Array.isArray(value)){
    let last=0;
    for(const a of value){await page.waitForTimeout(a.at-last);last=a.at;await page.locator('.stage-in '+a.click).first().click({force:true});actions.push({at:a.at,click:a.click})}
    await page.waitForTimeout(900);
   }else if(value.kind==='hover'){
    const box=await page.locator('.stage-in '+value.sel).first().boundingBox();
    await page.mouse.move(box.x+box.width/2,box.y+box.height/2);await page.waitForTimeout(200);
    await page.mouse.down();actions.push({at:200,down:value.sel});await page.waitForTimeout(120);
    await page.mouse.up();actions.push({at:320,up:value.sel});await page.waitForTimeout(450);
   }else{
    await page.locator('.stage-in '+value.sel).first().focus();actions.push({at:0,focus:value.sel});await page.waitForTimeout(700);
   }
   await cdp.send('Page.stopScreencast');
   frames.forEach((f,i)=>fs.writeFileSync(path.join(dir,`frame-${String(i).padStart(3,'0')}.png`),f.data));
   const span=frames.length>1?frames[frames.length-1].t-frames[0].t:0;
   const fps=span>0?+((frames.length-1)/span).toFixed(1):0;
   const baseDir=path.join(OUT,name,scenario);
   if(frames.length){
    run('ffmpeg','-y','-loglevel','error','-framerate',String(Math.max(1,Math.round(fps))),'-i',path.join(dir,'frame-%03d.png'),'-c:v','libx264','-pix_fmt','yuv420p',path.join(baseDir,'video.mp4'));
    run('ffmpeg','-y','-loglevel','error','-framerate',String(Math.max(1,Math.round(fps))),'-i',path.join(dir,'frame-%03d.png'),'-vf',"select='not(mod(n,4))',scale=240:150,tile=6x1",'-frames:v','1',path.join(baseDir,'strip.png'));
   }
   fs.writeFileSync(path.join(baseDir,'timing.json'),JSON.stringify({component:name,scenario,source:`upstream static site @${COMMIT}`,style:'soft',theme:'light',viewport:{width:1440,height:900},actions,frameCount:frames.length,spanSeconds:span,fps,capture:'CDP Page.startScreencast, everyNthFrame=1',capturedAt:new Date().toISOString()},null,2)+'\n');
   console.log('captured',name,scenario,frames.length,'frames',fps,'fps');
   await page.close();await ctx.close();
  }
 }
}
await browser.close();server.close();console.log('DONE lane 2 upstream motion');
