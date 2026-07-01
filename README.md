# URL Shortener

A backend URL shortening service built using Go, Gin, GORM and PostgreSQL. The service accepts long URLs, generates compact Base62-encoded short links, stores them in PostgreSQL, tracks redirect statistics, and redirects users back to the original destination.

This project was built to understand the core design principles behind production URL shortening services such as Bitly and TinyURL, while learning REST APIs, database design, HTTP redirects, and backend architecture in Go.

---

## Features

- Generate short URLs using **Base62 encoding**
- Redirect users using HTTP 302 redirects
- Store URL mappings in PostgreSQL
- Automatic click tracking for every redirect
- Request validation using Gin
- Health check endpoint
- GORM ORM for database interactions

---

## Tech Stack

| Layer | Technology |
|--------|------------|
| Language | Go |
| Web Framework | Gin |
| ORM | GORM |
| Database | PostgreSQL |
| API Style | REST |

---

## System Architecture

```
                Client
                   |
          POST /shorten
                   |
             Gin Router
                   |
             Request Handler
                   |
          URL Validation
                   |
        PostgreSQL (Create URL)
                   |
      Database generates ID
                   |
        Base62 Encode(ID)
                   |
      Update short_id column
                   |
        Return Short URL


                Client
                   |
           GET /:short_id
                   |
             Gin Router
                   |
             Request Handler
                   |
       Lookup by short_id
                   |
         Increment Click Count
                   |
        HTTP 302 Redirect
                   |
          Original Website
```

---

## API Endpoints

### Create Short URL

**POST** `/shorten`

Request

```json
{
    "url": "https://google.com"
}
```

Response

```json
{
    "short_url": "http://localhost:8080/bM"
}
```

---

### Redirect

**GET** `/:id`

Redirects the client to the original URL using **HTTP 302 Found**.

---

### Health Check

**GET** `/health`

Response

```json
{
    "status": "ok"
}
```

---

## Database Schema

| Column | Description |
|---------|-------------|
| id | Auto-increment primary key |
| short_id | Base62 encoded identifier |
| original_url | Original long URL |
| clicks | Number of redirects |
| created_at | Creation timestamp |

---

## Design Decisions

### Why PostgreSQL?

PostgreSQL provides reliable persistent storage with ACID guarantees and indexing support, making it suitable for storing URL mappings.

### Why Base62?

Instead of storing long numeric IDs, the database ID is converted into a Base62 representation using digits, lowercase letters, and uppercase letters. This produces compact, URL-friendly identifiers while avoiding collisions.

### Why GORM?

GORM simplifies database interactions by mapping Go structs directly to database tables, reducing boilerplate SQL while supporting migrations and CRUD operations.

### Why HTTP 302?

A temporary redirect allows the client to reach the original destination while preserving flexibility if the mapping changes in the future.

---

## Project Flow

```
Receive URL
      │
      ▼
Validate Request
      │
      ▼
Store URL in PostgreSQL
      │
      ▼
Database generates numeric ID
      │
      ▼
Encode ID using Base62
      │
      ▼
Update short_id
      │
      ▼
Return shortened URL
```

Redirect flow

```
Receive Short URL
      │
      ▼
Lookup short_id
      │
      ▼
Increment click count
      │
      ▼
HTTP 302 Redirect
```

---

## Demo

### API

![API Demo](docs/api_demo.png)

### Database

![Database](docs/database.png)

---

## Current Limitations

- Single-node deployment
- No authentication
- No caching layer
- No custom aliases
- No URL expiration
- No analytics dashboard

---

## Future Improvements

- Redis caching for faster redirects
- Custom aliases
- URL expiration support
- JWT authentication
- Rate limiting
- Docker containerization
- CI/CD using GitHub Actions
- Click analytics dashboard
- AWS deployment