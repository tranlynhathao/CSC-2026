// Parses import CSV files into student / graduation records.
//
// Formats (header row required, one row per subject score):
//   mock:       id,name,dob,subject,score
//   graduation: id,school,exam_date,subject,score
// Dates accept YYYY-MM-DD or DD/MM/YYYY.

function parseCsv(text) {
  const rows = [];
  let row = [];
  let field = '';
  let inQuotes = false;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (inQuotes) {
      if (c === '"') {
        if (text[i + 1] === '"') {
          field += '"';
          i++;
        } else {
          inQuotes = false;
        }
      } else {
        field += c;
      }
    } else if (c === '"') {
      inQuotes = true;
    } else if (c === ',') {
      row.push(field);
      field = '';
    } else if (c === '\n') {
      row.push(field);
      if (row.some((f) => f.trim() !== '')) rows.push(row);
      row = [];
      field = '';
    } else if (c !== '\r') {
      field += c;
    }
  }
  row.push(field);
  if (row.some((f) => f.trim() !== '')) rows.push(row);
  return rows;
}

function normalizeDate(value) {
  let m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);
  if (m) return value;
  m = /^(\d{1,2})\/(\d{1,2})\/(\d{4})$/.exec(value);
  if (m) return `${m[3]}-${m[2].padStart(2, '0')}-${m[1].padStart(2, '0')}`;
  return null;
}

const HEADERS = {
  mock: ['id', 'name', 'dob', 'subject', 'score'],
  graduation: ['id', 'school', 'exam_date', 'subject', 'score']
};

function parseImport(text, type) {
  const expected = HEADERS[type];
  const rows = parseCsv(text);
  if (rows.length < 2) {
    return { errors: ['File không có dữ liệu'] };
  }

  const header = rows[0].map((h) => h.trim().toLowerCase());
  if (header.length !== expected.length || expected.some((h, i) => header[i] !== h)) {
    return { errors: [`Dòng tiêu đề phải là: ${expected.join(',')}`] };
  }

  const errors = [];
  const byId = new Map();
  rows.slice(1).forEach((cols, idx) => {
    const line = idx + 2;
    if (cols.length !== expected.length) {
      errors.push(`Dòng ${line}: cần ${expected.length} cột`);
      return;
    }
    const [id, extra, dateRaw, subject, scoreRaw] = cols.map((c) => c.trim());
    const score = Number(scoreRaw);
    const date = normalizeDate(dateRaw);
    const rowErrors = [];
    if (!id) rowErrors.push(`Dòng ${line}: thiếu id`);
    if (!extra) rowErrors.push(`Dòng ${line}: thiếu ${type === 'mock' ? 'họ tên' : 'trường thi'}`);
    if (!date) rowErrors.push(`Dòng ${line}: ngày "${dateRaw}" không hợp lệ (YYYY-MM-DD hoặc DD/MM/YYYY)`);
    if (!subject) rowErrors.push(`Dòng ${line}: thiếu môn thi`);
    if (!Number.isFinite(score) || score < 0 || score > 10) {
      rowErrors.push(`Dòng ${line}: điểm "${scoreRaw}" không hợp lệ (0–10)`);
    }
    if (rowErrors.length) {
      errors.push(...rowErrors);
      return;
    }
    const record =
      byId.get(id) ||
      (type === 'mock'
        ? { id, name: extra, dob: date, scores: [] }
        : { id, school: extra, examDate: date, scores: [] });
    record.scores.push({ subject, score });
    byId.set(id, record);
  });

  if (errors.length) {
    return { errors: errors.slice(0, 10) };
  }
  return { records: [...byId.values()], errors: [] };
}

module.exports = { parseImport };
