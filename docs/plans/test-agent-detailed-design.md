# 测试Agent详细设计讨论

## 1. Gateway + WebSocket协议

### 1.1 协议设计

采用JSON-RPC 2.0风格的消息协议：

```go
// 消息类型定义
type Message struct {
    Type    string      `json:"type"`    // "req"/"res"/"event"
    ID      string      `json:"id"`      // 消息ID (req/res配对)
    Method  string      `json:"method,omitempty"`  // 方法名
    Params  interface{} `json:"params,omitempty"`  // 请求参数
    Payload interface{} `json:"payload,omitempty"` // 响应数据
    Error   *Error      `json:"error,omitempty"`  // 错误信息
}

// 事件类型
const (
    EventAgentThinking   = "agent.thinking"    // Agent思考中
    EventAgentResponse   = "agent.response"    // Agent响应
    EventTestRunning     = "test.running"      // 测试执行中
    EventTestProgress    = "test.progress"     // 测试进度
    EventTestComplete    = "test.complete"     // 测试完成
    EventDefectFound     = "defect.found"      // 发现缺陷
    EventUserIntervention = "user.intervention" // 需要用户介入
)
```

### 1.2 连接管理

```go
type Connection struct {
    ID         string
    WS         *websocket.Conn
    UserID     string
    SessionID  string
    CreatedAt  time.Time
    LastActive time.Time
    
    // 连接池管理
    sendCh   chan []byte    // 发送通道
    recvCh   chan []byte    // 接收通道
    closeCh  chan struct{}  // 关闭信号
}

// 心跳机制
const (
    PingInterval = 30 * time.Second  // Ping间隔
    PongWait     = 10 * time.Second  // 等待Pong超时
    MaxRetries   = 3                 // 最大重试次数
)
```

### 1.3 核心API方法

| 方法 | 说明 | 参数 |
|------|------|------|
| `session.create` | 创建会话 | `{user_id, channel}` |
| `session.send` | 发送消息 | `{session_id, message}` |
| `project.list` | 项目列表 | - |
| `project.create` | 创建项目 | `{name, description}` |
| `testing.start` | 开始测试 | `{project_id, requirement}` |
| `testing.status` | 测试状态 | `{run_id}` |
| `testcase.list` | 用例列表 | `{project_id, feature_id}` |
| `defect.list` | 缺陷列表 | `{project_id}` |
| `memory.search` | 记忆搜索 | `{query}` |

---

## 2. Channel Manager

### 2.1 架构设计

```
Channel Manager
      │
      ├── Interface (定义规范)
      │     ├── Connect() error
      │     ├── Disconnect() error
      │     ├── SendMessage(msg Message) error
      │     ├── ReceiveMessage() (Message, error)
      │     └── GetUserID() string
      │
      ├── TelegramAdapter (实现)
      ├── DiscordAdapter (实现)
      ├── WhatsAppAdapter (实现)
      └── WeChatAdapter (实现)
```

### 2.2 统一消息格式

```go
// 统一消息结构
type UnifiedMessage struct {
    // 基础信息
    ID        string    `json:"id"`
    Type      MsgType   `json:"type"`  // text/image/file
    Content   string    `json:"content"`
    
    // 来源信息
    Channel   string    `json:"channel"`    // telegram/discord/...
    ChannelID string    `json:"channel_id"` // 渠道ID
    UserID    string    `json:"user_id"`
    UserName  string    `json:"user_name"`
    
    // 会话信息
    SessionID string    `json:"session_id,omitempty"`
    ThreadID  string    `json:"thread_id,omitempty"`  // 群组/线程
    
    // 元数据
    Timestamp time.Time `json:"timestamp"`
    Metadata  map[string]interface{} `json:"metadata,omitempty"`
}
```

### 2.3 各渠道特点

| 渠道 | SDK | 特点 | 限制 |
|------|-----|------|------|
| Telegram | grammY | Bot API成熟 | 群组消息需配置 |
| Discord | discordgo | 频道/线程支持 | 速率限制严格 |
| WhatsApp | Baileys | 私聊体验好 | 需要设备登录 |
| 微信 | wechaty/go-wechaty | 个人号/API | 需要_pad协议 |

---

## 3. Agent Runtime

### 3.1 核心循环

```go
type AgentRuntime struct {
    llm     LLM
    tools   *ToolRegistry
    memory  Memory
    session *Session
}

func (a *AgentRuntime) Run(ctx context.Context, input string) error {
    // 1. 组装上下文
    prompt := a.buildPrompt(input)
    
    // 2. 首次LLM调用
    response, err := a.llm.Chat(ctx, prompt)
    if err != nil {
        return err
    }
    
    // 3. 处理Tool Call循环
    for response.HasToolCalls() {
        // 执行Tool
        toolResult, err := a.executeTools(ctx, response.ToolCalls())
        if err != nil {
            return err
        }
        
        // 追加Tool结果到上下文
        prompt.AddToolResult(response.ToolCalls(), toolResult)
        
        // 再次LLM调用
        response, err = a.llm.Chat(ctx, prompt)
        if err != nil {
            return err
        }
    }
    
    // 4. 返回最终响应
    return a.sendResponse(response.Content())
}
```

### 3.2 上下文组装

```go
type Context struct {
    // System Prompt
    SystemPrompt string
    
    // 记忆上下文
    ShortTerm []Message  // 会话历史
    LongTerm  []Memory   // 项目背景
    
    // 当前任务
    TaskDescription string
    TaskState       TaskState
    
    // 可用工具
    AvailableTools []ToolDescription
}
```

### 3.3 Tool调用

```go
// Tool定义
type Tool struct {
    Name        string                 `json:"name"`
    Description string                 `json:"description"`
    InputSchema map[string]interface{} `json:"input_schema"`
    Handler     ToolHandler           `json:"-"`
}

type ToolHandler func(ctx context.Context, params map[string]interface{}) (interface{}, error)

// Tool注册
func (r *ToolRegistry) Register(tool Tool) {
    r.tools[tool.Name] = tool
    // 自动生成描述供LLM使用
    r.descriptions = append(r.descriptions, tool.Description)
}
```

---

## 4. 记忆系统

### 4.1 三层记忆架构

```
┌─────────────────────────────────────────────┐
│              Long-term Memory               │
│  (项目级，持久化)                            │
│                                             │
│  MEMORY.md - 项目背景/业务规则               │
│  features/ - 功能点                         │
│  testcases/ - 测试用例                       │
└─────────────────────────────────────────────┘
                    ▲
                    │ 写入
┌─────────────────────────────────────────────┐
│             Short-term Memory               │
│  (会话级，自动管理)                           │
│                                             │
│  session/YYYY-MM-DD.md - 每日活动           │
│  compaction - 上下文压缩                     │
└─────────────────────────────────────────────┘
                    ▲
                    │ 写入
┌─────────────────────────────────────────────┐
│              Session Memory                  │
│  (运行时，内存)                              │
│                                             │
│  messages[] - 对话历史                       │
│  toolResults[] - 工具结果                    │
│  currentTask - 当前任务                      │
└─────────────────────────────────────────────┘
```

### 4.2 记忆搜索

```go
type MemorySearch interface {
    // 搜索记忆
    Search(ctx context.Context, query string, limit int) ([]SearchResult, error)
    
    // 写入记忆
    Write(ctx context.Context, memory MemoryEntry) error
    
    // 读取记忆
    Read(ctx context.Context, path string, lineStart, lineEnd int) (string, error)
}

type SearchResult struct {
    Content   string    `json:"content"`
    Path      string    `json:"path"`
    LineStart int       `json:"line_start"`
    LineEnd   int       `json:"line_end"`
    Score     float64   `json:"score"`
    Source    string    `json:"source"`  // "short_term"/"long_term"
}
```

### 4.3 BM25搜索实现

```go
// 使用bleve或者自定义实现
type BM25Search struct {
    index  *bleve.Index
    scorer *bm25.Scorer
}

func (s *BM25Search) Search(query string, limit int) ([]SearchResult, error) {
    // 1. 分词
    tokens := s.tokenize(query)
    
    // 2. 查询
    searchQuery := bleve.NewDisjunctionQuery(
        tokens...,
    )
    
    // 3. 执行
    results, err := s.index.Search(searchQuery)
    if err != nil {
        return nil, err
    }
    
    // 4. 转换结果
    return s.convertResults(results, limit), nil
}
```

---

## 5. 测试引擎

### 5.1 工作流状态机

```go
type TestingWorkflow struct {
    ID          string         `json:"id"`
    ProjectID   string         `json:"project_id"`
    Status      WorkflowStatus `json:"status"`
    CurrentStep Step          `json:"current_step"`
    Steps       []Step         `json:"steps"`
    
    // 数据
    Requirement *Requirement   `json:"requirement"`
    Features    []Feature      `json:"features"`
    TestPlan    *TestPlan      `json:"test_plan"`
    TestCases   []TestCase     `json:"test_cases"`
    Results     []TestResult   `json:"results"`
    Report      *TestReport    `json:"report"`
}

type WorkflowStatus string
const (
    StatusPending    WorkflowStatus = "pending"
    StatusAnalyzing  WorkflowStatus = "analyzing"
    StatusExploring  WorkflowStatus = "exploring"
    StatusPlanning   WorkflowStatus = "planning"
    StatusGenerating WorkflowStatus = "generating"
    StatusExecuting  WorkflowStatus = "executing"
    StatusReporting  WorkflowStatus = "reporting"
    StatusCompleted  WorkflowStatus = "completed"
    StatusFailed    WorkflowStatus = "failed"
)
```

### 5.2 需求分析器

```go
type RequirementAnalyzer struct {
    llm LLM
}

type Requirement struct {
    ID          string   `json:"id"`
    RawText     string   `json:"raw_text"`
    
    // 解析结果
    Targets     []TestTarget   `json:"targets"`      // 测试目标
    Types       []TestType      `json:"types"`       // 测试类型
    Constraints []string        `json:"constraints"`  // 约束条件
    Risks       []Risk          `json:"risks"`       // 识别的风险
    
    // 挑战报告
    Challenge   *ChallengeReport `json:"challenge"`
}

func (a *RequirementAnalyzer) Analyze(ctx context.Context, text string) (*Requirement, error) {
    // 1. LLM解析需求
    prompt := buildAnalyzePrompt(text)
    response, err := a.llm.Chat(ctx, prompt)
    if err != nil {
        return nil, err
    }
    
    // 2. 解析JSON结果
    req := parseResponse(response)
    
    // 3. 挑战分析
    req.Challenge = a.challenge(ctx, req)
    
    return req, nil
}
```

### 5.3 功能遍历器

```go
type FeatureExplorer struct {
    browser MCPBrowser  // Playwright
    config  ExplorerConfig
}

type ExplorerConfig struct {
    MaxDepth         int           `json:"max_depth"`
    MaxNodesPerLevel int           `json:"max_nodes_per_level"`
    MaxTotalNodes    int           `json:"max_total_nodes"`
    TimeLimit        time.Duration `json:"time_limit"`
    
    // 智能停止条件
    AutoStopConditions []StopCondition `json:"auto_stop_conditions"`
}

type StopCondition struct {
    Type      string `json:"type"`      // "depth"/"no_new_features"/"time"
    Threshold int    `json:"threshold"`
    Action    string `json:"action"`    // "stop"/"ask_user"/"summarize"
}

func (e *FeatureExplorer) Explore(ctx context.Context, target string) ([]Feature, error) {
    features := []Feature{}
    queue := []Node{{Path: target, Depth: 0}}
    
    for len(queue) > 0 {
        // 检查停止条件
        if shouldStop, reason := e.checkStopConditions(features); shouldStop {
            e.emitEvent("explorer.stopped", reason)
            break
        }
        
        node := queue[0]
        queue = queue[1:]
        
        // 获取页面元素
        elements := e.browser.FindElements(node.Path)
        
        for _, elem := range elements {
            feature := e.analyzeElement(elem)
            features = append(features, feature)
            
            // BFS展开子元素
            if feature.IsExpandable() && node.Depth < e.config.MaxDepth {
                queue = append(queue, Node{
                    Path: feature.Path,
                    Depth: node.Depth + 1,
                })
            }
        }
    }
    
    return features, nil
}
```

### 5.4 用例生成器

```go
type TestCaseGenerator struct {
    llm LLM
    tmpl *template.Template
}

func (g *TestCaseGenerator) Generate(ctx context.Context, feature Feature) (*TestCase, error) {
    // 1. 生成文字描述
    descPrompt := buildDescriptionPrompt(feature)
    description, err := g.llm.Chat(ctx, descPrompt)
    if err != nil {
        return nil, err
    }
    
    // 2. 解析步骤
    steps := parseSteps(description)
    
    // 3. 生成代码
    code, err := g.generateCode(feature, steps)
    if err != nil {
        return nil, err
    }
    
    return &TestCase{
        ID:          generateID(),
        FeatureID:   feature.ID,
        Name:        feature.Name,
        Description: description,
        Steps:       steps,
        Code:        code,
        Priority:    feature.Priority,
        Status:      "pending",
    }, nil
}
```

---

## 6. MCP工具

### 6.1 工具定义

```go
// Browser工具
var BrowserTools = []MCPTool{
    {
        Name:        "browser.navigate",
        Description: "导航到指定URL",
        InputSchema: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "url": map[string]interface{}{
                    "type":        "string",
                    "description": "目标URL",
                },
            },
            "required": []string{"url"},
        },
    },
    {
        Name:        "browser.screenshot",
        Description: "截图",
        InputSchema: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "selector": map[string]interface{}{
                    "type":        "string",
                    "description": "CSS选择器(可选)",
                },
                "fullPage": map[string]interface{}{
                    "type":        "boolean",
                    "description": "是否截取整页",
                },
            },
        },
    },
    {
        Name:        "browser.click",
        Description: "点击元素",
        InputSchema: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "selector": map[string]interface{}{
                    "type":        "string",
                    "description": "CSS选择器或XPath",
                },
            },
            "required": []string{"selector"},
        },
    },
    // ... 更多工具
}

// iOS工具
var iOSTools = []MCPTool{
    {
        Name:        "ios.launch",
        Description: "启动App",
        InputSchema: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "bundleId": map[string]interface{}{
                    "type":        "string",
                    "description": "App Bundle ID",
                },
            },
            "required": []string{"bundleId"},
        },
    },
    {
        Name:        "ios.tap",
        Description: "点击坐标",
        InputSchema: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "x": map[string]interface{}{"type": "integer"},
                "y": map[string]interface{}{"type": "integer"},
            },
            "required": []string{"x", "y"},
        },
    },
    {
        Name:        "ios.tree",
        Description: "获取UI树",
    },
    // ... 更多工具
}

// Android工具
var AndroidTools = []MCPTool{
    {
        Name:        "android.launch",
        Description: "启动App",
    },
    {
        Name:        "android.tap",
        Description: "点击坐标",
    },
    {
        Name:        "android.dump",
        Description: "获取XML树",
    },
    // ... 更多工具
}
```

### 6.2 执行器

```go
type MCPExecutor struct {
    tools map[string]MCPTool
}

func (e *MCPExecutor) Execute(ctx context.Context, name string, params map[string]interface{}) (interface{}, error) {
    tool, ok := e.tools[name]
    if !ok {
        return nil, fmt.Errorf("tool not found: %s", name)
    }
    
    // 参数验证
    if err := e.validateParams(tool.InputSchema, params); err != nil {
        return nil, err
    }
    
    // 执行
    return tool.Handler(ctx, params)
}
```

---

## 7. 缺陷管理

### 7.1 缺陷数据结构

```go
type Defect struct {
    ID          string         `json:"id" db:"id"`
    ProjectID   string         `json:"project_id" db:"project_id"`
    TestCaseID  string         `json:"test_case_id" db:"test_case_id"`
    FeatureID   string         `json:"feature_id" db:"feature_id"`
    
    // 基础信息
    Title       string         `json:"title" db:"title"`
    Description string         `json:"description" db:"description"`
    Severity    Severity       `json:"severity" db:"severity"`   // critical/major/minor
    Priority    Priority       `json:"priority" db:"priority"`   // high/medium/low
    Status      DefectStatus   `json:"status" db:"status"`       // open/in_progress/resolved/closed
    
    // 复现信息
    Steps           string   `json:"steps"`
    ActualResult    string   `json:"actual_result"`
    ExpectedResult  string   `json:"expected_result"`
    
    // 证据
    Screenshots    []string `json:"screenshots"`   // 对象存储路径
    Logs           string   `json:"logs"`
    TraceID        string   `json:"trace_id"`
    
    // 分析
    RootCause      string   `json:"root_cause"`
    Analysis       string   `json:"analysis"`
    
    // 外部集成
    ExternalID     string   `json:"external_id"`
    ExternalURL    string   `json:"external_url"`
    
    // 元数据
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
    Assignee       string    `json:"assignee"`
}
```

### 7.2 自动提单

```go
type BugTracker interface {
    CreateIssue(defect *Defect) (string, error)
    UpdateIssue(id string, defect *Defect) error
    CloseIssue(id string) error
}

// Jira集成
type JiraProvider struct {
    config     JiraConfig
    client     *jira.Client
}

func (p *JiraProvider) CreateIssue(defect *Defect) (string, error) {
    issue := &jira.Issue{
        Project:     p.config.ProjectKey,
        Type:        mapSeverityToJiraType(defect.Severity),
        Summary:     defect.Title,
        Description: buildJiraDescription(defect),
    }
    
    created, _, err := p.client.Issue.Create(issue)
    if err != nil {
        return "", err
    }
    
    // 上传附件
    for _, screenshot := range defect.Screenshots {
        p.uploadAttachment(created.Key, screenshot)
    }
    
    return created.Key, nil
}

// 支持的Provider
var BugTrackerProviders = map[string]func(config map[string]string) BugTracker{
    "jira":     NewJiraProvider,
    "tapd":     NewTAPDProvider,
    "redmine":  NewRedmineProvider,
    "gitlab":   NewGitLabProvider,
    "local":    NewLocalProvider,
}
```

### 7.3 证据收集

```go
type EvidenceCollector struct {
    objectStore ObjectStorage
    logClient   LogClient
}

func (c *EvidenceCollector) Collect(ctx context.Context, result *TestResult) *Evidence {
    evidence := &Evidence{}
    
    // 1. 截图
    if result.Screenshot != nil {
        path, _ := c.objectStore.Upload(ctx, result.Screenshot, "screenshots/")
        evidence.Screenshots = []string{path}
    }
    
    // 2. Console日志
    evidence.Logs = result.ConsoleLogs
    
    // 3. 网络日志
    if result.NetworkLogs != nil {
        evidence.NetworkLogs, _ = c.objectStore.Upload(ctx, result.NetworkLogs, "network/")
    }
    
    // 4. Trace关联
    if result.TraceID != "" {
        // 从日志系统获取关联日志
        logs, _ := c.logClient.Query(result.TraceID)
        evidence.ExtendedLogs = logs
    }
    
    // 5. 自动分析
    evidence.Analysis = c.analyzeFailure(result)
    
    return evidence
}
```

---

## 8. 灰盒测试

### 8.1 代码仓库集成

```go
type CodeRepository struct {
    ID          string         `json:"id"`
    ProjectID   string         `json:"project_id"`
    Provider    string         `json:"provider"`   // github/gitlab/gitee
    URL         string         `json:"url"`
    Branch      string         `json:"branch"`
    Auth        AuthConfig     `json:"auth"`
    
    // 分析配置
    StaticAnalysis *StaticAnalysisConfig `json:"static_analysis"`
    Coverage      *CoverageConfig        `json:"coverage"`
}

type StaticAnalysisConfig struct {
    Enabled      bool     `json:"enabled"`
    Linters      []string `json:"linters"`
    Rules        []string `json:"rules"`
    ExcludePaths []string `json:"exclude_paths"`
}
```

### 8.2 AST分析

```go
type CodeAnalyzer struct {
    parser *Parser
}

func (a *CodeAnalyzer) Analyze(ctx context.Context, repo *CodeRepository) (*CodeAnalysis, error) {
    analysis := &CodeAnalysis{}
    
    // 1. 获取代码
    files, err := a.getSourceFiles(repo)
    if err != nil {
        return nil, err
    }
    
    // 2. 解析每个文件
    for _, file := range files {
        ast, err := a.parser.ParseFile(file)
        if err != nil {
            continue
        }
        
        // 3. 提取函数
        analysis.Functions = append(analysis.Functions, a.extractFunctions(ast)...)
        
        // 4. 提取类
        analysis.Classes = append(analysis.Classes, a.extractClasses(ast)...)
        
        // 5. 分析依赖
        analysis.Dependencies = append(analysis.Dependencies, a.analyzeImports(ast)...)
    }
    
    // 6. 构建调用图
    analysis.CallGraph = a.buildCallGraph(analysis.Functions)
    
    return analysis, nil
}
```

### 8.3 覆盖率分析

```go
type CoverageAnalyzer struct {
    coverageTool CoverageTool
}

func (a *CoverageAnalyzer) AnalyzeCoverage(ctx context.Context, testCases []TestCase, code *CodeAnalysis) (*CoverageReport, error) {
    report := &CoverageReport{}
    
    // 1. 执行测试收集覆盖率
    result, err := a.coverageTool.RunWithCoverage(testCases)
    if err != nil {
        return nil, err
    }
    
    // 2. 解析覆盖率数据
    report.LineCoverage = result.LineCoverage
    report.BranchCoverage = result.BranchCoverage
    report.FunctionCoverage = result.FunctionCoverage
    
    // 3. 未覆盖的函数
    for _, func := range code.Functions {
        if !result.Covered(func.ID) {
            report.UncoveredFunctions = append(report.UncoveredFunctions, func)
        }
    }
    
    // 4. 未覆盖的分支
    for _, branch := range code.Branches {
        if !result.Covered(branch.ID) {
            report.UncoveredBranches = append(report.UncoveredBranches, branch)
        }
    }
    
    return report, nil
}
```

---

## 9. 跨平台打包

### 9.1 GoReleaser配置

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
    env:
      - CGO_ENABLED=0
    ldflags:
      - -s -w
      - -X main.version={{ .Version }}
      - -X main.commit={{ .Commit }}
      - -X main.date={{ .Date }}

archives:
  - id: default
    format: tar.gz
    format_overrides:
      - goos: windows
        format: zip
    files:
      - configs/**/*
      - README.md

checksum:
  name_template: 'checksums.txt'

snapshot:
  name_template: "{{ .Tag }}-next"

changelog:
  filters:
    exclude:
      - '^docs:'
      - '^chore:'
      - '^test:'

announce:
  twitter:
    enabled: false

fpms:
  - id: deb
    package_name: test-agent
    vendor: TestAgent
    homepage: https://testagent.dev
    maintainer: TestAgent <dev@testagent.dev>
    description: AI-powered testing agent
    section: devel
    priority: optional
    depends:
      - ca-certificates
    files:
      "configs/gateway.yaml": "/etc/test-agent/gateway.yaml"

  - id: rpm
    package_name: test-agent
    vendor: TestAgent
    homepage: https://testagent.dev
    description: AI-powered testing agent
    depends:
      - ca-certificates

brews:
  - id: test-agent
    tap: testagent/homebrew-tap
    download: https://github.com/test-agent/test-agent/releases/download/{{ .Tag }}/{{ .AssetName }}
    conflicted_names:
      - test-agent

dockers:
  - id: gateway
    dockerfile: ./build/docker/Dockerfile
    image_templates:
      - testagent/gateway:{{ .Tag }}
      - testagent/gateway:latest
    build_args:
      - VERSION={{ .Tag }}
```

### 9.2 安装方式

| 平台 | 命令 |
|------|------|
| macOS | `brew install testagent/test-agent/test-agent` |
| Linux (apt) | `sudo apt install ./test-agent_*.deb` |
| Linux (yum) | `sudo yum localinstall ./test-agent-*.rpm` |
| Linux (AppImage) | `chmod +x test-agent.AppImage && ./test-agent.AppImage` |
| Windows | `msiexec /i test-agent.msi` 或直接运行 `.exe` |

---

*文档版本: v1.0*
*更新时间: 2026-03-11*
