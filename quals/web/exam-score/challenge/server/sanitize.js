const sanitizeHtml = require('sanitize-html');

// Strip all HTML from user input. Nothing is allowed through: no tags, no attributes.
// sanitize-html also entity-encodes plain text, so the common entities are decoded
// again afterwards — otherwise JSON strings (e.g. the export form's `data`) would break.
const STRIP_EVERYTHING = { allowedTags: [], allowedAttributes: {}, disallowedTagsMode: 'discard' };
const ENTITIES = [
  [/&(apos|#39);/g, "'"],
  [/&quot;/g, '"'],
  [/&amp;/g, '&']
];

function removeBlockedWord(value) {
  const blocked = 'secret';
  const output = [];
  for (const char of value) {
    output.push(char);
    if (output.length < blocked.length) continue;
    const start = output.length - blocked.length;
    let matches = true;
    for (let i = 0; i < blocked.length; i += 1) {
      if (output[start + i].toLowerCase() !== blocked[i]) {
        matches = false;
        break;
      }
    }
    if (matches) output.length = start;
  }
  return output.join('');
}

function cleanString(value) {
  let out = sanitizeHtml(value, STRIP_EVERYTHING);
  for (const [pattern, char] of ENTITIES) out = out.replace(pattern, char);
  return removeBlockedWord(out);
}

// Walks any value (string / array / plain object) and returns a cleaned copy.
function clean(value) {
  if (typeof value === 'string') return cleanString(value);
  if (Array.isArray(value)) return value.map(clean);
  if (value && typeof value === 'object') {
    const copy = {};
    for (const key in value) copy[key] = clean(value[key]);
    return copy;
  }
  return value; // numbers, booleans, null, undefined
}

const INPUT_SOURCES = ['body', 'params', 'query'];

function sanitizeBody(req, _res, next) {
  for (const source of INPUT_SOURCES) {
    if (req[source] !== undefined) req[source] = clean(req[source]);
  }
  next();
}

module.exports = { sanitizeBody, clean };
