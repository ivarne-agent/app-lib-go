const { chromium } = require('playwright');
const fs = require('fs');
exports.start = async (tag) => {
  const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH, args: ['--no-sandbox'] });
  const ctx = await browser.newContext({ viewport: { width: 1200, height: 1400 }, recordHar: { path: `flow-${tag}.har`, content: 'embed', urlFilter: /^http:\/\/local\.altinn\.cloud:8000\/(?!.*\.(js|css|woff2?|png|svg|ico)(\?|$))/ } });
  const out = `exchanges-${tag}.jsonl`; fs.writeFileSync(out, '');
  let n = 0; let step = 'start';
  ctx.on('requestfinished', async req => {
    const u = req.url();
    if (/\.(js|css|woff2?|png|svg|ico|map)(\?|$)/.test(u) || u.includes('localhost:8081')) return;
    try {
      const res = await req.response();
      let body; try { body = (await res.body()).toString('utf8'); } catch (e) { body = '<<unavailable>>'; }
      fs.appendFileSync(out, JSON.stringify({ seq: ++n, step, method: req.method(), url: u, reqHeaders: await req.allHeaders(), reqBody: req.postData(), status: res.status(), resHeaders: await res.allHeaders(), body, nav: req.isNavigationRequest() }) + '\n');
    } catch (e) { fs.appendFileSync(out, JSON.stringify({ err: String(e), url: u }) + '\n'); }
  });
  ctx.on('requestfailed', r => fs.appendFileSync(out, JSON.stringify({ failed: r.url(), method: r.method(), err: r.failure()?.errorText }) + '\n'));
  const page = await ctx.newPage();
  page.on('console', m => { if (m.type() === 'error') console.log('[console.error]', m.text().slice(0, 300)); });
  return { browser, ctx, page, setStep: s => { step = s; } };
};
