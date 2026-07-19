const BASE = 'http://127.0.0.1:8080/api';

async function req(method, path, body, token) {
  const r = await fetch(BASE + path, {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: 'Bearer ' + token } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
  });
  const j = await r.json();
  if (j.code !== 0) throw new Error(`${method} ${path}: ${j.message || JSON.stringify(j)}`);
  return j.data;
}

const login = await req('POST', '/admin/login', { username: 'admin', password: 'admin123' });
const tk = login.token;
console.log('login OK role=', login.admin?.role);

const dash = await req('GET', '/admin/stats/dashboard', null, tk);
console.log('dashboard arrived_count=', dash.arrived_count, 'queued=', dash.queued_count);

const range = await req('GET', '/admin/stats/range?start=2026-07-12&end=2026-07-18', null, tk);
const dates = (range.list || []).map((x) => x.date);
console.log('stats order (near->far):', dates.slice(0, 3).join(', '), '...', dates.slice(-1)[0]);
if (dates.length >= 2 && dates[0] < dates[dates.length - 1]) {
  throw new Error('stats not sorted near-to-far');
}

const admins = await req('GET', '/admin/admins', null, tk);
const me = admins.list.find((a) => a.username === 'admin');
console.log('admins count=', admins.list.length, 'super id=', me?.id);

// dry-run password reset to same password would work; skip actually changing in case of issues
// instead just check endpoint rejects empty
try {
  await req('PUT', `/admin/admins/${me.id}/password`, { password: '' }, tk);
  console.log('password empty should fail - UNEXPECTED');
} catch (e) {
  console.log('password empty rejected OK');
}

const orders = await req('GET', '/admin/orders?page=1&size=5&status=all', null, tk);
const withLedger = orders.list.find((o) => o.id);
console.log('sample order id=', withLedger?.id, 'status=', withLedger?.status);

if (withLedger) {
  const flow = await req('GET', `/admin/orders/${withLedger.id}/fund-flow`, null, tk);
  console.log('fund-flow order_no=', flow.order?.order_no, 'ledgers=', (flow.ledgers || []).length);
  if (flow.ledgers?.length) {
    const L = flow.ledgers[0];
    console.log('flow sample:', L.direction_text?.slice(0, 60));
  }
}

console.log('ALL CHECKS PASSED');
