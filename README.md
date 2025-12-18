# User Age API

A RESTful API built with Go to manage users with their date of birth and calculate age dynamically.

## Tech Stack

- [GoFiber](https://gofiber.io/)
- PostgreSQL + [SQLC](https://sqlc.dev/)
- [Uber Zap](https://github.com/uber-go/zap) for logging
- [go-playground/validator](https://github.com/go-playground/validator) for input validation

## Project Structure

```
/cmd/server/main.go
/config/
/db/migrations/
/db/sqlc/<generated>
/internal/
├── handler/
├── repository/
├── service/
├── routes/
├── middleware/
├── models/
└── logger/
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL
- SQLC

## Setup Instructions

1. **Clone the repository**

```bash
git clone <repository-url>
cd user-age-api
```

2. **Install dependencies**

```bash
go mod download
```

3. **Set up PostgreSQL database**

#### Step 3.1: Install PostgreSQL (if not already installed)

1. Download PostgreSQL from [https://www.postgresql.org/download/windows/](https://www.postgresql.org/download/windows/)
2. Run the installer and follow the setup wizard
3. During installation, remember the password you set for the `postgres` superuser
4. Make sure PostgreSQL service is running (it usually starts automatically)

#### Step 3.2: Access PostgreSQL

Open a command prompt or PowerShell and use one of these methods:

**Option A: Using psql (if added to PATH during installation)**
```bash
psql -U postgres
```

**Option B: Using pgAdmin (GUI tool installed with PostgreSQL)**
- Open pgAdmin from Start Menu
- Connect to the default server (you'll need the password you set during installation)

**Option C: Navigate to PostgreSQL bin directory**
```bash
cd "C:\Program Files\PostgreSQL\<version>\bin"
psql.exe -U postgres
```

#### Step 3.3: Create the database

Once connected to PostgreSQL, run:

```sql
CREATE DATABASE userdb;
```

To verify the database was created:
```sql
\l
```

Exit psql:
```sql
\q
```

#### Step 3.4: Run migrations

Connect to the `userdb` database:

```bash
psql -U postgres -d userdb
```

Then run the migration SQL:

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL
);
```

**Or**, you can run the migration file directly:

```bash
psql -U postgres -d userdb -f db/migrations/001_create_users.up.sql
```

To verify the table was created:
```sql
\dt
```

You should see the `users` table listed. Exit psql:
```sql
\q
```

5. **Generate SQLC code**

Install SQLC if you haven't already:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

Generate the database access layer:

```bash
sqlc generate
```

6. **Configure environment variables**

#### For Windows PowerShell:

```powershell
$env:DB_HOST="localhost"
$env:DB_PORT="5432"
$env:DB_USER="postgres"
$env:DB_PASSWORD="your_postgres_password"
$env:DB_NAME="userdb"
$env:PORT="8080"
```

#### For Windows Command Prompt:

```cmd
set DB_HOST=localhost
set DB_PORT=5432
set DB_USER=postgres
set DB_PASSWORD=your_postgres_password
set DB_NAME=userdb
set PORT=8080
```

**Note:** Replace `your_postgres_password` with the actual password you set during PostgreSQL installation.

**Alternative:** If you don't set these environment variables, the application will use these defaults:
- `DB_HOST=localhost`
- `DB_PORT=5432`
- `DB_USER=postgres`
- `DB_PASSWORD=postgres`
- `DB_NAME=userdb`
- `PORT=8080`

Make sure to update the `DB_PASSWORD` if your PostgreSQL password is different from `postgres`.

7. **Run the server**

```bash
go run cmd/server/main.go
```

The server will start on port 8080 (or the port specified in the PORT environment variable).

## API Endpoints

### Create User

**POST** `/users`

**Request:**
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID

**GET** `/users/:id`

**Response:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

### Update User

**PUT** `/users/:id`

**Request:**
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response:**
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

**DELETE** `/users/:id`

**Response:**
- HTTP `204 No Content`

### List All Users

**GET** `/users`

**Query Parameters:**
- `page` (optional) - Page number, default: 1
- `page_size` (optional) - Items per page, default: 10, max: 100

**Response:**
```json
{
  "users": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 34
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

## Features

- Store date of birth in the database
- Calculate age dynamically using Go's `time` package
- Input validation using `go-playground/validator`
- Logging using Uber Zap
- Clean HTTP status codes and error handling
- **Pagination** on `/users` endpoint (query params: `page`, `page_size`)
- **Request ID** middleware for request tracking
- **Request duration** logging middleware
- **Docker support** with docker-compose
- **Unit tests** for age calculation

## Bonus Features

### Pagination

The `/users` endpoint supports pagination with query parameters:

- `page` - Page number (default: 1)
- `page_size` - Items per page (default: 10, max: 100)

Example:
```bash
GET /users?page=1&page_size=20
```

Response includes pagination metadata:
```json
{
  "users": [...],
  "total": 100,
  "page": 1,
  "page_size": 20,
  "total_pages": 5
}
```

### Middleware

- **Request ID**: Automatically generates and injects `X-Request-Id` header in all responses
- **Request Duration**: Logs request duration for all requests with request ID

### Docker Support

Run the entire application with Docker Compose:

```bash
docker-compose up
```

This will:
- Start PostgreSQL database
- Run database migrations automatically
- Start the API server
- Both services are connected and ready to use

The API will be available at `http://localhost:8080`

To stop:
```bash
docker-compose down
```

To rebuild after code changes:
```bash
docker-compose up --build
```

### Running Tests

Run unit tests:
```bash
go test ./internal/service -v
```
- **Pagination** on `/users` endpoint (query params: `page`, `page_size`)
- **Request ID** middleware for request tracking
- **Request duration** logging middleware
- **Docker support** with docker-compose
- **Unit tests** for age calculation

## Bonus Features

### Pagination

The `/users` endpoint supports pagination with query parameters:

- `page` - Page number (default: 1)
- `page_size` - Items per page (default: 10, max: 100)

Example:
```bash
GET /users?page=1&page_size=20
```

Response includes pagination metadata:
```json
{
  "users": [...],
  "total": 100,
  "page": 1,
  "page_size": 20,
  "total_pages": 5
}
```

### Middleware

- **Request ID**: Automatically generates and injects `X-Request-Id` header in all responses
- **Request Duration**: Logs request duration for all requests with request ID

### Docker Support

Run the entire application with Docker Compose:

```bash
docker-compose up
```

This will:
- Start PostgreSQL database
- Run database migrations automatically
- Start the API server
- Both services are connected and ready to use

The API will be available at `http://localhost:8080`

To stop:
```bash
docker-compose down
```

To rebuild after code changes:
```bash
docker-compose up --build
```

### Running Tests

Run unit tests:
```bash
go test ./internal/service -v
```
