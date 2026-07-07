# Lara Cities API

Microservicio REST en Go que expone el listado oficial de ciudades del estado Lara, Venezuela.

## Endpoint disponible

```
GET /api/v1/lara/cities
```

### Ejemplo de respuesta

```json
{
  "count": 6,
  "cities": [
    {"name": "Barquisimeto", "population": 1500000, "foundation": "1552"},
    {"name": "Carora",       "population": 250000,  "foundation": "1572"},
    {"name": "Quíbor",       "population": 120000,  "foundation": "1620"},
    {"name": "El Tocuyo",    "population": 80000,   "foundation": "1545"},
    {"name": "Cabudare",     "population": 300000,  "foundation": "1620"},
    {"name": "Guarico",      "population": 60000,   "foundation": "1620"}
  ]
}
```

## Construir y ejecutar con Docker

```bash
# Construir la imagen
docker build -t lara-cities-api .

# Ejecutar el contenedor
docker run -p 8080:8080 lara-cities-api
```

### Probar el endpoint

```bash
curl http://localhost:8080/api/v1/lara/cities
```

## Correr los tests

```bash
go test ./internal/handlers/ -v -cover
```

## Estructura del proyecto

```
.
├── cmd/
│   └── lara-cities-api/
│       └── main.go          # Punto de entrada
├── internal/
│   ├── handlers/
│   │   ├── cities.go        # Lógica HTTP
│   │   └── cities_test.go   # Tests unitarios
│   └── models/
│       └── city.go          # Definición del modelo
├── go.mod
├── Dockerfile
└── README.md
```
