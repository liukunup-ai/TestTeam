# TESTING ENGINE

**Domain:** Testing automation pipeline - analysis, planning, generation, execution, reporting

## STRUCTURE
```
backend/internal/testing/
├── analyzer/            # Requirements analyzer (regex-based target detection)
├── challenge/            # Requirements challenger (completeness, risks)
├── explorer/             # Feature explorer (BFS DOM traversal)
├── generator/             # Test case generator (templates, Go + Python)
│   ├── python/          # Python pytest test generation
│   └── storage.go       # Generated test storage
├── executor/             # Test executor (Playwright-based execution)
├── reporter/             # Report generation (JSON + Markdown)
├── planner/              # Test planner (strategy, coverage)
├── regression/           # Regression testing orchestration
├── intervention/         # User intervention workflow
└── graybox/             # Gray-box testing with code analysis
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Test planning | planner/ | Analyze features, generate test plans |
| Test generation | generator/ | Create test cases from features |
| Test execution | executor/ | Run tests via Playwright |
| Requirements analysis | analyzer/ | Parse requirements, detect targets |
| Feature discovery | explorer/ | BFS DOM traversal for features |
| Test reporting | reporter/ | JSON/Markdown output |

## CONVENTIONS

### Testing Pipeline
- **Data flow**: Analyzer → Explorer → Planner → Generator → Executor → Reporter
- **Templates**: Go-based templates (basic, happy_path, edge_case) for test generation
- **Python output**: Generates pytest-compatible test code via python/generator.go
- **BFS exploration**: Explorer uses DOM walker for feature discovery
- **Strategy pattern**: Planner selects templates based on feature priority

### Module Interactions

1. **Analyzer (`analyzer/`)**
   - Analyzes requirements (natural language or structured)
   - Detects test targets, constraints, risks
   - Returns AnalysisResult with Requirements, TestTarget type

2. **Explorer (`explorer/`)**
   - BFS-based DOM traversal via dom_walker.go
   - Collects Feature points (Path, TagName, Text, Attributes)
   - Coordinates with executor for Playwright actions

3. **Planner (`planner/`)**
   - Analyzes features for dependencies, complexity, risks
   - Generates test plans with coverage analysis
   - Selects templates based on strategy and feature characteristics

4. **Generator (`generator/`)**
   - Template-driven test case generation
   - Go templates + Python pytest templates
   - Supports single and multi-template generation
   - Storage integration for generated tests

5. **Executor (`executor/`)**
   - Playwright-based test execution
   - Actions: navigate, click, type, wait, screenshot
   - Returns TestResult with status, duration, logs

6. **Reporter (`reporter/`)**
   - Aggregates test results
   - Outputs JSON and Markdown formats
   - Provides summary statistics

## ANTI-PATTERNS (THIS PROJECT)
- **TODO comments**: Found in backend/internal/gateway/ (4 TODOs for request/event handling)
- **Docker health checks**: Both Dockerfiles use wget for health probes, but wget not installed in Alpine runtime - may fail

## COMMANDS
```bash
# Run testing pipeline
cd backend/internal/testing
# Individual modules (conceptual)
go run ./analyzer/main.go     # Run analyzer
go run ./planner/main.go      # Run planner
go run ./generator/main.go     # Generate test cases
go run ./executor/main.go      # Execute tests

# Full integration (via backend root)
go run ./cmd/main.go          # Agent runtime includes testing engine
```

## NOTES
- **Multi-language support**: Generates both Go test artifacts and Python pytest code
- **Feature discovery**: BFS DOM traversal ensures comprehensive feature coverage
- **Template system**: Flexible template selection based on feature priority
- **Gray-box testing**: Integration with code repository for deeper analysis
- **Challenge system**: Pauses workflow for user input/approval
- **Regression support**: Re-runs tests against defect-linked cases
