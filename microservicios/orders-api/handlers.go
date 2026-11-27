package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// Estados válidos de un pedido
var validStatuses = map[string]bool{
	"pending":   true,
	"paid":      true,
	"shipped":   true,
	"delivered": true,
	"cancelled": true,
}

type Order struct {
	ID        int64   `json:"id"`
	UserID    int64   `json:"user_id"`
	ProductID int64   `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Total     float64 `json:"total"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

type Server struct {
	db *sql.DB
}

// ---------- utilidades ----------

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func parseID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (s *Server) findOrder(id int64) (Order, error) {
	var o Order
	err := s.db.QueryRow(
		`SELECT id, user_id, product_id, quantity, total, status, created_at
		 FROM orders WHERE id = ?`, id,
	).Scan(&o.ID, &o.UserID, &o.ProductID, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt)
	return o, err
}

// ---------- handlers ----------

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "orders-api"})
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		UserID    int64   `json:"user_id"`
		ProductID int64   `json:"product_id"`
		Quantity  int     `json:"quantity"`
		Total     float64 `json:"total"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if in.UserID <= 0 || in.ProductID <= 0 || in.Quantity <= 0 || in.Total < 0 {
		writeError(w, http.StatusBadRequest,
			"user_id, product_id y quantity deben ser mayores a 0 y total no puede ser negativo")
		return
	}

	createdAt := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO orders (user_id, product_id, quantity, total, status, created_at)
		 VALUES (?, ?, ?, ?, 'pending', ?)`,
		in.UserID, in.ProductID, in.Quantity, in.Total, createdAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "No se pudo crear el pedido")
		return
	}

	id, _ := res.LastInsertId()
	order, _ := s.findOrder(id)
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(
		`SELECT id, user_id, product_id, quantity, total, status, created_at
		 FROM orders ORDER BY id`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "No se pudieron consultar los pedidos")
		return
	}
	defer rows.Close()

	orders := []Order{} // slice vacío (no nil) para devolver [] en JSON
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.ProductID, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "Error leyendo los pedidos")
			return
		}
		orders = append(orders, o)
	}
	writeJSON(w, http.StatusOK, orders)
}

func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	order, err := s.findOrder(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Pedido no encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Error consultando el pedido")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) updateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	var in struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if !validStatuses[in.Status] {
		writeError(w, http.StatusBadRequest,
			"status inválido. Valores permitidos: pending, paid, shipped, delivered, cancelled")
		return
	}

	res, err := s.db.Exec(`UPDATE orders SET status = ? WHERE id = ?`, in.Status, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "No se pudo actualizar el pedido")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "Pedido no encontrado")
		return
	}

	order, _ := s.findOrder(id)
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) deleteOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	res, err := s.db.Exec(`DELETE FROM orders WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "No se pudo eliminar el pedido")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "Pedido no encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Pedido eliminado"})
}
