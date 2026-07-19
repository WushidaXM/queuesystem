const BASE = 'https://xingmengai.top';
const login = await (await fetch(BASE + '/api/screen/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ passcode: '888888' }),
})).json();
console.log('login', login.code, login.message);
if (login.code !== 0) process.exit(1);
const tk = login.data.token;
const q = await (await fetch(BASE + '/api/screen/queue', {
  headers: { Authorization: 'Bearer ' + tk },
})).json();
const all = [...(q.data.queued || []), ...(q.data.loading || [])];
console.log('orders', all.length);
for (const o of all.slice(0, 5)) {
  console.log({
    id: o.id,
    plate: o.plate_no,
    img: o.vehicle_image,
    url: o.vehicle_image ? (o.vehicle_image.startsWith('/') ? o.vehicle_image : '/uploads/' + o.vehicle_image) : null,
  });
  if (o.vehicle_image) {
    const path = o.vehicle_image.startsWith('/') ? o.vehicle_image : '/uploads/' + o.vehicle_image;
    const r = await fetch(BASE + path);
    console.log('  GET', path, '->', r.status, r.headers.get('content-type'));
  }
}
