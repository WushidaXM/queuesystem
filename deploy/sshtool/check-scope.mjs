const js = await (await fetch('https://xingmengai.top/assets/Board-BfI5_Js9.js')).text();
const css = await (await fetch('https://xingmengai.top/assets/Board-rcg_UVY_.css')).text();
const jsScope = js.match(/data-v-([a-f0-9]+)/);
const cssScope = css.match(/data-v-([a-f0-9]+)/);
console.log('JS scope', jsScope && jsScope[0]);
console.log('CSS scope', cssScope && cssScope[0]);
console.log('match', jsScope && cssScope && jsScope[1] === cssScope[1]);

// Also check a few image URLs from live queue
const login = await (await fetch('https://xingmengai.top/api/screen/login', {
  method: 'POST', headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ passcode: '888888' }),
})).json();
const q = await (await fetch('https://xingmengai.top/api/screen/queue', {
  headers: { Authorization: 'Bearer ' + login.data.token },
})).json();
const all = [...(q.data.queued || []), ...(q.data.loading || [])];
for (const o of all) {
  const path = o.vehicle_image?.startsWith('/') ? o.vehicle_image : '/uploads/' + o.vehicle_image;
  const r = await fetch('https://xingmengai.top' + path);
  console.log(o.id, o.vehicle_image, r.status, r.headers.get('content-type'));
}
