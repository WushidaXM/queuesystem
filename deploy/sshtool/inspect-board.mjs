import fs from 'fs';

const board = fs.readFileSync('c:/Users/34185/Desktop/queuesystem/deploy/sshtool/Board.js', 'utf8');
console.log('Board.js len', board.length);

// extract img related snippet
const i = board.indexOf('vehicle_image');
console.log('vehicle_image ctx:\n', board.slice(Math.max(0, i - 100), i + 200));

const j = board.indexOf('vehicle-img');
console.log('\nvehicle-img style ctx:\n', board.slice(j, j + 250));

// download scoped css if any
const cssMatch = board.match(/Board-[A-Za-z0-9_-]+\.css/);
console.log('css match', cssMatch && cssMatch[0]);

const imgUrl = board.match(/function h\(t\)\{[^}]+\}/);
console.log('imgUrl fn', imgUrl && imgUrl[0]);

// Test: does browser need absolute URL when behind something?
const r = await fetch('https://xingmengai.top/uploads/2026/07/20260718_164eea51.png', {
  headers: { Referer: 'https://xingmengai.top/screen' },
});
console.log('img with referer', r.status, r.headers.get('content-type'), r.headers.get('content-length'));
