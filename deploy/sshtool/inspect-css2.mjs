const css = await (await fetch('https://xingmengai.top/assets/index-D6kpuXfW.css')).text();
const keys = ['screen-board', 'order-card', 'vehicle', 'cards', 'columns', 'plate'];
for (const k of keys) {
  let idx = 0, n = 0;
  while ((idx = css.indexOf(k, idx)) >= 0 && n < 2) {
    console.log('\n===', k, 'at', idx, '===');
    console.log(css.slice(idx, idx + 300));
    idx += k.length;
    n++;
  }
  if (n === 0) console.log(k, 'NOT FOUND');
}
