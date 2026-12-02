const path = require('path');
const fs = require('fs');
const Database = require('better-sqlite3');

const DATA_DIR = process.env.DATA_DIR || path.join(__dirname, '..', 'data');
const DB_PATH = path.join(DATA_DIR, 'scores.db');

fs.mkdirSync(DATA_DIR, { recursive: true });

const db = new Database(DB_PATH);
db.pragma('journal_mode = WAL');

db.exec(`
  CREATE TABLE IF NOT EXISTS students (
    id     TEXT PRIMARY KEY,
    name   TEXT NOT NULL,
    dob    TEXT NOT NULL,
    scores TEXT NOT NULL
  );
  CREATE TABLE IF NOT EXISTS graduation (
    id        TEXT PRIMARY KEY REFERENCES students(id),
    school    TEXT NOT NULL,
    exam_date TEXT NOT NULL,
    scores    TEXT NOT NULL
  );
`);

const studentCount = db.prepare('SELECT COUNT(*) AS n FROM students').get().n;
const gradCount = db.prepare('SELECT COUNT(*) AS n FROM graduation').get().n;
if (studentCount === 0 || gradCount === 0) {
  require('./seed')(db);
}

const selectById = db.prepare('SELECT * FROM students WHERE id = ?');
const selectGradById = db.prepare(`
  SELECT s.id, s.name, s.dob, g.school, g.exam_date, g.scores
  FROM graduation g
  JOIN students s ON s.id = g.id
  WHERE g.id = ?
`);

function getStudentById(id) {
  const row = selectById.get(id);
  if (!row) return null;
  return {
    id: row.id,
    name: row.name,
    dob: row.dob,
    scores: JSON.parse(row.scores)
  };
}

function getGraduationById(id) {
  const row = selectGradById.get(id);
  if (!row) return null;
  return {
    id: row.id,
    name: row.name,
    dob: row.dob,
    school: row.school,
    examDate: row.exam_date,
    scores: JSON.parse(row.scores)
  };
}

const insertStudentStmt = db.prepare(
  'INSERT OR REPLACE INTO students (id, name, dob, scores) VALUES (?, ?, ?, ?)'
);
const insertGradStmt = db.prepare(
  'INSERT OR REPLACE INTO graduation (id, school, exam_date, scores) VALUES (?, ?, ?, ?)'
);
const hasStudentStmt = db.prepare('SELECT 1 FROM students WHERE id = ?');

const importStudents = db.transaction((records) => {
  for (const r of records) {
    insertStudentStmt.run(r.id, r.name, r.dob, JSON.stringify(r.scores));
  }
  return records.length;
});

// Graduation rows reference students; unknown ids are skipped and reported
const importGraduation = db.transaction((records) => {
  const missing = [];
  let imported = 0;
  for (const r of records) {
    if (!hasStudentStmt.get(r.id)) {
      missing.push(r.id);
      continue;
    }
    insertGradStmt.run(r.id, r.school, r.examDate, JSON.stringify(r.scores));
    imported++;
  }
  return { imported, missing };
});

module.exports = { db, getStudentById, getGraduationById, importStudents, importGraduation };
