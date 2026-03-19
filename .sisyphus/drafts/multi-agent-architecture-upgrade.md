# Multi-Agent Architecture Upgrade Research Notes

## Context
**User Vision**: 升级Test Agent项目到多Agent架构，管理50-500人的测试团队。

**原始需求**（已变更）:
- Master agent作为测试主管，管理：需求分析、测试策略、测试规划、测试执行与缺陷提交、质量管理、流程管理、UAT自由测试、产品体验测试
- 系统根据情况自行"雇佣"新agent

**重大需求变更**（最新）:

### NEW 1: 团队管理系统（类似测试主管） - 简化版
- **场景**: 管理一个50-500人的**单一团队**
- **组织结构**: 测试人员分为不同的工作组
- **角色**:
  - 测试主管：顶层，负责整体协调
  - 工作组：按功能/项目分组的测试人员
  - 测试人员：执行具体测试任务
- **Multi-Agent作为后端能力**: 9个agents为团队提供自动化能力
  - 测试人员可以调用agents辅助工作
  - agents自动执行分析、规划、执行等任务
- **重要简化**: **去除企业级多租户** - 单一组织，无需租户隔离

### NEW 2: 3D可视化界面（建筑物隐喻）
- **技术**: 使用three.js实现3D渲染
- **布局**:
  - 一栋大楼，每层楼代表一个工作组
  - 顶层留给Master/测试主管
  - 工作组按楼层分布
  - 测试人员在各自楼层/工作组
- **风格**: 漫画风格UX设计

### NEW 3: Feishu用户协作（保留）
- 用户通过飞书机器人与系统交互
- 用户可以查看多Agent协调进度
- 用户可以提供反馈（用于人机迭代）

### NEW 4: Agent自我迭代与进化（保留）
- **机制**: 强化学习(RL) + 人工标注反馈
- Agent在使用中不断学习和改进

### NEW 5: 去中心化多Agent通信（保留）
- **Agents之间可以直接通信**
- 主要场景：经验/知识共享

---

## 架构理解的重大变化

| 方面 | 原本理解 | 新理解 |
|-------|---------|--------|
| **核心系统** | Multi-Agent系统 | **团队管理系统** + Multi-Agent后端能力 |
| **用户** | 通过Feishu的个别用户 | **50-500人团队** + 工作组 + 测试主管 |
| **前端界面** | React组件（聊天、报告等） | **3D可视化大楼**（three.js + 漫画风格） |
| **Master角色** | 多Agent协调者 | **测试主管**（顶层，人类或Agent） |
| **工作流程** | 用户请求 → Agents执行 | 测试主管分配任务 → 工作组执行 → Agents辅助 |
| **状态管理** | 会话级别 | **多租户团队状态** + 工作组状态 + 个人状态 |

---

## 需要Oracle重新评估的问题

### 1. 架构重新设计
从"Multi-Agent系统"变成了"**团队管理平台 + Multi-Agent能力**"：
- 这是正确的理解吗？
- 还是Multi-Agent系统仍然是核心，团队管理只是前端可视化？

### 2. 3D可视化架构
- 使用three.js的**漫画风格UX设计**具体指什么？
  - 低多边形3D风格？（类似《塞尔达传说》）
  - 2D卡通风格但3D渲染？
  - 线框图风格？（类似《传送门》）
- 建筑物隐喻如何表示实时状态？
  - 楼层高亮表示活跃工作组
  - 测试人员位置表示当前工作状态
  - 动态动画表示任务进度？
- 50-500个测试人员全部渲染可行吗？
  - 性能考虑：实例化 vs. GPU instancing
  - 视锥剔除，LOD，虚拟化？

### 3. 多租户团队管理
- 50-500人团队的规模需要什么样的状态管理？
- 工作组如何组织？（静态配置 vs. 动态创建？）
- 测试主管如何分配任务？
  - 分配给个人？
  - 分配给工作组？
  - 分配给Agent辅助执行？
- Feishu机器人如何融入团队管理？
  - 只是个体用户的入口？
  - 还是团队协调的中央接口？

### 4. Agent与人类测试人员的关系
- Multi-Agent是为自动化，人类测试人员如何使用？
- 场景1: 人类测试人员手动执行，Agent辅助分析结果
- 场景2: 人类测试人员分配任务，Agent自动执行
- 场景3: 混合，人类监督Agent执行
- 哪个场景最符合需求？

### 5. 前端架构
- 3D可视化（three.js）与传统UI（聊天、报告）如何共存？
  - 3D场景作为背景/主界面？
  - 点击楼层打开工作组详情面板？
  - 传统UI组件作为HUD（heads-up display）？
- React + three.js集成方案？
  - 使用@react-three/fiber库？
  - 还是原生three.js + React overlay？

### 6. 后端架构调整
- 50-500人团队需要什么样的后端API？
  - 团队管理API（CRUD用户、工作组）
  - 任务分配API
  - 状态同步API（WebSocket给3D界面实时更新）
  - Agent调用API（人类测试人员触发Agent执行）
- 需要用户认证/授权吗？
- 需要权限管理吗？（只看自己工作组，主管看全部）

---

**Current State**: Single agent model with testing pipeline modules not wired to multi-agent infrastructure.

**NEW CONTEXT**: 这是一个团队管理平台，Multi-Agent作为后端自动化能力。

---

## Research Findings

### 1. Current Agent Runtime Analysis

**Existing Architecture**:
```
Runtime (singleton)
  └── Loop (AI execution)
      ├── LLMClient (interface)
      ├── ToolRegistry (thread-safe map)
      └── Session (conversation history)
```

**Key Files**:
- `backend/internal/agent/runtime.go` - Core orchestrator
- `backend/internal/agent/loop.go` - AI execution loop
- `backend/internal/agent/session.go` - Session model
- `backend/internal/agent/tools.go` - Tool registry
- `backend/internal/agent/skills/` - Skills system (metadata only, no handlers)
- `backend/internal/agent/master/` - **Already scaffolded!** (Decomposer, Scheduler, Aggregator)
- `backend/internal/agent/worker/` - Worker pool
- `backend/internal/agent/msgprotocol/` - Message protocol for multi-agent
- `backend/internal/agent/queue/` - Task queue (in-memory, Redis-ready)

**Critical Findings**:
- Multi-agent scaffolding exists but NOT wired to Runtime
- Skills loaded as metadata only, no executable handlers
- Router exists but not connected to agents
- Worker execution is a stub
- Gateway has TODOs, no actual agent invocation

**Extension Opportunities**:
- Create `AgentContext` to share ToolRegistry/SkillRegistry across agents
- Add `Runtime.SubmitTask()` and `Runtime.GetTaskResult()` APIs
- Wire Master to Runtime for task decomposition
- Implement real Worker execution via ToolRegistry

---

### 2. Testing Engine Architecture Analysis

**Current Pipeline** (5 stages):
```
User Input
  ↓
Analyzer (parse text → targets, test types, constraints, risks)
  ↓
Explorer (optional, BFS DOM traversal → FeaturePoints)
  ↓
Planner (analyze features → generate TestCases → calculate coverage)
  ↓
Generator (apply templates → save to SQLite → TestCase IDs)
  ↓
Executor (Playwright test execution, parallel worker pool)
  ↓
Reporter (aggregate results → JSON/MD/HTML/JUnit)
```

**State Management Bottleneck**:
- Global SQLite connection (`storage.DB`) serializes all persistence
- Test Plans are in-memory only
- Browser state in Executor and Explorer

**Existing Parallelism**:
- Executor: Semaphore-controlled goroutines for parallel test execution
- Explorer: Sequential BFS (NO parallelism)
- Analyzer/Planner/Generator/Reporter: Stateless, could be parallelized

**Natural Agent Boundaries**:
```
Master Agent (Coordinator)
  ├─ Analyzer Agents (stateless, CPU-bound)
  ├─ Planner Agents (stateless, CPU-bound)
  ├─ Generator Agents (stateless, can parallelize per feature)
  ├─ Explorer Agents (stateful, I/O-bound, browser pool)
  ├─ Executor Agents (stateful, I/O-bound, browser pool)
  └─ Reporter Agent (stateless, terminal aggregator)
```

**Recommendations**:
- Replace global SQLite with per-agent DB connections
- Parallelize Explorer by partitioning DOM regions
- Pool of Executor agents with browser management
- Add LLM integration to Analyzer/Planner for intelligent decomposition

---

### 3. Multi-Agent Architecture Patterns (Production Best Practices)

**Hierarchical (Master-Sub) Pattern**:
- **When to use**: Multi-step tasks requiring planning vs execution separation (test automation fits!)
- **Trade-offs**:
  - ✅ Clear ownership, reduced context drift (65% improvement)
  - ✅ Enables cheaper models for sub-tasks
  - ❌ Manager becomes bottleneck, sequential dependency reduces parallelism
- **Performance**: Logic consistency 72% → 94% (+22%), Tokens per success -34%

**Supervisor with Sub-Orchestrators (Multi-Tier)**:
- **When to use**: 5+ agents across multiple domains
- **Reduces coordination complexity**: O(n²) → O(n) per layer

**Peer-to-Peer (Swarm) Pattern**:
- **When to use**: Dynamic capability discovery, customer support routing
- **Trade-offs**: Highly flexible but difficult debugging and observability

**Hybrid Pattern (Production Reality)**:
Most production systems combine:
- Top-level: Supervisor for decomposition and synthesis
- Mid-level: Domain orchestrators for team coordination
- Bottom-level: Specialists for execution
- Cross-cutting: Peer delegation for dynamic routing

**Shared Skills Libraries**:
- **Agent Skills Standard**: 26+ platforms support (agentskills.io)
- **Progressive disclosure**: Name+description at startup (~30-50 tokens), full content on trigger
- **Centralized Registry**: AgentRegistry (github.com/agentregistry-dev/agentregistry)
  - Curate & deploy artifacts across org
  - Security & governance before deployment
  - Centralized control reduces configuration drift

**Dynamic Agent Spawning**:
```python
class TestAgentPool:
    async def spawn_agent(self, task_type: str):
        # 1. Query registry for capable agents
        available = await agent_registry.query(capabilities=[task_type])
        # 2. Check pool availability
        if self.available_agents.empty():
            agent = AgentPool.spawn(available[0].config)
        else:
            agent = self.available_agents.get()
        return agent
```

**Coordination Patterns**:
- **Task Delegation Protocol**: Structured format with objective, constraints, context, verification_spec
- **Review Loops**: Worker generates → Reviewer examines → Worker revises → Repeat until zero issues or max iterations
- **Critical**: Cap functional loops at 3-4 rounds, follow with security-focused pass
- **Trust Boundaries Matrix**: Classify actions by impact + reversibility

**Communication Protocols**:
- **Anthropic MCP (Model Context Protocol)**: Vertical protocol - how agents connect to tools
- **Google A2A (Agent-to-Agent)**: Horizontal protocol - how peer agents communicate
- **Production recommendation**: Event-driven for coordination, request-response for delegation

**Production Case Studies**:
- **Metropolis**: Multi-agent E2E test generation (Story ID → Analyzer → Generator → Executor → Reporter → PR)
- **BrowserStack**: Test Case Generator converted PRD to Playwright tests, 30% flaky test reduction
- **CallSphere**: 57+ languages, sub-1.5s voice latency, multi-agent voice agents with supervisor pattern
- **Miso ClawPod**: 12 specialized agents 24/7, lessons: isolation + human oversight + role clarity

---

### 4. Go Concurrency Patterns for Multi-Agent Systems

**Core Patterns**:

**Worker Pool Pattern** (Essential for bounding concurrency):
```go
type AgentWorkerPool struct {
    workerCount int
    jobs        chan AgentTask
    results     chan AgentResult
    wg          sync.WaitGroup
    ctx          context.Context
}

func (wp *AgentWorkerPool) worker(id int) {
    defer wp.wg.Done()
    for {
        select {
        case task := <-wp.jobs:
            result := wp.processTask(task)
            wp.results <- result
        case <-wp.ctx.Done():
            return
        }
    }
}
```

**errgroup Pattern** (For coordinated fan-out/fan-in with early failure):
```go
func executeAgentTasks(ctx context.Context, tasks []AgentTask) error {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(10) // Bound concurrency

    for _, task := range tasks {
        task := task
        g.Go(func() error {
            return executeAgentTask(ctx, task)
        })
    }

    return g.Wait() // Returns first error, cancels others
}
```

**Dependency Injection** (Interface-based design):
```go
type Agent struct {
    tools  ToolRegistry
    memory MemoryStore
    llm    LLMProvider
}

func NewAgent(tr ToolRegistry, ms MemoryStore, llp LLMProvider) *Agent {
    return &Agent{tools: tr, memory: ms, llm: llp}
}
```

**Agent Lifecycle Management**:

**Supervisor Tree Pattern** (Erlang/OTP for Go):
```go
type SupervisorStrategy string
const (
    OneForOne   SupervisorStrategy = "one_for_one"   // Restart only failed child
    OneForAll   SupervisorStrategy = "one_for_all"   // Restart all children
    RestForOne   SupervisorStrategy = "rest_for_one"   // Restart failed and those after it
)

type Supervisor struct {
    strategy    SupervisorStrategy
    children     []SupervisedProcess
    maxRestarts  int
}
```

**Graceful Shutdown** (Two-phase: mark not-ready → drain):
```go
func (ar *AgentRuntime) Shutdown(ctx context.Context) error {
    // Phase 1: Mark not-ready, wait for LB drain
    ar.healthChecker.SetNotReady()
    time.Sleep(5 * time.Second)

    // Phase 2: Stop HTTP server
    shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    ar.httpServer.Shutdown(shutdownCtx)

    // Phase 3: Drain worker pool
    ar.workerPool.Shutdown()

    // Phase 4: Close resources
    ar.closeResources()

    return nil
}
```

**Error Handling**:

**Panic Recovery in Goroutines**:
```go
func safeAgentRunner(agent *Agent) {
    defer func() {
        if r := recover(); r != nil {
            log.Error("agent panic recovered", "agent", agent.ID, "panic", r)
        }
    }()
    agent.Run()
}
```

**Circuit Breaker Pattern** (Prevent cascading failures):
```go
type CircuitBreaker struct {
    mu             sync.Mutex
    state          CircuitState
    failures       int
    threshold       int
}

func (cb *CircuitBreaker) Allow() bool {
    // Check state and return true/false
}
```

**Performance Considerations**:

**Worker Count Sizing**:
```go
func calculateOptimalWorkerCount(workType string) int {
    switch workType {
    case "cpu_bound":
        return runtime.NumCPU()
    case "io_bound":
        return runtime.NumCPU() * 4
    case "connection_bound":
        return 10
    default:
        return runtime.NumCPU()
    }
}
```

**Dynamic Pool Scaling**:
```go
type AdaptivePool struct {
    minWorkers  int
    maxWorkers  int
    jobs        chan func()
    activeCount atomic.Int64
}

func (p *AdaptivePool) monitor() {
    ticker := time.NewTicker(1 * time.Second)
    for range ticker.C {
        queueLen := len(p.jobs)
        utilization := float64(queueLen) / float64(cap(p.jobs))

        if utilization > 0.8 && int(p.activeCount.Load()) < p.maxWorkers {
            // Scale up
            toAdd := min(int(p.activeCount.Load())/2+1, p.maxWorkers-int(p.activeCount.Load()))
            for i := 0; i < toAdd; i++ {
                p.spawnWorker()
            }
        }
    }
}
```

---

## Recommended Architecture for Test Team

Based on all research, here's the **optimal architecture**:

### Master-Supervisor Hierarchical Pattern
```
Test Orchestrator (Master Agent - Test Supervisor)
         │
    ├───┬───┬───┬───┬───┬───┬───┬───┬───┐
    │   │   │   │   │   │   │   │   │   │   │
    ▼   ▼   ▼   ▼   ▼   ▼   ▼   ▼   ▼   ▼   ▼
Requirements  Test  Test  Test  Test  Test  Test  Test  Test  UAT  Product
Analysis     Strategy Plan Exec Defect Quality Process Free   Experience
Agent        Agent  Agent Agent Sub   Mgmt    Mgmt   Test  Agent  Agent
                           mit
```

**Rationale**:
- Test automation has **clear stages** that map well to hierarchy
- Orchestrator handles planning and synthesis (high-reasoning model like Claude Opus/GPT-4)
- Workers execute specific stages (can use domain-optimized or cheaper models like GPT-4o-mini)
- Review loops between stages ensure quality convergence

### Shared Skills Library Pattern
```
Test Agent
    ├── skills/
    │   ├── requirements-analysis/
    │   ├── test-strategy/
    │   ├── test-planning/
    │   ├── test-execution/
    │   ├── defect-submission/
    │   ├── quality-management/
    │   ├── process-management/
    │   ├── uat-testing/
    │   └── product-experience/
    └── SKILL.md (skill registry metadata)
```

### Dynamic Agent Spawning Pattern
- **AgentRegistry**: Query for capable agents based on task requirements
- **AgentPool**: Manage agent lifecycle (spawn, release, scale up/down)
- **Service Discovery**: Agents advertise capabilities on startup, discovered dynamically

### Coordination & Communication
- **MCP Protocol**: Vertical integration with tools (Playwright, database, external services)
- **A2A Protocol**: Horizontal agent-to-agent communication (task delegation, result aggregation)
- **Message Router**: Existing `msgprotocol/Router` for topic-based pub/sub
- **Task Queue**: Extend existing `queue/queue.go` to Redis for durable persistence

---

## Oracle Architectural Recommendations

### Q1: Critical Clarification Needed (PENDING)

**Oracle's Question**: What is your expected peak concurrent test sessions, and do they share state?

| Scale | State Sharing Needs | Agent Pool Strategy |
|-------|---------------------|---------------------|
| **<50 concurrent** | Per-session isolation OK | Pre-warmed pools work well |
| **50-500 concurrent** | May need shared test artifacts | Hybrid with shared storage |
| **500+ concurrent** | Requires distributed state | Dedicated state service, event sourcing |

**User to answer**: What's your expected concurrent load and state sharing requirements?

### Q2: LLM Model Strategy → **Tiered with Hybrid**

**Oracle Recommendation**: High-reasoning (Claude Opus/GPT-4) for **Master + Strategy agents only**; cheaper models for **Execution + Reporting**.

| Agent Type | Model | Rationale |
|------------|-------|-----------|
| Master Supervisor | Opus/4 | Orchestration quality matters most; failure cascades |
| Strategy/Planning | Opus/4 | High reasoning, low volume calls |
| Analyzer/Generator | GPT-4o-mini/Claude Haiku | Volume work, deterministic-ish output |
| Executor/Reporter | Haiku | Minimal LLM, mostly tool calling |

**Trade-off**: Lose "average reasoning quality" but gain 5-10x cost reduction. In test automation, execution agents don't need frontier reasoning—they need reliable tool execution.

**Risk**: Latency variance between tiers. Mitigate with async message queues between tiers.

### Q3: Dynamic Spawning → **Hybrid**

**Oracle Recommendation**: Pre-warmed pool for **common types** (executor, reporter), on-demand for **specialized types** (security testing, performance).

```
┌─────────────────────────────────────────────────┐
│                  Agent Pool                     │
├──────────────────┬──────────────────────────────┤
│  Pre-Warmed (2N) │  On-Demand Spawned           │
│  - Executor (8)   │  - Security Tester          │
│  - Reporter (4)   │  - Performance Tester       │
│  - Planner (2)    │  - Accessibility Auditor    │
│  - Generator (4)  │  ...                        │
└──────────────────┴──────────────────────────────┘
```

**Rationale**: Test execution is latency-sensitive (user waiting). Strategy changes are rare (can tolerate 2-5s spawn).

**Sizing formula**: `pool_size = ceil(peak_concurrent / max_tests_per_agent) + 2 buffer`

### Q4: Failure Handling → **Rest-for-One with Checkpoint Recovery**

**Oracle Recommendation**: Rest-for-one with **checkpoint-based recovery**.

```
Test Pipeline: [Analyzer] → [Planner] → [Generator] → [Executor] → [Reporter]
                       ↓            ↓            ↓            ↓
                   Checkpoint   Checkpoint    Checkpoint   Checkpoint
```

**When Executor fails**:
1. Restart Executor + all downstream (Reporter)
2. Resume from last Executor checkpoint
3. Re-generate only failed test artifacts (not full pipeline)

**Why not One-for-All**: Wastes 80% of work on cascading restarts.
**Why not One-for-One**: Test artifacts may be stale/inconsistent.

**Critical**: Each checkpoint must include: input params + deterministic output hash. Enables idempotent resume.

### Q5: V1 Scope → **Incremental with 3-Phase**

**Oracle Recommendation**:

| Phase | Scope | Duration | Value |
|-------|-------|----------|-------|
| **V1.0** | Wire scaffolding, 3 core agents (Analyzer, Planner, Executor), REST-based coordination | 2-3 weeks | End-to-end test generation |
| **V1.1** | Add 3 more agents (Generator, Reporter, Quality Manager), message queue | 2-3 weeks | Parallel execution, reporting |
| **V1.2** | Master supervision, dynamic spawning, skill sharing | 4-6 weeks | Production-scale operations |

**Rationale**:
- V1.0 validates core flow before investing in orchestration complexity
- Each phase delivers demonstrable value
- Flexibility to pivot if requirements change

### Q6: Skills Architecture → **Hybrid**

**Oracle Recommendation**:

```
Skill = LLM Reasoning + Go Execution
         ↓                    ↓
    SKILL.md            Go Handler
    - Context           - Deterministic operations
    - Prompt logic      - Template rendering
    - Fallback rules    - Report generation
```

**For test automation domain**:

| Skill Component | LLM | Go Handler |
|-----------------|-----|------------|
| Requirements analysis | ✅ (contextual reasoning) | ❌ |
| Test strategy decisions | ✅ (trade-off analysis) | ❌ |
| Test template generation | Partial | ✅ (Mustache/Go templates) |
| Playwright script generation | ✅ (code synthesis) | Partial |
| Report aggregation | ❌ | ✅ (deterministic) |
| Defect classification | ✅ (with confidence threshold) | ❌ |

**Key principle**: If it's **auditable/compliance-relevant**, Go handler. If it's **creative/reasoning**, LLM.

### Architectural Pattern Validation

**Oracle confirms**: Hierarchical master-sub is correct for test automation.

| Factor | Hierarchical Master-Sub | Peer-to-Peer | Comments |
|--------|------------------------|--------------|----------|
| **Coordination O(n)** | ✅ (via master) | ❌ (O(n²) mesh) | Critical for 9+ agents |
| **Failure isolation** | ✅ (supervisor tree) | ❌ | Pipeline state preserved |
| **Policy enforcement** | ✅ (master knows all) | ❌ | Audit/compliance critical |
| **Debuggability** | ✅ (single trace) | ❌ | Production ops critical |

**Why not Peer-to-Peer**: Test pipelines have **inherent dependency structure** (analyze → plan → execute). Peer-to-peer works for agents with equal authority; test automation has clear authority (master decides strategy).

### Gaps & Risks (Oracle Identified)

| Gap | Risk | Mitigation |
|-----|------|------------|
| **Agent identity/auth** | Who authorizes agents to spawn? Rogue executor accessing prod? | RBAC per agent type, audit logs mandatory |
| **Context window saturation** | Master tracking 9 agents + history = context bloat | Structured state dump to DB, not in-prompt |
| **Model version skew** | Analyzer uses v1 prompts, Executor expects v2 output format | Schema versioning in skill manifests |
| **Human-in-loop gates** | "Submit defect" should require human approval for 24/7? | Configurable checkpoint approvals |
| **Tenant isolation** | 20k employees = multiple teams, projects, compliance regimes | Agent pools scoped per tenant |

**Biggest risk**: Master becoming a **god object**.

**Mitigation**: Master handles **policy only** (which agents to spawn, priority, escalation), not **state** (actual test data, results). State lives in shared storage.

### Priority Implementation Order (Oracle Recommended)

```
Week 1-2: Core Pipeline (Analyzer → Planner → Executor)
          ↓
Week 3-4: Add Generator, wire to Playwright MCP
          ↓
Week 5-6: Add Reporter, basic dashboard
          ↓
Week 7-8: Introduce Master Supervisor (phase 1: policy only)
          ↓
Week 9-12: Dynamic spawning, skill sharing, observability
```

---

## Decisions Required from User

### PENDING: Oracle's Critical Question

**Q1: What is your expected peak concurrent test sessions, and do they share state?**

Please answer so I can refine:
- Agent pool sizing recommendations
- State management architecture
- Dynamic spawning strategy

## Oracle Complete Architecture Recommendations (All 3 New Requirements)

### ORACLE RECOMMENDATION SUMMARY

**Bottom Line**: Federated Hybrid Pattern with Master-mediated Feishu integration.

**Key Decisions**:
1. **Agent Self-Evolution**: Rule-based + Offline RL (NOT pure online RL)
2. **Decentralized Communication**: Federated knowledge base (NOT pure P2P)
3. **Feishu Integration**: Master dispatcher + progressive transparency (NOT direct agent routing)
4. **Phasing**: V1 (basic hierarchical + Feishu) → V2 (adaptation + feedback) → V3 (experience sharing)

---

## 1. Agent Self-Iteration & Evolution (Oracle Recommendation)

### Feasibility Assessment: **Pure Online RL is Impractical**

| RL Challenge | Test Automation Reality | Impact |
|-------------|------------------------|--------|
| **Episode cost** | Full test suite = minutes to hours | Can't afford thousands of episodes |
| **Feedback sparsity** | Defects are rare events | Reward signal is mostly zero/noise |
| **Non-stationary** | Codebase changes constantly | Learned policies become stale |
| **Partial observability** | Can't see untested paths | State space is incomplete |

### Recommended: **Tiered Adaptation Strategy**

```
┌─────────────────────────────────────────────────────────────┐
│                   ADAPTATION PYRAMID                        │
├─────────────────────────────────────────────────────────────┤
│  Level 3: Offline RL (when data sufficient)                │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  Train on historical data (past test runs, bugs)    │   │
│  │  Update agent "weights" monthly/quarterly           │   │
│  └─────────────────────────────────────────────────────┘   │
├─────────────────────────────────────────────────────────────┤
│  Level 2: Bayesian Optimization (hyperparameters)           │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  Tune: timeouts, retry counts, batch sizes          │   │
│  │  Use: Optuna, nevergrad                             │   │
│  └─────────────────────────────────────────────────────┘   │
├─────────────────────────────────────────────────────────────┤
│  Level 1: Rule-Based Heuristics (immediate)                │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  IF coverage < 80% THEN increase test density       │   │
│  │  IF flakiness > 5% THEN stabilize selectors         │   │
│  │  IF execution_time > 2x avg THEN investigate        │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

### State Space (What agents observe)
```go
type AgentState struct {
    TestOutcome      float64   // pass rate
    CoverageDelta    float64   // change in coverage
    FlakinessRate    float64   // % flaky tests
    ExecutionTime    float64   // relative to baseline
    DefectDensity    float64   // bugs per kloc detected
    HumanFeedbackSum float64   // aggregated ratings
}
```

### Action Space (What agents can change)
- Test prioritization strategy (high/low coverage areas)
- Tool selection (Playwright vs. custom selectors)
- Retry behavior (for flaky tests)
- Prompt adjustments (verbosity, examples)

### Reward Function (Composite)
```
R = 0.3 × defect_detection_rate
  + 0.3 × (1 - false_positive_rate)
  + 0.2 × execution_efficiency
  + 0.2 × human_rating
```

### Model Versioning Strategy

| Phase | Approach | Trigger | Rollback |
|-------|----------|---------|----------|
| Shadow Mode | New model runs parallel, no real impact | Pre-production | Instant |
| Canary | 5% of requests to new model | Shadow passes 100 runs | Automatic if error rate > 2x |
| Gradual Rollout | 10% → 50% → 100% | Canary stable | Manual or automatic |
| Full Deploy | 100% traffic | All gates pass | Full rollback |

---

## 2. Decentralized Inter-Agent Communication (Oracle Recommendation)

### Recommended: **Federated Hybrid Pattern**

```
┌─────────────────────────────────────────────────────────────┐
│                      MASTER AGENT                           │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │   Policy    │  │  Experience │  │  Trust & Reputation │ │
│  │ Coordination│  │  Aggregator │  │      Manager        │ │
│  └─────────────┘  └─────────────┘  └─────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
            │                    ▲
            ▼                    │
┌─────────────────────────────────────────────────────────────┐
│                 FEDERATED KNOWLEDGE BASE                    │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │   Patterns  │  │   Metrics   │  │    Agent Models     │ │
│  │   (JSON)    │  │   (Stats)   │  │   (Versioned)       │ │
│  └─────────────┘  └─────────────┘  └─────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
            ▲                    │
            │                    ▼
┌───────────┴───────────────────────────────────────────────┐
│                    AGENT SWARM                              │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐     │
│  │ Analyzer │ │ Planner  │ │Generator │ │ Executor │     │
│  │    A     │ │    A     │ │    A     │ │    A     │     │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘     │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐     │
│  │ Analyzer │ │ Planner  │ │Generator │ │ Executor │     │
│  │    B     │ │    B     │ │    B     │ │    B     │     │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘     │
└───────────────────────────────────────────────────────────┘
```

### Knowledge Representation: Three-Tier Format

**Layer 1: Structured Patterns (JSON)**
```json
{
  "type": "selector",
  "pattern": "[data-testid='{id}']",
  "success_rate": 0.92,
  "context": "dynamic forms",
  "sample_count": 847
}
```

**Layer 2: Embeddings (Vector Search)**
- Embed("login form selectors that work on mobile") → [0.12, -0.34, 0.78, ...] (1536 dims)
- Enable similarity search

**Layer 3: Semantic Graph (Relationships)**
- (Selector) -[used_in]-> (LoginForm)
- (Selector) -[replaced]-> (XPathSelector)
- (Selector) -[trust_score]-> 0.85

### Communication Protocol: Federated with Periodic Sync

```
Agent A discovers pattern P
         │
         ▼
Agent A publishes to local KB
         │
         ▼
┌──────────────────┐
│ Central KB receives│ ───┐ Periodic sync (every 5 min)
│ validates, stores  │    │
└──────────────────┘    │
         │                 │
         ▼                 ▼
Agent B pulls updates  Agent C pulls updates
         │
         ▼
Agent B/C validate locally (may reject)
```

### Trust Mechanisms

| Trust Component | Implementation |
|-----------------|----------------|
| **Source Verification** | Agents sign experiences with ID + reputation |
| **Cross-Validation** | Pattern requires N agents to independently discover it |
| **Success Tracking** | Monitor if shared patterns actually work in practice |
| **Decay** | Unused knowledge degrades over 30 days |
| **Poisoning Detection** | Anomaly detection on KB (sudden spikes) |

### Conflict Resolution

```
Agent A shares: "Use XPath for dynamic tables"
Agent B shares: "Avoid XPath, use CSS selectors"

         │
         ▼
┌─────────────────────────────────────┐
│  Master Agent receives conflict     │
│  - Checks success rates: A=72%, B=68% │
│  - Runs A/B test with 100 trials   │
│  - Decides: CSS preferred, XPath   │
│    allowed for specific cases      │
└─────────────────────────────────────┘
         │
         ▼
Both agents receive: "Context-specific guidance"
  - General: CSS selectors
  - Special case: XPath for React virtualized tables
```

---

## 3. Feishu User Collaboration (Oracle Recommendation)

### Current Feishu Adapter Issues (Critical Bugs to Fix)

| Issue | Location | Fix |
|-------|----------|------|
| **Timeout bug** | Line 25: `30 * 1000000000` nanoseconds | Change to `30 * time.Second` |
| **Legacy API endpoint** | Line 26: `/bot/v2/hook` | Change to `/im/v1/messages` |
| **Hardcoded receive_id** | Line 49: `"open_id"` | Store per-conversation in session |
| **No webhook receiver** | Line 34: `Start()` returns nil | Implement HTTP handler |
| **Empty Stop()** | Line 38: `Stop()` returns nil | Add graceful shutdown |

### Message Routing: Master Dispatcher (Recommended)

```
Feishu Message → Webhook Handler → Master Dispatcher
                                      ↓
                             ┌─────────┴────────┐
                             │  Intent Classifier (lightweight)  │
                             └─────────┬────────┘
                                       │
                ┌────────────────────────────┼─────────────────────────────┐
                │                            │                             │
                ▼                            ▼                             ▼
        [Analyzer Agent]           [Planner Agent]              [Executor Agent]
```

**Key decision: Stateful routing** - Each user conversation maintains a `ConversationContext` with:
- Current workflow phase (analyze → plan → generate → execute → report)
- Active task ID for feedback linkage
- Last active agent for "continue" requests

### User Experience: Progressive Transparency

**Recommended: Unified Face + Optional Expansion**

| UX Pattern | When to Use | Example |
|-----------|-------------|---------|
| **Default view** | All interactions | Single bot messages, agent mentions hidden |
| **Progress cards** | During execution | Feishu interactive card with progress bar |
| **On-demand transparency** | User asks "show agents" | Reveals agent activity |
| **Rich media cards** | Key milestones | Detailed status, screenshots, buttons |

**Feishu Card Structure for Progress:**
```json
{
  "msg_type": "interactive",
  "card": {
    "header": {"title": {"tag": "plain_text", "content": "🧪 Test Automation"}},
    "elements": [
      {"tag": "markdown", "content": "**Analyzing requirements...**"},
      {"tag": "progress", "value": 25, "percentage": "25%"},
      {"tag": "note", "elements": [{"tag": "plain_text", "content": "2 of 5 agents active"}]}
    ]
  }
}
```

### Feedback Collection: Milestone + Reaction Hybrid

**Recommended: Sparse Reactions + Structured Commands at Key Milestones**

| Feedback Type | When | Mechanism |
|-------------|------|----------|
| **End-of-phase reactions** | After each agent phase completes | Feishu reaction (👍👎) |
| **Explicit corrections** | On-demand via `/fix <agent> <issue>` | Text command |
| **Quality rating** | On final report delivery | Interactive buttons |
| **Never** | Continuous rating every message | Anti-pattern |

**Linking feedback to agents:**
- Each task has a unique `execution_id`
- Master logs which agent produced which output
- Feedback metadata: `{execution_id, agent_id, user_id, rating, timestamp}`
- Enables reputation-weighted learning

**Avoiding feedback fatigue:**
- Maximum 1 feedback prompt per workflow phase
- Only prompt after significant milestones (not every sub-agent message)
- Users can disable feedback entirely

### Session Management: Hybrid with Master Aggregation

```
User Session (Feishu context):
├── conversation_history: [User messages, synthesized responses]
├── active_task_id: "task-123"
├── workflow_phase: "executing"
└── execution_contexts: {
    "analyzer": {...},
    "planner": {...},
    "executor": {...}
}
```

**Context window management:**
- Master maintains condensed user-facing history (last 10 exchanges)
- Sub-agent contexts stored separately, summarized to Master
- Master periodically synthesizes: "Analyzer found 12 features, Planner created 5 test scenarios"
- Old sub-agent context evicted after phase completion

### Webhook Implementation: Security + Reliability

**Key requirements:**

1. **Authentication**: Verify Feishu signature (X-Feishu-Signature header)
2. **Idempotency**: Use `message_id` deduplication
3. **Rate limiting**: Token bucket, 20 messages/second per tenant
4. **Timeout fix**: 30 minutes → 30 seconds
5. **Dynamic `open_id`**: Store per-conversation

### Progress Update Flow (Already Partially Implemented)

The `msgprotocol/router.go` already has infrastructure:

```go
// Agents publish progress
router.Publish(TopicTaskProgress, map[string]interface{}{
    "task_id": "task-123",
    "agent_id": "analyzer",
    "phase": "analyzing",
    "progress": 0.5,
    "message": "Found 12 UI elements",
})

// Master subscribes and aggregates
router.Subscribe(TopicTaskProgress, func(msg map[string]interface{}) error {
    aggregator.UpdateProgress(msg)
    feishuAdapter.SendProgressCard(userID, aggregator.GetSummary())
    return nil
})
```

### Message Flood Prevention (Critical for 9 Agents)

```go
// In Master Aggregator
type Aggregator struct {
    mu           sync.Mutex
    updateThrottle time.Duration // 5 seconds minimum between Feishu updates
    pendingUpdates map[string]*Update
}

// Batch updates, send combined card every 5 seconds max
func (a *Aggregator) OnAgentProgress(agentID string, progress float64) {
    a.mu.Lock()
    defer a.mu.Unlock()
    a.pendingUpdates[agentID] = &Update{progress, time.Now()}
    // Debounced send to Feishu
}
```

### Realistic Latency Estimate

| User Action | Latency | Reason |
|------------|---------|--------|
| User sends message → Feishu webhook received | 100-500ms | Network + Feishu processing |
| Webhook → Master routing decision | 10-50ms | Intent classification if used |
| Master → First agent starts | 200-500ms | LLM inference for task decomposition |
| Agent publishes first progress | 1-5s | LLM analysis/generation time |
| **User sees first response** | **2-6 seconds** | End-to-end estimate |

---

## 4. Phasing Recommendation (Oracle Confirmed)

### V1 (Core - 2-3 months)

**Scope:**
- ✅ Hierarchical master-sub with 9 agents
- ✅ Feishu webhook + basic routing
- ✅ Core 3 agents (Analyzer, Planner, Executor)
- ✅ Basic progress visibility (text updates + simple card)
- ✅ Rest-for-one failure handling with checkpoints
- ✅ Fixed bugs in Feishu adapter

**Deliverable**: Users can send "Test login" and see "Working on it..." + final results.

### V2 (Enhanced - 2-3 months after V1)

**Scope:**
- ✅ Rule-based adaptation (Level 1 of adaptation pyramid)
- ✅ Implicit human feedback integration (passive signals)
- ✅ Rich progress cards (agent status, progress bars, screenshots)
- ✅ Federated knowledge base (read-only, populated manually)
- ✅ Feedback collection with reputation
- ✅ Session management (per-user conversation history)

**Deliverable**: Users see real-time progress, can rate results, can correct agent behavior.

### V3 (Advanced - 4-6 months after V1)

**Scope:**
- ✅ Bayesian optimization for hyperparameters
- ✅ Explicit feedback integration with reputation
- ✅ Experience sharing (agents publish/learn)
- ✅ Agent reputation and trust system
- ✅ Cross-tenant knowledge sharing

**Deliverable**: Agents improve over time based on feedback, share learnings.

### V4+ (Future, conditional on V2/V3 success)

**Scope:**
- ✅ Offline RL training from accumulated data
- ✅ Pure P2P communication (if value proven)
- ✅ Self-evolution models deployed

---

## 5. Risk Assessment (Oracle Identified)

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| **UX Complexity** (users overwhelmed) | Medium | High | Progressive disclosure, default to simple |
| **Message Flood** (notification spam) | High | High | Throttle at Master, batch updates, user notification settings |
| **Context Bloat** (window saturation) | Medium | Medium | Summarization, eviction policy, per-phase cleanup |
| **Feedback Quality** (noise > signal) | High | Medium | Reputation weighting, minimum threshold for learning |
| **Feishu Dependency** (downtime = unusable) | Low | Critical | Health check, graceful degradation, user notification |
| **RL diverges/breaks** | Medium | High | Hard constraints on action space; rollback capability |
| **Knowledge base corruption** | Low | Critical | Backup/restore; validation before propagation |

### Specific Mitigations

**UX Complexity Mitigation:**
- Default: Simple aggregated progress
- Power user: Real-time agent breakdown
- User control: Notification settings

**Message Flood Mitigation:**
- Master throttles Feishu updates to max every 5 seconds
- Batch agent progress into single card
- User can disable real-time updates

**Context Bloat Mitigation:**
- Master maintains condensed history (last 10 exchanges)
- Sub-agent contexts stored separately, summarized
- Periodic eviction of old contexts

**Feedback Quality Mitigation:**
- Reputation-weighted feedback aggregation
- Minimum threshold before applying feedback
- Feedback decay (old feedback less relevant)

---

## Oracle CONFIRMED Recommendations Summary

| Question | Answer |
|----------|--------|
| **Best pattern for 9 agents?** | Federated Hybrid: Master for policy + Federated KB for experience |
| **Experience sharing?** | Persistent federated knowledge base with trust-weighted reputation |
| **RL practical?** | Rule-based + Offline RL (not pure online RL) |
| **Human feedback?** | Sampled + implicit + reputation-weighted |
| **Feishu routing?** | Master Dispatcher with stateful conversation context |
| **Feishu UX?** | Progressive transparency (default simple, optional detail) |
| **Phasing?** | V1 (hierarchical + basic Feishu) → V2 (adaptation + feedback) → V3 (experience sharing) |

---

## STILL PENDING: Oracle's First Critical Question - UPDATED

**Q1: Expected concurrent sessions and state sharing needs (UPDATED)**

**User's Answer (CONFIRMED)**:
- **Concurrent Scale**: B) 中并发（50-500），部分共享
- **Master Role**: 单一，只负责方向性决策（策略协调）
- **Same-Class Agents**: 同类可以有多个并行工作并共享知识
- **Different-Class Agents**: 通过去中心化通信沟通和任务分配（不是通过Master中转）

**New Requirements (BEYOND Oracle's Initial Recommendation)**:
- ✅ Oracle推荐：联邦知识库（定期同步）
- ❌ 用户新需求：**实时去中心化P2P通信**（不同类Agents之间）
- ✅ Master负责策略和方向性决策
- ✅ 同类Agents可并行并共享知识
- ✅ 不同类Agents需要直接通信（任务分配、协调、经验分享）

**Clarification Needed from Oracle**:
1. 联邦混合模式需要调整吗？（实时P2P vs. 定期联邦同步）
2. 不同类Agents之间的去中心化通信如何设计？（P2P mesh, Gossip协议, 其他？）
3. 如何处理去中心化通信中的冲突和信任？（Master作为最终仲裁者？还是完全去中心化？）
4. 状态共享策略？（50-500并发，部分共享 - 具体哪些状态共享？）

---

## Next Steps After All Decisions Confirmed

1. **Oracle Re-Consultation (UPDATED REQUIREMENTS)**:
   - 如何平衡Master策略协调与去中心化P2P通信？
   - 同类多Agent并行 + 跨类P2P通信的架构设计？
   - 实时P2P vs. 联邦知识库同步的权衡？

2. **Create Comprehensive Work Plan** (Prometheus planning workflow):
   - Wire existing scaffolding to Runtime
   - Implement Feishu webhook + routing + progress cards
   - Implement core agents with P2P communication
   - Fix critical bugs in Feishu adapter
   - Follow Prometheus planning workflow with maximum parallelism
   - Break down into waves with 5-8 tasks per wave

3. **User confirms all decisions** before work plan generation

---

## Next Steps

1. **User Answer Oracle's Critical Question**: Expected concurrent test sessions and state sharing needs

2. **Oracle Re-Consultation** (CRITICAL - NEW REQUIREMENTS ADDED):
   - **UPDATED**: Added Feishu user collaboration scenario
   - How to reconcile hierarchical master-sub with decentralized communication?
   - Feasibility and design of RL-based self-evolution for test automation?
   - How to incorporate human-in-the-loop feedback into agent learning?
   - Architecture for experience sharing between agents?
   - Knowledge representation and trust mechanisms for decentralized communication?
   - **NEW**: How to design Feishu integration for multi-agent system?
     - Message routing strategy for 9 agents?
     - User experience for showing multi-agent coordination?
     - Feedback collection mechanism via Feishu?
     - Session management across multiple agents?
     - How to show parallel agent work in single chat?

3. **Confirm/Refine All Decisions**:
   - Review original Oracle recommendations
   - Understand new requirements' impact on architecture
   - Balance between coordination and flexibility

4. **Create Work Plan** (after all decisions confirmed):
   - Wire existing scaffolding to Runtime
   - Implement Feishu webhook + routing
   - Implement core 3 agents (V1.0)
   - Follow Prometheus planning workflow with maximum parallelism
