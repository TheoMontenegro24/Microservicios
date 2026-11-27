// Products API - Gestión de productos (Node.js + Express + SQLite)
const express = require("express");
const db = require("./db");

const app = express();
const PORT = process.env.PORT || 8003;

app.use(express.json());

// Sentencias preparadas
const stmts = {
  insert: db.prepare(
    "INSERT INTO products (name, description, price, stock) VALUES (?, ?, ?, ?)"
  ),
  all: db.prepare("SELECT * FROM products ORDER BY id"),
  byId: db.prepare("SELECT * FROM products WHERE id = ?"),
  update: db.prepare(
    "UPDATE products SET name = ?, description = ?, price = ?, stock = ? WHERE id = ?"
  ),
  remove: db.prepare("DELETE FROM products WHERE id = ?"),
};

// Valida los campos que vengan en el body. Devuelve un mensaje de error o null.
function validate({ name, description, price, stock }) {
  if (name !== undefined && (typeof name !== "string" || !name.trim()))
    return "name debe ser un texto no vacío";
  if (description !== undefined && typeof description !== "string")
    return "description debe ser un texto";
  if (price !== undefined && (typeof price !== "number" || price < 0))
    return "price debe ser un número mayor o igual a 0";
  if (stock !== undefined && (!Number.isInteger(stock) || stock < 0))
    return "stock debe ser un entero mayor o igual a 0";
  return null;
}

app.get("/health", (req, res) => {
  res.json({ status: "ok", service: "products-api" });
});

app.post("/products", (req, res) => {
  const body = req.body || {};
  if (body.name === undefined || body.price === undefined) {
    return res.status(400).json({ error: "name y price son obligatorios" });
  }
  const problem = validate(body);
  if (problem) return res.status(400).json({ error: problem });

  const info = stmts.insert.run(
    body.name.trim(),
    body.description ?? "",
    body.price,
    body.stock ?? 0
  );
  res.status(201).json(stmts.byId.get(info.lastInsertRowid));
});

app.get("/products", (req, res) => {
  res.json(stmts.all.all());
});

app.get("/products/:id", (req, res) => {
  const product = stmts.byId.get(req.params.id);
  if (!product) return res.status(404).json({ error: "Producto no encontrado" });
  res.json(product);
});

app.put("/products/:id", (req, res) => {
  const current = stmts.byId.get(req.params.id);
  if (!current) return res.status(404).json({ error: "Producto no encontrado" });

  const body = req.body || {};
  const problem = validate(body);
  if (problem) return res.status(400).json({ error: problem });

  stmts.update.run(
    body.name !== undefined ? body.name.trim() : current.name,
    body.description ?? current.description,
    body.price ?? current.price,
    body.stock ?? current.stock,
    current.id
  );
  res.json(stmts.byId.get(current.id));
});

app.delete("/products/:id", (req, res) => {
  const info = stmts.remove.run(req.params.id);
  if (info.changes === 0)
    return res.status(404).json({ error: "Producto no encontrado" });
  res.json({ message: "Producto eliminado" });
});

// Ruta inexistente
app.use((req, res) => {
  res.status(404).json({ error: "Ruta no encontrada" });
});

// Manejo de errores (por ejemplo, JSON mal formado)
app.use((err, req, res, next) => {
  if (err.type === "entity.parse.failed") {
    return res.status(400).json({ error: "JSON inválido" });
  }
  console.error(err);
  res.status(500).json({ error: "Error interno del servidor" });
});

app.listen(PORT, "0.0.0.0", () => {
  console.log(`products-api escuchando en el puerto ${PORT}`);
});
