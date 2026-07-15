// Usage: node upload.mjs <localPath> <remotePath> — upload one file via SFTP
import { Client } from 'ssh2';

const [local, remote] = process.argv.slice(2);
if (!local || !remote) { console.error('usage: node upload.mjs <local> <remote>'); process.exit(1); }

const conn = new Client();
conn.on('ready', () => {
  conn.sftp((err, sftp) => {
    if (err) { console.error(err.message); process.exit(1); }
    sftp.fastPut(local, remote, { step: () => {} }, (err2) => {
      if (err2) { console.error('UPLOAD ERROR: ' + err2.message); process.exit(1); }
      console.log('uploaded ' + local + ' -> ' + remote);
      conn.end();
    });
  });
}).on('error', (e) => {
  console.error('SSH ERROR: ' + e.message);
  process.exit(1);
}).connect({
  host: 'xingmengai.top',
  port: 22,
  username: 'root',
  password: '@wsd20050210',
  readyTimeout: 20000,
});
