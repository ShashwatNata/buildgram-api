# BuildGram API

A foundational REST API for a simplified Instagram-like service, built with **Go** and the **Gin** web framework. Data is stored in memory — the store resets on each server restart by design.

---

## Project Overview

BuildGram exposes a versioned REST API (`/api/v1/`) that lets clients create users, publish photo posts, like posts, and comment on them. The project focuses on clean API structure, proper HTTP semantics, request validation, and standardised JSON responses.

---

## How to Run

### Prerequisites
- Go **1.22** or later ([download](https://go.dev/dl/))

### Steps

```bash
# 1. Clone the repository
git clone <your-repo-url>
cd buildgram

# 2. Install dependencies
go mod tidy

# 3. Start the server (listens on :8080)
go run main.go
```

The server will be available at `http://localhost:8080`.

---

## Project Structure

```
buildgram/
├── main.go              # Entry point — router setup and server start
├── go.mod / go.sum      # Module definition and dependency lock
├── models/
│   └── models.go        # User, Post, Comment structs
├── store/
│   └── store.go         # Thread-safe in-memory data store
├── handlers/
│   ├── response.go      # Shared successResponse / errorResponse helpers
│   ├── user.go          # CreateUser, GetUser handlers
│   └── post.go          # CreatePost, GetAllPosts, GetPost, LikePost, AddComment handlers
└── middleware/
    └── logger.go        # Custom request logger middleware
```

---

## API Reference

All endpoints are prefixed with `/api/v1`.

### Users

| Method | Path | Description | Required body fields |
|--------|------|-------------|----------------------|
| `POST` | `/users` | Create a new user | `username`, `email` |
| `GET`  | `/users/:id` | Get a user's profile | — |

**POST /users — example request body**
```json
{
  "username": "harshit_is_sleeping",
  "email": "harshit@example.com",
  "bio": "Bio of Harshit"
}
```

---

### Posts

| Method | Path | Description | Required body fields |
|--------|------|-------------|----------------------|
| `POST` | `/posts` | Create a new post | `userID`, `imageURL` |
| `GET`  | `/posts` | Get all posts (global feed) | — |
| `GET`  | `/posts/:id` | Get a single post with its comments | — |

**POST /posts — example request body**
```json
{
  "userID": 1,
  "imageURL": "https://example.com/photo.jpg",
  "caption": "Hello world!"
}
```

---

### Engagement

| Method | Path | Description | Required body fields |
|--------|------|-------------|----------------------|
| `POST` | `/posts/:id/like` | Increment like count on a post | — |
| `POST` | `/posts/:id/comments` | Add a comment to a post | `userID`, `text` |

**POST /posts/:id/comments — example request body**
```json
{
  "userID": 2,
  "text": "This is stunning!"
}
```

---

## Response Format

**Success**
```json
{
  "status": "success",
  "data": { ... }
}
```

**Error**
```json
{
  "status": "error",
  "message": "human-readable explanation"
}
```

---

## Notes

- `Bio` on a `User` and `Caption` on a `Post` are optional (`*string`) — omit them from the request body or send `null`.
- IDs are auto-incremented integers, starting from 1, scoped per entity type.
- The custom logger middleware (`[BuildGram]`) prints method, path, and latency for every request.
