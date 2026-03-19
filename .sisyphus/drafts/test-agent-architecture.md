# 测试Agent架构设计方案

## 需求确认

| 需求项 | 选择 |
|--------|------|
| 部署环境 | 单主机部署 |
| IM渠道 | 全部支持 (Telegram/Discord/微信/WhatsApp等) |
| 测试目标 | Web + iOS + Android |
| 记忆存储 | Markdown + SQLite |

---

## 1. 系统架构总览

### 1.1 整体架构图

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              TestAgent Gateway (Go)                              │
│  ┌─────────────────────────────────────────────────────────────────────────────┐│
│  │                           WebSocket API (:18789)                            ││
│  │   { "type": "req/resp/event", "method": "...", "params": {...} }           ││
│  └─────────────────────────────────────────────────────────────────────────────┘│
│                                                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐│
│  │   Channel   │  │    Agent    │  │   Memory    │  │      MCP Registry       ││
│  │   Manager   │  │   Runtime   │  │   System    │  │                         ││
│  │             │  │             │  │             │  │  ┌─────┐ ┌─────┐ ┌─────┐│
│  │ Telegram    │  │ Session     │  │ Short-term  │  │  │Web  │ │ iOS │ │Andr ││
│  │ Discord     │  │ Skills      │  │ Long-term   │  │  │Pwrit│ │Xcrun│ │ ADB ││
│  │ WhatsApp    │  │ Tools       │  │ SQLite      │  │  └─────┘ └─────┘ └─────┘│
│  │ WeChat      │  │ Loop       │  │ Markdown    │  │                         ││
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────────────────┘│
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────────┐│
│  │                        Testing Engine                                        ││
│  │   Analyzer → Explorer → Planner → Generator → Executor → Reporter           ││
│  └─────────────────────────────────────────────────────────────────────────────┘│
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────────┐│
│  │                           Storage Layer                                      ││
│  │   SQLite (projects, features, testcases) + Markdown (memory, reports)       ││
│  └─────────────────────────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────────────────────┘
           │                              │                              │
           ▼                              ▼                              ▼
    ┌─────────────┐              ┌─────────────┐              ┌─────────────┐
    │  React UI   │              │  CLI Tool   │              │  WebChat   │
    │  (浏览器)   │              │  (终端)     │              │  (IM入口)  │
    └─────────────┘              └─────────────┘              └─────────────┘
```

---

## 2. 核心模块设计

### 2.1 Gateway (Go后端) 目录结构

```
backend/
├── cmd/
│   └── gateway/
│       └── main.go                 # 入口：openclaw gateway
├── internal/
│   ├── gateway/
│   │   ├── server.go               # WebSocket服务器 (gorilla/websocket)
│   │   ├── protocol.go             # 协议定义 (JSON-RPC风格)
│   │   ├── handler.go              # 请求处理
│   │   └── events.go               # 事件定义
│   │
│   ├── channel/                    # IM渠道管理
│   │   ├── manager.go              # 渠道管理器接口
│   │   ├── telegram/
│   │   │   ├── client.go           # Bot API调用
│   │   │   └── handler.go          # 消息处理
│   │   ├── discord/
│   │   │   ├── client.go
│   │   │   └── handler.go
│   │   ├── whatsapp/
│   │   │   ├── client.go           # Baileys库
│   │   │   └── handler.go
│   │   └── wechat/
│   │       ├── client.go           # wechaty/go-wxwork
│   │       └── handler.go
│   │
│   ├── agent/                      # Agent核心
│   │   ├── runtime.go              # 运行时
│   │   ├── loop.go                 # AI循环 (LLM调用 + Tool执行)
│   │   ├── context.go              # 上下文组装
│   │   ├── session.go              # 会话管理 (OpenClaw风格)
│   │   ├── memory.go               # 记忆接口
│   │   ├── skills/                 # Skills系统
│   │   │   ├── loader.go           # Skill发现/加载
│   │   │   ├── registry.go         # Skill注册表
│   │   │   └── skill.go            # Skill定义
│   │   └── tools/                  # 内置工具
│   │       ├── registry.go
│   │       └── memory_tools.go
│   │
│   ├── mcp/                        # MCP协议支持
│   │   ├── registry.go             # MCP工具注册
│   │   ├── executor.go             # 工具执行器
│   │   ├── protocol.go             # MCP协议解析
│   │   └── servers/                # 内置MCP服务器
│   │       ├── browser/            # Playwright MCP
│   │       │   ├── server.go
│   │       │   ├── navigate.go
│   │       │   ├── screenshot.go
│   │       │   └── evaluate.go
│   │       ├── ios/                 # iOS设备控制
│   │       │   ├── server.go
│   │       │   ├── device.go
│   │       │   └── automation.go
│   │       └── android/            # Android设备控制
│   │           ├── server.go
│   │           ├── device.go
│   │           └── automation.go
│   │
│   ├── testing/                    # 测试引擎
│   │   ├── engine.go               # 测试引擎入口
│   │   ├── analyzer/               # 需求分析
│   │   │   ├── analyzer.go
│   │   │   └── parser.go           # 需求解析
│   │   ├── explorer/               # 功能点遍历
│   │   │   ├── explorer.go
│   │   │   ├── dom_walker.go       # DOM遍历 (BFS/DFS)
│   │   │   └── element_finder.go   # 元素查找
│   │   ├── planner/                # 测试规划
│   │   │   ├── planner.go
│   │   │   ├── strategy.go         # 测试策略
│   │   │   └── coverage.go         # 覆盖率分析
│   │   ├── generator/              # 用例生成
│   │   │   ├── generator.go
│   │   │   ├── template.go         # 用例模板
│   │   │   └── validator.go        # 用例验证
│   │   ├── executor/               # 用例执行
│   │   │   ├── executor.go
│   │   │   ├── runner.go           # 执行器
│   │   │   └── reporter.go         # 结果收集
│   │   └── reporter/               # 报告生成
│   │       ├── reporter.go
│   │       ├── markdown.go         # Markdown报告
│   │       └── json.go             # JSON报告
│   │
│   ├── memory/                     # 记忆系统 (OpenClaw风格)
│   │   ├── memory.go               # 入口
│   │   ├── short_term.go           # 短期记忆 (会话)
│   │   ├── long_term.go            # 长期记忆 (项目)
│   │   ├── file_store.go           # Markdown文件存储
│   │   ├── search.go               # 搜索 (BM25)
│   │   └── compaction.go           # 上下文压缩
│   │
│   └── storage/                    # 数据存储
│       ├── db.go                   # SQLite连接
│       ├── project.go              # 项目CRUD
│       ├── feature.go              # 功能点CRUD
│       ├── testcase.go             # 测试用例CRUD
│       └── session.go              # 会话存储
│
├── pkg/
│   └── types/
│       ├── types.go                # 基础类型
│       ├── project.go
│       ├── testcase.go
│       ├── mindmap.go              # 脑图数据结构
│       └── mcp.go
│
├── configs/
│   └── config.go                   # 配置管理
│
├── workspace/                      # 工作空间
│   └── {project-id}/
│       ├── MEMORY.md               # 长期记忆
│       ├── memory/                 # 短期记忆
│       │   └── YYYY-MM-DD.md
│       ├── features/              # 功能点数据
│       ├── testcases/             # 测试用例
│       └── reports/               # 测试报告
│
├── skills/                         # Skills (可插拔)
│   ├── SKILL.md                   # Skill定义格式
│   ├── test-planning/             # 测试规划Skill
│   ├── test-execution/            # 测试执行Skill
│   ├── browser-automation/        # 浏览器自动化Skill
│   ├── mobile-automation/        # 移动端自动化Skill
│   └── report-generation/         # 报告生成Skill
│
└── go.mod
```

### 2.2 前端 (React) 目录结构

```
frontend/
├── src/
│   ├── components/
│   │   ├── Chat/                   # 聊天界面
│   │   │   ├── ChatWindow.tsx      # 主聊天窗口
│   │   │   ├── MessageBubble.tsx  # 消息气泡
│   │   │   ├── InputArea.tsx      # 输入区域
│   │   │   └── TypingIndicator.tsx
│   │   │
│   │   ├── MindMap/                # 脑图可视化
│   │   │   ├── MindMapCanvas.tsx  # React Flow画布
│   │   │   ├── FunctionNode.tsx   # 功能点节点
│   │   │   ├── TestCaseNode.tsx   # 测试用例节点
│   │   │   ├── RootNode.tsx       # 根节点
│   │   │   ├── MindMapControls.tsx
│   │   │   └── MindMapPanel.tsx   # 侧边栏
│   │   │
│   │   ├── Project/                 # 项目管理
│   │   │   ├── ProjectList.tsx
│   │   │   ├── ProjectCard.tsx
│   │   │   └── ProjectDetail.tsx
│   │   │
│   │   ├── TestCase/               # 测试用例
│   │   │   ├── TestCaseList.tsx
│   │   │   ├── TestCaseEditor.tsx
│   │   │   └── TestCaseDetail.tsx
│   │   │
│   │   ├── Report/                 # 测试报告
│   │   │   ├── ReportView.tsx
│   │   │   ├── Summary.tsx
│   │   │   ├── TestResultChart.tsx
│   │   │   └── ReportExport.tsx
│   │   │
│   │   └── Layout/
│   │       ├── Sidebar.tsx
│   │       ├── Header.tsx
│   │       └── Layout.tsx
│   │
│   ├── hooks/
│   │   ├── useWebSocket.ts         # WebSocket连接
│   │   ├── useMindMap.ts           # 脑图状态管理
│   │   ├── useProject.ts           # 项目数据
│   │   └── useTestExecution.ts     # 测试执行状态
│   │
│   ├── stores/
│   │   ├── chatStore.ts            # Zustand: 聊天状态
│   │   ├── projectStore.ts         # 项目状态
│   │   ├── mindMapStore.ts         # 脑图状态
│   │   └── executionStore.ts       # 执行状态
│   │
│   ├── api/
│   │   ├── client.ts               # WebSocket客户端
│   │   ├── methods.ts             # API方法定义
│   │   └── types.ts               # 请求/响应类型
│   │
│   ├── pages/
│   │   ├── Dashboard.tsx
│   │   ├── Chat.tsx
│   │   ├── ProjectDetail.tsx
│   │   ├── MindMapEditor.tsx
│   │   └── Reports.tsx
│   │
│   ├── utils/
│   │   ├── mindmap.ts             # 脑图工具函数
│   │   ├── websocket.ts
│   │   └── formatters.ts
│   │
│   ├── App.tsx
│   └── main.tsx
│
├── package.json
├── tsconfig.json
├── vite.config.ts
└── tailwind.config.js
```

---

## 3. 核心数据结构

### 3.1 项目与测试数据模型

```go
// 项目
type Project struct {
    ID          string    `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    Description string    `json:"description" db:"description"`
    Background  string    `json:"background"` // 业务背景 (存入Markdown)
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// 功能点 (树形结构)
type Feature struct {
    ID          string    `json:"id" db:"id"`
    ProjectID   string    `json:"project_id" db:"project_id"`
    Name        string    `json:"name" db:"name"`
    Description string    `json:"description" db:"description"`
    ParentID    *string   `json:"parent_id" db:"parent_id"`
    Path        string    `json:"path"`         // DOM路径 / App路径
    Status      string    `json:"status"`       // analyzed/planned/tested
    Priority    int       `json:"priority"`     // 优先级
    
    // 运行时
    Children    []Feature `json:"children,omitempty"`
    TestCases   []string  `json:"test_case_ids,omitempty"`
}

// 测试用例
type TestCase struct {
    ID          string     `json:"id" db:"id"`
    ProjectID   string     `json:"project_id" db:"project_id"`
    FeatureID   string     `json:"feature_id" db:"feature_id"`
    Name        string     `json:"name" db:"name"`
    Description string     `json:"description" db:"description"`
    Type        string     `json:"type"`        // unit/integration/e2e/manual/automated
    Priority    string     `json:"priority"`     // P0/P1/P2/P3
    Precondition string    `json:"precondition"`
    Steps       []TestStep `json:"steps"`
    Expected    string     `json:"expected"`
    Status      string     `json:"status"`       // pending/running/passed/failed/blocked
    
    // 执行结果
    Results     []TestResult `json:"results,omitempty"`
    LastRunAt   *time.Time   `json:"last_run_at,omitempty"`
}

type TestStep struct {
    Order  int    `json:"order"`
    Action string `json:"action"`   // click/input/switch/verify/wait
    Target string `json:"target"`   // selector/xpath/coordinates
    Value  string `json:"value"`
}

type TestResult struct {
    ID        string    `json:"id"`
    RunAt     time.Time `json:"run_at"`
    Status    string    `json:"status"`   // pass/fail/error
    Duration  int64     `json:"duration"`  // ms
    Output    string    `json:"output"`    // 日志/截图
    Error     string    `json:"error,omitempty"`
}

// 测试报告
type TestReport struct {
    ID          string    `json:"id"`
    ProjectID   string    `json:"project_id"`
    RunID       string    `json:"run_id"`       // 本次运行ID
    CreatedAt   time.Time `json:"created_at"`
    
    Summary     ReportSummary `json:"summary"`
    Features    []FeatureResult `json:"features"`
    TestCases   []TestCaseResult `json:"test_cases"`
    MindMap     MindMapData    `json:"mind_map"`   // 脑图快照
    ExportPath  string        `json:"export_path"`
}

type ReportSummary struct {
    Total      int     `json:"total"`
    Passed     int     `json:"passed"`
    Failed     int     `json:"failed"`
    Blocked    int     `json:"blocked"`
    PassRate   float64 `json:"pass_rate"`
    Duration   int64   `json:"duration"`  // ms
}
```

### 3.2 脑图数据模型

```typescript
// 前端脑图数据结构 (React Flow兼容)
interface MindMapData {
  nodes: MindMapNode[];
  edges: MindMapEdge[];
}

interface MindMapNode {
  id: string;
  type: 'root' | 'function' | 'feature' | 'testcase';
  position: { x: number; y: number };
  data: {
    label: string;
    description?: string;
    status: 'pending' | 'running' | 'passed' | 'failed';
    testCaseId?: string;
    featureId?: string;
    priority?: string;
    icon?: string;
  };
}

interface MindMapEdge {
  id: string;
  source: string;
  target: string;
  type: 'smoothstep';
  animated?: boolean;
  label?: string;
}

// 节点状态样式映射
const NODE_STATUS_STYLE = {
  pending: { borderColor: '#94a3b8', bgColor: '#f1f5f9' },
  running: { borderColor: '#3b82f6', bgColor: '#dbeafe', animated: true },
  passed:  { borderColor: '#22c55e', bgColor: '#dcfce7' },
  failed:  { borderColor: '#ef4444', bgColor: '#fee2e2' },
};
```

---

## 4. 协议设计 (WebSocket)

### 4.1 消息格式

```json
// 请求
{ "type": "req", "id": "uuid", "method": "project.create", "params": { ... } }

// 响应
{ "type": "res", "id": "uuid", "ok": true, "payload": { ... } }
{ "type": "res", "id": "uuid", "ok": false, "error": { "code": 500, "message": "..." } }

// 事件 (服务端推送)
{ "type": "event", "event": "agent.thinking", "payload": { "message": "..." } }
{ "type": "event", "event": "test.running", "payload": { "testCaseId": "...", "status": "running" } }
```

### 4.2 核心API方法

| 方法 | 说明 | 参数 |
|------|------|------|
| `project.list` | 获取项目列表 | - |
| `project.create` | 创建项目 | `{name, description}` |
| `project.get` | 获取项目详情 | `{id}` |
| `feature.list` | 获取功能点列表 | `{projectId}` |
| `feature.create` | 创建功能点 | `{projectId, name, parentId}` |
| `testcase.list` | 获取测试用例 | `{projectId, featureId?}` |
| `testcase.create` | 创建测试用例 | `{...}` |
| `testcase.run` | 执行测试用例 | `{testCaseId}` |
| `testcase.runBatch` | 批量执行 | `{testCaseIds[]}` |
| `testing.analyze` | 分析需求 | `{projectId, requirement}` |
| `testing.plan` | 生成测试计划 | `{projectId, features[]}` |
| `testing.execute` | 执行测试 | `{projectId, planId}` |
| `report.generate` | 生成报告 | `{projectId, runId}` |
| `report.export` | 导出报告 | `{reportId, format}` |
| `memory.search` | 搜索记忆 | `{query}` |
| `memory.write` | 写入记忆 | `{content, type}` |

---

## 5. 记忆系统设计 (OpenClaw风格)

### 5.1 记忆层级

```
┌─────────────────────────────────────────────────────────┐
│                   Long-term Memory                      │
│  ┌─────────────────────────────────────────────────────┐│
│  │  MEMORY.md (项目背景、业务规则、测试策略)          ││
│  │  workspace/{project-id}/MEMORY.md                  ││
│  └─────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────┘
                          ▲
                          │ 写入
┌─────────────────────────────────────────────────────────┐
│                   Short-term Memory                     │
│  ┌─────────────────────────────────────────────────────┐│
│  │  memory/YYYY-MM-DD.md (每日测试活动日志)           ││
│  │  workspace/{project-id}/memory/YYYY-MM-DD.md      ││
│  └─────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────┘
                          ▲
                          │ 写入
┌─────────────────────────────────────────────────────────┐
│                    Session Memory                        │
│  ┌─────────────────────────────────────────────────────┐│
│  │  当前会话的上下文 (LLM context window)              ││
│  │  - 会话历史 (messages)                              ││
│  │  - 当前任务状态                                    ││
│  │  - 工具执行结果                                    ││
│  └─────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────┘
```

### 5.2 记忆工作流

```
1. 会话开始
   ↓
2. 加载 MEMORY.md (长期记忆) + 今日.md (短期记忆)
   ↓
3. 会话进行中
   - 每次LLM调用前：注入记忆到context
   - 重要信息：自动/手动写入 memory/YYYY-MM-DD.md
   ↓
4. 会话结束 / 上下文压缩
   - 触发 memory flush
   - 将重要信息从 Session → memory/YYYY-MM-DD.md
   - 将持久信息从 memory → MEMORY.md
   ↓
5. 搜索记忆
   - memory_search 工具：BM25全文搜索
   - 返回相关片段 + 文件路径 + 行号
```

---

## 6. MCP工具设计

### 6.1 工具注册机制

```go
// MCP工具定义
type MCPTool struct {
    Name        string                 `json:"name"`
    Description string                 `json:"description"`
    InputSchema map[string]interface{} `json:"inputSchema"`
    Handler     ToolHandler            `json:"-"`
}

type ToolHandler func(ctx context.Context, params map[string]interface{}) (interface{}, error)

// 工具类别
const (
    ToolBrowser  = "browser"   // Web自动化
    ToolMobile   = "mobile"    // 移动端自动化
    ToolSystem   = "system"    // 系统操作
    ToolAI       = "ai"        // AI能力
)
```

### 6.2 内置MCP工具

#### Browser工具 (Playwright)
| 工具名 | 说明 | 参数 |
|--------|------|------|
| `browser.navigate` | 导航URL | `url` |
| `browser.screenshot` | 截图 | `selector?, fullPage?` |
| `browser.click` | 点击元素 | `selector` |
| `browser.input` | 输入文本 | `selector, value` |
| `browser.select` | 选择下拉 | `selector, value` |
| `browser.wait` | 等待 | `selector, timeout` |
| `browser.evaluate` | 执行JS | `script` |
| `browser.getHTML` | 获取HTML | `selector` |
| `browser.findElements` | 查找元素 | `selector, strategy` |

#### iOS工具 (XCRun + WebDriverAgent)
| 工具名 | 说明 | 参数 |
|--------|------|------|
| `ios.launch` | 启动App | `bundleId` |
| `ios.tap` | 点击坐标 | `x, y` |
| `ios.swipe` | 滑动 | `x1, y1, x2, y2` |
| `ios.input` | 输入文本 | `text` |
| `ios.screenshot` | 截图 | - |
| `ios.tree` | 获取UI树 | - |
| `ios.element` | 查找元素 | `predicate` |

#### Android工具 (ADB + UIAutomator2)
| 工具名 | 说明 | 参数 |
|--------|------|------|
| `android.launch` | 启动App | `package, activity` |
| `android.tap` | 点击坐标 | `x, y` |
| `android.swipe` | 滑动 | `x1, y1, x2, y2` |
| `android.input` | 输入文本 | `text` |
| `android.screenshot` | 截图 | - |
| `android.dump` | 获取XML树 | - |
| `android.element` | 查找元素 | `resourceId, text, class` |

---

## 7. 测试工作流设计

### 7.1 完整工作流

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                         用户发送测试需求                                       │
│  "测试登录功能，包括正常登录、错误密码、忘记密码"                              │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                         1. 需求分析 (Analyzer)                               │
│  - 解析需求文本                                                              │
│  - 提取测试目标、功能点                                                       │
│  - 识别测试类型 (功能/性能/安全)                                              │
│  输出: { targets: ["登录", "密码找回"], types: ["功能"] }                    │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                         2. 功能点遍历 (Explorer)                              │
│  - 启动目标应用 (Web浏览器/iOS模拟器/Android模拟器)                          │
│  - BFS遍历UI: 页面 → 组件 → 功能                                             │
│  - 记录每个功能的路径、状态、交互方式                                         │
│  输出: Feature树 + DOM/App路径                                               │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                         3. 测试规划 (Planner)                                │
│  - 分析功能点                                                                │
│  - 确定测试策略 (正向/逆向/边界/性能)                                         │
│  - 计算覆盖率                                                                │
│  输出: TestPlan { features[], strategies[], coverage }                      │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                         4. 用例生成 (Generator)                               │
│  - 为每个功能点生成测试用例                                                   │
│  - 撰写步骤、预期结果                                                        │
│  - 挂载到脑图叶子节点                                                         │
│  输出: TestCase[] + 更新MindMap                                              │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                         5. 用例执行 (Executor)                                │
│  - 按优先级执行                                                              │
│  - 调用MCP工具 (browser/ios/android)                                         │
│  - 收集结果、截图、日志                                                       │
│  输出: TestResult[] + 执行状态                                               │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                         6. 报告生成 (Reporter)                                │
│  - 汇总结果                                                                  │
│  - 生成Markdown/JSON报告                                                      │
│  - 生成脑图快照                                                               │
│  输出: TestReport + MindMap快照                                              │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   ▼
                         ┌─────────────────┐
                         │  输出测试报告    │
                         │  (Markdown/UI)  │
                         └─────────────────┘
```

### 7.2 脑图示例

```
                              ┌──────────────────┐
                              │  用户登录功能    │  ← Root
                              └────────┬─────────┘
                                       │
                    ┌──────────────────┼──────────────────┐
                    │                  │                  │
            ┌───────▼───────┐  ┌──────▼──────┐  ┌──────▼──────┐
            │ 账号密码登录   │  │ 短信验证码登录 │  │ 第三方登录  │
            └───────┬───────┘  └──────┬───────┘  └──────┬───────┘
                    │                  │                  │
         ┌──────────┼──────────┐       │                  │
         │          │          │       │                  │
   ┌─────▼────┐ ┌──▼──┐ ┌────▼────┐   │                  │
   │正常登录  │ │错误密码│ │锁定账户 │   │                  │
   └─────┬────┘ └──┬──┘ └────┬────┘   │                  │
         │         │         │         │                  │
   ┌─────▼────┐ ┌──▼──┐ ┌───▼────┐   │                  │
   │TC001    │ │TC002 │ │TC003  │   │                  │
   │✓ passed │ │✓pass │ │✓ pass │   │                  │
   └─────────┘ └─────┘ └───────┘   │                  │
                                   │                  │
                             ┌─────▼─────┐
                             │TC004      │
                             │✓ passed   │
                             └───────────┘
```

---

## 8. Skills设计

### 8.1 Skill结构 (参考OpenClaw)

```
skills/
├── SKILL.md                    # Skill定义 (可选)
└── {skill-name}/
    ├── SKILL.md                # 必须: 名称 + 描述 + 使用场景
    ├── references/             # 可选: 参考文档
    │   └── guide.md
    ├── scripts/                # 可选: 可执行脚本
    │   └── generate.py
    └── assets/                 # 可选: 资源文件
        └── template.md
```

### 8.2 SKILL.md格式

```yaml
---
name: test-login-feature
description: "用户登录功能测试。使用当：用户要求测试登录功能，包括正常登录、异常处理、账户锁定等。"
metadata:
  openclaw:
    emoji: "🔐"
    requires:
      bins: ["playwright", "xcrun", "adb"]
---

## 功能点

1. 正常登录
2. 错误密码
3. 账户锁定
4. 忘记密码

## 测试策略

- 正向测试：有效账号密码 → 登录成功
- 逆向测试：无效密码 → 错误提示
- 边界测试：空密码、最大长度

## 执行步骤

1. 打开登录页面
2. 输入账号密码
3. 点击登录按钮
4. 验证结果
```

---

## 9. 实施计划

### Phase 1: 基础设施 (2周)
- [ ] Go后端项目初始化
- [ ] WebSocket服务器实现
- [ ] SQLite数据库设计
- [ ] 配置管理
- [ ] 日志系统

### Phase 2: 核心功能 (3周)
- [ ] IM渠道管理器 (Telegram/Discord示例)
- [ ] Agent运行时 + Session管理
- [ ] 记忆系统 (Markdown + SQLite)
- [ ] Skills加载器

### Phase 3: MCP工具 (2周)
- [ ] MCP协议支持
- [ ] Browser MCP服务器 (Playwright)
- [ ] iOS MCP服务器 (XCRun)
- [ ] Android MCP服务器 (ADB)

### Phase 4: 测试引擎 (3周)
- [ ] 需求分析器
- [ ] 功能点遍历器
- [ ] 测试规划器
- [ ] 用例生成器
- [ ] 用例执行器
- [ ] 报告生成器

### Phase 5: 前端 (3周)
- [ ] React项目初始化
- [ ] WebSocket客户端
- [ ] 聊天界面
- [ ] 脑图组件 (React Flow)
- [ ] 项目管理界面
- [ ] 测试报告界面

### Phase 6: 集成与测试 (2周)
- [ ] 端到端测试
- [ ] 性能优化
- [ ] 文档编写
- [ ] 部署配置

---

## 10. 技术选型总结

| 组件 | 选型 | 版本/备注 |
|------|------|----------|
| 后端框架 | Go + standard library | Go 1.21+ |
| WebSocket | gorilla/websocket | 稳定、成熟 |
| HTTP Router | Gin | 简洁、高性能 |
| 数据库 | SQLite + modernc.org/sqlite | 嵌入Go |
| 前端框架 | React 18 + TypeScript | - |
| 状态管理 | Zustand | 轻量 |
| 脑图 | React Flow (@xyflow/react) | 功能强大 |
| 样式 | Tailwind CSS | 快速开发 |
| 构建 | Vite | 快速热更新 |
| 浏览器自动化 | Playwright | 跨浏览器 |
| iOS自动化 | XCRun + WDA | 官方工具 |
| Android自动化 | ADB + UIAutomator2 | 官方工具 |
| MCP SDK | @modelcontextprotocol/go-sdk | 官方 |

---

*文档版本: v1.0*
*基于OpenClaw架构设计理念*

## 11. 新增需求设计

### 11.1 循环式需求分析与功能遍历

#### 11.1.1 迭代工作流设计

系统采用**迭代式工作流**，支持在需求分析、功能遍历、测试规划、生成、执行之间循环：

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                         智能迭代工作流                                           │
│                                                                                 │
│    ┌─────────────┐      ┌─────────────┐      ┌─────────────┐               │
│    │  需求分析   │ ◄──► │  功能遍历   │ ◄──► │  测试规划   │               │
│    │  Challenge  │      │  Explorer   │      │  Planner   │               │
│    └──────┬──────┘      └──────┬──────┘      └──────┬──────┘               │
│           │                     │                     │                       │
│           │    用户介入点       │    用户介入点       │    用户介入点         │
│           ▼                     ▼                     ▼                       │
│    ┌─────────────┐      ┌─────────────┐      ┌─────────────┐               │
│    │ 需求确认    │      │ 进度汇报    │      │ 用例审核    │               │
│    │ (审批点)    │      │ (可选)      │      │ (审批点)    │               │
│    └─────────────┘      └─────────────┘      └─────────────┘               │
│           │                     │                     │                       │
│           └─────────────────────┴─────────────────────┘                       │
│                                 ▼                                               │
│                    ┌─────────────────────┐                                    │
│                    │   用例生成/执行      │                                    │
│                    │   Generator/Execute │                                    │
│                    └──────────┬──────────┘                                    │
│                               │                                               │
│                               ▼                                               │
│                    ┌─────────────────────┐                                    │
│                    │   执行确认 + 缺陷确认│                                    │
│                    └─────────────────────┘                                    │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### 11.1.2 用户介入机制（混合模式）

用户介入采用**混合模式**：审批点 + 实时对话 + 规则驱动

```go
// 用户介入配置
type InterventionConfig struct {
    // 模式: 混合模式
    Mode InterventionMode `json:"mode"`
    
    // 审批点配置
    ApprovalPoints []ApprovalPoint `json:"approval_points"`
    
    // 实时对话配置
    RealTimeEnabled bool     `json:"real_time_enabled"`
    RealTimeTriggers []string `json:"real_time_triggers"`
    
    // 规则驱动配置
    Rules []InterventionRule `json:"rules"`
}

// 审批点：需求确认、用例审核
var DefaultApprovalPoints = []ApprovalPoint{
    {
        Phase:   "analyze",
        Message: "需求分析完成，请确认测试目标是否正确？",
        Options: []string{"确认", "修改", "取消"},
        Timeout: 5 * time.Minute,
    },
    {
        Phase:   "generate",
        Message: "已生成N个测试用例，请审核？",
        Options: []string{"确认", "修改", "重新生成"},
        Timeout: 10 * time.Minute,
    },
}

// 实时对话触发关键词
var DefaultRealTimeTriggers = []string{
    "暂停", "继续", "跳过", "重点",
    "测试策略", "用例方法", "逆向",
}
```

#### 11.1.3 AI自动判断逻辑

循环停止条件采用**AI综合判断**：业务价值 + 覆盖率 + 效率

```go
// AI循环判断器
type LoopDecider struct {
    llm          LLM
    config       LoopConfig
    metrics      *LoopMetrics
}

type LoopConfig struct {
    // 基础阈值
    MaxDepth          int           `json:"max_depth"`
    MaxTotalNodes     int           `json:"max_total_nodes"`
    
    // AI判断权重
    Weights DecisionWeights `json:"weights"`
}

type DecisionWeights struct {
    BusinessValue float64 `json:"business_value"` // 业务价值权重
    Coverage      float64 `json:"coverage"`        // 覆盖率权重
    Efficiency    float64 `json:"efficiency"`      // 效率权重
}

func (d *LoopDecider) Decide(ctx context.Context, state *WorkflowState) (*LoopDecision, error) {
    // 1. 先检查基础阈值
    if d.exceedsBasicThreshold(state) {
        return &LoopDecision{
            ShouldContinue: false,
            Reason:        "达到基础阈值",
            Confidence:    1.0,
        }, nil
    }
    
    // 2. 计算各项指标
    metrics := d.calculateMetrics(state)
    
    // 3. AI综合判断 (业务价值 + 覆盖率 + 效率)
    score := metrics.BusinessValue * d.config.Weights.BusinessValue +
              metrics.Coverage * d.config.Weights.Coverage +
              metrics.Efficiency * d.config.Weights.Efficiency
    
    return &LoopDecision{
        ShouldContinue: score > 0.5,
        Reason:        fmt.Sprintf("综合评分: %.2f", score),
        Confidence:    score,
    }, nil
}

// 计算各项指标
func (d *LoopDecider) calculateMetrics(state *WorkflowState) *LoopMetrics {
    return &LoopMetrics{
        BusinessValue: d.assessBusinessValue(state),  // 核心功能占比、高风险覆盖
        Coverage:      d.assessCoverage(state),        // 页面/功能/路径覆盖
        Efficiency:    d.assessEfficiency(state),     // 发现速率、边际收益
    }
}
```

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `max_depth` | 5 | 最大遍历深度 |
| `max_total_nodes` | 500 | 总最大节点数 |
| `time_limit` | 30min | 最大运行时间 |
| `weights.business_value` | 0.4 | 业务价值权重 |
| `weights.coverage` | 0.3 | 覆盖率权重 |
| `weights.efficiency` | 0.3 | 效率权重 |

### 11.1 循环式需求分析与功能遍历

系统采用**迭代式工作流**，支持在需求分析、功能遍历、测试规划、生成、执行之间循环：

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                         智能迭代工作流                                           │
│                                                                                 │
│    ┌─────────────┐      ┌─────────────┐      ┌─────────────┐               │
│    │  需求分析   │ ◄──► │  功能遍历   │ ◄──► │  测试规划   │               │
│    │  Challenge  │      │  Explorer   │      │  Planner   │               │
│    └──────┬──────┘      └──────┬──────┘      └──────┬──────┘               │
│           │                     │                     │                       │
│           │    用户介入点       │    用户介入点       │    用户介入点         │
│           ▼                     ▼                     ▼                       │
│    ┌─────────────┐      ┌─────────────┐      ┌─────────────┐               │
│    │ 合理性验证  │      │ 深度控制    │      │ 策略调整    │               │
│    │ 完备性检查  │      │ 路径发现    │      │ 覆盖优化    │               │
│    │ 风险识别    │      │ 功能映射    │      │ 用例优化    │               │
│    └──────┬──────┘      └──────┬──────┘      └──────┬──────┘               │
│           │                     │                     │                       │
│           └─────────────────────┼─────────────────────┘                       │
│                                 ▼                                               │
│                    ┌─────────────────────┐                                    │
│                    │   用例生成/执行      │                                    │
│                    │   Generator/Execute │                                    │
│                    └──────────┬──────────┘                                    │
│                               │                                               │
│                               ▼                                               │
│                    ┌─────────────────────┐                                    │
│                    │   结果评估 + 循环   │                                    │
│                    │   回归测试触发      │                                    │
│                    └─────────────────────┘                                    │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### 11.1.1 最大遍历深度控制

```go
// 遍历深度配置
type ExplorerConfig struct {
    MaxDepth           int           `json:"max_depth"`           // 最大遍历深度
    MaxNodesPerLevel   int           `json:"max_nodes_per_level"` // 每层最大节点数
    MaxTotalNodes      int           `json:"max_total_nodes"`    // 总最大节点数
    AutoStopConditions []StopCondition `json:"auto_stop_conditions"` // 自动停止条件
    TimeLimit          time.Duration `json:"time_limit"`          // 时间限制
}

// 自动停止条件
type StopCondition struct {
    Type      string `json:"type"`       // "depth"/"nodes"/"time"/"coverage"
    Threshold int    `json:"threshold"`  // 阈值
    Action    string `json:"action"`    // "stop"/"ask_user"/"summarize"
}
```

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `max_depth` | 5 | 最大遍历深度 |
| `max_nodes_per_level` | 50 | 每层最大节点数 |
| `max_total_nodes` | 500 | 总最大节点数 |
| `time_limit` | 30min | 最大运行时间 |
| `auto_stop_conditions` | ask_user | 达到阈值时用户确认 |

#### 11.1.2 继续遍历 vs 停止规划判断

```go
// 决策逻辑
func (e *Explorer) shouldContinueExplore(ctx context.Context) (bool, string) {
    // 1. 检查是否达到最大深度
    if e.currentDepth >= e.config.MaxDepth {
        return false, "达到最大遍历深度"
    }
    
    // 2. 检查是否已发现足够功能点
    if len(e.discoveredFeatures) >= e.config.MaxTotalNodes {
        return false, "已发现足够功能点"
    }
    
    // 3. 检查新增功能点是否减少（边际效益递减）
    if e.isMarginalBenefitDeclining() {
        return false, "新增功能点减少"
    }
    
    // 4. 询问用户是否继续
    if e.config.AutoStopConditions.needUserConfirm() {
        return e.askUserContinue()
    }
    
    return true, "继续遍历"
}
```

### 11.2 主动思考与需求挑战

Agent具备**批判性思维**，在需求分析阶段主动质疑：

#### 11.2.1 合理性验证

```go
// 需求质疑器
type RequirementChallenger struct {
    llm *LLM
}

func (r *RequirementChallenger) Challenge(req *Requirement) *ChallengeReport {
    report := &ChallengeReport{}
    
    // 1. 逻辑合理性
    report.LogicalIssues = r.checkLogicalConsistency(req)
    
    // 2. 边界条件完整性
    report.BoundaryGaps = r.checkBoundaryCompleteness(req)
    
    // 3. 依赖关系
    report.DependencyRisks = r.checkDependencies(req)
    
    // 4. 性能/安全风险
    report.Risks = r.identifyRisks(req)
    
    // 5. 逆向思维
    report.CounterExamples = r.generateCounterExamples(req)
    
    return report
}

type ChallengeReport struct {
    LogicalIssues    []string       // 逻辑问题
    BoundaryGaps    []string       // 边界缺失
    DependencyRisks []string       // 依赖风险
    Risks           []Risk         // 识别的风险
    CounterExamples []string       // 反例
    Suggestions     []string       // 改进建议
}
```

| 检查项 | 说明 | 示例 |
|--------|------|------|
| 逻辑一致性 | 需求是否有自相矛盾 | 登录后跳转页面A，但页面A需要未登录状态 |
| 边界完整性 | 是否覆盖边界条件 | 空字符串、超长输入、特殊字符 |
| 依赖关系 | 是否有外部依赖风险 | 依赖第三方API、网络环境 |
| 风险识别 | 安全/性能/可用性风险 | 密码明文传输、接口无限流 |
| 逆向思维 | 反向场景是否考虑 | 频繁点击、并发操作、断网恢复 |

#### 11.2.2 挑战报告输出

```markdown
## 需求挑战报告

### ⚠️ 逻辑问题
- 需求#2与需求#4存在逻辑冲突：要求"记住密码"但又要求"每次输入密码"

### 🔲 边界缺失
- 未考虑：空用户名、空密码、超长输入(>100字符)
- 未考虑：网络异常、超时场景
- 未考虑：并发登录、异地登录

### ⚡ 风险识别
- [高] 敏感信息明文传输风险
- [中] 无登录失败次数限制，存在暴力破解风险
- [低] 密码找回流程无邮箱验证

### 🔄 建议改进
1. 明确"记住密码"的具体实现方式(Cookie/LocalStorage)
2. 添加登录失败锁定机制
3. 增加图形验证码

是否需要调整需求？[Y/N]
```

### 11.3 用户介入机制

用户可以在工作流任意阶段介入，提供指导：

#### 11.3.1 介入时机

```
用户介入点:

[1] 需求分析后        → 确认/修改测试目标
[2] 功能遍历中        → 指定重点功能/跳过某功能
[3] 测试规划前        → 输入测试策略/方法论
[4] 用例生成后        → 审核/修改/删除用例
[5] 执行前            → 确认执行范围
[6] 执行中            → 中断/调整参数
[7] 报告生成后        → 确认/补充
```

#### 11.3.2 用户输入格式

```yaml
# 用户输入示例

# 1. 测试策略输入
> 测试策略: 采用边界值分析 + 等价类划分，特别关注异常流程

# 2. 用例设计方法
> 用例方法: 状态迁移法，从登录态 → 下单 → 支付 → 订单完成

# 3. 逆向思维指导
> 逆向: 考虑并发下单、重复支付、库存超卖等场景

# 4. 重点指定
> 重点: 跳过注册流程，直接测试核心购买流程

# 5. 跳过指定
> 跳过: 第三方登录、社交分享功能
```

#### 11.3.3 用户介入接口

```go
// 用户介入请求
type UserIntervention struct {
    Type        InterventionType `json:"type"`       // confirm/override/skip/priority
    Phase       string          `json:"phase"`       // analyze/explore/plan/generate/execute
    Content     string          `json:"content"`     // 用户输入
    Options     []string        `json:"options"`     // 可选操作
    AutoProceed bool            `json:"auto_proceed"` // 超时自动继续
    Timeout     time.Duration   `json:"timeout"`     // 等待超时
}

type InterventionType string
const (
    InterventionConfirm  InterventionType = "confirm"   // 确认
    InterventionOverride InterventionType = "override"  // 覆盖
    InterventionSkip     InterventionType = "skip"      // 跳过
    InterventionPriority InterventionType = "priority" // 优先级
    InterventionStrategy InterventionType = "strategy"  // 策略
)
```

### 11.4 环境配置管理

支持用户配置完整的测试环境：

#### 11.4.1 环境配置结构

```go
// 环境配置
type EnvironmentConfig struct {
    ID          string          `json:"id" db:"id"`
    ProjectID   string          `json:"project_id" db:"project_id"`
    Name        string          `json:"name" db:"name"`
    Type        EnvType         `json:"type" db:"type"`  // dev/staging/prod
    
    // 接口配置
    APIs        []APIEndpoint   `json:"apis"`
    
    // 认证配置
    Credentials []Credential    `json:"credentials"`
    
    // 数据库配置
    Databases   []DatabaseConfig `json:"databases"`
    
    // 环境访问
    Access      AccessConfig    `json:"access"`
    
    // 日志配置
    Logging     LoggingConfig   `json:"logging"`
    
    // 对象存储
    ObjectStorage *ObjectStorageConfig `json:"object_storage"`
}

type APIEndpoint struct {
    Name      string            `json:"name"`
    BaseURL   string            `json:"base_url"`
    Headers   map[string]string `json:"headers"`
    Auth      AuthConfig        `json:"auth"`
    Timeout   int               `json:"timeout"`  // 秒
}

type Credential struct {
    Type     string `json:"type"`     // api_key/basic/oauth/token
    Key      string `json:"key"`
    Value    string `json:"value"`    // 加密存储
    Username string `json:"username"`
}

type DatabaseConfig struct {
    Name     string `json:"name"`     // mysql/postgresql/mongodb
    Host     string `json:"host"`
    Port     int    `json:"port"`
    Database string `json:"database"`
    Username string `json:"username"`
    Password string `json:"password"` // 加密存储
    SSLMode  string `json:"ssl_mode"`
}

type AccessConfig struct {
    Type         string   `json:"type"`       // vpn/ssh/bastion
    VPNConfig    *VPNConfig    `json:"vpn_config,omitempty"`
    SSHConfig    *SSHConfig    `json:"ssh_config,omitempty"`
    BastionHost  string   `json:"bastion_host"`
    AllowedIPs   []string `json:"allowed_ips"`
}

type LoggingConfig struct {
    Provider  string `json:"provider"`  // elk/splunk/cloudwatch/custom
    Endpoint  string `json:"endpoint"`
    APIKey    string `json:"api_key"`
    Index     string `json:"index"`
    QueryTemplate string `json:"query_template"`
}

type ObjectStorageConfig struct {
    Provider   string `json:"provider"`  // s3/oss/minio
    Endpoint   string `json:"endpoint"`
    Bucket     string `json:"bucket"`
    Region     string `json:"region"`
    AccessKey  string `json:"access_key"`
    SecretKey  string `json:"secret_key"`
    PathPrefix string `json:"path_prefix"`
}
```

#### 11.4.2 安全存储

```go
// 敏感信息加密
type SecureStore struct {
    cipher *crypto.AesCipher
    key    []byte
}

// 加密存储
func (s *SecureStore) Encrypt(value string) string {
    encrypted, _ := s.cipher.Encrypt([]byte(value))
    return base64.StdEncoding.EncodeToString(encrypted)
}

// 解密使用
func (s *SecureStore) Decrypt(encrypted string) string {
    decoded, _ := base64.StdEncoding.DecodeString(encrypted)
    decrypted, _ := s.cipher.Decrypt(decoded)
    return string(decrypted)
}
```

### 11.5 测试用例生成

#### 11.5.1 两阶段生成流程

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│  第一阶段:      │     │  第二阶段:      │     │  第三阶段:      │
│  文字描述       │ ──► │  Python代码     │ ──► │  对象存储       │
│  TestCase      │     │  pytest/playwright│     │  上传          │
└─────────────────┘     └─────────────────┘     └─────────────────┘

Phase 1: 生成人类可读的文字描述
  - 测试步骤 (自然语言)
  - 预期结果
  - 前置条件
  - 优先级

Phase 2: 转换为可执行代码
  - pytest格式
  - Playwright/Selenium/Appium
  - Page Object Model

Phase 3: 上传到对象存储
  - S3/OSS/MinIO
  - 按模块目录组织
```

#### 11.5.2 测试用例模板

```python
# templates/test_case.py.j2

"""
测试用例: {{ test_case.name }}
描述: {{ test_case.description }}
功能点: {{ test_case.feature_id }}
优先级: {{ test_case.priority }}
创建时间: {{ test_case.created_at }}
"""

import pytest
from playwright.sync_api import Page, expect


class Test{{ class_name }}:
    """{{ test_case.description }}"""
    
    @pytest.fixture(autouse=True)
    def setup(self, page: Page, config: TestConfig):
        """前置条件"""
        self.page = page
        self.config = config
        # 执行登录等前置操作
        
    {% for step in test_case.steps %}
    def test_step_{{ loop.index }}(self):
        """
        步骤 {{ loop.index }}: {{ step.action }}
        目标: {{ step.target }}
        {% if step.value %}值: {{ step.value }}{% endif %}
        """
        {% if step.action == 'navigate' %}
        self.page.goto("{{ step.target }}")
        {% elif step.action == 'click' %}
        self.page.click("{{ step.target }}")
        {% elif step.action == 'input' %}
        self.page.fill("{{ step.target }}", "{{ step.value }}")
        {% elif step.action == 'verify' %}
        expect(self.page.locator("{{ step.target }}")).to_be_visible()
        {% endif %}
    {% endfor %}
    
    def test_expected_result(self):
        """预期结果: {{ test_case.expected }}"""
        # 验证预期结果
        pass
```

#### 11.5.3 目录结构

```
testcases/
├── {{ project_id }}/
│   ├── conftest.py              # pytest配置
│   ├── config.yaml              # 环境配置
│   ├── requirements.txt         # 依赖
│   │
│   ├── modules/
│   │   ├── auth/               # 登录模块
│   │   │   ├── __init__.py
│   │   │   ├── test_login.py
│   │   │   ├── test_logout.py
│   │   │   └── test_password_reset.py
│   │   │
│   │   ├── order/              # 订单模块
│   │   │   ├── __init__.py
│   │   │   ├── test_create_order.py
│   │   │   ├── test_cancel_order.py
│   │   │   └── test_order_list.py
│   │   │
│   │   └── payment/            # 支付模块
│   │       ├── __init__.py
│   │       ├── test_payment.py
│   │       └── test_refund.py
│   │
│   ├── pages/                  # Page Object
│   │   ├── base_page.py
│   │   ├── login_page.py
│   │   ├── order_page.py
│   │   └── payment_page.py
│   │
│   ├── utils/
│   │   ├── logger.py
│   │   ├── screenshot.py
│   │   └── api_client.py
│   │
│   └── reports/                # 测试报告
│       ├── html/
│       └── json/
```

### 11.6 缺陷管理

#### 11.6.1 缺陷数据结构

```go
type Defect struct {
    ID          string      `json:"id" db:"id"`
    ProjectID   string      `json:"project_id" db:"project_id"`
    TestCaseID  string      `json:"test_case_id" db:"test_case_id"`
    FeatureID   string      `json:"feature_id" db:"feature_id"`
    
    // 缺陷信息
    Title       string      `json:"title" db:"title"`
    Description string      `json:"description" db:"description"`
    Severity    Severity    `json:"severity" db:"severity"`  // critical/major/minor
    Priority    Priority    `json:"priority" db:"priority"`  // high/medium/low
    Status      DefectStatus `json:"status" db:"status"`     // open/in_progress/resolved/closed
    Type        DefectType  `json:"type" db:"type"`         // functional/performance/security
    
    // 复现信息
    Steps       string      `json:"steps" db:"steps"`
    ActualResult string    `json:"actual_result" db:"actual_result"`
    ExpectedResult string   `json:"expected_result" db:"expected_result"`
    
    // 证据
    Screenshots []string    `json:"screenshots"`     // 对象存储路径
    Logs        string      `json:"logs" db:"logs"`
    TraceID     string      `json:"trace_id"`
    
    // 判断依据
    RootCause   string      `json:"root_cause" db:"root_cause"`
    Analysis    string      `json:"analysis" db:"analysis"`
    
    // 外部提单
    ExternalID  string      `json:"external_id"`      // Jira/TAPD等
    ExternalURL string     `json:"external_url"`
    
    // 元数据
    CreatedAt   time.Time   `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
    Assignee    string      `json:"assignee"`
}
```

#### 11.6.2 自动提单

```go
// 缺陷提单器
type DefectTracker struct {
    db          *sql.DB
    objectStore ObjectStorage
    providers   []BugTrackerProvider
}

// 支持的缺陷追踪系统
type BugTrackerProvider interface {
    CreateIssue(defect *Defect) (string, error)
    UpdateIssue(id string, defect *Defect) error
    CloseIssue(id string) error
}

// 内置支持
var BugTrackerProviders = map[string]func(config map[string]string) BugTrackerProvider{
    "jira":      NewJiraProvider,
    "tapd":      NewTAPDProvider,
    "redmine":   NewRedmineProvider,
    "gitlab":    NewGitLabProvider,
    "local":     NewLocalProvider,  // 仅本地存储
}
```

#### 11.6.3 证据收集

```go
// 自动收集证据
func (d *Defect) CollectEvidence(ctx context.Context, result *TestResult) {
    // 1. 截图
    if result.Screenshot != nil {
        path := d.uploadScreenshot(result.Screenshot)
        d.Screenshots = append(d.Screenshots, path)
    }
    
    // 2. 日志
    if result.Logs != "" {
        d.Logs = d.analyzeLogs(result.Logs)
    }
    
    // 3. 追踪ID
    if result.TraceID != "" {
        d.TraceID = result.TraceID
        // 从日志系统获取相关日志
        d.Logs = d.fetchLogsFromSystem(result.TraceID)
    }
    
    // 4. 分析
    d.Analysis = d.analyzeFailure(result)
    d.RootCause = d.identifyRootCause(result)
}
```

### 11.7 回归测试

#### 11.7.1 回归测试工作流

```
用户输入: "回归验证缺陷#123, #456"
    │
    ▼
┌─────────────────┐
│  获取缺陷列表   │
│  并解析IDs     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  查找相关用例   │
│  按feature关联 │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  标记回归用例   │
│  设置标记      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  执行用例      │
│  仅回归用例   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  生成回归报告   │
│  对比修复前后   │
└─────────────────┘
```

#### 11.7.2 回归用例标记

```go
type TestCase struct {
    // ... 其他字段
    
    // 回归测试标记
    RegressionMarkers []string `json:"regression_markers"`  // 关联的缺陷ID
    IsRegression       bool     `json:"is_regression"`
    LastRegressionRun  *time.Time `json:"last_regression_run"`
    RegressionHistory  []RegressionResult `json:"regression_history"`
}

type RegressionResult struct {
    RunAt      time.Time `json:"run_at"`
    DefectID   string    `json:"defect_id"`
    Status     string    `json:"status"`  // pass/fail
    Duration   int64     `json:"duration"`
}
```

### 11.8 灰盒测试支持

#### 11.8.1 代码仓库集成

```go
// 代码仓库配置
type CodeRepository struct {
    ID          string          `json:"id"`
    ProjectID   string          `json:"project_id"`
    Provider    string          `json:"provider"`  // github/gitlab/gitee/local
    URL         string          `json:"url"`
    Branch      string          `json:"branch"`
    Auth        AuthConfig      `json:"auth"`
    
    // 代码分析
    StaticAnalysis *StaticAnalysisConfig `json:"static_analysis"`
    Coverage       *CoverageConfig      `json:"coverage"`
}

type StaticAnalysisConfig struct {
    Enabled      bool     `json:"enabled"`
    Linters      []string `json:"linters"`  // go vet, pylint, eslint
    Rules        []string `json::"rules"`
    ExcludePaths []string `json:"exclude_paths"`
}

type CoverageConfig struct {
    Enabled     bool     `json:"enabled"`
    Tool        string   `json:"tool"`   // jacoco/go coverage/pytest-cov
    Threshold   float64  `json:"threshold"`  // 覆盖率阈值
}
```

#### 11.8.2 灰盒测试流程

```
┌─────────────────────────────────────────────────────────────────┐
│                      灰盒测试工作流                               │
│                                                                  │
│  1. 代码解析                                                      │
│     - 解析代码结构 (AST)                                         │
│     - 提取函数/类/接口                                           │
│     - 识别数据流                                                 │
│                                                                  │
│  2. 覆盖率分析                                                   │
│     - 对比测试用例与代码路径                                     │
│     - 识别未覆盖的分支/函数                                      │
│                                                                  │
│  3. 智能生成用例                                                │
│     - 基于代码逻辑生成测试数据                                   │
│     - 覆盖边界条件                                              │
│     - 构造异常输入                                               │
│                                                                  │
│  4. 执行 + 验证                                                  │
│     - 执行测试用例                                               │
│     - 验证覆盖率提升                                            │
│     - 收集执行路径                                              │
└─────────────────────────────────────────────────────────────────┘
```

#### 11.8.3 代码辅助测试生成

```go
// 代码辅助测试生成
type GrayBoxGenerator struct {
    repo    *CodeRepository
    parser  *ASTParser
    llm     *LLM
}

// 基于代码逻辑生成测试
func (g *GrayBoxGenerator) GenerateTests(ctx context.Context, funcInfo *FunctionInfo) []TestCase {
    testCases := []TestCase{}
    
    // 1. 分析函数签名
    params := g.analyzeParameters(funcInfo)
    returns := g.analyzeReturns(funcInfo)
    
    // 2. 识别边界条件
    boundaries := g.identifyBoundaries(funcInfo)
    
    // 3. 生成正向用例
    testCases = append(testCases, g.generatePositiveCases(params, returns)...)
    
    // 4. 生成边界用例
    testCases = append(testCases, g.generateBoundaryCases(boundaries)...)
    
    // 5. 生成异常用例
    testCases = append(testCases, g.generateErrorCases(params)...)
    
    // 6. LLM增强 (可选)
    if g.llm != nil {
        testCases = g.enhanceWithLLM(testCases, funcInfo)
    }
    
    return testCases
}
```

### 11.9 跨平台打包

参考OpenClaw的安装方式，支持多平台：

#### 11.9.1 支持的平台

| 平台 | 架构 | 打包格式 | 安装方式 |
|------|------|----------|----------|
| Windows | x64/arm64 | .exe (NSIS) | MSI/EXE |
| macOS | x64/arm64 | .app / .dmg | DMG |
| Linux | x64/arm64 | .deb/.rpm/AppImage | apt/yum/AppImage |

#### 11.9.2 打包工具

```yaml
# .goreleaser.yaml

project_name: test-agent

builds:
  - id: gateway
    dir: ./backend
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    main: ./cmd/gateway
    binary: test-agent-gateway
    
  - id: cli
    dir: ./backend
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    main: ./cmd/cli
    binary: test-agent

archives:
  - id: default
    format: tar.gz
    format_overrides:
      - goos: windows
        format: zip


fpms:
  - id: deb
    package_name: test-agent
    vendor: TestAgent
    homepage: https://testagent.dev
    description: AI-powered testing agent
    
  - id: rpm
    package_name: test-agent
    vendor: TestAgent
    
  - id: appimage
    binary: test-agent-gateway

brews:
  - id: test-agent
    tap: testagent/homebrew-tap
    
dockers:
  - id: gateway
    dockerfile: ./build/docker/Dockerfile
    image_templates:
      - testagent/gateway:{{ .Tag }}
```

#### 11.9.3 安装方式

```bash
# macOS
brew install testagent/test-agent/test-agent

# Linux
# Debian/Ubuntu
sudo apt install ./test-agent_*.deb

# RHEL/CentOS
sudo yum localinstall ./test-agent-*.rpm

# AppImage
chmod +x ./test-agent-*.AppImage
./test-agent-*.AppImage

# Windows
# MSI安装器
msiexec /i test-agent-*.msi

# 或直接运行
./test-agent-gateway.exe
```

---

*文档版本: v1.1 - 2026-03-11*
*新增: 循环工作流、用户介入、环境配置、用例生成、缺陷管理、回归测试、灰盒测试、跨平台打包*
## 12. 技术选型总结

### 12.1 后端技术栈

| 模块 | 技术选型 | 理由 |
|------|---------|------|
| Web框架 | Gin | 高性能、Go社区标准 |
| WebSocket | gorilla/websocket | 稳定、成熟 |
| 数据库 | SQLite | 嵌入Go、无需部署 |
| LLM集成 | langchain-go | 功能完整 |
| 记忆搜索 | bleve | 纯Go、无外部依赖 |
| Telegram Bot | grammY | 官方Bot API框架 |
| iOS控制 | XCRun + WDA | Apple官方+开源方案 |
| Android控制 | ADB + UIAutomator2 | Google官方 |
| 日志 | zap | Uber开源、高性能 |
| 测试框架 | Go testing | 标准库 |
| 配置管理 | Viper | 功能全面 |
| 容器化 | Docker | 多阶段构建 |
| CLI框架 | cobra | 功能强大 |

### 12.2 前端技术栈

| 模块 | 技术选型 | 理由 |
|------|---------|------|
| 框架 | React 18 | 生态丰富 |
| 状态管理 | Zustand | 轻量、简单 |
| 构建工具 | Vite | 快速 |
| UI库 | Tailwind CSS | 快速开发 |
| 脑图 | React Flow (@xyflow/react) | 功能强大 |
| 路由 | React Router | 官方标准 |
| HTTP | fetch / RTK Query | 轻量/功能全面 |

### 12.3 测试自动化

| 场景 | 技术选型 | 理由 |
|------|---------|------|
| Web测试 | Playwright | 跨浏览器、微软维护 |
| iOS测试 | XCRun + WebDriverAgent | 官方+开源方案 |
| Android测试 | ADB + UIAutomator2 | Google官方 |
| Python用例 | pytest + playwright-py | 主流测试框架 |

---

*文档版本: v1.2 - 2026-03-11*
*新增: 技术选型总结*