# 🎧 Digestify – Audio/Video Summarizer

Digestify is a full-stack application that allows users to upload or link to audio/video content (YouTube, Instagram, Twitter, etc.), and automatically generates a summarized TL;DR using AI.

## 🚀 Features

- 🎥 Upload or link to audio/video
- 🔊 Auto extract & transcribe with Whisper
- 🧠 Summarize content using GPT-4
- 📜 View transcript + TL;DR summary
- 🗃️ Local PostgreSQL and Redis setup
- 🐳 Fully Dockerized (client + server)

---

## Frontend

TypeScript Next.js frontend found inside `client/` directory.

---

## Backend

Go backend API found inside `server/` directory.

This Go API project follows a **modular, domain-driven layout** designed for scalability, maintainability, and separation of concerns. It adheres to best practices inspired by large Go teams (e.g., Uber, Monzo, Go Cloud) and is suitable for monoliths or evolving microservices.

## Design Justifications

### 1. `cmd/api/main.go`

> **Reason:** Follows Go’s convention for applications with multiple entry points. Each `cmd/<appname>` directory contains a `main.go` for that binary.

---

### 2. `internal/`

> **Reason:** Everything here is internal to the project and not importable from other modules (enforced by Go's visibility rules).

- Encourages **encapsulation**
- Prevents accidental import leaks

---

### 3. `internal/api/`

> **Purpose:** Wires up your HTTP server — acts as the application layer.

- `routes.go`: Central route composition
- `server.go`: Starts and configures the HTTP server
- `application.go`: Dependency injection (e.g., DB, config, logger)
- `middleware/`: Reusable HTTP middleware (auth, logging, CORS, etc.)

---

### 4. Domain Folders (`/summary`, `/health`, etc.)

> **Reason:** Separation of concerns by domain. Each domain owns its business logic, data models, transport layer, and service interfaces.

A domain typically includes:

- `model.go`: Domain types and structs
- `repository.go`: Interfaces and DB interaction
- `service.go`: Core business logic
- `transport/http`: HTTP handler & routes (can add gRPC, CLI, etc.)

---

### 5. `store/`

> **Reason:** Central persistence logic (DB abstractions, transactions, shared queries).

- Keeps domain code free from direct database coupling
- Encourages reuse and separation from business logic

---

### 6. `config/` and `env/`

> **Reason:** Isolate config and environment logic from core app concerns.

- Easier to test
- Easier to replace with external config providers

---

## 🧩 Extensibility

This structure makes it easy to:

- Add new transports (e.g., gRPC): `transport/grpc/`
- Add new domains: just create a new folder like `summary/`
- Split into microservices: each domain is loosely coupled
- Add testing per domain: each unit is isolated

---

## 📈 Inspired By

- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [Go Clean Architecture](https://github.com/bxcodec/go-clean-arch)
- Domain-Driven Design principles
- Real-world Go services at companies like Uber, Segment, Monzo

---

## 👌 Summary

✅ Clear separation between HTTP, domain, persistence, and configuration  
✅ Testable and modular  
✅ Follows idiomatic Go and team-scale best practices  
✅ Easy to extend with minimal friction

---

> If you’re onboarding new engineers or planning to grow your team, this structure will scale well and remain easy to reason about.

---

# Database Schema

## Overview

This PostgreSQL schema is designed for **Digestify**, an AI-powered content summarization platform that transforms videos and audio into quick, clear summaries. The schema supports multiple content sources (YouTube, uploads, URLs), various summary types, and scales efficiently for a SaaS application.

## Core Design Principles

### 1. **Content Deduplication & Efficiency**

The schema is built around the principle that **public content should be processed once and shared**. A YouTube video has one canonical summary regardless of who requested it, leading to:

- 🚀 **Faster response times** (instant results for previously processed content)
- 💰 **Lower infrastructure costs** (no duplicate processing)
- 🎯 **Better user experience** (immediate summaries for popular content)

### 2. **Scalability First**

- **UUID primary keys** for distributed scaling and avoiding ID collisions
- **Comprehensive indexing** strategy for query performance
- **Full-text search** capabilities with PostgreSQL's GIN indexes
- **Future-ready** for partitioning by date or user

### 3. **Flexible Processing Pipeline**

The `processing_jobs` table enables complex, multi-stage workflows:

- Track transcription, summarization, and other processing steps independently
- Support retry logic and detailed error handling
- Monitor performance metrics per job type
- Scale processing workers horizontally

## Schema Architecture

### Core Entities

```mermaid
graph TB
    A[Users] --> B[Content Items]
    B --> C[Transcriptions]
    B --> D[Summaries]
    B --> E[Processing Jobs]
    A --> F[Content Requests]
    A --> G[User Summary Interactions]
    D --> G
    B --> H[Content Tags]
    I[Tags] --> H
```

### Users Table

**Purpose**: Authentication, subscription management, and usage tracking

**Key Features**:

- Subscription tiers with usage quotas
- Monthly usage tracking with automatic reset
- Email verification and account status management

**Design Decisions**:

- `usage_quota_monthly` allows flexible billing models
- `quota_reset_date` enables prorated billing periods
- Soft user deletion preserves data integrity

### Content Items Table

**Purpose**: Central registry of all media content (videos/audio)

**Key Features**:

- **Content deduplication** via `content_hash` (SHA-256 of URL/file)
- **Public/private access control** with `is_public` flag
- **Multi-source support** (YouTube, uploads, URLs, API)
- **Nullable user_id** for shared public content

**Design Decisions**:

```sql
user_id UUID REFERENCES users(id) ON DELETE SET NULL
```

- `SET NULL` preserves public content when users delete accounts
- `content_hash` prevents duplicate processing of same URLs
- `is_public` enables different privacy models for different content sources

### Processing Jobs Table

**Purpose**: Detailed workflow tracking for complex processing pipelines

**Why This Approach**:
Traditional approaches embed processing status in the main content table, but this creates limitations:

- ❌ Can't track multiple simultaneous jobs (transcription + summarization)
- ❌ Poor error handling and retry logic
- ❌ No performance metrics per job type
- ❌ Difficult to scale processing workers

**Our Solution**:

```sql
CREATE TABLE processing_jobs (
    job_type VARCHAR(50) NOT NULL, -- 'transcription', 'summarization'
    status processing_status DEFAULT 'pending',
    retry_count INTEGER DEFAULT 0,
    processing_duration_ms INTEGER
);
```

**Benefits**:

- ✅ Track multiple jobs per content item
- ✅ Rich error handling with retry logic
- ✅ Performance monitoring per job type
- ✅ Easy horizontal scaling of workers

### Summaries Table (Content-Centric Design)

**Purpose**: Store generated summaries that can be shared across users

**Critical Design Decision**: **No user_id in summaries table**

**Why**: A YouTube video should have one canonical summary, not one per user.

```sql
-- Prevents duplicate summaries for same content+type
UNIQUE(content_item_id, summary_type, custom_prompt)
```

**User-specific data** (ratings, favorites) is stored separately in `user_summary_interactions`.

### User Summary Interactions Table

**Purpose**: Track user-specific interactions with summaries

**Design Rationale**:

- Separates shared content from personal preferences
- Enables features like favorites, ratings, and sharing
- Maintains user privacy while allowing content sharing

### Content Requests Table

**Purpose**: Track who requested what for analytics and billing

**Key Features**:

- **Billing accuracy**: Charge for requests, not processing
- **Cache hit tracking**: Different pricing for instant vs. processed results
- **Analytics**: Understand usage patterns and popular content

## Advanced Features

### Tag System (Normalized)

**Why normalized vs. array**:

```sql
-- ❌ Array approach (original design)
tags TEXT[]

-- ✅ Normalized approach (current design)
CREATE TABLE tags (name VARCHAR(100) UNIQUE)
CREATE TABLE content_tags (content_item_id, tag_id, PRIMARY KEY(...))
```

**Benefits of normalization**:

- More efficient storage and querying
- Enable tag analytics ("most popular tags")
- Support tag management features
- Better performance for tag-based searches

### Collections System

**Purpose**: User organization and content management

**Features**:

- Folder-like organization for user content
- Default collections created automatically
- Many-to-many relationship supports content in multiple collections

### Usage Tracking & Analytics

**Multi-layered approach**:

1. **Real-time quotas** in users table
2. **Detailed logs** in usage_logs table
3. **Request tracking** in content_requests table

**Enables**:

- Accurate billing and quota enforcement
- Performance monitoring and optimization
- User behavior analytics
- Cost analysis per feature

## Performance Optimizations

### Indexing Strategy

```sql
-- Content deduplication
CREATE INDEX idx_content_items_hash ON content_items(content_hash);

-- Fast user lookups
CREATE INDEX idx_content_items_user ON content_items(user_id);

-- Full-text search
CREATE INDEX idx_content_items_text_search ON content_items
USING gin(to_tsvector('english', title || ' ' || COALESCE(description, '')));

-- Processing job queries
CREATE INDEX idx_processing_jobs_status ON processing_jobs(status, job_type);
```

### Query Patterns Optimized

- **User dashboard**: Fast retrieval of user's content and summaries
- **Content discovery**: Full-text search across titles, descriptions, and summaries
- **Processing queues**: Efficient job queue management
- **Analytics queries**: Usage patterns and system performance

### Automatic Maintenance

```sql
-- Auto-update timestamps
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users;

-- Monthly quota reset
CREATE FUNCTION reset_monthly_usage();
```

## Business Model Support

### Subscription Tiers

```sql
subscription_tier VARCHAR(20) DEFAULT 'free'
CHECK (subscription_tier IN ('free', 'premium', 'enterprise'))
```

### Usage-Based Billing

- Track requests vs. actual processing costs
- Different pricing for cache hits vs. new processing
- Detailed usage analytics for cost optimization

### API Access

- API key management with permissions
- Rate limiting and usage tracking
- Webhook support for integrations

## Security Considerations

### Data Privacy

- **Private uploads**: Full user control and isolation
- **Public content**: Shared summaries, private user interactions
- **Soft deletion**: Preserve data integrity while respecting user privacy

### Access Control

- Content-level privacy with `is_public` flag
- User-owned collections and interactions
- API key permissions management

## Scalability Considerations

### Horizontal Scaling

- **UUID primary keys** avoid coordination across shards
- **Content deduplication** reduces processing load
- **Job queue architecture** enables independent worker scaling

### Caching Strategy

- **Application-level**: Cache popular summaries in Redis
- **Database-level**: PostgreSQL query result caching
- **CDN**: Cache static content and thumbnails

### Future Partitioning

The schema is designed for easy partitioning:

- **By date**: `content_items` and `usage_logs` by `created_at`
- **By user**: User-specific tables can be sharded
- **By content type**: Separate video and audio processing

## Migration and Evolution

### Version Management

- All processing includes `model_version` tracking
- Easy to reprocess content with new AI models
- A/B testing support for different summary types

### Schema Evolution

- Extensible JSONB fields for metadata
- Enum types for easy value set updates
- Nullable columns for backward compatibility

## Monitoring and Observability

### Built-in Analytics

```sql
-- User analytics view
CREATE VIEW user_analytics AS
SELECT
    u.id,
    COUNT(ci.id) as total_content_items,
    COUNT(s.id) as total_summaries,
    AVG(usi.user_rating) as avg_rating,
    u.usage_current_month
FROM users u
LEFT JOIN content_items ci ON u.id = ci.user_id
LEFT JOIN summaries s ON ci.id = s.content_item_id
LEFT JOIN user_summary_interactions usi ON s.id = usi.summary_id
GROUP BY u.id;
```

### Performance Monitoring

- Processing job duration tracking
- Cache hit rate monitoring
- User behavior analytics
- System resource utilization

## Conclusion

This schema balances several competing concerns:

- **Efficiency** through content deduplication
- **Privacy** through proper access controls
- **Scalability** through modern database design patterns
- **Flexibility** through extensible architecture
- **Business viability** through comprehensive usage tracking

The design enables Digestify to start as an MVP while scaling to enterprise-level usage without major architectural changes.

---

## 🛠️ Migrator CLI

The Migrator CLI is a command-line tool used to manage database schema migrations for the project. It uses [Goose](https://github.com/pressly/goose) as the migration engine and supports common actions such as applying, rolling back, resetting, and checking migration status.

### 🧱 Building the Migrator CLI

To compile the migrator tool into a standalone binary:

```bash
go build -o bin/migrate ./cmd/migrate
```

This will produce an executable binary at `./bin/migrate`.

> 💡 Tip: Add bin/ to your .gitignore if you don’t want to commit compiled binaries.

For cross-compiling (e.g. building for Linux on macOS):

```bash
GOOS=linux GOARCH=amd64 go build -o bin/migrate ./cmd/migrate
```

### 📦 Usage

Run the migrator with:

```bash
go run ./cmd/migrate --action <action> [--version <version> | --name <name>]
```

### ⚙️ Available Actions

| Action   | Description                                                      |
| -------- | ---------------------------------------------------------------- |
| `create` | Create a new migration file (requires `--name`).                 |
| `up`     | Apply all pending migrations.                                    |
| `down`   | Roll back the most recent migration.                             |
| `reset`  | Roll back all migrations, then reapply all of them.              |
| `status` | Print the current migration status.                              |
| `to`     | Migrate up or down to a specific version (requires `--version`). |

### 🧪 Example Commands

```bash
# Create a migration
go run ./cmd/migrate --action create --name create_users_table
```

```bash
# Run all migrations
go run ./cmd/migrate --action up
```

```bash
# Roll back the last migration
go run ./cmd/migrate --action down
```

```bash
# Reset the database (down + up)
Reset the database (down + up)
go run ./cmd/migrate --action reset
```

```bash
# Check current migration status
Check current migration status
go run ./cmd/migrate --action status
```

```bash
# Migrate to a specific version
Migrate to a specific version
go run ./cmd/migrate --action to --version <20250727120000>
```

### 📁 Migration Files

Migration files are stored in the `./migrations` directory and follow the naming convention:

```pgsql
<timestamp>_<name>.sql
```

You can generate new migrations using the migrate CLI:

```bash
go run ./cmd/migrate --action create --name new_migration --type <sql|go>
```

### 📌 Notes

- The migrator loads environment variables from .env using [godotenv](https://github.com/joho/godotenv)
- Database connection config is pulled from the project's config package
- The CLI includes a locking mechanism to prevent concurrent migrations
