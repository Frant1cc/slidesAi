# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

slidesAi is a full-stack application with:
- **Backend**: Go (Gin framework) with MongoDB
- **Frontend**: Vue 3 with Vite, Element Plus, TypeScript

## Development Commands

### Backend (Go)
```bash
# Run server
cd backend && go run cmd/server/main.go

# Build binary
cd backend && go build -o server cmd/server/main.go

# Install dependencies
cd backend && go mod tidy
```

### Frontend (Vue)
```bash
cd frontend

# Install dependencies
pnpm install

# Development server
pnpm dev

# Production build
pnpm build
```

## Architecture

### Backend Structure (`backend/`)
```
cmd/server/main.go          # Entry point, initializes MongoDB, sets up Gin router
internal/
  handlers/                 # HTTP handlers (auth.go, minimax.go)
  services/                 # Business logic (auth.go)
  repositories/             # Data access layer (user.go)
  models/                   # Data models and DTOs (user.go, response.go)
  router/                  # Route definitions and CORS middleware
  db/                       # MongoDB connection
  prompts/                  # AI prompt templates
pkg/                        # Shared utilities (response wrappers, helpers)
docs/                       # Swagger documentation
```

### API Routes
- `POST /api/auth/login` - User login
- `POST /api/auth/register` - User registration
- `POST /api/ai/chat` - AI chat with SSE streaming
- `GET /swagger/*any` - Swagger docs

### Data Flow
1. HTTP request → Router → Handler → Service → Repository → MongoDB
2. AI Chat: Handler → DeepSeek/MiniMax API (SSE streaming)

### AI Integration
- Supports two providers: `deepseek` (default) and `minimax`
- Configured via `AI_PROVIDER` environment variable
- Prompt templates in `internal/prompts/prompts.go` (ppt, code, general)

## Environment Variables

```env
# AI Configuration
AI_PROVIDER=deepseek          # deepseek or minimax
DEEPSEEK_API_KEY=              # Required if using DeepSeek
MINIMAX_API_KEY=               # Required if using MiniMax
MINIMAX_GROUP_ID=              # Required if using MiniMax

# JWT (defaults provided)
# JWT_SECRET=

# MongoDB (defaults provided)
# MONGODB_URI=mongodb://admin:password@localhost:27017
# MONGODB_DB=slidesAi
```

## MongoDB

The server requires MongoDB running. Connection is configured in `cmd/server/main.go` with hardcoded defaults pointing to `localhost:27017`.

## Key Dependencies

- **Backend**: gin-gonic/gin, golang-jwt/jwt, mongo-driver, bcrypt
- **Frontend**: vue, element-plus, axios, pinia, vue-router
