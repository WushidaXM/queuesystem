import { chromium } from 'playwright';

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage({ viewport: { width: 1400, height: 900 } });

page.on('console', (msg) => console.log('CONSOLE', msg.type(), msg.text()));
page.on('response', async (res) => {
  const u = res.url();
  if (u.includes('/uploads/') || u.includes('/screen/queue') || u.includes('Board-')) {
    console.log('RESP', res.status(), u.slice(0, 120));
  }
});

await page.goto('https://xingmengai.top/screen/login', { waitUntil: 'networkidle' });
await page.fill('input', '888888');
await page.click('button');
await page.waitForURL('**/screen');
await page.waitForTimeout(3000);

const imgs = await page.evaluate(() => {
  return [...document.querySelectorAll('img.vehicle-img, img')].map((img) => ({
    src: img.src,
    naturalWidth: img.naturalWidth,
    naturalHeight: img.naturalHeight,
    complete: img.complete,
    className: img.className,
    display: getComputedStyle(img).display,
    width: getComputedStyle(img).width,
    height: getComputedStyle(img).height,
  }));
});
console.log('IMGS', JSON.stringify(imgs, null, 2));

await page.screenshot({ path: 'c:/Users/34185/Desktop/queuesystem/deploy/sshtool/screen-shot.png', fullPage: true });
console.log('screenshot saved');
await browser.close();
