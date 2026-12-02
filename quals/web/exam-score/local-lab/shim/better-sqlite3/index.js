// Minimal better-sqlite3 shim over node:sqlite so the challenge's real db.js runs unmodified.
const { DatabaseSync } = require('node:sqlite');
class Stmt {
  constructor(db, sql) { this.db = db; this.sql = sql; this._s = db._db.prepare(sql); }
  get(...a) { return this._s.get(...a); }
  all(...a) { return this._s.all(...a); }
  run(...a) { return this._s.run(...a); }
}
class Database {
  constructor(p) { this._db = new DatabaseSync(p); }
  exec(sql) { this._db.exec(sql); return this; }
  pragma(s) { this._db.exec('PRAGMA ' + s); return []; }
  prepare(sql) { return new Stmt(this, sql); }
  transaction(fn) {
    const db = this._db;
    return (...args) => {
      db.exec('BEGIN');
      try { const r = fn(...args); db.exec('COMMIT'); return r; }
      catch (e) { try { db.exec('ROLLBACK'); } catch (_) {} throw e; }
    };
  }
  close() { this._db.close(); }
}
module.exports = Database;
