const fs = require('fs');
const path = require('path');
const nodemailer = require('nodemailer');
const Handlebars = require('handlebars');

const DATA_DIR = process.env.DATA_DIR || path.join(__dirname, '..', 'data');
const DRAFTS_DIR = path.join(DATA_DIR, 'mail-drafts');
const FROM = process.env.MAIL_FROM || 'Tra cứu điểm thi <no-reply@diemthi.local>';

// Plain-text message used for score notifications.
const BODY_TEMPLATE = Handlebars.compile(
  `Xin chào {{{name}}},
Dưới đây là bảng điểm của thí sinh {{ten_thi_sinh}},
Chúc mừng bạn đã vượt qua kỳ thi!`
);

// Real SMTP when configured (SMTP_HOST/SMTP_PORT/SMTP_USER/SMTP_PASS); otherwise "draft"
// mode: the complete message is written as an .eml file instead of being sent.
const smtpConfigured = Boolean(process.env.SMTP_HOST);
const transporter = smtpConfigured
  ? nodemailer.createTransport({
      host: process.env.SMTP_HOST,
      port: Number(process.env.SMTP_PORT || 587),
      secure: process.env.SMTP_SECURE === 'true',
      auth: process.env.SMTP_USER
        ? { user: process.env.SMTP_USER, pass: process.env.SMTP_PASS }
        : undefined
    })
  : nodemailer.createTransport({ streamTransport: true, buffer: true, newline: 'unix' });

function renderBody(vars) {
  return BODY_TEMPLATE(vars);
}

async function sendScoreMail({ to, name, studentName, pdf, filename }) {
  const text = renderBody({ name, ten_thi_sinh: studentName });
  const message = {
    from: FROM,
    to,
    subject: `Bảng điểm thí sinh ${studentName}`,
    text,
    html: text.replace(/\n/g, '<br>\n'),
    attachments: [{ filename, content: pdf, contentType: 'application/pdf' }]
  };

  const info = await transporter.sendMail(message);
  if (smtpConfigured) return { mode: 'sent', messageId: info.messageId };

  fs.mkdirSync(DRAFTS_DIR, { recursive: true });
  const file = `${Date.now()}-${filename.replace(/\.pdf$/, '')}.eml`;
  fs.writeFileSync(path.join(DRAFTS_DIR, file), info.message);
  return { mode: 'draft', file };
}

module.exports = { sendScoreMail, renderBody, smtpConfigured };
