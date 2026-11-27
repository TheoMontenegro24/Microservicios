"""Users API - Gestión de usuarios (Python + Flask + SQLite)."""
import sqlite3

from flask import Flask, jsonify, request
from werkzeug.security import generate_password_hash

import database as db

app = Flask(__name__)
db.init_db()

# Nunca se expone password_hash en las respuestas
PUBLIC_FIELDS = "id, name, email, created_at"


def error(message, status):
    return jsonify({"error": message}), status


def get_body():
    data = request.get_json(silent=True)
    return data if isinstance(data, dict) else {}


def find_user(user_id):
    rows = db.query(f"SELECT {PUBLIC_FIELDS} FROM users WHERE id = ?", (user_id,))
    return dict(rows[0]) if rows else None


def valid_email(email):
    return "@" in email and "." in email.split("@")[-1]


@app.get("/health")
def health():
    return jsonify({"status": "ok", "service": "users-api"})


@app.post("/users")
def create_user():
    data = get_body()
    name = str(data.get("name", "")).strip()
    email = str(data.get("email", "")).strip().lower()
    password = str(data.get("password", ""))

    if not name or not email or not password:
        return error("name, email y password son obligatorios", 400)
    if not valid_email(email):
        return error("El correo no tiene un formato válido", 400)
    if len(password) < 6:
        return error("La contraseña debe tener al menos 6 caracteres", 400)

    try:
        user_id, _ = db.execute(
            "INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)",
            (name, email, generate_password_hash(password)),
        )
    except sqlite3.IntegrityError:
        return error("Ya existe un usuario con ese correo", 409)

    return jsonify(find_user(user_id)), 201


@app.get("/users")
def list_users():
    rows = db.query(f"SELECT {PUBLIC_FIELDS} FROM users ORDER BY id")
    return jsonify([dict(r) for r in rows])


@app.get("/users/<int:user_id>")
def get_user(user_id):
    user = find_user(user_id)
    if user is None:
        return error("Usuario no encontrado", 404)
    return jsonify(user)


@app.put("/users/<int:user_id>")
def update_user(user_id):
    current = find_user(user_id)
    if current is None:
        return error("Usuario no encontrado", 404)

    data = get_body()
    name = str(data.get("name", current["name"])).strip()
    email = str(data.get("email", current["email"])).strip().lower()

    if not name or not valid_email(email):
        return error("name o email inválidos", 400)

    try:
        if data.get("password"):
            if len(str(data["password"])) < 6:
                return error("La contraseña debe tener al menos 6 caracteres", 400)
            db.execute(
                "UPDATE users SET name = ?, email = ?, password_hash = ? WHERE id = ?",
                (name, email, generate_password_hash(str(data["password"])), user_id),
            )
        else:
            db.execute(
                "UPDATE users SET name = ?, email = ? WHERE id = ?",
                (name, email, user_id),
            )
    except sqlite3.IntegrityError:
        return error("Ya existe un usuario con ese correo", 409)

    return jsonify(find_user(user_id))


@app.delete("/users/<int:user_id>")
def delete_user(user_id):
    _, affected = db.execute("DELETE FROM users WHERE id = ?", (user_id,))
    if affected == 0:
        return error("Usuario no encontrado", 404)
    return jsonify({"message": "Usuario eliminado"})


@app.errorhandler(404)
def not_found(_):
    return error("Ruta no encontrada", 404)


@app.errorhandler(405)
def method_not_allowed(_):
    return error("Método no permitido", 405)


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8000, debug=True)
