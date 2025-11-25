# 🚀 Go EDA y CQRS Project

Este proyecto es una implementación de ejemplo de Arquitectura Orientada a Eventos (EDA) y Command Query Responsibility Segregation (CQRS) en Go. Gestiona feeds de contenido utilizando microservicios, almacenamiento de eventos con NATS, base de datos PostgreSQL y búsqueda con Elasticsearch.

## 🏗️ Arquitectura

El sistema sigue el patrón CQRS:

- **Command Side**: `feed-service` maneja la creación de feeds y publica eventos.
- **Query Side**: `query-service` consulta feeds desde PostgreSQL y Elasticsearch.
- **Event-Driven**: `pusher-service` emite actualizaciones en tiempo real vía WebSockets.

Los servicios se orquestan con Docker Compose, y Nginx actúa como proxy reverso.

## 📦 Servicios

- **feed-service** (puerto 8081): Crea feeds y publica eventos en NATS.
- **query-service** (puerto 8082): Lista y busca feeds.
- **pusher-service** (puerto 8083): WebSocket server para notificaciones en tiempo real.
- **nats-server**: Broker de mensajes.
- **postgres**: Base de datos relacional.
- **elasticsearch**: Motor de búsqueda.
- **nginx** (puerto 8080): Proxy reverso.

## 🛠️ Tecnologías

- Go 1.24.3
- 🐘 PostgreSQL
- 🔍 Elasticsearch
- 📡 NATS
- 🌐 Nginx
- 🐳 Docker & Docker Compose

## 📋 Instalación y Ejecución

1. Clona el repositorio.
2. Ejecuta `docker-compose up --build` para iniciar todos los servicios.
3. Los servicios estarán disponibles en:
   - API: `http://localhost:8080`
   - NATS: `localhost:4222`
   - PostgreSQL: `localhost:5432`
   - Elasticsearch: `localhost:9200`

## 📜 Scripts

Comandos útiles para gestionar los servicios:

- **Iniciar servicios en segundo plano**: `docker-compose up -d`
- **Detener servicios**: `docker-compose down`
- **Ver logs**: `docker-compose logs -f`
- **Reiniciar servicios**: `docker-compose restart`
- **Construir imágenes**: `docker-compose build`

## 💡 Uso

### Crear un Feed

```bash
curl -X POST http://localhost:8080/feeds \
  -H "Content-Type: application/json" \
  -d '{"title": "Mi Feed", "description": "Descripción del feed"}'
```

### Listar Feeds

```bash
curl http://localhost:8080/feeds
```

### Buscar Feeds

```bash
curl "http://localhost:8080/feeds/search?q=palabra"
```

### WebSocket para Notificaciones

Conéctate a `ws://localhost:8080/feeds/ws` para recibir actualizaciones en tiempo real cuando se crean feeds.

## 🔗 Endpoints API

- `POST /feeds`: Crear feed.
- `GET /feeds`: Listar todos los feeds.
- `GET /feeds/search?q=<query>`: Buscar feeds.
- `GET /feeds/ws`: WebSocket para eventos.

## 🗄️ Base de Datos

La tabla `feeds` incluye: id, title, description, created_at, updated_at.

## 📝 Notas

- Usa Postman Collection (`postman_collection.json`) para probar la API.
- Los eventos se almacenan en NATS y se procesan para actualizar Elasticsearch.
