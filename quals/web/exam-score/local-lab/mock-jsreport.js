// Mock jsreport: runs the REAL jsreport render pipeline (resolveReferences + handlebars engine)
// and returns a genuine minimal PDF so pdftotext extraction can be validated.
const http = require('http');
const resolveReferences = require('./vendor-jsreport/resolveReferences.js');
const engineFactory = require('./vendor-jsreport/handlebarsEngine.js');

function htmlToText(html) {
  return String(html)
    .replace(/<style[\s\S]*?<\/style>/gi, ' ')
    .replace(/<script[\s\S]*?<\/script>/gi, ' ')
    .replace(/<[^>]+>/g, ' ')
    .replace(/&quot;/g, '"').replace(/&#39;/g, "'").replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&nbsp;/g, ' ');
}
function pdfEscape(s) { return s.replace(/\\/g, '\\\\').replace(/\(/g, '\\(').replace(/\)/g, '\\)'); }

function makePdf(text) {
  const lines = [];
  for (const raw of text.split(/\r?\n/)) {
    for (let i = 0; i < raw.length; i += 95) lines.push(raw.slice(i, i + 95));
    if (lines.length > 1800) break;
  }
  let content = 'BT /F1 9 Tf 12 TL 30 812 Td\n';
  for (const l of lines.length ? lines : ['']) content += `(${pdfEscape(l)}) Tj T*\n`;
  content += 'ET\n';
  const objs = [
    '<</Type/Catalog/Pages 2 0 R>>',
    '<</Type/Pages/Kids[3 0 R]/Count 1>>',
    '<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]/Resources<</Font<</F1 4 0 R>>>>/Contents 5 0 R>>',
    '<</Type/Font/Subtype/Type1/BaseFont/Helvetica/Encoding/WinAnsiEncoding>>',
    `<</Length ${Buffer.byteLength(content)}>>\nstream\n${content}endstream`
  ];
  let out = '%PDF-1.4\n';
  const offsets = [];
  objs.forEach((o, i) => { offsets.push(Buffer.byteLength(out)); out += `${i + 1} 0 obj\n${o}\nendobj\n`; });
  const xref = Buffer.byteLength(out);
  out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n`;
  for (const off of offsets) out += String(off).padStart(10, '0') + ' 00000 n \n';
  out += `trailer\n<</Size ${objs.length + 1}/Root 1 0 R>>\nstartxref\n${xref}\n%%EOF\n`;
  return Buffer.from(out, 'latin1');
}

http.createServer((req, res) => {
  if (req.method === 'GET' && req.url === '/api/ping') { res.writeHead(200); return res.end('pong'); }
  if (req.method === 'POST' && req.url === '/api/report') {
    let body = '';
    req.on('data', (c) => { body += c; });
    req.on('end', () => {
      let parsed;
      try { parsed = JSON.parse(body); } catch { res.writeHead(400); return res.end('bad json'); }
      try {
        const data = resolveReferences(parsed.data) || {};
        data.__appDirectory = '/app';
        const html = engineFactory(parsed.template.content, {})({}, data);
        res.writeHead(200, { 'Content-Type': 'application/pdf' });
        res.end(makePdf(htmlToText(html)));
      } catch (e) {
        console.error('[mock-jsreport] render failed:', e.message.split('\n')[0]);
        res.writeHead(500, { 'Content-Type': 'text/plain' });
        res.end('render error: ' + e.message.split('\n')[0]);
      }
    });
    return;
  }
  res.writeHead(404); res.end('nf');
}).listen(5488, '127.0.0.1', () => console.log('[mock-jsreport] listening on 127.0.0.1:5488'));
