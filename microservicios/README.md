# Miniactividad: Arquitectura de Microservicios con APIs Multilenguaje, SQLite y Docker

**Estudiante:** _(escribe aquí tu nombre)_

Cuatro APIs independientes, cada una en un lenguaje distinto, con su propia base de datos
SQLite, su propio `Dockerfile` y su propio volumen de Docker, ejecutadas juntas con Docker Compose.

| API          | Lenguaje / Framework  | Puerto | Base de datos | Volumen         |
|--------------|-----------------------|--------|---------------|-----------------|
| Users API    | Python + Flask        | 8000   | `users.db`    | `users_data`    |
| Auth API     | Java + Spring Boot    | 8001   | `auth.db`     | `auth_data`     |
| Orders API   | Go (`net/http`)       | 8002   | `orders.db`   | `orders_data`   |
| Products API | JavaScript + Express  | 8003   | `products.db` | `products_data` |

```
Docker Compose
├── users-api    :8000  →  /data/users.db     (volumen users_data)
├── auth-api     :8001  →  /data/auth.db      (volumen auth_data)
├── orders-api   :8002  →  /data/orders.db    (volumen orders_data)
└── products-api :8003  →  /data/products.db  (volumen products_data)
```

---

## 1. Requisitos

- **Docker Desktop** instalado y **abierto** (debe indicar "Engine running"). Incluye Docker Compose v2.
- **Conexión a internet** en la primera ejecución (se descargan imágenes y dependencias).
- Puertos **8000, 8001, 8002 y 8003** libres.
- Una terminal tipo Bash para los comandos `curl` (macOS, Linux, WSL o **Git Bash** en Windows).
  Alternativa: probar los endpoints con Postman o Thunder Client.

No hace falta instalar Python, Java, Go ni Node: todo se compila dentro de los contenedores.

## 2. Ejecutar (un solo comando)

Desde la carpeta que contiene `docker-compose.yml`:

```bash
docker compose up --build -d
```

> La **primera vez tarda varios minutos** (descarga imágenes y dependencias de Maven y Go).
> Las siguientes ejecuciones son casi inmediatas.

Verificar que los cuatro contenedores estén en estado **Up**:

```bash
docker compose ps
```

Verificar que cada API responde (la de Java puede tardar ~20-30 segundos en estar lista):

```bash
curl localhost:8000/health
curl localhost:8001/health
curl localhost:8002/health
curl localhost:8003/health
```

Cada una responde algo como `{"service":"users-api","status":"ok"}`.

### Prueba automática de todo

```bash
./scripts/smoke-test.sh
```

Ejecuta una operación representativa en cada una de las 4 APIs. Si el script no tiene permisos
de ejecución, usar `bash scripts/smoke-test.sh`.

## 3. Endpoints y ejemplos

Todas las respuestas son JSON.

### Users API: http://localhost:8000

| Método | Ruta          | Descripción              |
|--------|---------------|--------------------------|
| GET    | `/health`     | Estado de la API         |
| POST   | `/users`      | Registrar usuario        |
| GET    | `/users`      | Listar usuarios          |
| GET    | `/users/{id}` | Consultar usuario por ID |
| PUT    | `/users/{id}` | Actualizar usuario       |
| DELETE | `/users/{id}` | Eliminar usuario         |

```bash
curl -X POST localhost:8000/users -H "Content-Type: application/json" \
  -d '{"name":"Ana Torres","email":"ana@example.com","password":"secret123"}'
curl localhost:8000/users
curl localhost:8000/users/1
curl -X PUT localhost:8000/users/1 -H "Content-Type: application/json" -d '{"name":"Ana Actualizada"}'
curl -X DELETE localhost:8000/users/1
```

### Auth API: http://localhost:8001

| Método | Ruta             | Descripción                                          |
|--------|------------------|------------------------------------------------------|
| GET    | `/health`        | Estado de la API                                     |
| POST   | `/auth/login`    | Validar credenciales (200 si son válidas, 401 si no) |
| POST   | `/auth/register` | Crear credenciales para poder probar el login        |

Al iniciar se crea un usuario de prueba: **`admin@example.com` / `Admin123`**.
Cada intento de login se guarda en la tabla `login_attempts` y cada login válido crea una sesión
en la tabla `sessions`.

```bash
# Credenciales válidas  →  {"valid":true, ...}
curl -X POST localhost:8001/auth/login -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"Admin123"}'

# Credenciales inválidas  →  {"valid":false, ...}
curl -X POST localhost:8001/auth/login -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"incorrecta"}'
```

### Orders API: http://localhost:8002

| Método | Ruta                  | Descripción                     |
|--------|-----------------------|---------------------------------|
| GET    | `/health`             | Estado de la API                |
| POST   | `/orders`             | Crear pedido (inicia `pending`) |
| GET    | `/orders`             | Listar pedidos                  |
| GET    | `/orders/{id}`        | Consultar pedido por ID         |
| PATCH  | `/orders/{id}/status` | Actualizar el estado            |
| DELETE | `/orders/{id}`        | Eliminar pedido                 |

Estados válidos: `pending`, `paid`, `shipped`, `delivered`, `cancelled`.

```bash
curl -X POST localhost:8002/orders -H "Content-Type: application/json" \
  -d '{"user_id":1,"product_id":1,"quantity":2,"total":91.0}'
curl localhost:8002/orders
curl localhost:8002/orders/1
curl -X PATCH localhost:8002/orders/1/status -H "Content-Type: application/json" -d '{"status":"shipped"}'
curl -X DELETE localhost:8002/orders/1
```

### Products API: http://localhost:8003

| Método | Ruta             | Descripción               |
|--------|------------------|---------------------------|
| GET    | `/health`        | Estado de la API          |
| POST   | `/products`      | Registrar producto        |
| GET    | `/products`      | Listar productos          |
| GET    | `/products/{id}` | Consultar producto por ID |
| PUT    | `/products/{id}` | Actualizar producto       |
| DELETE | `/products/{id}` | Eliminar producto         |

```bash
curl -X POST localhost:8003/products -H "Content-Type: application/json" \
  -d '{"name":"Teclado","description":"Mecánico","price":45.5,"stock":10}'
curl localhost:8003/products
curl localhost:8003/products/1
curl -X PUT localhost:8003/products/1 -H "Content-Type: application/json" -d '{"stock":8}'
curl -X DELETE localhost:8003/products/1
```

## 4. Comprobar la persistencia de datos

```bash
# 1. Crear un dato
curl -X POST localhost:8003/products -H "Content-Type: application/json" \
  -d '{"name":"Mouse","price":15}'

# 2. Eliminar los contenedores (los volúmenes se conservan)
docker compose down

# 3. Volver a levantarlos
docker compose up -d

# 4. El dato sigue ahí
curl localhost:8003/products
```

Ver los volúmenes y el archivo de base de datos dentro de un contenedor:

```bash
docker volume ls
docker exec products-api ls -l /data
```

## 5. Estado de los contenedores y logs

```bash
docker compose ps                      # estado de los 4 contenedores
docker compose logs -f                 # logs de todos (Ctrl+C para salir)
docker compose logs -f orders-api      # logs de un servicio
```

## 6. Detener

```bash
docker compose down        # elimina contenedores; los datos SE CONSERVAN (volúmenes)
docker compose down -v     # elimina contenedores Y volúmenes (borra los datos)
```

## 7. Estructura del repositorio

```
.
├── docker-compose.yml          # orquesta los 4 servicios y sus volúmenes
├── scripts/smoke-test.sh       # prueba rápida de las 4 APIs
├── users-api/                  # Python: app.py, database.py, requirements.txt, Dockerfile
├── auth-api/                   # Java: pom.xml, src/main/java/..., src/main/resources/, Dockerfile
├── orders-api/                 # Go: main.go, db.go, handlers.go, go.mod, Dockerfile
└── products-api/               # JavaScript: src/server.js, src/db.js, package.json, Dockerfile
```

## 8. Decisiones de diseño

- **Independencia:** ningún servicio llama a otro ni comparte base de datos ni volumen.
- **Inicialización de la BD:** cada API crea su archivo `.db` y sus tablas al arrancar
  (`CREATE TABLE IF NOT EXISTS`), por eso no se incluyen archivos `.db` en el repositorio.
- **Configuración por variables de entorno** (`DB_PATH`, `PORT`), sin rutas fijas en el código.
- **Dockerfiles:** las dependencias se instalan antes de copiar el código (aprovecha la caché),
  compilación *multi-stage* en Java y Go, y ejecución con usuario sin privilegios.
- **Contraseñas** guardadas siempre como hash (werkzeug en Users, BCrypt en Auth) y nunca devueltas en las respuestas.
- **Orders:** `user_id` y `product_id` son solo números de referencia, porque la actividad
  indica que no se implementa comunicación entre las APIs.
- Todas las APIs exponen `GET /health`.

## 9. Solución de problemas

| Problema | Solución |
|----------|----------|
| `Cannot connect to the Docker daemon` | Abrir Docker Desktop y esperar a "Engine running". |
| `port is already allocated` | Hay otro programa usando 8000-8003. Cerrarlo y volver a ejecutar. |
| `curl` falla en el primer intento con la Auth API | Java tarda ~20-30 s en arrancar; esperar y reintentar. |
| Un contenedor aparece como `Exited` | Ver la causa con `docker compose logs <servicio>`. |
| Error al descargar dependencias durante el build | Revisar la conexión a internet y repetir `docker compose up --build -d`. |
| En PowerShell `curl` no funciona igual | Usar Git Bash, WSL, o Postman. |

## 10. Despliegue en AWS (EC2)

1. Crear una instancia EC2 (se recomienda **t3.small**, 2 GB de RAM, por el consumo de Java).
2. En el *Security Group* abrir los puertos **8000-8003** (TCP) y el 22 (SSH, solo desde tu IP).
3. Instalar Docker y el plugin de Compose, copiar el proyecto y ejecutar `docker compose up --build -d`.
4. Probar desde otro equipo: `./scripts/smoke-test.sh <IP-PUBLICA-EC2>`.

Los volúmenes viven en el disco (EBS) de la instancia, por lo que los datos sobreviven a
reinicios de contenedores y de la instancia.
