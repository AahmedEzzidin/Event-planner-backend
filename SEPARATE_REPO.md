# How to Separate Backend into its Own Repository

This backend is designed to be in its own repository separate from the frontend.

## Instructions to Create Separate Backend Repository

### Option 1: Fresh Repository

1. **Create a new repository on GitHub/GitLab**
   - Name it something like `eventplanner-backend`

2. **Initialize Git in this directory**
   ```bash
   cd backend
   git init
   git add .
   git commit -m "Initial commit: Event Planner Backend - Phase 0"
   ```

3. **Push to remote**
   ```bash
   git remote add origin <your-backend-repo-url>
   git branch -M main
   git push -u origin main
   ```

### Option 2: Move from Monorepo

If this backend is currently in a monorepo and you want to separate it:

1. **Create a new repository on GitHub/GitLab**
   - Name it something like `eventplanner-backend`

2. **Initialize Git and push**
   ```bash
   cd backend
   git init
   git add .
   git commit -m "Initial commit: Event Planner Backend - Phase 0"
   git remote add origin <your-backend-repo-url>
   git branch -M main
   git push -u origin main
   ```

3. **Remove backend from monorepo** (optional)
   ```bash
   cd ..
   git rm -r backend
   git commit -m "Remove backend - now in separate repository"
   ```

## Backend Repository Structure

Your backend repository should include:
```
backend/
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   ├── database/
│   ├── handlers/
│   ├── middleware/
│   └── models/
├── migrations/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Clone and Setup Instructions

After the repository is separated, others can clone and setup:

```bash
git clone <your-backend-repo-url>
cd eventplanner-backend
go mod download
cp .env.example .env
# Edit .env with your credentials
mysql -u root -p < migrations/001_init.sql
go run cmd/main.go
```

## CORS Configuration

The backend is configured with CORS middleware to allow requests from `http://localhost:5173` (default Vite port). If you need to allow other origins, update the `internal/middleware/cors.go` file.

## CI/CD Notes

If setting up CI/CD for the separate backend:
- Use environment variables for database credentials
- Build command: `go build -o bin/server cmd/main.go`
- Run tests: `go test ./...`

