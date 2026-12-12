// Shared Playwright setup: a Chromium context that records a HAR (JS/CSS/fonts/images left out) and appends every
// finished request of the app/front door to exchanges-<tag>.jsonl with the current step name and wall-clock times.
const { chromium } = require('playwright');
const fs = require('fs');
exports.start = async (tag, outDir = '.') => {
  const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH, args: ['--no-sandbox'] });
  const ctx = await browser.newContext({
    viewport: { width: 1200, height: 1400 },
    acceptDownloads: true,
    recordHar: { path: `${outDir}/flow-${tag}.har`, content: 'embed', urlFilter: /^http:\/\/local\.altinn\.cloud:8000\/(?!.*\.(js|css|woff2?|png|svg|ico)(\?|$))/ },
  });
  const out = `${outDir}/exchanges-${tag}.jsonl`; fs.writeFileSync(out, '');
  let n = 0; let step = 'start';
  ctx.on('request', req => { req._sentAt = new Date().toISOString(); req._step = step; });
  ctx.on('requestfinished', async req => {
    const u = req.url();
    if (/\.(js|css|woff2?|png|svg|ico|map)(\?|$)/.test(u) || u.includes('localhost:8081')) return;
    try {
      const res = await req.response();
      let body; try { const b = await res.body(); body = /pdf|octet/.test(res.headers()['content-type'] || '') ? `<<binary ${b.length} bytes>>` : b.toString('utf8'); } catch (e) { body = '<<unavailable>>'; }
      fs.appendFileSync(out, JSON.stringify({ seq: ++n, step: req._step, sentAt: req._sentAt, finishedAt: new Date().toISOString(), method: req.method(), url: u, reqHeaders: await req.allHeaders(), reqBody: req.postData(), status: res.status(), resHeaders: await res.allHeaders(), body, nav: req.isNavigationRequest() }) + '\n');
    } catch (e) { fs.appendFileSync(out, JSON.stringify({ err: String(e), url: u }) + '\n'); }
  });
  ctx.on('requestfailed', r => fs.appendFileSync(out, JSON.stringify({ failed: r.url(), method: r.method(), step, err: r.failure()?.errorText }) + '\n'));
  const page = await ctx.newPage();
  page.on('console', m => { if (m.type() === 'error' || m.type() === 'warning') console.log(`[console.${m.type()}]`, m.text().slice(0, 300)); });
  return { browser, ctx, page, setStep: s => { step = s; } };
};
// Marks a point in the proxy logs: a GET through the inbound proxy that the app answers with a redirect or 404.
exports.marker = async name => { try { await fetch(`http://127.0.0.1:${process.env.INPORT || 5106}/__marker/${name}`, { redirect: 'manual' }); } catch (e) { console.log('marker failed', e.message); } };
