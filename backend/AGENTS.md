# BACKEND

**Domain:** Go backend services, WebSocket gateway, agent runtime, testing engine

## STRUCTURE
```
backend/
├── cmd/                   # Entry points (main.go, gateway/)
├── internal/
│   ├── agent/            # Agent runtime, tools, skills
│   ├── channel/          # IM channel integrations (Telegram, Discord, WhatsApp)
│   ├── gateway/          # WebSocket server
│   ├── mcp/              # MCP protocol & tools (browser/iOS/Android)
│   ├── testing/           # Testing engine (10 submodules)
│   ├── middleware/         # JWT, RBAC, rate limiting
│   ├── storage/           # SQLite & object storage
│   └── ...
└── go.mod
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Main entry | cmd/main.go | Primary Go app entrypoint |
| Gateway entry | cmd/gateway/main.go | WebSocket gateway service |
| Agent runtime | internal/agent/ | LLM agent + tools + skills system |
| Testing engine | internal/testing/ | analyzer, planner, generator, executor, reporter |
| MCP tools | internal/mcp/ | Playwright (browser), XCRun (iOS), ADB (Android) |
| IM channels | internal/channel/ | Telegram, Discord, WhatsApp adapters |

## CONVENTIONS

### Go Backend
- **Module layout**: Standard Go layout with cmd/ for binaries, internal/ for private packages, pkg/ for public types
- **Testing**: Table-driven tests, test file naming: `*_test.go`
- **Logging**: zap logger with structured logging
- **Config**: YAML-based (config.yaml) + environment variable overrides
- **Concurrency**: Uses goroutines and channels for WebSocket handling
- **Error handling**: fmt.Errorf wrapper with `%w` for wrapping errors
- **Context propagation**: context.Context passed through handlers and middleware
- **DI pattern**: Constructor-based injection (NewHandler, NewClient, etc.) via interfaces
- **Interfaces**: Channel, Tool, Skill, LLMClient - enable testability and swapping

### Key Architectural Patterns

1. **Agent Runtime (`internal/agent/`)**
   - Loop-based AI execution with ToolRegistry for tools
   - Skills loaded from filesystem via loader.go
   - Session management for conversation history
   - RWMutex-protected registries for thread-safe tool/skill access

2. **Testing Engine (`internal/testing/`)**
   - Pipeline: Analyzer → Planner → Generator → Executor → Reporter
   - BFS-based DOM exploration for feature discovery
   - Template-driven test generation (Go + Python pytest)
   - Playwright-based execution for browser automation
   - Gray-box testing with code repository integration

3. **MCP Protocol (`internal/mcp/`)**
   - JSON-RPC-like protocol for tool invocation
   - Server registry + client-side tool definitions
   - Bridges external MCP tools to internal agent runtime

4. **Channel Adapters (`internal/channel/`)**
   - Channel interface + Factory pattern
   - Concrete implementations: Telegram, Discord, WeChat
   - Message translation between IM and internal format

## ANTI-PATTERNS (THIS PROJECT)
- **TODO comments**: Found in backend/internal/gateway/ (4 TODOs for request/event handling) - should be implemented or filed as issues
- **Docker health checks**: Dockerfile uses wget for health probes, but wget not installed in Alpine runtime - may fail

## COMMANDS
```bash
# Backend
make build              # Build binaries
make test               # Run all tests
make test-coverage      # Run with coverage
make lint               # Run golangci-lint
make run                 # Run main service

# Tests
go test ./...         # Run package tests
```

## NOTES
- **Monorepo**: Backend and frontend are separate, but managed in single repo with shared CI
- **WebSocket communication**: Gateway provides real-time connection between frontend channels and agent runtime
- **Testing workflow**: Loop-based with max depth control and stop conditions
- **Module isolation**: internal/ packages cannot be imported from outside
- **No docker-compose.yml**: Found at root but docker-compose.yml not present - add if local dev orchestration needed
