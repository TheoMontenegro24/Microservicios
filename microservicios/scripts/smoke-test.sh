#!/usr/bin/env bash
# Prueba rápida de las 4 APIs. Uso: ./scripts/smoke-test.sh [HOST]
# Ejemplo en AWS: ./scripts/smoke-test.sh 54.12.34.56
HOST="${1:-localhost}"
H='Content-Type: application/json'

section() { echo; echo "=== $1 ==="; }

section "HEALTH"
for p in 8000 8001 8002 8003; do curl -s "http://$HOST:$p/health"; echo; done

section "USERS API (8000)"
curl -s -X POST "http://$HOST:8000/users" -H "$H" -d '{"name":"Ana Torres","email":"ana@example.com","password":"secret123"}'; echo
curl -s "http://$HOST:8000/users"; echo
curl -s "http://$HOST:8000/users/1"; echo
curl -s -X PUT "http://$HOST:8000/users/1" -H "$H" -d '{"name":"Ana T. Actualizada"}'; echo

section "AUTH API (8001)"
echo "Login válido:";   curl -s -X POST "http://$HOST:8001/auth/login" -H "$H" -d '{"email":"admin@example.com","password":"Admin123"}'; echo
echo "Login inválido:"; curl -s -X POST "http://$HOST:8001/auth/login" -H "$H" -d '{"email":"admin@example.com","password":"incorrecta"}'; echo

section "PRODUCTS API (8003)"
curl -s -X POST "http://$HOST:8003/products" -H "$H" -d '{"name":"Teclado","description":"Mecánico","price":45.5,"stock":10}'; echo
curl -s "http://$HOST:8003/products"; echo
curl -s -X PUT "http://$HOST:8003/products/1" -H "$H" -d '{"stock":8}'; echo

section "ORDERS API (8002)"
curl -s -X POST "http://$HOST:8002/orders" -H "$H" -d '{"user_id":1,"product_id":1,"quantity":2,"total":91.0}'; echo
curl -s "http://$HOST:8002/orders"; echo
curl -s -X PATCH "http://$HOST:8002/orders/1/status" -H "$H" -d '{"status":"paid"}'; echo

echo
echo "Listo. (Para probar DELETE usa los comandos del README.)"
