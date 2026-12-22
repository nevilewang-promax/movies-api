# Movies API

Hive Helsinki team project by Xinyu Wang and Sergei Egorov. This portfolio copy contains the application and sample data.

Movies API is a Go REST API for managing movies, genres, actors, and their many-to-many relationships. It uses SQLite, `database/sql`, and raw SQL through the `go-sqlite3` driver.

## Setup

Requirements: Go 1.25 or later and a C compiler supported by `go-sqlite3`.

```bash
git clone https://github.com/nevilewang-promax/movies-api.git
cd movies-api
go mod download
go run .
```

The server runs at `http://localhost:8080`. The SQLite database is created at `data/movies.db`, and the schema and sample data are loaded automatically.

## Implemented Mandatory Features

- Genre, movie, and actor entities with CRUD endpoints.
- Many-to-many movie-genre and movie-actor relationships using join tables.
- Separate repository, service, and HTTP handler layers.
- Raw SQL database access with `database/sql` and SQLite.
- Movie filtering by genre, release year, and actor.
- Case-insensitive actor-name filtering.
- Retrieval of movies in a genre and actors in a movie.
- Creation and partial updating of movies with associated genres and actors.
- ISO `YYYY-MM-DD` actor birth-date validation and basic request validation.
- Relationship-aware genre and actor deletion, including `?force=true`.
- Sample data with at least 5 genres, 20 movies, and 15 actors.

## Implemented Extra Features

- Movie pagination with `page` and `size`, including invalid-parameter validation.
- Case-insensitive partial movie-title search.
- Multiple movie filters can be combined in one request.

Example extra-feature requests:

```text
GET /api/movies?page=0&size=10
GET /api/movies/search?title=matrix
GET /api/movies?genre=1&year=1999&actor=2&page=0&size=10
```

Movie list responses include `items`, `page`, `size`, and `totalItems`.

## API Usage

| Method | Endpoint | Purpose |
|---|---|---|
| GET, POST | `/api/genres` | List or create genres |
| GET, PATCH, DELETE | `/api/genres/{id}` | Read, update, or delete a genre |
| GET | `/api/genres/{id}/movies` | List movies in a genre |
| GET, POST | `/api/actors` | List/search or create actors |
| GET, PATCH, DELETE | `/api/actors/{id}` | Read, update, or delete an actor |
| GET, POST | `/api/movies` | List/filter or create movies |
| GET | `/api/movies/search?title={text}` | Search movies by title |
| GET, PATCH, DELETE | `/api/movies/{id}` | Read, update, or delete a movie |
| GET | `/api/movies/{id}/actors` | List actors in a movie |

Requests that create or update data use JSON and the `Content-Type: application/json` header.

## Current Limitations

- The included Postman collection supports manual checks. Automated Go tests are still pending.
- Pagination is currently implemented for movie-list requests, not every collection endpoint.
- Some actor and genre create/update/delete responses still need final status-code and response-body alignment with the mandatory testing checklist.
- A shared custom not-found error and some explicitly named service methods from the checklist still need to be added.

