// Seeds the students table with sample records. Called automatically by db.js
// when the database is empty; can also be run standalone: `npm run seed`.
const SAMPLE_STUDENTS = [
  {
    id: '10001',
    name: 'Nguyễn Văn An',
    dob: '2008-03-15',
    scores: [
      { subject: 'Toán', score: 8.6 },
      { subject: 'Ngữ văn', score: 7.5 },
      { subject: 'Ngoại ngữ', score: 9.0 },
      { subject: 'Vật lý', score: 8.25 },
      { subject: 'Hóa học', score: 7.75 }
    ]
  },
  {
    id: '10002',
    name: 'Trần Thị Bình',
    dob: '2008-07-22',
    scores: [
      { subject: 'Toán', score: 9.2 },
      { subject: 'Ngữ văn', score: 8.0 },
      { subject: 'Ngoại ngữ', score: 8.8 },
      { subject: 'Sinh học', score: 9.5 },
      { subject: 'Hóa học', score: 9.0 }
    ]
  },
  {
    id: '10003',
    name: 'Lê Minh Cường',
    dob: '2008-01-09',
    scores: [
      { subject: 'Toán', score: 6.4 },
      { subject: 'Ngữ văn', score: 7.0 },
      { subject: 'Ngoại ngữ', score: 6.6 },
      { subject: 'Lịch sử', score: 8.5 },
      { subject: 'Địa lý', score: 7.75 }
    ]
  },
  {
    id: '10004',
    name: 'Phạm Thu Dung',
    dob: '2008-11-30',
    scores: [
      { subject: 'Toán', score: 7.8 },
      { subject: 'Ngữ văn', score: 9.25 },
      { subject: 'Ngoại ngữ', score: 9.4 },
      { subject: 'Lịch sử', score: 9.0 },
      { subject: 'GDCD', score: 9.5 }
    ]
  },
  {
    id: '10005',
    name: 'Hoàng Đức Em',
    dob: '2008-05-04',
    scores: [
      { subject: 'Toán', score: 5.6 },
      { subject: 'Ngữ văn', score: 6.5 },
      { subject: 'Ngoại ngữ', score: 5.8 },
      { subject: 'Vật lý', score: 6.0 },
      { subject: 'Hóa học', score: 6.25 }
    ]
  }
];

// Graduation-exam results (điểm thi tốt nghiệp): exam school/location + date per student.
const SAMPLE_GRADUATION = [
  {
    id: '10001',
    school: 'Trường Trung học phổ thông Chuyên Tuyên Quang',
    examDate: '2026-07-21',
    scores: [
      { subject: 'Toán', score: 10 },
      { subject: 'Ngữ văn', score: 10 },
      { subject: 'Ngoại ngữ', score: 10 },
      { subject: 'Vật lý', score: 10 },
      { subject: 'Hóa học', score: 10 }
    ]
  },
  {
    id: '10002',
    school: 'Trường Trung học phổ thông Chuyên Tuyên Quang',
    examDate: '2026-07-21',
    scores: [
      { subject: 'Toán', score: 10 },
      { subject: 'Ngữ văn', score: 10 },
      { subject: 'Ngoại ngữ', score: 10 },
      { subject: 'Sinh học', score: 10 },
      { subject: 'Hóa học', score: 10 }
    ]
  },
  {
    id: '10003',
    school: 'Trường Trung học phổ thông Nguyễn Văn Huyên',
    examDate: '2026-07-21',
    scores: [
      { subject: 'Toán', score: 6.8 },
      { subject: 'Ngữ văn', score: 7.25 },
      { subject: 'Ngoại ngữ', score: 6.4 },
      { subject: 'Lịch sử', score: 8.0 },
      { subject: 'Địa lý', score: 7.5 }
    ]
  },
  {
    id: '10004',
    school: 'Trường Trung học phổ thông Tân Trào',
    examDate: '2026-07-22',
    scores: [
      { subject: 'Toán', score: 8.0 },
      { subject: 'Ngữ văn', score: 9.0 },
      { subject: 'Ngoại ngữ', score: 9.6 },
      { subject: 'Lịch sử', score: 8.75 },
      { subject: 'GDCD', score: 9.25 }
    ]
  },
  {
    id: '10005',
    school: 'Trường Trung học phổ thông Sông Lô',
    examDate: '2026-07-22',
    scores: [
      { subject: 'Toán', score: 5.8 },
      { subject: 'Ngữ văn', score: 6.75 },
      { subject: 'Ngoại ngữ', score: 6.0 },
      { subject: 'Vật lý', score: 6.25 },
      { subject: 'Hóa học', score: 6.5 }
    ]
  }
];

function seed(db) {
  const insertStudent = db.prepare(
    'INSERT OR REPLACE INTO students (id, name, dob, scores) VALUES (?, ?, ?, ?)'
  );
  const insertGrad = db.prepare(
    'INSERT OR REPLACE INTO graduation (id, school, exam_date, scores) VALUES (?, ?, ?, ?)'
  );
  const insertAll = db.transaction(() => {
    for (const s of SAMPLE_STUDENTS) {
      insertStudent.run(s.id, s.name, s.dob, JSON.stringify(s.scores));
    }
    for (const g of SAMPLE_GRADUATION) {
      insertGrad.run(g.id, g.school, g.examDate, JSON.stringify(g.scores));
    }
  });
  insertAll();
  console.log(`Seeded ${SAMPLE_STUDENTS.length} students and ${SAMPLE_GRADUATION.length} graduation results`);
}

module.exports = seed;

if (require.main === module) {
  const { db } = require('./db');
  seed(db);
}
