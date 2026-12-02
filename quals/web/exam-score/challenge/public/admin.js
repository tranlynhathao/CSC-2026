const form = document.getElementById('import-form');
const message = document.getElementById('message');
const button = document.getElementById('import-btn');

function showMessage(text, ok) {
  message.textContent = text;
  message.classList.toggle('ok', ok);
  message.hidden = false;
}

form.addEventListener('submit', async (e) => {
  e.preventDefault();
  const file = document.getElementById('csv-file').files[0];
  if (!file) return;

  message.hidden = true;
  button.disabled = true;
  try {
    const type = document.getElementById('import-type').value;
    const res = await fetch(`/api/admin/import?type=${type}`, {
      method: 'POST',
      headers: {
        'Content-Type': 'text/csv',
        'x-admin-key': document.getElementById('admin-key').value
      },
      body: await file.text()
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      const details = body.details ? `\n- ${body.details.join('\n- ')}` : '';
      throw new Error((body.error || 'Import thất bại') + details);
    }
    let text = `Đã import ${body.imported} thí sinh`;
    if (body.missing && body.missing.length) {
      text += `. Bỏ qua ${body.missing.length} SBD chưa có trong dữ liệu: ${body.missing.join(', ')}`;
    }
    showMessage(text, true);
  } catch (err) {
    showMessage(err.message, false);
  } finally {
    button.disabled = false;
  }
});
