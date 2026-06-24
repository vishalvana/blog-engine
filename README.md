# Blog Engine/CMS

A simple blog engine built with Go while learning the language.

## Features

- Create, read, update, delete blog posts
- Add comments to posts
- JSON file storage
- Thread-safe operations with mutex

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Running the Project

```bash
go run main.go
```

This will create a sample post and save it to `posts.json`.

## Project Structure

- `main.go` - Entry point and basic demo
- `models.go` - Data structures (Post, Comment)
- `storage.go` - File storage operations

## Learning Phases

- [x] Phase 1: Go Fundamentals & Project Setup
- [ ] Phase 2: Web Server with REST API
- [ ] Phase 3: Database Integration
- [ ] Phase 4: Web Interface
