# Test Agent 🤖

> AI-Powered Testing Agent with Feishu Integration and Direct Automation Tools

## Overview

Test Agent is an intelligent testing automation system built with Go (backend) and React (frontend). It supports Feishu IM integration, direct automation tools (Playwright, Appium for iOS, ADB for Android), and provides a streamlined testing workflow: requirements analysis → feature traversal → test planning → case generation → execution → reporting.

## Features

### Core Capabilities
- **Feishu IM Integration**: Feishu channel support
- **Direct Automation Tools**:
  - Web automation via Playwright
  - iOS automation via Appium/WDA (Go)
  - Android automation via ADB (Go)
- **Smart Testing Engine**: AI-powered requirements analysis and test case generation
- **Loop Workflow**: Iterative workflow with max depth control and stop conditions

### Testing Features
- **Requirements Analyzer**: Parse and extract testing objectives from user input
- **Feature Explorer**: BFS-based DOM traversal to discover functional points
- **Test Planner**: Analyze features and generate test strategies
- **Test Generator**: Generate Go test cases
- **Test Executor**: Execute tests with screenshots and logs
- **Reporter**: Generate JSON/Markdown test reports

## Project Structure

```
OpenPanda/
├── backend/                    # Go backend
│   ├── cmd/                   # Entry points
│   │   ├── main.go           # Main entry
│   │   └── gateway/          # WebSocket gateway
│   ├── internal/             # Internal packages
│   │   ├── agent/           # Agent runtime, tools
│   │   │   ├── tools/     # Automation tools
│   │   │   │   ├── android/   # ADB tool
│   │   │   │   ├── ios/       # Appium tool
│   │   │   │   └── browser/   # Playwright tool
│   │   │   └── ...
│   │   ├── channel/         # IM channel adapters
│   │   │   └── feishu/     # Feishu adapter
│   │   ├── config/          # Configuration management
│   │   ├── gateway/         # WebSocket server
│   │   ├── logger/          # Logging system
│   │   ├── storage/         # SQLite & object storage
│   │   └── testing/         # Testing engine
│   │       ├── analyzer/    # Requirements analyzer
│   │       ├── executor/    # Test executor
│   │       ├── explorer/    # Feature explorer
│   │       ├── generator/   # Test case generator
│   │       ├── planner/     # Test planner
│   │       └── reporter/    # Report generation
│   └── pkg/                  # Public packages
│
├── frontend/                  # React frontend
│   ├── src/
│   │   ├── api/            # WebSocket client
│   │   ├── components/     # UI components
│   │   │   ├── Chat/        # Chat interface
│   │   │   ├── Layout/      # App layout
│   │   │   └── Report/      # Test reports
│   │   ├── stores/         # Zustand stores
│   │   ├── App.tsx
│   │   └── main.tsx
│   └── package.json
│
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.25+
- Node.js 18+
- npm or yarn

### Backend Setup

```bash
cd backend

# Install dependencies
go mod tidy

# Build
go build ./...

# Run
go run cmd/main.go
```

### Frontend Setup

```bash
cd frontend

# Install dependencies
npm install

# Development
npm run dev

# Build
npm run build
```

## Configuration

### Backend Configuration

Create `config.yaml`:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

database:
  path: "data.db"

log:
  level: "info"
  file: "app.log"
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_PATH` | SQLite path | `./data.db` |
| `LOG_LEVEL` | Logging level | `info` |

## Usage

### Start Backend

```bash
cd backend
go run cmd/main.go
```

### Start Frontend

```bash
cd frontend
npm run dev
```

### Connect via Feishu

1. Create a Feishu bot
2. Configure bot token
3. Start chatting with bot

## Architecture

### Flow Diagram

```
User (Feishu) → Channel → Gateway → Agent Runtime
                                     ↓
                             ┌─────────┴────────┐
                             ↓                 ↓
                       Requirements      Testing Engine
                             ↓                 ↓
                       Analyzer → Planner → Generator → Executor → Reporter
```

### Key Components

| Component | Description |
|-----------|-------------|
| Gateway | WebSocket server for real-time communication |
| Channel | Feishu IM adapter |
| Agent | LLM-powered agent with tool execution |
| Testing Engine | Core testing logic (analyze, plan, generate, execute, report) |
| Automation Tools | Platform-specific tools (Playwright, Appium, ADB) |

## API

### WebSocket Messages

```json
// Client → Server
{
  "type": "message",
  "content": "Test login flow",
  "channel": "feishu"
}

// Server → Client
{
  "type": "message",
  "content": "Analyzing requirements...",
  "session_id": "abc123"
}
```

## Development

### Running Tests

```bash
# Backend
cd backend
go test ./...

# Frontend
cd frontend
npm run test
```

### Building for Release

```bash
# Backend
go build ./...

# Frontend
npm run build
```

## License

MIT License - See LICENSE file for details

## Contributing

Contributions are welcome! Please read our contributing guidelines before submitting PRs.

---

**Built with** ❤️ using Go + React + Playwright
