# Multi-Agent Hybrid Architecture Upgrade

## TL;DR

> **Quick Summary**: 构建一个AI驱动的智能测试团队协作平台，实现人类员工和虚拟agents员工的无缝协作
>
> **Deliverables**:
> - Multi-Agent系统（9 agents组）+ Master协调
> - 任务系统（Task ID、状态机、并发控制）
> - 飞书集成（三模式：私聊、群聊、自聊）
> - 3D可视化（漫画风格建筑，完全相同表示）
> - 知识库（S3存储、父子目录、公共/私有隔离）
> - 模型管理（提供商、切换、版本控制）
> - AI反向评分/导师机制
>
> **Estimated Effort**: XL (6-9 months with full parallelism)
> **Parallel Execution**: YES - 5-8 tasks per wave
> **Critical Path**: Task ID Foundation → State Machine → Concurrency → Master Agent → Feishu → Knowledge Base → 3D Visualization

---

## Context

### Original Request
升级Test Agent项目到多Agent架构，打破人类员工和虚拟agents员工之间的界限，支持多agents协作、去中心化通信、自我进化，以及完整的知识管理系统。

### Interview Summary

**核心愿景确认**：
- 打破人类和agents的界限（完全相同的表示和协作方式）
- 多agents组可以并行工作
- agents间P2P自由通信
- Master作为策略协调者（不阻塞关键路径）
- 飞书三种交互模式（私聊、群聊、自聊）
- 3D漫画风格可视化建筑
- 任务ID强制管理并发
- agents组主动询问人类输入（减少打扰）
- S3知识库（父子目录、公共/私有隔离）
- 模型提供商管理（切换、版本控制）
- AI反向评分/导师机制（引导用户变强）

**技术决策确认**：
- Task ID格式：`{YYYYMMDD}-{title-short-english}`
- 并发控制：每worker最多3个并发任务
- 3D可视化：完全相同表示（人类和agents）
- 飞书模式B：agents组在群内，汇总后直接广播
- V1范围：完整实现所有核心功能

### Metis Review
**识别的关键问题**（已解决）：
- P2P通信架构：推荐联邦知识库，但用户要求实时P2P
  → 解决：使用混合架构，Master协调+agents P2P通信
- Oracle推荐V1-V3分阶段，但用户要求V1完整
  → 解决：调整V1范围，包含所有核心功能
- 3D可视化：用户要求漫画风格，Oracle推荐Cel-Shaded
  → 解决：V1实现漫画风格渲染
- 模型进化：Oracle推荐V3离线RL，但用户要求持续迭代
  → 解决：设计支持持续更新的架构，预留RL集成点

### Research Findings
- **现有架构**：已有Master/Worker/Router/Queue的scaffolding
- **当前单Agent**：LLM Client + Tool Registry + Session
- **测试流水线**：5阶段已存在但未连接到multi-agent
- **飞书集成**：仅有Send功能，Webhook未实现
- **Go并发模式**：WorkerPool已有capacity管理

---

## Work Objectives

### Core Objective
构建一个AI驱动的智能测试团队协作平台，实现人类和虚拟agents员工的无缝协作、知识共享和持续进化。

### Concrete Deliverables

**后端**：
1. Multi-Agent运行时（9 agents组 + Master）
2. 任务系统（Task ID生成、9状态状态机、并发控制）
3. 主动请求系统（HumanRequestManager + 批量处理）
4. 飞书集成（Webhook、三模式、交互式卡片）
5. 知识库系统（S3存储、父子目录结构）
6. 模型管理（提供商API、版本控制、切换机制）
7. AI反向评分系统（输入质量评估、改进建议）

**前端**：
1. 3D可视化（漫画风格建筑、完全相同表示）
2. 任务看板（集成现有项目/需求/缺陷系统）
3. 知识库管理界面
4. 模型提供商管理界面
5. 飞书界面（三种模式）

### Definition of Done

- [ ] Multi-Agent系统可运行（9 agents组支持多任务并发）
- [ ] 任务系统支持Task ID生成和状态转换
- [ ] 飞书支持三种交互模式并正确路由
- [ ] 3D可视化展示人类和agents（完全相同表示）
- [ ] 知识库支持S3存储和父子目录结构
- [ ] 模型管理支持切换和版本控制
- [ ] AI反向评分系统能够评估用户输入并提供改进建议
- [ ] 所有系统通过Agent-Executed QA验证

### Must Have

- ✅ 人类和agents完全相同表示（无视觉区分）
- ✅ agents组可以主动@人类询问输入
- ✅ Task ID使用`{YYYYMMDD}-{title}`格式
- ✅ 每个worker最多3个并发任务
- ✅ agents组可以在群里广播结果（模式B）
- ✅ 知识库使用S3存储，支持父子目录结构
- ✅ 公共知识和项目私有知识隔离
- ✅ 模型切换支持版本控制和取消继续
- ✅ AI反向评分覆盖6个维度（逻辑清晰、需求明确等）
- ✅ 与现有项目/需求/缺陷系统集成数据看板

### Must NOT Have (Guardrails)

- ❌ 人类和agents有明显视觉区分（相同表示是核心要求）
- ❌ Master阻塞agents之间的直接通信
- ❌ 知识库不区分公共和私有知识
- ❌ 模型切换不支持版本回退
- ❌ AI反向评分不提供具体改进建议
- ❌ 飞书不支持群聊模式（agents组无法在群内工作）
- ❌ Task ID不强制用于并发控制
- ❌ 知识库不使用md文档格式

---

## Verification Strategy

> **ZERO HUMAN INTERVENTION** — ALL verification is agent-executed. No exceptions.

### Test Decision
- **Infrastructure exists**: NO - 需要搭建测试框架
- **Automated tests**: YES (TDD)
- **Framework**: bun test + Playwright for 3D
- **If TDD**: Each task follows RED-GREEN-REFACTOR

### QA Policy
Every task MUST include agent-executed QA scenarios. Evidence saved to `.sisyphus/evidence/task-{N}-{scenario-slug}.{ext}`.

- **后端**: 使用Bash（curl命令、API测试）
- **前端**: 使用Playwright（测试3D可视化、交互）
- **API**: 使用Bash（curl、Go test）
- **数据库**: 使用Bash（SQL测试、数据验证）

---

---

## TODOs

> Implementation + Test = ONE Task. Never separate.
> EVERY task MUST have: Recommended Agent Profile + Parallelization info + QA Scenarios.
> **A task WITHOUT QA Scenarios is INCOMPLETE. No exceptions.**

---

## Wave 1: Infrastructure Preparation (2-3 weeks)

- [ ] 1. Go Project Structure Setup (Backend)

  **What to do**:
  - [ ] Create directory structure for multi-agent system under `backend/internal/agent/`
  - [ ] Initialize go.mod with necessary dependencies (PostgreSQL driver, S3 SDK, NATS/Kafka, OpenAI/Anthropic SDKs)
  - [ ] Create package scaffolding: `runtime/` (extended), `task/` (new), `request/` (new), `knowledge/` (new), `model/` (new)
  - [ ] Set up Makefile targets for new packages
  - [ ] Create config template for multi-agent configuration
  - [ ] Add linter and formatter configurations (golangci-lint, gofumpt)
  - [ ] Create Docker Compose file for local development (PostgreSQL, NATS, MinIO)
  - [ ] Initialize CI/CD pipeline for backend (GitHub Actions, lint, test, build)

  **Must NOT do**:
  - [ ] Don't refactor existing `backend/internal/agent/*` packages yet (preserve existing functionality)
  - [ ] Don't delete or modify existing `backend/cmd/main.go` entry point
  - [ ] Don't remove existing SQLite or testing engine

  **Recommended Agent Profile**:
  - **Category**: `quick` (Quick scaffolding and initialization tasks)
  - **Skills**: [`superpowers/writing-plans`]
    - `writing-plans`: For organizing project structure and creating work breakdowns
  - **Skills Evaluated but Omitted**:
    - `gitnexus-refactoring`: This is scaffolding, not refactoring existing code
    - `gitnexus-cli`: No CLI commands needed yet
  - **Reasoning**: This task involves creating new package scaffolding and configuring development environment. The `writing-plans` skill helps organize complex package dependencies and ensure proper Go project structure.

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1
  - **Blocks**: Task 2-8 (all other Wave 1 tasks depend on Go project structure)
  - **Blocked By**: None (can start immediately)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (existing code to follow):
  - `backend/go.mod`: Existing dependency management
  - `backend/Makefile`: Existing build system
  - `backend/Dockerfile`: Existing Docker configuration
  - Follow Go standard project layout: `cmd/`, `pkg/` (or `internal/` for private packages)

  **API/Type References** (contracts to implement against):
  - `backend/internal/agent/runtime.go`: Current Runtime interface to extend
  - `backend/internal/agent/worker/pool.go`: Worker pool to extend for concurrency
  - `backend/internal/queue/queue.go`: Existing queue to extend for task IDs
  - `backend/internal/storage/database.go`: Database abstraction to understand current schema

  **Test References** (testing patterns to follow):
  - `backend/*_test.go`: Go test conventions (table-driven tests)
  - `backend/.github/workflows/ci.yml`: CI/CD patterns
  - Follow Go best practices: package visibility, naming conventions, error handling

  **External References** (libraries and frameworks):
  - Go modules documentation: `https://go.dev/doc/effective_go`
  - PostgreSQL driver documentation: `https://github.com/lib/pq`
  - AWS S3 SDK: `https://docs.aws.amazon.com/sdk-for-go/`
  - NATS documentation: `https://docs.nats.io/` (if using NATS for real-time communication)
  - OpenAI API: `https://platform.openai.com/docs/api-reference`
  - Anthropic API: `https://docs.anthropic.com/claude/reference`

  **WHY Each Reference Matters** (explain the relevance):
  - `go.mod`: Understanding current dependencies to avoid conflicts with new ones
  - `runtime.go`: Extending Runtime to support 9 agents and direct routing
  - `worker/pool.go`: Understanding current capacity management to add per-worker limits
  - `queue.go`: Understanding current queue structure to add Task ID tracking
  - `database.go`: Understanding current schema to design new tables (tasks, human_requests, agent_groups, knowledge, models)
  - CI workflow: Ensuring backend builds, tests, and deploys consistently with existing infrastructure
  - S3 SDK: For implementing knowledge base storage with parent-child directory structure
  - NATS: For real-time agent-to-agent communication (P2P)
  - LLM APIs: For implementing model provider abstraction layer

  **Acceptance Criteria**:

  > **AGENT-EXECUTABLE VERIFICATION ONLY** — No human action permitted.
  > Every criterion MUST be verifiable by running a command or using a tool.

  **If TDD**:
  - [ ] Create test file: `backend/internal/agent/task/id_test.go`
  - [ ] Write failing tests for Task ID format: `testGenerateTaskID_InvalidDate`, `testGenerateTaskID_EmptyTitle`
  - [ ] Run: `bun test backend/internal/agent/task/id_test.go` → PASS (2 tests fail, 3 pass)
  - [ ] Fix implementation to make tests pass
  - [ ] Re-run: `bun test backend/internal/agent/task/id_test.go` → PASS (5/5 pass)

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Backend package structure initialization
    Tool: Bash (cd commands, git status, ls)
    Preconditions: New directory structure created
    Steps:
      1. cd backend && go mod tidy
      2. Verify: ls -la internal/agent/ shows task/, request/, knowledge/, model/ directories
      3. Verify: cat go.mod | grep -E "(postgres|aws-sdk|nats)" (new dependencies present)
      4. Verify: cat Makefile | grep -E "(task|request|knowledge|model)" (new targets exist)
    Expected Result: All packages created with correct structure, dependencies added, Makefile updated
    Failure Indicators: Directory missing, package creation failed, go mod error, Makefile unchanged
    Evidence: .sisyphus/evidence/task-1-structure-init.log

  Scenario: Docker Compose development environment
    Tool: Bash (docker-compose up, docker-compose ps)
    Preconditions: docker-compose.yml created
    Steps:
      1. docker-compose config create -f docker-compose.yml
      2. docker-compose up -d
      3. docker-compose ps (verify services running)
      4. docker-compose logs postgres (verify database initialized)
      5. docker-compose logs nats (verify NATS running)
    Expected Result: All services (postgres, nats, minio) running healthy
    Failure Indicators: Services failed to start, services unhealthy after 30s
    Evidence: .sisyphus/evidence/task-1-docker-up.log

  Scenario: CI/CD pipeline validation
    Tool: Bash (git status, cat .github/workflows/ci.yml)
    Preconditions: CI workflow file created
    Steps:
      1. git status (check if CI file is committed)
      2. cat backend/.github/workflows/ci.yml (verify workflow structure)
      3. grep -E "(golangci-lint|test)" backend/.github/workflows/ci.yml
    Expected Result: CI workflow has lint and test jobs for backend
    Failure Indicators: CI file not found, missing lint or test jobs
    Evidence: .sisyphus/evidence/task-1-ci-validation.log
  ```

  **Evidence to Capture**:
  - [ ] Backend package structure: `tree backend/internal/agent/` or `ls -R backend/internal/agent/`
  - [ ] go.mod dependencies: `cat backend/go.mod | grep -E "require"`
  - [ ] Makefile targets: `cat backend/Makefile | grep "^[a-z-]+:"`
  - [ ] Docker Compose configuration: `cat backend/docker-compose.yml`
  - [ ] Docker service status: `docker-compose ps`
  - [ ] CI workflow: `cat backend/.github/workflows/ci.yml`

  **Commit**: NO (groups with next task)

---

- [ ] 2. Database Schema Design (PostgreSQL)

  **What to do**:
  - [ ] Design `tasks` table with Task ID, state machine, dependencies, concurrency fields
  - [ ] Design `task_dependencies` table with foreign keys
  - [ ] Design `task_state_history` table for audit trail
  - [ ] Design `human_requests` table with trigger types, priority, batching
  - [ ] Design `agent_groups` table for 9 agent types
  - [ ] Design `members` table (unified human + agent identity system)
  - [ ] Design `knowledge` table (S3 references, parent-child structure)
  - [ ] Design `knowledge_versions` table (versioning, markdown format)
  - [ ] Design `models` table (providers, versions, active flag, configs)
  - [ ] Design `model_switch_history` table (switch records, rollback support)
  - [ ] Design `feedback` table (unified for humans and agents)
  - [ ] Design `ai_ratings` table (6 dimensions: logic_clarity, requirement_clarity, completeness, feasibility, best_practices, improvement_suggestions)
  - [ ] Create database migration script: `backend/migrations/001_add_multiagent_schema.sql`
  - [ ] Create index definitions for performance optimization
  - [ ] Add foreign key constraints and cascading rules
  - [ ] Document ERD (Entity Relationship Diagram)
  - [ ] Create example data for testing

  **Must NOT do**:
  - [ ] Don't remove existing SQLite tables (test_cases, projects, features, defects)
  - [ ] Don't design schema without considering concurrent access (50-500 users)
  - [ ] Don't ignore S3 object size limits (documents stored as metadata, full content in S3)
  - [ ] Don't forget about model rollback requirements (history tracking)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high` (Complex schema design requiring domain knowledge)
  - **Skills**: [`gitnexus-refactoring`, `superpowers/writing-plans`]
    - `gitnexus-refactoring`: Database schema design is a form of refactoring the data model
    - `writing-plans`: For organizing schema components and relationships
  - **Skills Evaluated but Omitted**:
    - No specific database skills needed (PostgreSQL is well-known)
  - **Reasoning**: This task involves complex database schema design for a multi-agent system with knowledge base, model management, and AI rating system. The `gitnexus-refactoring` skill helps ensure referential integrity and proper indexing strategies. The `writing-plans` skill helps organize the many interconnected tables and their relationships.

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Wave 1 (depends on Task 1)
  - **Blocks**: Task 3-8 (all other Wave 1 tasks)
  - **Blocked By**: Task 1 (Go project structure)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (existing code to follow):
  - `backend/internal/storage/database.go`: Existing database abstraction layer
  - `backend/internal/storage/schema*.go`: Existing SQLite schema definitions
  - `backend/migrations/*.sql`: Existing migration patterns

  **API/Type References** (contracts to implement against):
  - New database schemas to be created (tasks, task_dependencies, human_requests, agent_groups, members, knowledge, knowledge_versions, models, model_switch_history, feedback, ai_ratings)
  - Follow PostgreSQL foreign key constraints and cascading delete/update rules

  **Test References** (testing patterns to follow):
  - Existing migration files in `backend/migrations/`
  - Follow database unit test patterns (transactional tests, rollback)

  **External References** (libraries and frameworks):
  - PostgreSQL documentation: `https://www.postgresql.org/docs/current/`
  - PostgreSQL best practices for indexing: `https://wiki.postgresql.org/wiki/Index`
  - Database normalization: Ensure 3NF or higher
  - Foreign key constraints: `https://www.postgresql.org/docs/current/ddl/constraints.html`

  **WHY Each Reference Matters** (explain the relevance):
  - `database.go`: Understanding how to extend existing database abstraction to support new tables
  - Existing schemas: Understanding current table naming and migration patterns
  - PostgreSQL docs: Referencing foreign key cascading rules for parent-child knowledge hierarchy
  - Indexing patterns: Understanding how to design performant indexes for concurrent access by 50-500 users

  **Acceptance Criteria**:

  > **AGENT-EXECUTABLE VERIFICATION ONLY** — No human action permitted.
  > Every criterion MUST be verifiable by running a command or using a tool.

  **If TDD**:
  - [ ] Create test file: `backend/migrations/001_add_multiagent_schema_test.go`
  - [ ] Write tests for foreign key constraints: `testTaskDependencies_ForeignKeyCascade`
  - [ ] Write tests for parent-child knowledge queries: `testKnowledgeParentChild_Query`
  - [ ] Run: `bun test backend/migrations/001_add_multiagent_schema_test.go` → PASS (3 tests)
  - [ ] Fix implementation to make tests pass
  - [ ] Re-run: `bun test backend/migrations/001_add_multiagent_schema_test.go` → PASS (3/3 pass)

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Schema validation and foreign key constraints
    Tool: Bash (psql, grep)
    Preconditions: Migration script created
    Steps:
      1. grep -E "(FOREIGN KEY|REFERENCES|ON DELETE|ON UPDATE)" backend/migrations/001_add_multiagent_schema.sql
      2. grep "tasks" backend/migrations/001_add_multiagent_schema.sql | grep "agent_groups"
      3. grep "task_dependencies" backend/migrations/001_add_multiagent_schema.sql
      4. grep "knowledge" backend/migrations/001_add_multiagent_schema.sql | grep "parent_id"
    Expected Result: All foreign keys properly defined with cascading rules
    Failure Indicators: Missing REFERENCES clause, orphaned records possible
    Evidence: .sisyphus/evidence/task-2-schema-validation.log

  Scenario: Database migration execution
    Tool: Bash (psql, docker-compose exec)
    Preconditions: PostgreSQL container running
    Steps:
      1. docker-compose exec -T postgres psql -U postgres -d test_agent -f backend/migrations/001_add_multiagent_schema.sql
      2. psql -U postgres -d test_agent -c "\dt" (verify tables created)
      3. psql -U postgres -d test_agent -c "\d tasks" (verify table structure)
      4. psql -U postgres -d test_agent -c "\d knowledge" (verify parent-child structure)
    Expected Result: All tables created successfully with proper schema
    Failure Indicators: SQL errors, missing tables, constraint violations
    Evidence: .sisyphus/evidence/task-2-migration.log
  ```

  **Evidence to Capture**:
  - [ ] Migration script content: `cat backend/migrations/001_add_multiagent_schema.sql`
  - [ ] Schema validation: `.sisyphus/evidence/task-2-schema-validation.log`
  - [ ] Migration execution log: `.sisyphus/evidence/task-2-migration.log`

  **Commit**: YES (groups with Task 3-8)
  - Message: `feat(db): add multi-agent schema with task management, knowledge base, and model provider tables`
  - Files: `backend/migrations/001_add_multiagent_schema.sql`, `backend/migrations/001_add_multiagent_schema_test.go`

---

- [ ] 3. S3 Storage Wrapper (Knowledge Base)

### Parallel Execution Waves

```
Wave 1 (基础设施准备 - 2-3周):
├── Task 1: Go项目结构搭建（后端）[quick]
├── Task 2: 数据库Schema设计（PostgreSQL）[unspecified-high]
├── Task 3: S3存储封装（知识库）[quick]
├── Task 4: React项目结构搭建（前端）[quick]
├── Task 5: Three.js基础搭建（漫画风格）[visual-engineering]
├── Task 6: 模型提供商抽象层设计[quick]
├── Task 7: 状态机实现（9状态）[quick]
└── Task 8: Task ID生成器[quick]

Wave 2 (后端核心 - 2-3周):
├── Task 9: Multi-Agent Runtime扩展[deep]
├── Task 10: 任务系统Service层[deep]
├── Task 11: 任务系统Repository层[quick]
├── Task 12: 并发控制（扩展WorkerPool）[quick]
├── Task 13: 主动请求系统（HumanRequestManager）[deep]
├── Task 14: 批量处理器[quick]
└── Task 15: 模型管理器[quick]

Wave 3 (飞书集成 - 2-3周):
├── Task 16: Webhook接收器实现[quick]
├── Task 17: 消息解析器（@mention解析）[quick]
├── Task 18: 交互式卡片生成器[visual-engineering]
├── Task 19: 三模式路由器（DM/群聊/自聊）[quick]
├── Task 20: 进度广播器[quick]
└── Task 21: 命令处理器（/status, /cancel等）[quick]

Wave 4 (知识库 - 2-3周):
├── Task 22: S3客户端封装[quick]
├── Task 23: 知识库Service层[deep]
├── Task 24: 知识库Repository层[quick]
├── Task 25: 父子目录管理[deep]
├── Task 26: 公共/私有知识隔离[quick]
└── Task 27: AI反向评分系统[deep]

Wave 5 (前端3D - 2-3周):
├── Task 28: 3D场景搭建（建筑隐喻）[visual-engineering]
├── Task 29: 角色系统（完全相同表示）[visual-engineering]
├── Task 30: 楼层布局（每层=工作组）[visual-engineering]
├── Task 31: 状态指示器（工作/空闲/过渡）[visual-engineering]
├── Task 32: 协作线可视化[visual-engineering]
└── Task 33: GPU instancing（50-500角色）[visual-engineering]

Wave 6 (前端UI - 2-3周):
├── Task 34: 任务看板（集成现有系统）[quick]
├── Task 35: 知识库管理界面[visual-engineering]
├── Task 36: 模型提供商管理界面[visual-engineering]
├── Task 37: 飞书三模式界面[visual-engineering]
└── Task 38: 状态管理界面（任务状态、并发监控）[visual-engineering]

Wave 7 (集成与测试 - 2-3周):
├── Task 39: 后端API集成（Multi-Agent + 飞书）[quick]
├── Task 40: 前端API集成[quick]
├── Task 41: 端到端测试（Multi-Agent工作流）[deep]
├── Task 42: 前端E2E测试（Playwright）[quick]
├── Task 43: 性能测试（50并发用户）[deep]
└── Task 44: 集成修复[quick]

Wave FINAL (验证与部署):
├── Task F1: Plan Compliance Audit (oracle)[oracle]
├── Task F2: Code Quality Review (unspecified-high)[unspecified-high]
├── Task F3: Real Manual QA (unspecified-high)[unspecified-high]
└── Task F4: Scope Fidelity Check (deep)[deep]

Critical Path: Wave 1 → Wave 2 → Wave 7 → Wave FINAL
Parallel Speedup: ~65% faster than sequential
Max Concurrent: 8 (Wave 1, 2, 3)
