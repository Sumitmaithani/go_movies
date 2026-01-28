# Go CRUD API

A RESTful API built with Go (Golang) for managing movies. This project demonstrates a complete CRUD (Create, Read, Update, Delete) application using Gin web framework and PostgreSQL database.

## Features

- ✅ Create new movies
- ✅ Read all movies or a specific movie by ID
- ✅ Update existing movies
- ✅ Delete movies
- 🔒 PostgreSQL database integration
- 🚀 Fast and lightweight Gin framework
- 📦 Environment-based configuration

## Tech Stack

- **Language**: Go 1.25.6
- **Web Framework**: [Gin](https://github.com/gin-gonic/gin)
- **ORM**: [GORM](https://github.com/jinzhu/gorm)
- **Database**: PostgreSQL
- **UUID Generation**: [google/uuid](https://github.com/google/uuid)
- **Environment Variables**: [godotenv](https://github.com/joho/godotenv)

## Project Structure

```
go-crud-api/
├── db/
│   └── db.go          # Database connection and CRUD operations
├── router/
│   └── router.go      # HTTP routes and handlers
├── main.go            # Application entry point
├── go.mod             # Go module dependencies
├── go.sum             # Dependency checksums
└── .env               # Environment variables (not in git)
```

## Prerequisites

- Go 1.25.6 or higher
- PostgreSQL database
- Git

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd go-crud-api
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up PostgreSQL database**
   - Create a PostgreSQL database
   - Note down your database credentials

4. **Configure environment variables**
   Create a `.env` file in the root directory:
   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=your_username
   DB_NAME=your_database_name
   DB_PASSWORD=your_password
   ```

## Running the Application

1. **Start the server**
   ```bash
   go run main.go
   ```

   The server will start on `http://localhost:8080` by default.

## API Endpoints

### Get All Movies
```http
GET /movies
```

**Response:**
```json
{
  "movies": [
    {
      "id": "uuid-here",
      "name": "Movie Name",
      "description": "Movie Description"
    }
  ]
}
```

### Get Movie by ID
```http
GET /movies/:id
```

**Response:**
```json
{
  "movie": {
    "id": "uuid-here",
    "name": "Movie Name",
    "description": "Movie Description"
  }
}
```

### Create Movie
```http
POST /movies
Content-Type: application/json

{
  "name": "Movie Name",
  "description": "Movie Description"
}
```

**Response:**
```json
{
  "movie": {
    "id": "generated-uuid",
    "name": "Movie Name",
    "description": "Movie Description"
  }
}
```

### Update Movie
```http
PUT /movies/:id
Content-Type: application/json

{
  "name": "Updated Movie Name",
  "description": "Updated Movie Description"
}
```

**Response:**
```json
{
  "movie": {
    "id": "uuid-here",
    "name": "Updated Movie Name",
    "description": "Updated Movie Description"
  }
}
```

### Delete Movie
```http
DELETE /movies/:id
```

**Response:**
```json
{
  "message": "movie deleted successfully"
}
```

## Example Usage

### Using cURL

**Create a movie:**
```bash
curl -X POST http://localhost:8080/movies \
  -H "Content-Type: application/json" \
  -d '{
    "name": "The Matrix",
    "description": "A computer hacker learns about the true nature of reality"
  }'
```

**Get all movies:**
```bash
curl http://localhost:8080/movies
```

**Get a specific movie:**
```bash
curl http://localhost:8080/movies/{movie-id}
```

**Update a movie:**
```bash
curl -X PUT http://localhost:8080/movies/{movie-id} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "The Matrix Reloaded",
    "description": "Neo returns to Zion"
  }'
```

**Delete a movie:**
```bash
curl -X DELETE http://localhost:8080/movies/{movie-id}
```

## Database Schema

The `Movie` model has the following structure:

```go
type Movie struct {
    ID          string `json:"id" gorm:"primarykey"`
    Name        string `json:"name"`
    Description string `json:"description"`
}
```

The database table is automatically created/migrated when the application starts.

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK` - Successful GET, PUT, DELETE operations
- `201 Created` - Successful POST operation
- `400 Bad Request` - Invalid request data
- `404 Not Found` - Movie not found

Error responses follow this format:
```json
{
  "error": "error message here"
}
```

## Development

### Building the Application

```bash
go build -o go-crud-api main.go
```

### Running Tests

```bash
go test ./...
```

## License

This project is open source and available for learning purposes.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Author

Sumit Maithani
