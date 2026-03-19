# AGENT RUNTIME

**Domain:** LLM-powered agent with tools, skills, session management

## STRUCTURE
```
backend/internal/agent/
├── runtime.go           # Agent lifecycle and orchestration
├── loop.go              # AI loop with LLM client integration
├── session.go            # Session model with message history
├── tools.go             # Tool abstraction and ToolRegistry
├── skills/
│   ├── loader.go         # Skill loading from filesystem
│   ├── registry.go        # Skill registry with thread-safe CRUD
│   └── skill.go         # Skill data model
└── ...
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Tool registry | tools.go | Thread-safe tool registry for LLM |
| Skills system | skills/ | Dynamic skill loading from SKILL.md files |
| Agent loop | loop.go | Main AI execution loop |
| Session mgmt | session.go | Conversation history with timestamps |

## CONVENTIONS

### Agent Architecture
- **LLM integration**: Chat endpoint for tool invocation
- **Tool registry**: RWMutex-protected map for thread-safe access
- **Skills**: Loaded from filesystem via loader.go
- **Session**: Records messages with timestamps
- **Stop channels**: Context-based cancellation

### Key Patterns

1. **Tool Execution Flow**
   - Loop collects tool definitions via ToolRegistry.GetToolDefinitions()
   - Passes to LLM in ChatRequest
   - LLM returns ToolCall with tool name, args
   - Registry.Execute() runs tool and returns result
   - Result pushed to session

2. **Skill System**
   - Skills discovered via SKILL.md files
   - Registered in SkillRegistry with thread-safe operations
   - Used by LLM for domain-specific operations

3. **Concurrency Safety**
   - ToolRegistry: RWMutex for read/write operations
   - SkillRegistry: RWMutex for skill CRUD
   - Agent runtime: Stop channels for graceful shutdown

## ANTI-PATTERNS (THIS PROJECT)
- **TODO comments**: Found in backend/internal/gateway/ (4 TODOs for request/event handling) - should be implemented or filed as issues

## COMMANDS
```bash
# Run agent
cd backend
go run ./cmd/main.go          # Agent runtime includes all tools and skills
```

## NOTES
- **Dynamic tools**: ToolRegistry allows runtime tool registration without code changes
- **LLM interface**: Chat-based tool calling with function-like semantics
- **Skill loading**: Skills loaded from SKILL.md files with metadata
- **Extensibility**: New tools/skills can be added without core changes
