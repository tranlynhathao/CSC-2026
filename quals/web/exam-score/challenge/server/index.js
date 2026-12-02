const path = require('path');
const fs = require('fs');
const express = require('express');
const { getStudentById, getGraduationById, importStudents, importGraduation } = require('./db');
const { parseImport } = require('./import');
const { sanitizeBody, clean } = require('./sanitize');
const { sendScoreMail, smtpConfigured } = require('./mail');

const PORT = process.env.PORT || 3000;
const JSREPORT_URL = process.env.JSREPORT_URL || 'http://localhost:5488';
const JSREPORT_USER = process.env.JSREPORT_USER || 'admin';
const JSREPORT_PASS_FILE = process.env.JSREPORT_PASS_FILE || '';

function readJsreportPassword() {
  if (!JSREPORT_PASS_FILE) return process.env.JSREPORT_PASS || '';
  const raw = fs.readFileSync(JSREPORT_PASS_FILE, 'utf8').trim();
  const record = JSON.parse(raw);
  if (!record || typeof record.current !== 'string' || !record.current) {
    throw new Error('invalid report service credentials');
  }
  return record.current;
}

function jsreportAuthHeader() {
  return 'Basic ' + Buffer.from(`${JSREPORT_USER}:${readJsreportPassword()}`).toString('base64');
}
const ADMIN_KEY = (process.env.ADMIN_KEY || '').trim();
const TEMPLATES_DIR = process.env.TEMPLATES_DIR || path.join(__dirname, '..', 'templates');

const app = express();
app.use(express.static(path.join(__dirname, '..', 'public')));
app.use(express.urlencoded({ extended: false, limit: '200kb' }));
app.use(sanitizeBody);

function getRecord(id, type) {
  return type === 'graduation' ? getGraduationById(id) : getStudentById(id);
}

function notFoundMessage(type) {
  return type === 'graduation'
    ? 'Không tìm thấy điểm thi tốt nghiệp cho số báo danh này'
    : 'Không tìm thấy thí sinh với số báo danh này';
}

// Simple per-IP rate limit on lookups to slow down ID/DOB guessing
const RATE_LIMIT = 30; // requests per minute
const lookupHits = new Map();
setInterval(() => {
  const cutoff = Date.now() - 60000;
  for (const [ip, hits] of lookupHits) {
    const recent = hits.filter((t) => t > cutoff);
    if (recent.length) lookupHits.set(ip, recent);
    else lookupHits.delete(ip);
  }
}, 5 * 60000).unref();

function rateLimit(req, res, next) {
  const now = Date.now();
  const hits = (lookupHits.get(req.ip) || []).filter((t) => now - t < 60000);
  if (hits.length >= RATE_LIMIT) {
    return res.status(429).json({ error: 'Bạn tra cứu quá nhanh, vui lòng thử lại sau ít phút' });
  }
  hits.push(now);
  lookupHits.set(req.ip, hits);
  next();
}

const CHROME_PDF = {
  format: 'A4',
  marginTop: '1.5cm',
  marginBottom: '1.5cm',
  marginLeft: '2cm',
  marginRight: '2cm',
  printBackground: true
};
const templateCache = new Map();
function loadTemplate(name) {
  if (templateCache.has(name)) return templateCache.get(name);
  try {
    if (name.includes('..')) return null;
    const file = path.resolve(TEMPLATES_DIR, name);
    const template = {
      content: fs.readFileSync(file, 'utf8'),
      engine: 'handlebars',
      recipe: 'chrome-pdf',
      chrome: CHROME_PDF
    };
    templateCache.set(name, template);
    return template;
  } catch {
    return null;
  }
}

// exam type: 'mock' (thi thử, default) | 'graduation' (thi tốt nghiệp)
app.get('/api/score/:id', rateLimit, (req, res) => {
  const type = req.query.type === 'graduation' ? 'graduation' : 'mock';
  const student = getRecord(req.params.id.trim(), type);
  if (!student) {
    return res.status(404).json({ error: notFoundMessage(type) });
  }
  res.json(student);
});

// Bulk import from CSV (see server/import.js for the format), guarded by ADMIN_KEY
app.post('/api/admin/import', express.text({ type: '*/*', limit: '5mb' }), sanitizeBody, (req, res) => {
  if (!ADMIN_KEY) {
    return res.status(503).json({ error: 'Chức năng import chưa được bật (chưa cấu hình ADMIN_KEY)' });
  }
  if (req.get('x-admin-key') !== ADMIN_KEY) {
    return res.status(403).json({ error: 'Sai khóa quản trị' });
  }
  const type = req.query.type === 'graduation' ? 'graduation' : 'mock';
  const { records, errors } = parseImport(String(req.body || ''), type);
  if (errors.length) {
    return res.status(400).json({ error: 'Dữ liệu có lỗi, chưa import gì cả', details: errors });
  }
  if (type === 'mock') {
    return res.json({ imported: importStudents(records), missing: [] });
  }
  res.json(importGraduation(records));
});

// Container healthcheck: healthy only when jsreport is reachable too
app.get('/api/health', async (req, res) => {
  try {
    const ping = await fetch(`${JSREPORT_URL}/api/ping`);
    if (!ping.ok) throw new Error(`jsreport responded ${ping.status}`);
    res.json({ status: 'ok' });
  } catch (err) {
    res.status(503).json({ status: 'error', error: 'jsreport không phản hồi' });
  }
});

// Validates the export form fields (template, data) shared by /api/export and /api/email.
// Returns { templateName, data } or sends the error response and returns null.
function isDataReference(value) {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false;
  const keys = Object.keys(value);
  return keys.length === 1 && keys[0] === '$ref' && typeof value.$ref === 'string';
}

function containsArrayReferenceEnvelope(value) {
  const pending = [value];
  while (pending.length) {
    const current = pending.pop();
    if (!current || typeof current !== 'object') continue;
    if (Object.prototype.hasOwnProperty.call(current, '$values')) return true;
    for (const key of Object.keys(current)) pending.push(current[key]);
  }
  return false;
}

function readExportRequest(req, res) {
  const templateName = String(req.body.template || '').trim();
  if (!templateName) {
    res.status(400).json({ error: 'Thiếu tham số template' });
    return null;
  }
  const template = loadTemplate(templateName);
  if (!template) {
    res.status(404).json({ error: `Mẫu phiếu "${templateName}" không tồn tại trên máy chủ` });
    return null;
  }
  let data;
  try {
    data = JSON.parse(req.body.data);
  } catch {
    data = null;
  }
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    res.status(400).json({ error: 'Tham số data không hợp lệ' });
    return null;
  }

  const cleanedData = clean(data);
  if (
    cleanedData.name !== undefined &&
    typeof cleanedData.name !== 'string' &&
    !isDataReference(cleanedData.name)
  ) {
    res.status(400).json({ error: 'Tên thí sinh không hợp lệ' });
    return null;
  }
  if (containsArrayReferenceEnvelope(cleanedData)) {
    res.status(400).json({ error: 'Dữ liệu tham chiếu không hợp lệ' });
    return null;
  }

  return { templateName, template, data: cleanedData };
}

async function renderPdf(template, data) {
  const jsreportRes = await fetch(`${JSREPORT_URL}/api/report`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: jsreportAuthHeader() },
    body: JSON.stringify({ template, data: { ...data } })
  });
  if (!jsreportRes.ok) {
    const detail = await jsreportRes.text();
    throw Object.assign(new Error(`jsreport responded ${jsreportRes.status}: ${detail}`), { jsreport: true });
  }
  return Buffer.from(await jsreportRes.arrayBuffer());
}

function pdfFilename(templateName, data) {
  return `${templateName}-${String(data.id || 'export').replace(/[^\w-]/g, '')}.pdf`;
}

function pdfErrorResponse(res, err) {
  console.error('PDF generation failed:', err);
  const msg = err.jsreport ? 'Tạo PDF thất bại, vui lòng thử lại sau' : 'Không kết nối được máy chủ tạo PDF';
  res.status(502).json({ error: msg });
}

app.post('/api/export', rateLimit, async (req, res) => {
  const input = readExportRequest(req, res);
  if (!input) return;
  try {
    const pdf = await renderPdf(input.template, input.data);
    res.setHeader('Content-Type', 'application/pdf');
    res.setHeader('Content-Disposition', `attachment; filename="${pdfFilename(input.templateName, input.data)}"`);
    res.send(pdf);
  } catch (err) {
    pdfErrorResponse(res, err);
  }
});

// Same inputs as /api/export plus `email` and `name` (greeting name): renders the PDF and
// emails it. Without SMTP configured the message is saved as a draft .eml under data/mail-drafts.
app.post('/api/email', rateLimit, async (req, res) => {
  const input = readExportRequest(req, res);
  if (!input) return;
  const email = String(req.body.email || '').trim();
  const name = String(req.body.name || '').trim();
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
    return res.status(400).json({ error: 'Địa chỉ email không hợp lệ' });
  }
  if (!name) {
    return res.status(400).json({ error: 'Vui lòng nhập tên người nhận' });
  }
  // Fail before rendering the PDF: without SMTP there is nothing useful this route can do
  if (!smtpConfigured) {
    return res.status(503).json({ error: 'Máy chủ email chưa được cấu hình, không thể gửi bảng điểm' });
  }
  try {
    const pdf = await renderPdf(input.template, input.data);
    const result = await sendScoreMail({
      to: email,
      name,
      studentName: String(input.data.name || ''),
      pdf,
      filename: pdfFilename(input.templateName, input.data)
    });
    res.json({ ...result, message: `Đã gửi bảng điểm tới ${email}` });
  } catch (err) {
    if (err.jsreport || err.cause) return pdfErrorResponse(res, err);
    console.error('mail failed:', err);
    res.status(502).json({ error: 'Gửi email thất bại, vui lòng thử lại sau' });
  }
});

app.listen(PORT, () => {
  console.log(`Score viewer listening on port ${PORT} (jsreport at ${JSREPORT_URL})`);
});
