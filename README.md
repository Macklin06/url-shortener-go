# URL Shortener

A URL shortening service built with Go, Gin, GORM and PostgreSQL.

## Features

- URL shortening
- Redirect using short IDs
- PostgreSQL persistence
- Click tracking
- URL validation
- Health check endpoint

## Tech Stack

- Go
- Gin
- GORM
- PostgreSQL

## Architecture

Client
↓
Gin Router
↓
Handlers
↓
GORM
↓
PostgreSQL

## API

### POST /shorten

Request

{
  "url":"https://google.com"
}

Response

{
  "short_url":"http://localhost:8080/AbCd12"
}

### GET /:id

Redirects to original URL.

### GET /health

Returns service health.

## Database Schema

urls

- id
- short_id
- original_url
- clicks
- created_at

## Demo

### API Response

![API Demo](docs/api-demo.png)

### Database

![Database](docs/database.png)

## Future Improvements

- Redis caching
- Rate limiting
- Docker
- AWS deployment
