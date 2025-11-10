# Hexagonal Architecture API - Go Boilerplate

Una plantilla completa de API REST en Golang siguiendo arquitectura hexagonal (Ports & Adapters) con las mejores prácticas de desarrollo.

## Características

- **Arquitectura Hexagonal (Ports & Adapters)**: Separación clara entre dominio, aplicación e infraestructura
- **DTOs (Data Transfer Objects)**: Separación completa entre capas con Request/Response DTOs
- **Inyección de Dependencias**: Patrón constructor con contenedor DI centralizado
- **Validación Robusta**: Validación de requests con go-playground/validator
- **Cache con Redis**: Patrón Cache-Aside con invalidación automática
- **Base de Datos**: MySQL/PostgreSQL con GORM
- **Middleware Completo**: Logger, Error Handler, CORS, Rate Limiting, Request ID
- **Tests Completos**: Unit tests, integration tests y handler tests
- **Docker**: docker-compose con MySQL, Redis y herramientas de gestión
- **Makefile**: Comandos para desarrollo, testing y deployment

## Tecnologías

- **Framework HTTP**: [Fiber v2](https://github.com/gofiber/fiber)
- **ORM**: [GORM](https://gorm.io/)
- **Cache**: [Redis](https://redis.io/) con [go-redis/v9](https://github.com/redis/go-redis)
- **Validación**: [validator/v10](https://github.com/go-playground/validator)
- **Logger**: [Logrus](https://github.com/sirupsen/logrus)
- **Testing**: [Testify](https://github.com/stretchr/testify)
- **Config**: [godotenv](https://github.com/joho/godotenv)

## Estructura del Proyecto

```
.
├── cmd/
│   └── api/
│       └── main.go                 # Entry point de la aplicación
├── config/
│   └── config.go                   # Configuración y variables de entorno
├── internal/
│   ├── domain/
│   │   └── user.go                 # Entidades de dominio (sin dependencias)
│   ├── application/
│   │   └── user_service.go         # Lógica de aplicación y casos de uso
│   ├── infrastructure/
│   │   ├── cache/
│   │   │   └── redis_cache.go      # Implementación de cache con Redis
│   │   ├── http/
│   │   │   ├── handlers/
│   │   │   │   ├── user_handler.go # Handlers HTTP
│   │   │   │   └── health_handler.go
│   │   │   ├── middleware/
│   │   │   │   ├── validator.go
│   │   │   │   ├── error_handler.go
│   │   │   │   ├── logger.go
│   │   │   │   ├── request_id.go
│   │   │   │   └── cors.go
│   │   │   └── routes/
│   │   │       └── routes.go       # Configuración de rutas
│   │   └── repository/
│   │       └── postgres/
│   │           ├── database.go
│   │           ├── user_model.go
│   │           └── user_repository.go
│   ├── ports/
│   │   ├── user_repository.go      # Interface del repositorio
│   │   └── cache_service.go        # Interface del servicio de cache
│   ├── dto/
│   │   ├── request/
│   │   │   ├── create_user_request.go
│   │   │   └── update_user_request.go
│   │   └── response/
│   │       ├── user_response.go
│   │       └── api_response.go     # Wrapper estándar de respuestas
│   └── di/
│       └── container.go            # Contenedor de inyección de dependencias
├── pkg/
│   ├── errors/
│   │   └── errors.go               # Errores personalizados
│   └── utils/
│       └── pagination.go           # Utilidades de paginación
├── tests/
│   ├── mocks/
│   │   ├── user_repository_mock.go
│   │   └── cache_service_mock.go
│   ├── unit/
│   │   ├── domain_user_test.go
│   │   └── application_user_service_test.go
│   └── integration/
│       ├── user_repository_test.go
│       └── handler_user_test.go
├── .env.example                    # Ejemplo de variables de entorno
├── docker-compose.yml              # Servicios Docker
├── Dockerfile                      # Dockerfile para la aplicación
├── Makefile                        # Comandos útiles
├── go.mod
└── README.md
```

## Arquitectura Hexagonal

### Capas

1. **Domain (`internal/domain/`)**:
   - Entidades de negocio puras sin dependencias externas
   - Lógica de negocio y validaciones de dominio
   - Independiente de frameworks, base de datos, HTTP, etc.

2. **Application (`internal/application/`)**:
   - Casos de uso y servicios de aplicación
   - Orquesta el flujo entre repositorios, cache y dominio
   - Contiene la lógica de la aplicación

3. **Ports (`internal/ports/`)**:
   - Interfaces que definen contratos
   - Desacoplan el dominio de la infraestructura
   - Repositorios, servicios externos, etc.

4. **Infrastructure (`internal/infrastructure/`)**:
   - Implementaciones concretas de los ports
   - Adaptadores para HTTP, base de datos, cache, etc.
   - Detalles técnicos y frameworks

5. **DTOs (`internal/dto/`)**:
   - Request DTOs: Validación de entrada
   - Response DTOs: Serialización de salida
   - Nunca se exponen entidades de dominio directamente

## Flujo de Datos (Request → Response)

```
1. HTTP Request
   ↓
2. Handler recibe Request DTO
   ↓
3. Middleware valida el Request DTO
   ↓
4. Handler convierte Request DTO → Domain Entity
   ↓
5. Handler llama al Service con Domain Entity
   ↓
6. Service ejecuta lógica (consulta repo/cache)
   ↓
7. Service retorna Domain Entity
   ↓
8. Handler convierte Domain Entity → Response DTO
   ↓
9. Handler retorna ApiResponse con Response DTO
   ↓
10. HTTP Response
```

## Instalación y Setup

### Prerequisitos

- Go 1.21 o superior
- Docker y Docker Compose
- Make (opcional, pero recomendado)

### 1. Clonar el repositorio

```bash
git clone <repository-url>
cd boilerplate-hexagonal-golang
```

### 2. Configurar variables de entorno

```bash
cp .env.example .env
# Editar .env con tus valores
```

### 3. Instalar dependencias

```bash
go mod download
# o usando make
make deps
```

### 4. Iniciar servicios con Docker

```bash
# Iniciar MySQL y Redis
make docker-up

# Verificar que los servicios estén corriendo
docker-compose ps
```

### 5. Ejecutar la aplicación

```bash
# Opción 1: Con go run
make run

# Opción 2: Compilar y ejecutar
make build
./bin/hexagonal-api

# Opción 3: Con hot-reload (requiere air)
make install-tools
make air
```

La aplicación estará disponible en `http://localhost:8080`

## Endpoints de la API

### Health Check

```bash
# Health simple
GET /health

# Health detallado (verifica DB y Redis)
GET /health/ready
```

### Usuarios (CRUD Completo)

#### Crear Usuario

```bash
POST /api/v1/users
Content-Type: application/json

{
  "email": "user@example.com",
  "name": "John Doe",
  "age": 25
}

# Respuesta exitosa (201 Created)
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "email": "user@example.com",
    "name": "John Doe",
    "age": 25,
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Obtener Usuario por ID

```bash
GET /api/v1/users/:id

# Respuesta exitosa (200 OK)
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "email": "user@example.com",
    "name": "John Doe",
    "age": 25,
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Listar Usuarios (Paginado)

```bash
GET /api/v1/users?page=1&per_page=10

# Respuesta exitosa (200 OK)
{
  "success": true,
  "data": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "email": "user1@example.com",
      "name": "User 1",
      "age": 25,
      "status": "active",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 50,
    "total_pages": 5
  }
}
```

#### Actualizar Usuario

```bash
PUT /api/v1/users/:id
Content-Type: application/json

{
  "name": "Jane Doe",
  "age": 30
}

# Respuesta exitosa (200 OK)
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "email": "user@example.com",
    "name": "Jane Doe",
    "age": 30,
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
}
```

#### Eliminar Usuario

```bash
DELETE /api/v1/users/:id

# Respuesta exitosa (200 OK)
{
  "success": true,
  "data": {
    "message": "User deleted successfully"
  }
}
```

#### Operaciones de Estado

```bash
# Activar usuario
PATCH /api/v1/users/:id/activate

# Desactivar usuario
PATCH /api/v1/users/:id/deactivate

# Bloquear usuario
PATCH /api/v1/users/:id/block
```

### Respuestas de Error

```json
{
  "success": false,
  "error": {
    "code": "USER_NOT_FOUND",
    "message": "User not found: 123",
    "details": []
  }
}
```

### Códigos de Error

- `BAD_REQUEST`: Solicitud inválida
- `VALIDATION_ERROR`: Error de validación
- `NOT_FOUND`: Recurso no encontrado
- `USER_NOT_FOUND`: Usuario no encontrado
- `USER_ALREADY_EXISTS`: Usuario ya existe
- `INTERNAL_ERROR`: Error interno del servidor
- `DATABASE_ERROR`: Error de base de datos
- `CACHE_ERROR`: Error de cache

## Testing

### Ejecutar todos los tests

```bash
make test
```

### Ejecutar tests con cobertura

```bash
make test-coverage
# Abre coverage/coverage.html en tu navegador
```

### Ejecutar tests unitarios

```bash
make test-unit
```

### Ejecutar tests de integración

```bash
make test-integration
```

### Estructura de Tests

- **Unit Tests** (`tests/unit/`): Tests de dominio y servicios con mocks
- **Integration Tests** (`tests/integration/`): Tests de repositorios y handlers
- **Mocks** (`tests/mocks/`): Mocks de interfaces usando testify/mock

## Comandos Make

```bash
make help              # Muestra todos los comandos disponibles
make run               # Ejecuta la aplicación
make build             # Compila la aplicación
make test              # Ejecuta todos los tests
make test-coverage     # Ejecuta tests con reporte de cobertura
make test-unit         # Ejecuta solo tests unitarios
make test-integration  # Ejecuta solo tests de integración
make docker-up         # Inicia servicios Docker (MySQL, Redis)
make docker-down       # Detiene servicios Docker
make docker-logs       # Muestra logs de Docker
make docker-clean      # Limpia volúmenes de Docker
make lint              # Ejecuta golangci-lint
make fmt               # Formatea el código
make tidy              # Limpia dependencias
make clean             # Limpia archivos generados
make dev               # Inicia entorno de desarrollo completo
make install-tools     # Instala herramientas de desarrollo
```

## Servicios Docker

El `docker-compose.yml` incluye:

- **MySQL** (puerto 3306): Base de datos principal
- **Redis** (puerto 6379): Cache
- **phpMyAdmin** (puerto 8081): Interfaz web para MySQL
- **Redis Commander** (puerto 8082): Interfaz web para Redis

Acceder a las interfaces:
- phpMyAdmin: http://localhost:8081
- Redis Commander: http://localhost:8082

## Inyección de Dependencias

El proyecto usa **Constructor Injection** con un contenedor DI centralizado:

```go
// Ejemplo en internal/di/container.go
type Container struct {
    Config       *config.Config
    DB           *gorm.DB
    UserRepo     ports.UserRepository
    CacheService ports.CacheService
    UserService  *application.UserService
    UserHandler  *handlers.UserHandler
}

func NewContainer() (*Container, error) {
    // 1. Cargar configuración
    // 2. Conectar a servicios externos (DB, Redis)
    // 3. Inicializar repositorios
    // 4. Inicializar servicios
    // 5. Inicializar handlers
    return container, nil
}
```

## Sistema de Cache

El proyecto implementa el patrón **Cache-Aside** con Redis:

1. **Get**: Intenta obtener del cache primero, luego de la DB
2. **Set**: Almacena en DB y luego en cache
3. **Update/Delete**: Actualiza/elimina en DB e invalida cache

```go
// Ejemplo en application/user_service.go
func (s *UserService) GetByID(ctx context.Context, id string) (*domain.User, error) {
    // 1. Intentar obtener del cache
    cacheKey := s.getUserCacheKey(id)
    var cachedUser domain.User

    if err := s.cache.Get(ctx, cacheKey, &cachedUser); err == nil {
        return &cachedUser, nil // Cache hit
    }

    // 2. Cache miss - obtener de DB
    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // 3. Cachear el resultado
    _ = s.cache.Set(ctx, cacheKey, user, s.config.Cache.UserTTL)

    return user, nil
}
```

## Validación

El proyecto usa `go-playground/validator` con validaciones personalizadas:

```go
// Request DTO con validaciones
type CreateUserRequest struct {
    Email string `json:"email" validate:"required,email,max=255"`
    Name  string `json:"name" validate:"required,min=3,max=100"`
    Age   int    `json:"age" validate:"required,gte=18,lte=120"`
}
```

Las validaciones se ejecutan en el middleware y retornan errores descriptivos.

## Logging

Todos los requests se registran con información estructurada:

```json
{
  "level": "info",
  "request_id": "123e4567-e89b-12d3-a456-426614174000",
  "method": "GET",
  "path": "/api/v1/users/123",
  "status": 200,
  "duration": 45,
  "ip": "127.0.0.1",
  "user_agent": "curl/7.68.0",
  "time": "2024-01-01T00:00:00Z",
  "message": "Request completed"
}
```

## Variables de Entorno

Ver `.env.example` para todas las variables disponibles:

- **SERVER_**: Configuración del servidor
- **DB_**: Configuración de base de datos
- **REDIS_**: Configuración de Redis
- **CACHE_**: Configuración de cache (TTLs)
- **LOG_**: Configuración de logging

## Deployment

### Docker

```bash
# Construir imagen
docker build -t hexagonal-api .

# Ejecutar contenedor
docker run -p 8080:8080 --env-file .env hexagonal-api
```

### Compilar para producción

```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api ./cmd/api/main.go
```

## Extensión del Proyecto

### Agregar una nueva entidad

1. Crear entidad en `internal/domain/`
2. Crear interface en `internal/ports/`
3. Crear DTOs en `internal/dto/request/` y `internal/dto/response/`
4. Implementar repositorio en `internal/infrastructure/repository/postgres/`
5. Crear servicio en `internal/application/`
6. Crear handler en `internal/infrastructure/http/handlers/`
7. Registrar rutas en `internal/infrastructure/http/routes/`
8. Agregar al contenedor DI en `internal/di/container.go`
9. Crear tests

### Agregar validador personalizado

```go
// En internal/infrastructure/http/middleware/validator.go
func NewValidator() *Validator {
    v := validator.New()

    // Registrar validador personalizado
    v.RegisterValidation("customTag", func(fl validator.FieldLevel) bool {
        // Lógica de validación
        return true
    })

    return &Validator{validator: v}
}
```

## Contribuir

1. Fork el proyecto
2. Crear una rama para tu feature (`git checkout -b feature/amazing-feature`)
3. Commit tus cambios (`git commit -m 'Add amazing feature'`)
4. Push a la rama (`git push origin feature/amazing-feature`)
5. Abrir un Pull Request

## Licencia

Este proyecto es un boilerplate de código abierto para uso libre.

## Contacto

Para preguntas o sugerencias, abre un issue en el repositorio.

---

**¡Happy Coding!** 🚀
