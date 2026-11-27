// Acceso a la base de datos SQLite de la Products API (products.db)
const fs = require("fs");
const path = require("path");
const Database = require("better-sqlite3");

// La ruta se configura por variable de entorno (en Docker apunta al volumen /data)
const DB_PATH = process.env.DB_PATH || "./data/products.db";

fs.mkdirSync(path.dirname(path.resolve(DB_PATH)), { recursive: true });

const db = new Database(DB_PATH);

// Crea la tabla si no existe (idempotente)
db.exec(`
  CREATE TABLE IF NOT EXISTS products (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price       REAL NOT NULL CHECK (price >= 0),
    stock       INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at  TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
  )
`);

module.exports = db;
