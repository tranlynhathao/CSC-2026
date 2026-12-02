const tabs = document.getElementById('tabs');
const form = document.getElementById('lookup-form');
const input = document.getElementById('student-id');
const button = document.getElementById('lookup-btn');
const message = document.getElementById('message');
const result = document.getElementById('result');
const exportForm = document.getElementById('export-form');

// exam type: 'mock' (thi thử) | 'graduation' (thi tốt nghiệp)
let examType = 'mock';
// each tab exports with its own jsreport template
const TEMPLATE_BY_TYPE = { mock: 'score-report', graduation: 'graduation-report' };
// report data of the currently displayed result, sent as the form's `data` field on export
let exportData = null;

function formatDate(iso) {
  const [y, m, d] = iso.split('-');
  return `${d}/${m}/${y}`;
}

function fillExportForm(student) {
  exportData = {
    id: student.id,
    name: student.name,
    dob: formatDate(student.dob),
    scores: student.scores.map((s) => ({ subject: s.subject, score: s.score.toFixed(2) })),
    average: (
      student.scores.reduce((sum, s) => sum + s.score, 0) / student.scores.length
    ).toFixed(2)
  };
  if (student.school) exportData.school = student.school;
  if (student.examDate) exportData.examDate = formatDate(student.examDate);
  document.getElementById('export-template').value = TEMPLATE_BY_TYPE[examType];
}

async function lookup(id) {
  message.hidden = true;
  result.hidden = true;
  button.disabled = true;

  try {
    const res = await fetch(`/api/score/${encodeURIComponent(id)}?type=${examType}`);
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error(body.error || 'Đã xảy ra lỗi, vui lòng thử lại');
    }
    const student = await res.json();

    document.getElementById('r-name').textContent = student.name;
    document.getElementById('r-dob').textContent = formatDate(student.dob);
    document.getElementById('r-id').textContent = student.id;

    const isGrad = examType === 'graduation';
    document.getElementById('r-school-row').hidden = !isGrad;
    document.getElementById('r-exam-date-row').hidden = !isGrad;
    if (isGrad) {
      document.getElementById('r-school').textContent = student.school;
      document.getElementById('r-exam-date').textContent = formatDate(student.examDate);
    }

    const tbody = document.getElementById('r-scores');
    tbody.innerHTML = '';
    let sum = 0;
    for (const s of student.scores) {
      sum += s.score;
      const tr = document.createElement('tr');
      const tdSubject = document.createElement('td');
      tdSubject.textContent = s.subject;
      const tdScore = document.createElement('td');
      tdScore.textContent = s.score.toFixed(2);
      tr.append(tdSubject, tdScore);
      tbody.appendChild(tr);
    }
    document.getElementById('r-average').textContent =
      (sum / student.scores.length).toFixed(2);

    fillExportForm(student);
    result.hidden = false;
  } catch (err) {
    message.textContent = err.message;
    message.hidden = false;
  } finally {
    button.disabled = false;
  }
}

tabs.addEventListener('click', (e) => {
  const tab = e.target.closest('.tab');
  if (!tab || tab.dataset.type === examType) return;
  examType = tab.dataset.type;
  for (const t of tabs.querySelectorAll('.tab')) {
    t.classList.toggle('active', t === tab);
  }
  message.hidden = true;
  result.hidden = true;
  const id = input.value.trim();
  if (id) lookup(id);
});

form.addEventListener('submit', (e) => {
  e.preventDefault();
  const id = input.value.trim();
  if (id) lookup(id);
});

exportForm.addEventListener('submit', (e) => {
  if (!exportData) {
    e.preventDefault();
    return;
  }
  document.getElementById('export-data').value = JSON.stringify({
    ...exportData,
    generatedAt: new Date().toLocaleString('vi-VN')
  });
});


const emailForm = document.getElementById('email-form');
const emailMessage = document.getElementById('email-message');

emailForm.addEventListener('submit', async (e) => {
  e.preventDefault();
  if (!exportData) return;
  const btn = document.getElementById('email-btn');
  btn.disabled = true;
  emailMessage.hidden = true;
  emailMessage.classList.remove('ok');

  const body = new URLSearchParams({
    template: document.getElementById('export-template').value,
    data: JSON.stringify({ ...exportData, generatedAt: new Date().toLocaleString('vi-VN') }),
    name: document.getElementById('email-name').value.trim(),
    email: document.getElementById('email-to').value.trim()
  });
  try {
    const res = await fetch('/api/email', { method: 'POST', body });
    const json = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(json.error || 'Gửi email thất bại');
    emailMessage.textContent = json.message;
    emailMessage.classList.add('ok');
  } catch (err) {
    emailMessage.textContent = err.message;
  } finally {
    emailMessage.hidden = false;
    btn.disabled = false;
  }
});
