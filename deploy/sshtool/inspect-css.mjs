import fs from 'fs';

const cssUrl = 'https://xingmengai.top/assets/index-D6kpuXfW.css';
const css = await (await fetch(cssUrl)).text();
console.log('css len', css.length);
console.log('has vehicle-img', css.includes('vehicle-img'));
console.log('has screen-board', css.includes('screen-board'));
const i = css.indexOf('vehicle-img');
if (i >= 0) console.log(css.slice(i - 20, i + 180));

// Also list all Board-*.css on server by checking common pattern from Board.js imports
const board = await (await fetch('https://xingmengai.top/assets/Board-BfI5_Js9.js')).text();
const imports = [...board.matchAll(/from"\.\/([^"]+)"/g)].map(m => m[1]);
console.log('Board imports', imports);

// Check if styles are inlined via vite
console.log('has insertStyle', board.includes('insert') || board.includes('.css'));
const styleIdx = board.indexOf('.vehicle-img');
console.log('inline .vehicle-img idx', styleIdx);
if (styleIdx >= 0) console.log(board.slice(styleIdx, styleIdx + 200));
