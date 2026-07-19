const index = await (await fetch('https://xingmengai.top/assets/index-Kqo0Nh8K.js')).text();
const i = index.indexOf('Board-BfI5');
console.log('Board-BfI5 idx', i);
console.log(index.slice(Math.max(0, i - 100), i + 200));

// find all Board references
const matches = [...index.matchAll(/Board-[A-Za-z0-9_.-]+/g)].map((m) => m[0]);
console.log('all Board refs', [...new Set(matches)]);

// Check if Board-BfI5_Js9.css content has vehicle-img
const css404 = await fetch('https://xingmengai.top/assets/Board-BfI5_Js9.css');
console.log('Board-BfI5_Js9.css', css404.status);
if (css404.status === 200) {
  const css = await css404.text();
  console.log('css len', css.length, 'vehicle-img', css.includes('vehicle-img'), 'aspect-ratio', css.includes('aspect-ratio'));
  console.log(css.slice(0, 400));
}
