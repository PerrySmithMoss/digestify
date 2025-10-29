# 🎧 Digestify – AI Audio/Video Summariser

Digestify is a full-stack application that allows users to **upload or link to audio/video content** (YouTube, Instagram, Twitter, etc.) and automatically generates a **TL;DR summary** using AI.

It extracts audio, transcribes it, and summarises the content into key points and a concise summary.

---

## 🚀 Features

- 🎥 Upload or link to audio/video content
- 🔊 Auto extract audio & transcribe using Whisper / Deepgram
- 🧠 Summarise transcripts using GPT-4 / Gemini API
- 📜 View full transcript + TL;DR summary
- 🗃️ Local PostgreSQL + Redis for persistence and caching
- 🐳 Fully Dockerized (frontend + backend)

---

## 🏗️ Architecture Overview

Client (Next.js) <--> Server (Go API) <--> DB (PostgreSQL) --> Cache (Redis)

- **Client:** TypeScript + Next.js frontend in `client/`
- **Server:** Go backend API in `server/`
- **Media Handling:** Downloads YouTube videos to `/tmp`, transcribes, summarises, and cleans up temp files
- **AI Services:** Whisper / Deepgram for transcription, GPT-4 / Gemini for summarisation

---

## 📦 Getting Started

### Prerequisites

- Docker & Docker Compose
- Go 1.21+
- Node.js 20+
- PostgreSQL & Redis (if not using Docker)

### Run with Docker

```bash
docker-compose up --build
```

This will start:

- client: Web frontend
- server: Go backend
- postgres: Database
- redis: Cache

### Run Locally (Server)

```bash
cd server
go run ./cmd/server
```

### Run Locally (Client)

```bash
cd client
npm install
npm run dev
```

---

## 📝 Usage

1. Upload or provide a URL to a video/audio.
2. The backend downloads the media (if a URL), transcribes it, and generates a summary.
3. View the transcript and TL;DR summary on the frontend.

---

## 📁 Directory Structure

- client/ # Frontend (Next.js)
- server/ # Backend API (Go)

## ⚡ Future Improvements

- Upload media to S3 / Cloudinary for cloud processing
- Real-time progress updates via WebSockets
- Multi-language transcription & summarisation
- Support for longer videos using chunking & streaming
