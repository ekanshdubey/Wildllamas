# Wild Llamas API

A REST API for tracking wild llamas and their sightings, built with Go, Chi router, and PostgreSQL.

## Features

- User authentication with JWT tokens
- CRUD operations for llamas
- Sighting tracking with location data
- Secure password hashing with bcrypt
- Environment-based configuration
- Proper error handling and validation

## API Endpoints

### Authentication
- `POST /login` - User login
- `POST /users` - User registration

### Llamas (Protected)
- `POST /llamas` - Create a new llama (requires authentication)
- `GET /llamas` - List all llamas (public)

### Sightings (Protected)
- `POST /llamas/{id}/sightings` - Create a sighting for a llama (requires authentication)
- `GET /llamas/{id}/sightings` - List sightings for a llama (public)

## Setup

### Prerequisites
- Go 1.24 or higher
- PostgreSQL database

### Environment Variables

Create a `.env` file or set the following environment variables:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=wild_llamas
DB_SSLMODE=disable

# JWT Secret (change in production)
JWT_SECRET=your_jwt_secret_key
```

### Database Setup

1. Create a PostgreSQL database named `wild_llamas`
2. Run the migration files in order:

```bash
psql -d wild_llamas -f db/migrations/users.sql
psql -d wild_llamas -f db/migrations/llamas.sql
psql -d wild_llamas -f db/migrations/sightings.sql
```

### Installation

1. Clone the repository
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Set up environment variables
4. Run database migrations
5. Start the server:
   ```bash
   go run main.go
   ```

The server will start on port 8080.

## API Usage Examples

### Register a User
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "securepassword"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "securepassword"
  }'
```

### Create a Llama (Authenticated)
```bash
curl -X POST http://localhost:8080/llamas \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "name": "Fluffy",
    "date_of_birth": "2020-05-15T00:00:00Z",
    "last_seen_timestamp": "2024-01-15T10:30:00Z",
    "last_seen_lat": 35.0512,
    "last_seen_lon": -116.2637
  }'
```

### List Llamas
```bash
curl http://localhost:8080/llamas
```

### Create a Sighting (Authenticated)
```bash
curl -X POST http://localhost:8080/llamas/{llama_id}/sightings \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "timestamp": "2024-01-16T14:20:00Z",
    "lat": 35.0520,
    "lon": -116.2640,
    "image_url": "https://example.com/llama-photo.jpg"
  }'
```

### List Sightings for a Llama
```bash
curl http://localhost:8080/llamas/{llama_id}/sightings
```

## Security Features

- JWT-based authentication
- Secure password hashing with bcrypt
- Environment variable configuration for sensitive data
- Proper authorization middleware
- Input validation and sanitization

## Database Schema

### Users Table
- `id` (UUID, Primary Key)
- `username` (TEXT, NOT NULL)
- `email` (TEXT, UNIQUE, NOT NULL)
- `password` (TEXT, NOT NULL) - bcrypt hashed
- `created_at` (TIMESTAMPTZ, DEFAULT now())

### Llamas Table
- `id` (UUID, Primary Key)
- `name` (TEXT, NOT NULL)
- `date_of_birth` (TIMESTAMPTZ, NOT NULL)
- `last_seen_timestamp` (TIMESTAMPTZ, NOT NULL)
- `last_seen_lat` (DOUBLE PRECISION, NOT NULL)
- `last_seen_lon` (DOUBLE PRECISION, NOT NULL)

### Sightings Table
- `id` (UUID, Primary Key)
- `llama_id` (UUID, Foreign Key to llamas.id)
- `timestamp` (TIMESTAMPTZ, NOT NULL)
- `lat` (DOUBLE PRECISION, NOT NULL)
- `lon` (DOUBLE PRECISION, NOT NULL)
- `image_url` (TEXT, NOT NULL)

## Recent Fixes Applied

1. **Missing Handler Functions**: Created all missing handler functions for llama and sighting operations
2. **Missing Models**: Added Llama and Sighting models with proper database operations
3. **Security Issues**: 
   - Fixed hardcoded JWT secret to use environment variables
   - Improved authentication middleware to properly reject unauthorized requests
4. **Dependency Issues**: Fixed go.mod to properly declare direct dependencies
5. **Error Handling**: Added comprehensive error handling and input validation
6. **Database Configuration**: Made database connection configurable via environment variables
7. **Code Quality**: Improved code structure, added proper HTTP status codes and content types

## Development

To run in development mode:
```bash
go run main.go
```

To build for production:
```bash
go build -o wild-llamas-api
./wild-llamas-api
```

## Testing

The application includes a test llama entry in the database for initial testing. You can verify the API is working by:

1. Starting the server
2. Registering a user
3. Logging in to get a JWT token
4. Using the token to create llamas and sightings
5. Viewing the data through the public endpoints
