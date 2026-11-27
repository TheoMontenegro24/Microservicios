"""Acceso a la base de datos SQLite de la Users API (users.db)."""
import os
import sqlite3

# La ruta se configura por variable de entorno (en Docker apunta al volumen /data)
DB_PATH = os.getenv("DB_PATH", "./data/users.db")


def get_connection():
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row  # permite acceder a las columnas por nombre
    return conn


def init_db():
    """Crea la carpeta y la tabla si no existen (idempotente)."""
    os.makedirs(os.path.dirname(os.path.abspath(DB_PATH)), exist_ok=True)
    conn = get_connection()
    try:
        conn.execute(
            """
            CREATE TABLE IF NOT EXISTS users (
                id            INTEGER PRIMARY KEY AUTOINCREMENT,
                name          TEXT NOT NULL,
                email         TEXT NOT NULL UNIQUE,
                password_hash TEXT NOT NULL,
                created_at    TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
            )
            """
        )
        conn.commit()
    finally:
        conn.close()


def query(sql, params=()):
    """SELECT: devuelve una lista de filas."""
    conn = get_connection()
    try:
        return conn.execute(sql, params).fetchall()
    finally:
        conn.close()


def execute(sql, params=()):
    """INSERT / UPDATE / DELETE: devuelve (lastrowid, filas_afectadas)."""
    conn = get_connection()
    try:
        cur = conn.execute(sql, params)
        conn.commit()
        return cur.lastrowid, cur.rowcount
    finally:
        conn.close()
