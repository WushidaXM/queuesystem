const r = await fetch('https://xingmengai.top/assets/Board-rcg_UVY_.css');
console.log('status', r.status, 'type', r.headers.get('content-type'));
const css = await r.text();
console.log('len', css.length);
console.log('vehicle-img', css.includes('vehicle-img'));
console.log('aspect-ratio', css.includes('aspect-ratio'));
console.log('order-card', css.includes('order-card'));
console.log(css.slice(0, 500));
