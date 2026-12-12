// Drives the standard frontend through the process of ttd/dotnet-process-app.
//   node flow.js A   instantiate, harKommentar=nei, submit -> Gateway_1 default -> PDF -> end -> receipt, download the PDF
//   node flow.js B   instantiate, harKommentar=ja, submit -> Task_2, reject -> Task_1, submit -> Task_2, confirm -> PDF -> end
// Run with NODE_PATH=$(npm root -g) CHROME_PATH=... ; writes flow-<run>.har, exchanges-<run>.jsonl, screenshots to OUT.
const { start, marker } = require('./lib');
const fs = require('fs');
const OUT = process.env.OUT || '.';
const APP = process.env.APP || 'ttd/dotnet-process-app';
const run = process.argv[2];
const sleep = ms => new Promise(r => setTimeout(r, ms));
(async () => {
  const { browser, ctx, page, setStep } = await start(run, OUT);
  const t0 = Date.now();
  const act = async (name, fn, wait = 1800) => {
    setStep(name); console.log(new Date().toISOString(), 'STEP', name); await marker(`${run}-${name}`); await fn(); await sleep(wait);
  };
  const shot = async name => page.screenshot({ path: `${OUT}/${run}-${name}.png`, fullPage: true });
  const text = async () => (await page.locator('body').innerText()).replace(/\s+/g, ' ').slice(0, 400);
  const timed = async (label, fn) => { const s = Date.now(); await fn(); console.log(`  ${label}: ${Date.now() - s} ms`); };

  await act('01-login-testuser', async () => {
    await page.goto('http://local.altinn.cloud:8000/');
    await page.selectOption('#UserSelect', '30001.530001');
    await page.selectOption('#AuthenticationLevel', '3');
    await page.fill('#AppPathSelection', APP);
    await Promise.all([page.waitForLoadState('load'), page.click('button[type=submit]')]);
    await page.waitForSelector('#navn', { timeout: 30000 });
  }, 2500);
  console.log('url', page.url());
  await act('02-type-navn', async () => { await page.fill('#navn', run === 'A' ? 'Ola' : 'Kari'); await page.keyboard.press('Tab'); });
  await act('03-type-etternavn', async () => { await page.fill('#etternavn', 'Nordmann'); await page.keyboard.press('Tab'); });
  await act('04-type-alder', async () => { await page.fill('#alder', '42'); await page.keyboard.press('Tab'); });

  const submit = async (tag, waitFor) => {
    await act(tag, async () => {
      await timed('submit click -> next view', async () => {
        await page.getByRole('button', { name: 'Send inn' }).click();
        await waitFor();
      });
    }, 4000);
    console.log('  url', page.url()); console.log('  text', await text());
    await shot(tag);
  };
  const receipt = () => page.waitForFunction(() => /kvittering|sendt inn|er sendt/i.test(document.body.innerText), null, { timeout: 60000 });
  const task2 = () => page.getByRole('button', { name: 'Avvis' }).waitFor({ timeout: 60000 });
  const downloadPdf = async () => {
    await act('99-download-pdf', async () => {
      const links = await page.locator('a').evaluateAll(as => as.map(a => ({ text: a.innerText, href: a.href })));
      console.log('  links', JSON.stringify(links));
      const pdf = page.locator('a[href*="/data/"]').first();
      if (await pdf.count() === 0) { console.log('  no PDF link on the receipt'); return; }
      const [dl] = await Promise.all([page.waitForEvent('download', { timeout: 15000 }), pdf.click()]);
      const p = `${OUT}/${run}-${dl.suggestedFilename()}`; await dl.saveAs(p);
      console.log('  downloaded', dl.url(), '->', p, fs.statSync(p).size, 'bytes');
    }, 2500);
  };

  if (run === 'A') {
    await act('05-radio-nei', async () => { await page.check('input[type=radio][value=nei]'); });
    await shot('05-filled');
    await submit('06-submit', receipt);
    await downloadPdf();
  } else if (run === 'B') {
    await act('05-radio-ja', async () => { await page.check('input[type=radio][value=ja]'); });
    await act('06-type-kommentar', async () => { await page.fill('textarea', 'Første kommentar'); await page.keyboard.press('Tab'); });
    await shot('06-filled');
    await submit('07-submit-1', task2);
    await act('08-reject', async () => {
      await timed('reject click -> Task_1 form', async () => {
        await page.getByRole('button', { name: 'Avvis' }).click();
        await page.waitForSelector('#navn', { timeout: 60000 });
      });
    }, 4000);
    console.log('  url', page.url()); console.log('  text', await text()); await shot('08-after-reject');
    console.log('  navn after reject =', await page.inputValue('#navn'), 'kommentar =', await page.inputValue('textarea').catch(() => '<none>'));
    await act('09-type-kommentar-2', async () => { await page.fill('textarea', 'Andre kommentar'); await page.keyboard.press('Tab'); });
    await submit('10-submit-2', task2);
    await act('11-confirm', async () => {
      await timed('confirm click -> receipt', async () => {
        await page.getByRole('button', { name: 'Bekreft' }).click();
        await receipt();
      });
    }, 4000);
    console.log('  url', page.url()); console.log('  text', await text()); await shot('11-receipt');
    await downloadPdf();
  }
  await marker(`${run}-end`);
  console.log('total', Date.now() - t0, 'ms');
  await ctx.close(); await browser.close();
})().catch(async e => { console.error('FAIL', e); await marker(`${run}-fail`); process.exit(1); });
