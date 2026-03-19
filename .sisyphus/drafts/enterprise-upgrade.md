# Draft: 企业级升级需求

## 已确认需求

### 1. 多租户架构
- **模式**: D) SaaS 多租户
- **说明**: 每个租户独立实例，租户间完全隔离，有租户管理员
- **影响**: 需要租户隔离的数据库设计、API 路由、缓存策略

### 2. 多 Agent 协作
- **模式**: D) Agent 间通信
- **说明**: 主 agent 协调子 agent，子 agent 之间可以消息传递
- **场景**: 复杂任务分解并行执行，结果汇总

### 3. 前端管理页
- **页面**: 需求管理、测试用例管理、缺陷管理、模型管理、IM配置管理
- **数据规模**: 大规模 (10万+)
- **要求**: 虚拟滚动、无限滚动、高级过滤

### 4. 鉴权方案
- **方案**: JWT Token + OAuth 2.0
- **说明**: 无状态 JWT + 第三方登录支持

### 5. 测试覆盖
- **前端 E2E**: Playwright
- **后端接口**: Go test

---

## 待确认问题

- [ ] 多租户数据隔离策略: 独立数据库 vs 表级隔离 vs schema 隔离
- [ ] Agent 通信协议: 消息队列 vs WebSocket vs gRPC
- [ ] OAuth 提供商: Google/GitHub/企业SSO
- [ ] 监控告警方案: Prometheus + Grafana / ELK / 云服务

## 待确认问题 (已补充)

- [x] 多租户数据隔离策略: 独立数据库
- [x] Agent 通信协议: WebSocket
- [x] OAuth 提供商: Keycloak
- [x] 监控告警方案: Prometheus + Grafana

---

## 架构技术选型总结

| 类别 | 选择 |
|------|------|
| 多租户隔离 | 独立数据库 |
| Agent 通信 | WebSocket |
| OAuth/鉴权 | Keycloak + JWT |
| 监控告警 | Prometheus + Grafana |
| 前端 E2E | Playwright |
| 后端测试 | Go test |
- [x] 部署形态: Docker + K8s 都支持
- [x] 用户数据: 暂不考虑迁移，全新开始
- [x] 项目优先级: 分阶段实现
- [x] Keycloak: 自建
- [x] 移动端: 需要管理界面
- [x] 时间线: 无约束

### IM 渠道覆盖

#### 国际主流渠道
- [ ] Telegram Bot
- [ ] Discord Bot
- [ ] Slack App
- [ ] WhatsApp Business
- [ ] Microsoft Teams

#### 国内主流渠道
- [ ] 微信企业微信 (WeCom)
- [ ] 钉钉 (DingTalk) 机器人
- [ ] 飞书 (Feishu/Lark) 机器人
- [ ] 微信公众号/企业微信客服
- [x] IM 渠道: 全部覆盖 (国际+国内)
- [x] 消息能力: 完整交互 (按钮+表单+文件上传)
# Enterprise Upgrade Implementation Guide

## Step 1: Copy Code to Worktree

```bash
cd /Users/liukunup/Documents/repo/OpenPanda

# Copy backend
cp -r backend/* .worktrees/enterprise-upgrade/backend/

# Copy frontend  
cp -r frontend/* .worktrees/enterprise-upgrade/frontend/

# Verify
ls -la .worktrees/enterprise-upgrade/
```

## Step 2: Add Dependencies

```bash
cd .worktrees/enterprise-upgrade/backend

# Add PostgreSQL and HTTP router
go get github.com/jackc/pgx/v5
go get github.com/jmoiron/sqlx
go get github.com/gorilla/mux

# Verify build
go build ./...
```

## Step 3: Create Tenant Module

Create file: `backend/internal/tenant/models.go`

```go
package tenant

import (
    "time"
    "github.com/google/uuid"
)

type Tenant struct {
    ID           string    `json:"id" db:"id"`
    Name         string    `json:"name" db:"name"`
    Slug         string    `json:"slug" db:"slug"`
    Status       string    `json:"status" db:"status"`
    PlanID       string    `json:"plan_id" db:"plan_id"`
    MaxUsers     int       `json:"max_users" db:"max_users"`
    MaxStorage   int64     `json:"max_storage" db:"max_storage"`
    LogoURL      string    `json:"logo_url" db:"logo_url"`
    PrimaryColor string    `json:"primary_color" db:"primary_color"`
    Domain       string    `json:"domain" db:"domain"`
    Config       string    `json:"config" db:"config"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
```

## Step 4: Verify

```bash
cd .worktrees/enterprise-upgrade/backend
go build ./...
```