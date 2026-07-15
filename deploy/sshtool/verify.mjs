const BASE = 'https://xingmengai.top/api';

async function post(path, body, token) {
  const r = await fetch(BASE + path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: 'Bearer ' + token } : {}) },
    body: JSON.stringify(body),
  });
  return r.json();
}
async function get(path, token) {
  const r = await fetch(BASE + path, { headers: token ? { Authorization: 'Bearer ' + token } : {} });
  return r.json();
}

const login = await post('/admin/login', { username: 'admin', password: 'admin123' });
console.log('admin login:', login.code === 0 ? 'OK role=' + login.data.role : JSON.stringify(login));
if (login.code !== 0) process.exit(1);
const tk = login.data.token;

const cfg = await get('/admin/config', tk);
console.log('config keys:', cfg.code === 0 ? Object.keys(cfg.data).length : JSON.stringify(cfg));

const orders = await get('/admin/orders?page=1&page_size=5', tk);
console.log('orders:', orders.code === 0 ? 'OK total=' + orders.data.total : JSON.stringify(orders));

const storage = await get('/admin/storage', tk);
console.log('storage:', storage.code === 0 ? JSON.stringify(storage.data) : JSON.stringify(storage));

const queue = await get('/mp/queue');
console.log('public queue:', queue.code === 0 ? 'OK queued=' + (queue.data.queued || []).length + ' loading=' + (queue.data.loading || []).length : JSON.stringify(queue));

const mp = await post('/mp/login', { code: 'dev_test', role: 'driver' });
console.log('mp dev login:', mp.code === 0 ? 'OK' : JSON.stringify(mp));
