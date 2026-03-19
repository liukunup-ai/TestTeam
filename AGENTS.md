# PROJECT KNOWLEDGE BASE

**Generated:** 2026-03-19
**Commit:** 93f6fed
**Branch:** master

## OVERVIEW
Test Agent - AI-powered testing automation with Go backend and React frontend. Supports multi-channel IM integration (Telegram, Discord, WhatsApp), MCP tools for Web/iOS/Android automation, complete testing workflow: requirements analysis → test planning → case generation → execution → reporting.

## STRUCTURE
```
OpenPanda/
├── backend/                    # Go backend (WebSocket gateway, agent runtime, testing engine)
│   ├── cmd/                   # Entry points (main.go, gateway/)
│   ├── internal/                # Internal packages
│   │   ├── agent/            # Agent runtime, tools, skills
│   │   ├── channel/          # IM channel integrations
│   │   ├── gateway/          # WebSocket server
│   │   ├── mcp/              # MCP protocol & tools (browser/iOS/Android)
│   │   ├── testing/           # Testing engine (10 submodules)
│   │   └── ...
│   ├── go.mod
│   └── Dockerfile
├── frontend/                   # React frontend (Vite + TypeScript)
│   ├── src/
│   │   ├── components/       # UI components (Chat, Layout, MindMap, Report, TestCase)
│   │   ├── pages/            # Route pages
│   │   ├── mobile/            # Mobile-specific pages & components
│   │   ├── stores/            # Zustand state management
│   │   ├── api/               # WebSocket client
│   │   └── main.tsx           # Entry point
│   ├── package.json
│   └── Dockerfile
└── README.md
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Main entry (backend) | backend/cmd/main.go | Primary Go app entrypoint |
| Gateway entry | backend/cmd/gateway/main.go | WebSocket gateway service |
| React entry | frontend/src/main.tsx | Vite/React bootstrap |
| Agent runtime | backend/internal/agent/ | LLM agent + tools + skills system |
| Testing engine | backend/internal/testing/ | analyzer, planner, generator, executor, reporter |
| MCP tools | backend/internal/mcp/ | Playwright (browser), XCRun (iOS), ADB (Android) |
| IM channels | backend/internal/channel/ | Telegram, Discord, WhatsApp adapters |
| Frontend components | frontend/src/components/ | Chat, Layout, MindMap, Report, TestCase |

## CONVENTIONS

### Go Backend
- **Module layout**: Standard Go layout with cmd/ for binaries, internal/ for private packages, pkg/ for public types
- **Testing**: Uses table-driven tests, test file naming: `*_test.go`
- **Logging**: zap logger with structured logging
- **Config**: YAML-based (config.yaml) + environment variable overrides
- **Concurrency**: Uses goroutines and channels for WebSocket handling

### React Frontend
- **TypeScript**: Strict mode enabled, composite project (tsconfig.app.json + tsconfig.node.json)
- **State management**: Zustand stores (frontend/src/stores/)
- **Routing**: react-router-dom v7 (NOTE: Future version, verify compatibility)
- **Testing**: Playwright E2E tests (*.spec.ts) in frontend/tests/
- **Styling**: Tailwind CSS v4.2.1 with PostCSS
- **Linting**: ESLint with TypeScript + React plugins (eslint.config.js)

### CI/CD
- **GitHub Actions**: Multi-stage pipeline (.github/workflows/ci.yml)
  - Backend: Go 1.25, golangci-lint, coverage threshold 60%
  - Frontend: Node 20, ESLint, Vitest, Playwright E2E, coverage threshold 70%
  - Build: Docker multi-stage builds with health checks
- **Coverage gates**: Must meet backend 60% / frontend 70% before merging

## ANTI-PATTERNS (THIS PROJECT)
- **TODO comments**: Found in backend/internal/gateway/ (4 TODOs for request/event handling) - should be implemented or filed as issues
- **Coverage script at root**: frontend/coverage/sorter.js should be in tools/scripts or ignored
- **Docker health checks**: Both Dockerfiles use wget for health probes, but wget not installed in Alpine runtime - may fail
- **React 19 / Router 7**: frontend/package.json uses React ^19.2.0 and react-router-dom ^7.13.1 (unreleased/preview versions)
- **Electron scripts**: Frontend has build:win/mac/linux scripts for Electron packaging, but frontend served via nginx in Dockerfile - clarify if needed

## COMMANDS
```bash
# Backend
cd backend
make build              # Build binaries
make test               # Run all tests
make test-coverage      # Run with coverage
make lint               # Run golangci-lint
make run                 # Run main service

# Frontend
cd frontend
npm run dev             # Development server (Vite)
npm run build           # Production build
npm run test            # Vitest unit tests
npm run test:e2e        # Playwright E2E tests
npm run lint            # ESLint

# Docker
docker-compose up        # Start all services (if docker-compose.yml exists)
```

## NOTES
- **Monorepo structure**: Backend and frontend are separate, but managed in single repo with shared CI
- **WebSocket communication**: Gateway provides real-time connection between frontend channels and agent runtime
- **Testing workflow**: Loop-based with max depth control and stop conditions
- **MCP protocol**: Central abstraction for platform-specific automation tools
- **No docker-compose.yml**: Found at root but docker-compose.yml not present - add if local dev orchestration needed
- **go.mod location**: Backend has go.mod, module is github.com/test-agent/backend
