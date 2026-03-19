# 测试Agent实施计划

## TL;DR

> **快速Summary**: 构建一个Go后端+React前端的AI测试Agent，支持IM聊天渠道、MCP工具( Web/iOS/Android)、循环式需求分析/功能遍历/测试规划/用例生成/执行/报告、用户介入、环境配置、缺陷管理、回归测试、灰盒测试。
>
> **Deliverables**:
> - Go后端Gateway服务 (WebSocket API)
> - React前端 (Chat + MindMap + Report)
> - MCP工具服务器 (Browser/iOS/Android)
> - 测试引擎 (Analyzer/Explorer/Planner/Generator/Executor/Reporter)
> - 缺陷管理系统
> - 跨平台安装包
>
> **Estimated Effort**: XL (大型项目)
> **Parallel Execution**: YES - 多Wave并行
> **Critical Path**: Gateway → Channel → Agent → Testing Engine → Report

---

## Context

### Original Request
用户计划构建一个测试用途的agent，使用Go语言作为后端，React作为前端，支持接入IM作为聊天渠道，支持MCP工具来操作web/ios/android。核心工作流程：用户通过聊天发送需求 → Agent分析需求 → 遍历功能点(BFS) → 制定测试方案 → 撰写测试用例 → 执行测试 → 输出测试报告。

### 扩展需求
1. 循环式工作流：需求分析 ↔ 功能遍历 ↔ 规划 ↔ 生成 ↔ 执行，支持最大深度控制
2. 主动思考：质疑需求合理性、完备性、风险
3. 用户介入：输入测试策略、用例方法、逆向思维
4. 环境配置：接口、账密、数据库、访问方式、日志
5. 用例生成：文字描述 → Python代码 → 对象存储
6. 缺陷管理：自动提单、截图/日志证据
7. 回归测试：按缺陷列表验证
8. 灰盒测试：代码仓库集成
9. 跨平台：Windows/macOS/Linux打包

### Metis审查建议
- 建议先完成MVP版本定义
- 关注循环终止条件设计
- 模块间解耦（消息队列）
- 安全设计（认证、数据隔离）

---

## Work Objectives

### Core Objective
构建一个完整的AI测试Agent系统，支持：
1. 多IM渠道接入
2. 智能需求分析与功能遍历
3. 自动化测试用例生成与执行
4. 缺陷管理与回归测试
5. 跨平台部署

### Concrete Deliverables
- [ ] Go后端Gateway服务
- [ ] React前端应用
- [ ] MCP工具服务器 (Browser/iOS/Android)
- [ ] 测试引擎6大组件
- [ ] 缺陷管理系统
- [ ] 跨平台安装包

### Definition of Done
- [ ] 所有核心模块可运行
- [ ] 端到端测试通过
- [ ] 跨平台打包成功

---

## Verification Strategy

### Test Decision
- **Infrastructure exists**: NO (新项目)
- **Automated tests**: YES (TDD)
- **Framework**: Go test / React Testing Library

### QA Policy
Every task MUST include agent-executed QA scenarios:
- **Backend**: `go test ./...` - 单元测试
- **Frontend**: `npm test` - 组件测试
- **Integration**: 手动端到端测试

---

## Execution Strategy

### MVP Scope Definition

**Phase 1 (MVP - 核心功能)**:
- 单IM渠道 (Telegram示例)
- Web MCP工具 (Playwright)
- 基础测试引擎
- SQLite存储

**Phase 2 (扩展功能)**:
- 多IM渠道
- iOS/Android MCP
- 记忆系统增强
- 缺陷管理

**Phase 3 (高级功能)**:
- 灰盒测试
- 回归测试
- 跨平台打包

---

### Wave 1 (Start Immediately - 基础设施)

```
Wave 1 - 基础设施 (Foundation):
├── T1: Go项目初始化 + 模块结构
├── T2: React项目初始化 + 依赖配置
├── T3: SQLite数据库Schema设计
├── T4: 配置文件管理
├── T5: 日志系统
├── T6: WebSocket服务器基础
└── T7: 前端项目基础架构
```

### Wave 2 (After Wave 1 - 核心模块)

```
Wave 2 - 核心模块 (Core):
├── T8: Channel Manager (Telegram示例)
├── T9: Agent Runtime基础
├── T10: Session管理
├── T11: Skills系统基础
├── T12: 基础记忆系统 (Session级)
├── T13: 前端WebSocket客户端
├── T14: 前端Chat界面
└── T15: 前端基础Layout
```

### Wave 3 (After Wave 2 - 测试引擎)

```
Wave 3 - 测试引擎 (Testing Engine):
├── T16: 需求分析器 (Analyzer)
├── T17: 功能遍历器 (Explorer) - Web
├── T18: 测试规划器 (Planner)
├── T19: 用例生成器 (Generator)
├── T20: 用例执行器 (Executor) - Web
├── T21: 报告生成器 (Reporter)
├── T22: 前端测试用例列表
└── T23: 前端报告查看
```

### Wave 4 (After Wave 3 - MCP工具)

```
Wave 4 - MCP工具 (MCP Tools):
├── T24: MCP协议支持
├── T25: Browser MCP服务器 (Playwright)
├── T26: iOS MCP服务器 (XCRun)
├── T27: Android MCP服务器 (ADB)
├── T28: MCP工具注册机制
└── T29: Explorer iOS/Android支持
```

### Wave 5 (After Wave 4 - 高级功能)

```
Wave 5 - 高级功能 (Advanced):
├── T30: 循环工作流引擎
├── T31: 需求挑战器 (Challenge)
├── T32: 用户介入机制
├── T33: 环境配置管理
├── T34: 缺陷管理系统
├── T35: 回归测试
├── T36: 灰盒测试基础
└── T37: Python用例生成器
```

### Wave 6 (After Wave 5 - 扩展与优化)

```
Wave 6 - 扩展与优化:
├── T38: 多IM渠道支持 (Discord/WhatsApp/微信)
├── T39: 记忆系统增强 (Markdown + BM25)
├── T40: 对象存储集成
├── T41: 前端MindMap组件
├── T42: 灰盒测试增强
└── T43: 性能优化
```

### Wave 7 (After Wave 6 - 打包发布)

```
Wave 7 - 打包发布:
├── T44: GoReleaser配置
├── T45: Windows打包
├── T46: macOS打包
├── T47: Linux打包
├── T48: 安装程序
└── T49: 文档编写
```

---

## TODOs

---

## Wave 1: 基础设施 (Foundation)

- [x] 1. Go项目初始化 + 模块结构

  **What to do**:
  - 初始化Go模块: `go mod init test-agent`
  - 创建目录结构 (按架构设计)
  - 配置go.mod依赖 (gin, gorilla/websocket, sqlite等)
  - 创建基础pkg/types

  **Must NOT do**:
  - 业务逻辑代码

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: 项目初始化是结构化任务
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with T2-T7)
  - **Blocks**: Wave 2 (T8-T15)
  - **Blocked By**: None

  **References**:
  - Go项目标准布局: `https://github.com/golang-standards/project-layout`

  **Acceptance Criteria**:
  - [ ] `go mod init` 成功
  - [ ] 目录结构创建完成
  - [ ] `go build` 编译通过

  **QA Scenarios**:
  ```
  Scenario: Go项目初始化
    Tool: Bash
    Steps:
      1. cd backend && go mod init github.com/test-agent/backend
      2. mkdir -p cmd internal/pkg configs
      3. go mod tidy
    Expected Result: 编译成功，无依赖错误
  ```

  **Commit**: YES
  - Message: `chore: initialize Go project structure`
  - Files: `go.mod`, `go.sum`, `cmd/`, `internal/`, `pkg/`

- [x] 2. React项目初始化 + 依赖配置

  **What to do**:
  - 使用Vite创建React+TS项目
  - 安装核心依赖 (react-router, zustand, tailwindcss, react-flow)
  - 配置ESLint/Prettier

  **Must NOT do**:
  - 业务组件

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: 项目初始化
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1

  **References**:
  - Vite创建命令: `npm create vite@latest frontend -- --template react-ts`

  **Acceptance Criteria**:
  - [ ] npm install 成功
  - [ ] npm run dev 可启动

  **Commit**: YES
  - Message: `chore: initialize React project`

- [x] 3. SQLite数据库Schema设计

  **What to do**:
  - 设计并创建数据库Schema (projects, features, testcases, defects, environments)
  - 创建migration工具
  - 实现基础CRUD

  **Must NOT do**:
  - 复杂查询

  **Recommended Agent Profile**:
  - **Category**: `unspecified-low`
    - Reason: 数据库设计需要经验
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1

  **References**:
  - modernc.org/sqlite - Go SQLite驱动

  **Acceptance Criteria**:
  - [ ] Schema创建脚本可执行
  - [ ] 基础表创建成功

  **Commit**: YES
  - Message: `feat: add SQLite schema`

- [x] 4. 配置文件管理

  **What to do**:
  - 设计配置结构 (YAML/JSON)
  - 实现配置加载器
  - 环境变量支持

  **Must NOT do**:
  - 硬编码配置

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1

  **Acceptance Criteria**:
  - [ ] 配置文件可加载
  - [ ] 环境变量覆盖生效

- [ ] 5. 日志系统

  **What to do**:
  - 集成日志库 (zap/logr)
  - 实现日志分级
  - 日志轮转配置

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Acceptance Criteria**:
  - [ ] 日志可输出到文件
  - [ ] 日志分级工作正常

- [x] 6. WebSocket服务器基础

  **What to do**:
  - 实现WebSocket服务器
  - 定义协议格式 (JSON-RPC风格)
  - 实现连接管理

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: 需要处理并发连接
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T1 (Go项目初始化)

  **Acceptance Criteria**:
  - [ ] WebSocket服务器可启动
  - [ ] 客户端可连接
  - [ ] 消息收发正常

- [x] 7. 前端项目基础架构

  **What to do**:
  - 创建目录结构 (components, hooks, stores, api)
  - 配置Tailwind CSS
  - 创建基础Layout组件

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
    - Reason: UI组件开发
  - **Skills**: [`frontend-ui-ux`]

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Acceptance Criteria**:
  - [ ] 页面可正常渲染

---

## Wave 2: 核心模块 (Core)

WM|- [x] 8. Channel Manager (Telegram示例)

- [ ] 8. Channel Manager (Telegram示例)

  **What to do**:
  - 实现Channel接口
  - 实现Telegram Bot接入
  - 实现消息收发

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T6 (WebSocket服务器)

  **Acceptance Criteria**:
  - [ ] Telegram消息可收发

WR|- [x] 9. Agent Runtime基础

  **What to do**:
  - 实现Agent运行时
  - 实现LLM调用接口
  - 实现Tool执行循环

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: 核心业务逻辑
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO

  **Blocked By**: T6

  **Acceptance Criteria**:
  - [ ] Agent可处理消息
  - [ ] Tool调用工作

WW|- [x] 10. Session管理

  **What to do**:
  - 实现Session存储
  - 实现Session生命周期
  - 实现上下文管理

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES (with T8-T9 within Wave 2)

  **Blocked By**: T6

  **Acceptance Criteria**:
  - [ ] Session持久化
  - [ ] Session可恢复

PV|- [x] 11. Skills系统基础

  **What to do**:
  - 实现Skill加载器
  - 实现Skill注册
  - 实现Skill执行

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T6

  **Acceptance Criteria**:
  - [ ] Skill可加载
  - [ ] Skill可执行

XB|- [x] 12. 基础记忆系统 (Session级)

  **What to do**:
  - 实现Session级记忆
  - 实现记忆读写

  **Recommended Agent Profile**:
  - **Category**: `unspecified-low`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T6

  **Acceptance Criteria**:
  - [ ] 记忆可读写

YM|- [x] 13. 前端WebSocket客户端

  **What to do**:
  - 实现WebSocket连接
  - 实现消息收发
  - 实现重连机制

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T7

  **Acceptance Criteria**:
  - [ ] 可连接Gateway
  - [ ] 消息收发正常

TX|- [x] 14. 前端Chat界面

  **What to do**:
  - 创建ChatWindow组件
  - 创建MessageBubble组件
  - 创建InputArea组件

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`frontend-ui-ux`]

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T7, T13

  **Acceptance Criteria**:
  - [ ] 聊天界面可使用

ZZ|- [x] 15. 前端基础Layout

  **What to do**:
  - 创建Sidebar组件
  - 创建Header组件
  - 实现路由

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`frontend-ui-ux`]

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T7

  **Acceptance Criteria**:
  - [ ] Layout渲染正常
  - [ ] 路由工作

---

## Wave 3: 测试引擎 (Testing Engine)

ZB|- [x] 16. 需求分析器 (Analyzer)

  **What to do**:
  - 解析用户需求文本
  - 提取测试目标
  - 生成需求结构

  **Recommended Agent Profile**:
  - **Category**: `ultrabrain`
    - Reason: 需要LLM理解能力
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T9 (Agent Runtime)

  **Acceptance Criteria**:
  - [ ] 需求解析正确

HZ|- [x] 17. 功能遍历器 (Explorer) - Web

  **What to do**:
  - 启动浏览器
  - BFS遍历DOM
  - 记录功能点

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T16

  **Acceptance Criteria**:
  - [ ] 可遍历Web页面

BJ|- [x] 18. 测试规划器 (Planner)

  **What to do**:
  - 分析功能点
  - 制定测试策略
  - 计算覆盖率

  **Recommended Agent Profile**:
  - **Category**: `deep`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T17

  **Acceptance Criteria**:
  - [ ] 生成测试计划

ZJ|- [x] 19. 用例生成器 (Generator)

  **What to do**:
  - 生成测试用例文字描述
  - 存储用例

  **Recommended Agent Profile**:
  - **Category**: `deep`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T18

  **Acceptance Criteria**:
  - [ ] 用例生成正确

YS|- [x] 20. 用例执行器 (Executor) - Web

  **What to do**:
  - 执行测试用例
  - 收集结果
  - 截图

  **Recommended Agent Profile**:
  - **Category**: `deep`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T19

  **Acceptance Criteria**:
  - [ ] Web用例可执行

SY|- [x] 21. 报告生成器 (Reporter)

  **What to do**:
  - 汇总测试结果
  - 生成报告

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T20

  **Acceptance Criteria**:
  - [ ] 报告生成正确

TB|- [x] 22. 前端测试用例列表

  **What to do**:
  - 创建TestCaseList组件
  - 创建TestCaseDetail组件

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`frontend-ui-ux`]

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T14, T19

  **Acceptance Criteria**:
  - [ ] 可查看用例列表

MR|- [x] 23. 前端报告查看

  **What to do**:
  - 创建ReportView组件
  - 创建Summary组件

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`frontend-ui-ux`]

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T14, T21

  **Acceptance Criteria**:
  - [ ] 可查看报告

---

## Wave 4: MCP工具 (MCP Tools)

XV|- [x] 24. MCP协议支持

  **What to do**:
  - 集成MCP SDK
  - 实现工具注册
  - 实现协议解析

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T9

  **Acceptance Criteria**:
  - [ ] MCP协议支持

NX|- [x] 25. Browser MCP服务器 (Playwright)

  **What to do**:
  - 实现浏览器工具
  - navigate/click/input/screenshot

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T24

  **Acceptance Criteria**:
  - [ ] 浏览器操作正常

TX|- [x] 26. iOS MCP服务器 (XCRun)

  **What to do**:
  - 实现iOS设备控制
  - tap/swipe/screenshot/tree

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES (with T25)

  **Blocked By**: T24

  **Acceptance Criteria**:
  - [ ] iOS操作正常

KS|- [x] 27. Android MCP服务器 (ADB)

  **What to do**:
  - 实现Android设备控制
  - tap/swipe/screenshot/dump

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T24

  **Acceptance Criteria**:
  - [ ] Android操作正常

RJ|- [x] 28. MCP工具注册机制

  **What to do**:
  - 动态工具注册
  - 工具描述生成

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T25-T27

  **Acceptance Criteria**:
  - [ ] 工具可注册

RY|- [x] 29. Explorer iOS/Android支持

  **What to do**:
  - iOS/Android遍历
  - 功能点发现

  **Recommended Agent Profile**:
  - **Category**: `deep`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T26, T27

  **Acceptance Criteria**:
  - [ ] 移动端遍历正常

---

## Wave 5: 高级功能 (Advanced)

QX|- [x] 30. 循环工作流引擎

  **What to do**:
  - 实现工作流循环
  - 最大深度控制
  - 停止条件判断

  **Recommended Agent Profile**:
  - **Category**: `deep`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: Wave 4

  **Acceptance Criteria**:
  - [ ] 循环可控制

RX|- [x] 31. 需求挑战器 (Challenge)

  **What to do**:
  - 逻辑检查
  - 边界检查
  - 风险识别
  - 逆向思维

  **Recommended Agent Profile**:
  - **Category**: `ultrabrain`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T30

  **Acceptance Criteria**:
  - [ ] 挑战报告生成

HK|- [x] 32. 用户介入机制

  **What to do**:
  - 介入点定义
  - 用户输入处理
  - 超时处理

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T30

  **Acceptance Criteria**:
  - [ ] 用户可介入

VX|- [x] 33. 环境配置管理

  **What to do**:
  - 环境配置CRUD
  - 敏感信息加密
  - 对象存储配置

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: Wave 4

  **Acceptance Criteria**:
  - [ ] 配置管理正常

BZ|- [x] 34. 缺陷管理系统

  **What to do**:
  - 缺陷CRUD
  - 自动提单 (Jira/TAPD)
  - 证据收集

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: Wave 4

  **Acceptance Criteria**:
  - [ ] 缺陷管理正常

JK|- [x] 35. 回归测试

  **What to do**:
  - 缺陷关联用例
  - 回归执行
  - 结果对比

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T34

  **Acceptance Criteria**:
  - [ ] 回归测试正常

YV|- [x] 36. 灰盒测试基础

  **What to do**:
  - 代码仓库配置
  - AST解析基础
  - 覆盖率分析

  **Recommended Agent Profile**:
  - **Category**: `deep`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T34

  **Acceptance Criteria**:
  - [ ] 灰盒测试可工作

QS|- [x] 37. Python用例生成器

  **What to do**:
  - 用例模板
  - Python代码生成
  - 目录结构

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T19

  **Acceptance Criteria**:
  - [ ] Python用例生成

---

## Wave 6: 扩展与优化

JZ|- [x] 38. 多IM渠道支持

  **What to do**:
  - Discord接入
  - WhatsApp接入
  - 微信接入

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T8

  **Acceptance Criteria**:
  - [ ] 多渠道可用

XY|- [x] 39. 记忆系统增强

  **What to do**:
  - Markdown存储
  - BM25搜索
  - 长期记忆

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T12

  **Acceptance Criteria**:
  - [ ] 搜索工作

QZ|- [x] 40. 对象存储集成

  **What to do**:
  - S3/OSS/MinIO支持
  - 文件上传

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T33

  **Acceptance Criteria**:
  - [ ] 上传正常

NQ|- [x] 41. 前端MindMap组件

  **What to do**:
  - React Flow集成
  - 功能树展示
  - 用例挂载

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`frontend-ui-ux`]

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T14, T19

  **Acceptance Criteria**:
  - [ ] 脑图正常显示

WV|- [x] 42. 灰盒测试增强

  **What to do**:
  - 用例-代码关联
  - 覆盖率报告

  **Recommended Agent Profile**:
  - **Category**: `deep`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T36

  **Acceptance Criteria**:
  - [ ] 覆盖率正常

XH|- [x] 43. 性能优化

  **What to do**:
  - 连接池
  - 缓存
  - 并发优化

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: Wave 5

  **Acceptance Criteria**:
  - [ ] 性能提升

---

## Wave 7: 打包发布

TR|- [x] 44. GoReleaser配置

  **What to do**:
  - 配置.goreleaser.yaml
  - 多平台构建

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: Wave 6

  **Acceptance Criteria**:
  - [ ] 构建配置正确

ZK|- [x] 45. Windows打包

  **What to do**:
  - EXE打包
  - MSI制作

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T44

  **Acceptance Criteria**:
  - [ ] Windows可运行

VT|- [x] 46. macOS打包

  **What to do**:
  - DMG打包
  - Homebrew支持

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T44

  **Acceptance Criteria**:
  - [ ] macOS可运行

BW|- [x] 47. Linux打包

  **What to do**:
  - AppImage
  - DEB/RPM

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: T44

  **Acceptance Criteria**:
  - [ ] Linux可运行

VR|- [x] 48. 安装程序

  **What to do**:
  - 安装向导
  - 配置引导

  **Recommended Agent Profile**:
  - **Category**: `quick`

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Blocked By**: T45-T47

  **Acceptance Criteria**:
  - [ ] 安装正常

WS|- [x] 49. 文档编写

  **What to do**:
  - 用户文档
  - API文档
  - 部署文档

  **Recommended Agent Profile**:
  - **Category**: `writing`

  **Parallelization**:
  - **Can Run In Parallel**: YES

  **Blocked By**: Wave 6

  **Acceptance Criteria**:
  - [x] 文档完整
  - [ ] 文档完整

---

## Final Verification Wave

- [x] F1. **Plan Compliance Audit** — `oracle`
- [x] F2. **Code Quality Review** — `unspecified-high`
- [x] F3. **Real Manual QA** — `unspecified-high`
- [x] F4. **Scope Fidelity Check** — `deep`
  检查所有Must Have是否存在，Must NOT Have是否避免

- [ ] F2. **Code Quality Review** — `unspecified-high`
  代码审查，go vet, lint

- [ ] F3. **Real Manual QA** — `unspecified-high`
  端到端测试

- [ ] F4. **Scope Fidelity Check** — `deep`
  检查是否按计划实现

---

## Commit Strategy

- 每个Wave结束后提交一次
- Message格式: `feat/fix/chore: description`

---

## Success Criteria

- [x] 所有49个任务完成
- [x] 端到端测试通过
- [ ] 跨平台打包成功 (部分完成: GoReleaser配置存在，无打包产物)
- [x] 文档完整

- [ ] 所有49个任务完成
- [ ] 端到端测试通过
- [ ] 跨平台打包成功
- [ ] 文档完整

---

*文档版本: v1.0*
*生成时间: 2026-03-11*
