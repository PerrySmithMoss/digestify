# 🖥️ Digestify Server – Go API

This Go API is the backend for Digestify. It handles:

- Media download, transcription, and summarisation
- Storing summaries, transcripts, and user data
- Progress reporting to frontend clients

The backend follows a **modular, domain-driven structure**, making it easy to scale and maintain.

---

## 🛠️ Features

- YouTube / direct file download
- Audio transcription using Deepgram / Whisper
- Summary generation via GPT-4 / Gemini
- Job queue & worker system for background processing
- PostgreSQL + Redis support
- Temp file handling and cleanup

---

## 🐇 Worker & Background Jobs

- Transcription and summarisation run asynchronously in workers.
- Temporary files are created in job-specific `/tmp` directories and fully cleaned after job completion.

---

## 🛠️ Migrator CLI

The Migrator CLI manages database schema migrations. It uses [Goose](https://github.com/pressly/goose) for versioning.

### Build

```bash
cd server
go build -o bin/migrate ./cmd/migrate
```

## 🛠️ Migrator CLI

The Migrator CLI is a command-line tool used to manage database schema migrations for the project. It uses [Goose](https://github.com/pressly/goose) as the migration engine and supports common actions such as applying, rolling back, resetting, and checking migration status.

### 🧱 Building the Migrator CLI

To compile the migrator tool into a standalone binary:

```bash
go build -o bin/migrate ./cmd/migrate
```

This will produce an executable binary at `./bin/migrate`.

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

# Run all migrations
go run ./cmd/migrate --action up

# Roll back the last migration
go run ./cmd/migrate --action down

# Reset the database (down + up)
Reset the database (down + up)
go run ./cmd/migrate --action reset

# Check current migration status
Check current migration status
go run ./cmd/migrate --action status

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

---

### 📌 Notes

- Uses temp folders per job to prevent collisions
- Cleans up all temporary files after job completion
- Retries media inspection and transcription in case of transient failures
- The migrator loads environment variables from .env using [godotenv](https://github.com/joho/godotenv)
- Database connection config is pulled from the project's config package
- The CLI includes a locking mechanism to prevent concurrent migrations

---

## Improvements & Feature Roadmap

This document lists planned improvements and features for the API, organized by priority, complexity, impact, and estimated time.

---

### 🔹 1. High Priority (Reliability & Accuracy)

| Feature                                    | Description                                                                                          | Complexity | Impact | Time     |
| ------------------------------------------ | ---------------------------------------------------------------------------------------------------- | ---------- | ------ | -------- |
| Proper error handling & retries in workers | Retry transient errors from Deepgram/Gemini; move permanent failures to a Dead Letter Queue (DLQ)    | Medium     | High   | 1–2 days |
| Structured logging & progress reporting    | Use structured logs (JSON, timestamps, job IDs); improve `PublishProgress()` for fine-grained stages | Low        | High   | <1 day   |
| Version pinning for yt-dlp / ffmpeg        | Ensure reproducible downloads; prevents empty file errors                                            | Low        | High   | <0.5 day |
| Cache transcripts for repeated URLs        | Use Redis or S3 with hash of media URL; avoids unnecessary Deepgram/Gemini calls                     | Medium     | High   | 1–2 days |

---

### ⚡ 2. Medium Priority (Performance / Cost Efficiency)

| Feature                                   | Description                                                                                              | Complexity | Impact      | Time     |
| ----------------------------------------- | -------------------------------------------------------------------------------------------------------- | ---------- | ----------- | -------- |
| Preprocessing worker separation           | Separate download & inspect from transcribe & summarise to avoid blocking                                | Medium     | Medium-High | 2–3 days |
| ffmpeg normalization / re-encoding        | Convert media to a standard format (mono WAV @ 16kHz) for better Deepgram accuracy and reduced file size | Medium     | Medium-High | 1–2 days |
| Use FromFile with temp /tmp files (local) | Keeps uploads cheap & fast; future-proof for S3/Cloudinary swap                                          | Low        | Medium      | <1 day   |
| Limit job concurrency / prefetch          | Prevent Deepgram API rate limits or worker overload                                                      | Medium     | Medium      | <1 day   |

---

### 💡 3. Longer-term / Optional Features (UX & Product Enhancement)

| Feature                                      | Description                                              | Complexity  | Impact | Time     |
| -------------------------------------------- | -------------------------------------------------------- | ----------- | ------ | -------- |
| Summarisation caching                        | Cache Gemini summaries for identical transcripts         | Medium      | Medium | 1–2 days |
| Granular real-time progress & estimated ETA  | Use SSE or WebSocket to push job stages to users         | Medium      | Medium | 2–3 days |
| Speaker diarization & multi-language support | Deepgram supports both; improves transcript usability    | Medium-High | Medium | 3–5 days |
| Human-friendly summarisation modes / tones   | “Academic”, “Bullet points”, “Casual”                    | Medium      | Medium | 2–3 days |
| Upload media to cloud (S3/Cloudinary)        | Safer for long-term storage; enables URL-based `FromURL` | Medium      | Medium | 2–3 days |

---

### 🌐 4. Advanced / Future Enhancements (Cutting-edge / Big Wins)

| Feature                                 | Description                                                          | Complexity | Impact | Time      |
| --------------------------------------- | -------------------------------------------------------------------- | ---------- | ------ | --------- |
| Hybrid summary model with vector search | Store embeddings in pgvector/Pinecone; allow “Ask the video” queries | High       | High   | 1–2 weeks |
| Live transcription (WebSocket)          | For Twitch/YT Live streams                                           | High       | High   | 1–2 weeks |
| Monitoring / observability              | Prometheus metrics, job durations, failure rates                     | Medium     | Medium | 1–2 days  |
| Data privacy / encryption               | Encrypt stored transcripts/summaries                                 | Medium     | Medium | 2–3 days  |

### 🔥 Final Recommended Priority Order

1. Cleanup temp files & ensure reliability
2. Error handling + retry + DLQ
3. Structured logging + progress reporting
4. Pin yt-dlp / ffmpeg versions
5. Transcript caching (Redis / S3)
6. Preprocessing worker separation
7. ffmpeg normalization
8. Use FromFile with /tmp
9. Limit job concurrency / prefetch
10. Summarisation caching
11. Granular real-time progress / ETA
12. Speaker diarization & multi-language support
13. Human-friendly summarisation modes
14. Upload media to cloud (S3/Cloudinary)
15. Hybrid summary + vector search (Ask the video)
16. Live transcription (WebSocket)
17. Monitoring / observability
18. Data privacy / encryption

---
