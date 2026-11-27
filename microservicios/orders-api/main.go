// Orders API - Gestión de pedidos (Go + net/http + SQLite)
package main

import (
	"log"
	"net/http"
	"os"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// logging registra cada petición recibida (visible con `docker compose logs`)
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	dbPath := getEnv("DB_PATH", "./data/orders.db")
	port := getEnv("PORT", "8002")

	db, err := openDB(dbPath)
	if err != nil {
		log.Fatalf("no se pudo abrir la base de datos: %v", err)
	}
	defer db.Close()

	s := &Server{db: db}

	// Go 1.22+: el patrón admite método HTTP y parámetros de ruta ({id})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /orders", s.createOrder)
	mux.HandleFunc("GET /orders", s.listOrders)
	mux.HandleFunc("GET /orders/{id}", s.getOrder)
	mux.HandleFunc("PATCH /orders/{id}/status", s.updateStatus)
	mux.HandleFunc("DELETE /orders/{id}", s.deleteOrder)

	log.Printf("orders-api escuchando en el puerto %s", port)
	log.Fatal(http.ListenAndServe(":"+port, logging(mux)))
}
