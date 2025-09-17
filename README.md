# WebRTC Chat Application

A Go-based WebRTC chat application built with Echo framework, PostgreSQL, and modern Go practices.

## 🚀 Quick Start with Docker

### Using Docker Hub (Recommended)

```bash
# Pull the latest image
docker pull chithanh1999/webrtc:latest

# Run with environment variables
docker run -p 8080:8080 \
  -e POSTGRES_HOST=your_db_host \
  -e POSTGRES_PASSWORD=your_password \
  -e POSTGRES_DB=chat_app \
  chithanh1999/webrtc:latest
```

### Using Docker Compose

```bash
# Clone the repository
git clone <your-repo-url>
cd chat-app-webrtc

# Start the application with PostgreSQL
docker-compose up -d
```

## 🛠️ Development

### Prerequisites

- Go 1.23.5+
- PostgreSQL 15+
- Docker (optional)

### Local Development

1. **Set up environment variables:**
   ```bash
   export POSTGRES_HOST=localhost
   export POSTGRES_PORT=5432
   export POSTGRES_USER=postgres
   export POSTGRES_PASSWORD=password
   export POSTGRES_DB=chat_app
   export APP_HTTP_SERVER=:8080
   ```

2. **Run the application:**
   ```bash
   go run cmd/app/main.go
   ```

### Building Docker Image

```bash
# Build locally
docker build -f dockerfile-app -t chithanh1999/webrtc:latest .

# Or use the build script
./build-and-push.sh latest
```

## 📡 API Endpoints

- `GET /chat/v1/ping` - Health check
- `POST /chat/v1/register` - User registration

## 🏗️ Architecture

- **Framework**: Echo v4
- **Database**: PostgreSQL with GORM
- **Authentication**: Keycloak + JWT
- **Dependency Injection**: Uber FX
- **Configuration**: Viper
- **Logging**: Logrus

## 🐳 Docker Hub

This image is available on Docker Hub as `chithanh1999/webrtc`.

### Available Tags

- `latest` - Latest stable version
- `v1.0.0` - Specific version tags
- `main` - Latest from main branch

### Pull Command

```bash
docker pull chithanh1999/webrtc:latest
```

## 🔧 Configuration

The application uses environment variables for configuration:

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_HTTP_SERVER` | HTTP server address | `:8080` |
| `POSTGRES_HOST` | Database host | `localhost` |
| `POSTGRES_PORT` | Database port | `5432` |
| `POSTGRES_USER` | Database user | `postgres` |
| `POSTGRES_PASSWORD` | Database password | - |
| `POSTGRES_DB` | Database name | `chat_app` |

## 📝 License

[Add your license here]
