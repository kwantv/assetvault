# AssetVault

> Build something useful. Understand everything underneath it.

A self-hosted creative asset management platform for developers, designers, and 3D artists.

AssetVault aims to provide one place to store, organize, preview, search, version, and share creative assets — including 3D models, textures, materials, HDRIs, fonts, images, videos, SVGs, and reusable components.

This project is both a practical product and a backend engineering learning journey. Every major implementation should help build a useful application while developing a deeper understanding of production-ready software engineering.

---

# 1. Project Goals

Build a self-hosted asset management platform that supports:

- Uploading and downloading creative assets.
- Organizing assets into projects, collections, and tags.
- Extracting metadata from different asset formats.
- Generating thumbnails and previews.
- Previewing GLB/GLTF models directly in the browser.
- Searching and filtering assets.
- Tracking asset versions and detecting duplicates.
- Sharing assets through controlled links and permissions.
- Managing users, workspaces, and collaboration.
- Processing uploaded files asynchronously.
- Receiving real-time processing notifications.
- Tracking storage usage and quotas.

The initial focus is on building a reliable backend foundation before expanding into the complete product.

# 2. Technical Stack

## Backend

| Technology    | Responsibility                           |
| ------------- | ---------------------------------------- |
| Go            | Main backend language                    |
| Chi           | HTTP routing and middleware              |
| pgx / pgxpool | PostgreSQL driver and connection pooling |
| sqlc          | Type-safe SQL code generation            |
| Goose         | Database migrations                      |
| PostgreSQL    | Primary relational database              |
| Redis         | Caching, transient state, messaging      |
| Asynq         | Background job processing                |
| MinIO         | S3-compatible object storage             |

## Frontend

| Technology                   | Responsibility             |
| ---------------------------- | -------------------------- |
| Next.js App Router           | Frontend application       |
| React                        | UI components              |
| TypeScript                   | Static typing              |
| Tailwind CSS                 | Styling                    |
| shadcn/ui                    | UI primitives              |
| Three.js / React Three Fiber | 3D asset previews          |
| GSAP / Motion                | Animation and interactions |

## Infrastructure and Engineering

- Docker and Docker Compose
- Ubuntu VPS
- Caddy or Nginx reverse proxy
- GitHub Actions
- Go testing and Testcontainers
- Playwright
- Prometheus and Grafana
- OpenTelemetry

# 3. Architecture Principles

## Modular Monolith

AssetVault will use a modular monolith architecture.

The backend will initially run as one Go application with clearly separated internal modules.

We will not introduce microservices or Kubernetes prematurely.

## Database as the Source of Truth

PostgreSQL is the primary source of truth for application data.

Redis is used for caching, transient state, queues, and messaging — not as a replacement for persistent relational data.

## Object Storage

Large files should not pass through the Go API unnecessarily.

The intended upload workflow uses presigned S3-compatible URLs:

1. Browser requests an upload authorization from the API.
2. API validates the request and generates a presigned URL.
3. Browser uploads directly to MinIO.
4. API confirms the upload and records the asset metadata.
5. Background workers process the uploaded file.

## Authentication

The application will use server-side sessions.

- Secure HTTP-only cookies.
- Session expiration and revocation.
- OAuth 2.0 / OpenID Connect for external authentication.
- Authorization through roles and resource-level permissions.

JWT will be studied as an authentication technology but will not be used as the application's primary session model.

## Backend Dependency Flow

Keep responsibilities separated:

- HTTP handlers: HTTP requests and responses.
- Services: application rules and use cases.
- Repositories: persistence operations.
- Database: relational data and integrity constraints.

Dependencies should be passed explicitly through constructors rather than accessed through global variables.

# 4. Repository Structure

Current intended monorepo structure:

```text
assetvault/
├── apps/
│   ├── api/
│   │   ├── cmd/
│   │   │   └── api/
│   │   │       └── main.go
│   │   ├── internal/
│   │   │   ├── auth/
│   │   │   ├── config/
│   │   │   ├── database/
│   │   │   │   ├── generated/
│   │   │   │   ├── queries/
│   │   │   │   └── postgres.go
│   │   │   ├── server/
│   │   │   └── user/
│   │   ├── migrations/
│   │   ├── go.mod
│   │   ├── go.sum
│   │   └── sqlc.yaml
│   └── web/
├── docs/
│   ├── adr/
│   └── journal/
├── infra/
│   └── compose.yaml
├── .env
├── .env.example
├── .gitignore
└── README.md
```

Some directories represent the intended structure and may not have been created yet.

# 5. Backend Engineering Learning Checklist

The learning path is organized into six levels. Topics may be revisited when they become relevant to the implementation.

## Level 01 — Web Fundamentals & Networking

- [ ] HTTP request/response lifecycle
- [ ] HTTP methods and status codes
- [ ] Headers, cookies, and content types
- [ ] DNS resolution
- [ ] TCP/IP fundamentals
- [ ] TLS and HTTPS
- [ ] Sessions and cookies
- [ ] CORS
- [ ] REST API design
- [ ] WebSockets and SSE
- [ ] Reverse proxies and load balancing

## Level 02 — Database Engineering

- [ ] Relational database fundamentals
- [ ] Database modeling and normalization
- [ ] SQL queries and joins
- [ ] Primary keys and foreign keys
- [ ] Unique, check, and not-null constraints
- [ ] Database indexes
- [ ] Query plans and EXPLAIN ANALYZE
- [ ] ACID properties
- [ ] Transactions and isolation levels
- [ ] Locks and concurrency
- [ ] Connection pooling
- [ ] Database migrations
- [ ] Data integrity
- [ ] PostgreSQL performance optimization

## Level 03 — API & Server Architecture

- [ ] Go fundamentals
- [ ] Go interfaces and composition
- [ ] Error handling
- [ ] Goroutines and channels
- [ ] Context and cancellation
- [ ] net/http
- [ ] HTTP handlers and middleware
- [ ] Chi routing
- [ ] Layered architecture
- [ ] Dependency injection
- [ ] Configuration management
- [ ] Request validation
- [ ] Error handling and error mapping
- [ ] Pagination
- [ ] Filtering and sorting
- [ ] File uploads and downloads
- [ ] OpenAPI documentation
- [ ] API versioning

## Level 04 — Authentication & Security

- [ ] Authentication vs authorization
- [ ] Password hashing
- [ ] Server-side sessions
- [ ] Session expiration and revocation
- [ ] Secure cookie configuration
- [ ] JWT structure and verification
- [ ] OAuth 2.0
- [ ] OpenID Connect and PKCE
- [ ] Role-based access control
- [ ] Resource-level authorization
- [ ] Workspace and tenant isolation
- [ ] CSRF, XSS, and SQL injection
- [ ] Rate limiting
- [ ] Security headers
- [ ] Audit logs
- [ ] Secure file uploads

## Level 05 — Advanced Backend Engineering

- [ ] Redis fundamentals
- [ ] Caching strategies
- [ ] Cache invalidation and TTL
- [ ] Background jobs and queues
- [ ] Producers and consumers
- [ ] Acknowledgments and retries
- [ ] Exponential backoff
- [ ] Dead-letter handling
- [ ] Idempotency
- [ ] Event-driven architecture
- [ ] Eventual consistency
- [ ] WebSocket connection management
- [ ] Redis Pub/Sub
- [ ] Distributed locking
- [ ] Go concurrency patterns
- [ ] Mutexes and race conditions
- [ ] Graceful shutdown
- [ ] Backpressure
- [ ] Database performance
- [ ] N+1 query problems
- [ ] Timeouts and circuit breakers
- [ ] Fault tolerance

## Level 06 — Deployment & Infrastructure

- [ ] Linux fundamentals
- [ ] Users, permissions, and processes
- [ ] Signals and process management
- [ ] Bash scripting
- [ ] SSH
- [ ] Networking and firewalls
- [ ] Docker fundamentals
- [ ] Docker Compose
- [ ] Multi-stage builds
- [ ] Non-root containers
- [ ] Reverse proxy configuration
- [ ] DNS and TLS
- [ ] Secrets management
- [ ] GitHub Actions
- [ ] CI/CD pipelines
- [ ] Health checks
- [ ] Backups and recovery
- [ ] Deployment rollback
- [ ] Server resource monitoring
- [ ] Production troubleshooting

# 6. Current Development Progress

## Environment and tooling

| Item                      | Status                                  |
| ------------------------- | --------------------------------------- |
| Go 1.24.2                 | Installed                               |
| Node.js / Next.js tooling | Installed                               |
| Docker Desktop            | Installed                               |
| Git                       | Initialized                             |
| Go module                 | Created                                 |
| Chi                       | Installed                               |
| pgx/v5                    | Dependency added                        |
| Goose                     | Installed                               |
| sqlc                      | Installation instructed; verify locally |
| Next.js frontend scaffold | Created                                 |

## Backend foundation

| Item | Status |
| --- | --- |
| Go API entry point | Implemented |
| Chi router | Implemented |
| Request ID middleware | Implemented |
| Real IP middleware | Implemented |
| Request logger | Implemented |
| Panic recovery | Implemented |
| GET `/health` | Implemented |
| HTTP server wrapper | Implemented |
| Config package | Implemented |
| PostgreSQL connection pool | Implemented |
| Database startup ping | Implemented |
| Graceful HTTP shutdown | Implemented in proposed startup integration; verify locally |
| GET `/ready` | Implemented in proposed router update; verify locally |

## Database foundation

| Item                                | Status               |
| ----------------------------------- | -------------------- |
| Docker PostgreSQL service           | Successfully started |
| Persistent PostgreSQL volume        | Configured           |
| Root `.env` and `.env.example`      | Created              |
| PostgreSQL connection configuration | Implemented          |
| Initial users migration             | Created              |
| User schema improvement migration   | Created              |
| Goose migration execution           | Needs verification   |
| sqlc configuration                  | Created              |
| User SQL queries                    | Created              |
| sqlc generation                     | Needs verification   |
| Generated query signatures          | Needs inspection     |

## User domain

| Item                             | Status                 |
| -------------------------------- | ---------------------- |
| User repository                  | Implementation drafted |
| Argon2id password hashing        | Implementation drafted |
| Password verification            | Implementation drafted |
| User registration service        | Implementation drafted |
| Email normalization              | Implementation drafted |
| Duplicate email handling         | Implementation drafted |
| Registration HTTP handler        | Implementation drafted |
| POST `/api/v1/users`             | Implementation drafted |
| Database registration test       | Not yet verified       |
| Automated unit/integration tests | Not yet implemented    |

**Progress tracking rule:** An implementation marked as drafted is not automatically considered completed. Future agents must verify the actual source files, compile the application, and run the relevant commands before changing its status to complete.

# 7. Current Database Design

## Users

The initial users table:

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

The proposed second migration:

- Adds `gen_random_uuid()` as the default UUID generator.
- Replaces case-sensitive email uniqueness with a unique index on `LOWER(email)`.
- Provides a Goose Down migration.

Target schema:

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL,
    password_hash TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX users_email_lower_unique_idx
    ON users (LOWER(email));
```

This target schema describes the result of applying both migrations, not a replacement migration to run manually.

## Database migration history

```text
00001_create_users.sql
00002_improve_users.sql
```

Migration execution must be checked using Goose before assuming the database matches the target schema.

# 8. Current User Registration Design

Target request:

```http
POST /api/v1/users
Content-Type: application/json
```

Example body:

```json
{
  "email": "developer@example.com",
  "password": "my-secure-development-password"
}
```

Expected successful response:

```http
HTTP/1.1 201 Created
```

```json
{
  "message": "user created successfully"
}
```

Expected error mapping:

| Condition                   | HTTP status               |
| --------------------------- | ------------------------- |
| Invalid JSON or input       | 400 Bad Request           |
| Email already registered    | 409 Conflict              |
| Unexpected internal failure | 500 Internal Server Error |
| Successful registration     | 201 Created               |

The intended workflow:

1. Decode and validate the JSON request.
2. Normalize the email address.
3. Validate the password length.
4. Hash the password using Argon2id.
5. Create the user through the repository.
6. Let PostgreSQL enforce email uniqueness.
7. Translate known errors into appropriate HTTP responses.

Security considerations:

- Never store or return raw passwords.
- Never return password hashes in API responses.
- Use database constraints as the final protection against duplicate data.
- Benchmark Argon2id parameters on deployment hardware.
- Add authentication rate limiting before public deployment.
- Add email verification and session management in later milestones.

# 9. Current Local Development Configuration

The local PostgreSQL setup uses Docker only.

A previous local PostgreSQL installation occupied port 5432 and caused connection confusion. The user removed the local PostgreSQL installation and pgAdmin 4.

The Docker PostgreSQL host mapping was restored to the standard configuration:

```yaml
ports:
  - '5432:5432'
```

The root `.env`:

```env
POSTGRES_PASSWORD=local_dev_password
DATABASE_URL=postgres://assetvault:local_dev_password@localhost:5432/assetvault?sslmode=disable
PORT=8080
```

Compose configuration is explicitly loaded from the repository root:

```powershell
docker compose --env-file ./.env -f ./infra/compose.yaml up -d
```

Useful development commands:

```powershell
# Start PostgreSQL
docker compose --env-file ./.env -f ./infra/compose.yaml up -d

# Inspect containers
docker compose --env-file ./.env -f ./infra/compose.yaml ps

# Inspect PostgreSQL logs
docker compose --env-file ./.env -f ./infra/compose.yaml logs postgres

# Enter PostgreSQL
docker exec -it assetvault-postgres psql -U assetvault -d assetvault

# From apps/api: set database connection
$env:DATABASE_URL="postgres://assetvault:local_dev_password@localhost:5432/assetvault?sslmode=disable"

# Apply migrations
goose -dir migrations postgres "$env:DATABASE_URL" up

# Inspect migration status
goose -dir migrations postgres "$env:DATABASE_URL" status

# Generate SQL code
sqlc generate

# Format Go code
gofmt -w ./cmd ./internal

# Run tests
go test ./...
```

The application does not currently load `.env` automatically. PowerShell environment variables must be set before running `go run`, unless a dotenv loader is introduced later.

Do not delete the persistent PostgreSQL volume as a troubleshooting shortcut. Changing `POSTGRES_PASSWORD` does not automatically change credentials in an already-initialized database.

# 10. Project Roadmap

## Milestone 01 — Foundation

- [x] Initialize monorepo.
- [x] Create Go API module.
- [x] Scaffold Next.js application.
- [x] Set up Chi router and middleware.
- [x] Create Docker Compose PostgreSQL service.
- [x] Create configuration package.
- [x] Implement PostgreSQL connection pool.
- [ ] Verify migrations and sqlc generation.
- [ ] Verify API startup and graceful shutdown.
- [ ] Verify liveness and readiness endpoints.
- [ ] Complete user registration workflow.
- [ ] Add automated tests.
- [ ] Introduce Redis.
- [ ] Establish workspace and user relationships.

## Milestone 02 — Asset Management

- [ ] Integrate MinIO.
- [ ] Configure S3-compatible object storage.
- [ ] Implement presigned upload URLs.
- [ ] Validate file types and file sizes.
- [ ] Create asset metadata model.
- [ ] Implement asset creation and retrieval.
- [ ] Implement collections and tags.
- [ ] Implement downloads.
- [ ] Track storage usage and quotas.

## Milestone 03 — Processing Pipeline

- [ ] Introduce background workers.
- [ ] Integrate Asynq and Redis.
- [ ] Extract file metadata.
- [ ] Generate image thumbnails.
- [ ] Generate 3D previews.
- [ ] Inspect GLB/GLTF structure.
- [ ] Extract meshes, materials, textures, and animations.
- [ ] Track processing status.
- [ ] Implement retries and idempotency.
- [ ] Notify clients when processing finishes.

## Milestone 04 — Asset Discovery

- [ ] Implement full-text search.
- [ ] Implement filtering and sorting.
- [ ] Optimize database queries.
- [ ] Implement pagination.
- [ ] Implement asset versioning.
- [ ] Implement duplicate detection.

## Milestone 05 — Collaboration and Sharing

- [ ] Implement workspace permissions.
- [ ] Implement roles and authorization.
- [ ] Create shareable asset links.
- [ ] Add expiring links.
- [ ] Implement WebSocket notifications.
- [ ] Introduce Redis Pub/Sub where necessary.
- [ ] Add audit logs.

## Milestone 06 — Production Deployment

- [ ] Prepare Docker production builds.
- [ ] Provision Ubuntu VPS.
- [ ] Configure firewall and SSH.
- [ ] Deploy PostgreSQL, Redis, and MinIO.
- [ ] Configure reverse proxy.
- [ ] Configure DNS and TLS.
- [ ] Configure persistent storage.
- [ ] Set up GitHub Actions CI/CD.
- [ ] Implement backups and recovery.
- [ ] Introduce monitoring and logging.
- [ ] Test deployment rollback.
- [ ] Document production operations.

# 11. Engineering Requirements

The project should progressively meet these standards.

## Testing

- Unit tests for application services.
- Repository integration tests against PostgreSQL.
- API integration tests.
- Testcontainers for infrastructure-dependent tests.
- Playwright for frontend workflows.

## Reliability

- Structured logging.
- Graceful shutdown.
- Context propagation and cancellation.
- Request and database timeouts.
- Idempotent background jobs.
- Retry and failure handling.
- Health and readiness checks.

## Observability

- Request IDs.
- Request duration and status logging.
- Application metrics.
- Database performance monitoring.
- Distributed tracing when appropriate.

## Security

- Secure session management.
- Password hashing.
- Input validation.
- Resource-level authorization.
- Rate limiting.
- Secure file handling.
- Secrets management.
- Audit logging.

# 12. Engineering Journal

Use this section to record meaningful implementation progress and engineering decisions.

## 2026-11-22 — Project Initialization

- Selected AssetVault as the official project.
- Established the product vision and six-milestone roadmap.
- Initialized the monorepo.
- Created the Go backend module.
- Added Chi as the HTTP router.
- Scaffolded the Next.js frontend.
- Established the initial backend learning path.

## 2026-11-23 — Configuration and Database Foundation

- Added PostgreSQL through Docker Compose.
- Created environment configuration files.
- Implemented the Go configuration package.
- Added pgx connection pooling.
- Introduced Goose migrations.
- Investigated Docker Compose environment-variable resolution.
- Discovered a local PostgreSQL installation occupying host port 5432.
- Temporarily used host port 6969 to distinguish the Docker database.
- Removed local PostgreSQL and pgAdmin 4.
- Restored Docker PostgreSQL to host port 5432.

## 2026-11-24 — Database Engineering and User Domain

- Improved the users schema with UUID generation.
- Planned case-insensitive email uniqueness.
- Introduced sqlc for type-safe SQL generation.
- Created user SQL queries.
- Designed a user repository.
- Introduced Argon2id password hashing.
- Designed the user registration service and HTTP handler.
- Defined the initial `POST /api/v1/users` workflow.

**Verification still required:** Confirm Goose migration status, inspect generated sqlc method signatures, compile the repository and service code, and run the registration workflow against PostgreSQL.

# 13. Architecture Decision Records

Record significant decisions in `docs/adr/`.

Suggested format:

```markdown
# ADR-001: Decision title

## Status

Accepted

## Context

What problem are we solving?

## Decision

What did we choose?

## Consequences

What trade-offs or future implications does this create?
```

Important decisions to document as the project evolves:

- Modular monolith instead of microservices.
- PostgreSQL as the source of truth.
- Server-side sessions instead of JWT-based application sessions.
- Direct browser-to-object-storage uploads.
- sqlc for database query generation.
- Redis for transient state, caching, and messaging.
- Background processing through Asynq.

# 14. Instructions for Future AI Agents

This README is the primary project and learning-progress reference.

When continuing the project:

1. Read this README before making implementation decisions.
2. Preserve the established technology stack and architecture.
3. Inspect the actual repository files before assuming that proposed code was implemented.
4. Verify migrations, generated code, and application behavior rather than trusting progress labels alone.
5. Update this README when meaningful milestones are completed.
6. Maintain the engineering journal with dated entries.
7. Record important architectural decisions as ADRs.
8. Do not introduce unnecessary technologies, abstractions, or microservices.
9. Prefer simple, readable, production-conscious Go code.
10. Explain why an architectural decision is being made, not just what code to write.

## Teaching preferences

The user defines three teaching paces:

- **Sprout:** Baby steps, explaining each new concept and implementation decision.
- **Sapling:** Step-by-step implementation with less explanation.
- **Tree:** Larger implementation steps with execution instructions and minimal explanations.

The current preferred pace is **Sprout**.

Teaching should be concise but meaningful. Avoid explaining the same concept repeatedly or making the material unnecessarily slow.

Do not assign unsolicited exercises, quizzes, or homework. Focus on implementing the actual AssetVault product and explaining concepts when they become relevant.

The user prefers continuing in small, coherent milestones rather than receiving an entire application implementation at once.

## Immediate continuation task

The next agent should continue from **Session 03 — Database Engineering & User Domain**.

Before adding new features:

1. Inspect the current Go source files and `go.mod`.
2. Verify PostgreSQL is running on `localhost:5432`.
3. Run Goose migration status and apply any missing migrations.
4. Verify `sqlc generate` succeeds.
5. Inspect generated query signatures, especially the return type of `CreateUser`. Do not assume it returns `db.User`; sqlc may generate a distinct `CreateUserRow` type.
6. Fix any compile errors in the repository, service, password hashing, and HTTP handler.
7. Run `gofmt` and `go test ./...`.
8. Start the API and test `GET /health`, `GET /ready`, and `POST /api/v1/users`.
9. Verify duplicate-email handling and the stored Argon2id hash.
10. Add automated tests before proceeding to session-based authentication.

Do not mark these tasks complete until they have actually been verified.

---

**AssetVault — Build something useful. Understand everything underneath it.**
