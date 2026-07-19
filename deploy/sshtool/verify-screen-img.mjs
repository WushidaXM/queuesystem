const html = await (await fetch('https://xingmengai.top/screen')).text();
const jsPath = html.match(/src="(\/assets\/index-[^"]+\.js)"/)?.[1];
console.log('index', jsPath);
const index = await (await fetch('https://xingmengai.top' + jsPath)).text();
const boardRefs = [...index.matchAll(/Board-[A-Za-z0-9_.-]+/g)].map((m) => m[0]);
console.log('board refs', [...new Set(boardRefs)]);
const boardJs = boardRefs.find((x) => x.endsWith('.js'));
const boardCss = boardRefs.find((x) => x.endsWith('.css'));
const js = await (await fetch('https://xingmengai.top/assets/' + boardJs)).text();
const css = await (await fetch('https://xingmengai.top/assets/' + boardCss)).text();
console.log('js has xingmengai fallback', js.includes('xingmengai.top'));
console.log('js has location.origin', js.includes('location.origin') || js.includes('window.location.origin'));
console.log('css vehicle-img', css.includes('vehicle-img'));
console.log('css placeholder', css.includes('vehicle-placeholder'));

const login = await (await fetch('https://xingmengai.top/api/screen/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ passcode: '888888' }),
})).json();
const q = await (await fetch('https://xingmengai.top/api/screen/queue', {
  headers: { Authorization: 'Bearer ' + login.data.token },
})).json();
const all = [...(q.data.queued || []), ...(q.data.loading || [])];
for (const o of all) {
  const rel = `/uploads/${o.vehicle_image}`;
  const r = await fetch('https://xingmengai.top' + rel);
  console.log('order', o.id, rel, r.status, r.headers.get('content-type'));
}
console.log('DONE');
