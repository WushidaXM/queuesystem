// Usage: node run.mjs "<command>"  — run a command on the remote server via SSH
import { Client } from 'ssh2';

const cmd = process.argv[2];
if (!cmd) { console.error('no command'); process.exit(1); }

const conn = new Client();
conn.on('ready', () => {
  conn.exec(cmd, (err, stream) => {
    if (err) { console.error(err.message); process.exit(1); }
    let out = '', errout = '';
    stream.on('data', d => { out += d.toString(); });
    stream.stderr.on('data', d => { errout += d.toString(); });
    stream.on('close', (code) => {
      process.stdout.write(out);
      if (errout) process.stderr.write('[STDERR] ' + errout);
      console.log('\n[EXIT ' + code + ']');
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
