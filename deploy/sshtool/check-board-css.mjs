const urls = [
  'https://xingmengai.top/assets/Board-BfI5_Js9.js',
  'https://xingmengai.top/assets/Board-CcjMnROr.css',
  'https://xingmengai.top/assets/Board-BfI5_Js9.css',
];
for (const u of urls) {
  const r = await fetch(u);
  console.log(r.status, u);
}
const js = await (await fetch('https://xingmengai.top/assets/Board-BfI5_Js9.js')).text();
console.log('prod Board has .css import?', /\.css/.test(js));
console.log('match', js.match(/Board-[A-Za-z0-9_-]+\.css/));
