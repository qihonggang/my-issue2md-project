# Web 界面实现任务清单

**版本：** 1.0
**状态：** 进行中
**创建日期：** 2026-01-23
**关联规划：** plan.md

---

## 任务概览

| 阶段 | 任务数 | 状态 |
|------|--------|------|
| Phase 1: 基础设施 | 3 | 待开始 |
| Phase 2: 核心功能 | 4 | 待开始 |
| Phase 3: 集成测试 | 2 | 待开始 |

---

## Phase 1: 基础设施搭建

### Task 1.1: 创建 Web 包结构
**优先级:** P0
**依赖:** 无

- [ ] 创建 `internal/web/` 目录
- [ ] 创建 `cmd/issue2md-web/` 目录
- [ ] 创建基础文件骨架

**验收标准:**
- 目录结构符合 plan.md 3.1 节定义

---

### Task 1.2: 实现 Handler 测试 (TDD Red Phase)
**优先级:** P0
**依赖:** Task 1.1

根据项目宪法，必须先编写失败的测试：

- [ ] 编写 `GET /` 测试 - 期望返回 HTML 表单
- [ ] 编写 `GET /health` 测试 - 期望返回 JSON `{"status": "ok"}`
- [ ] 编写 `POST /convert` 成功场景测试
- [ ] 编写 `POST /convert` 错误场景测试 (空 URL、无效 URL、资源未找到)

**测试用例表:**

| 测试名称 | 方法 | 路径 | 输入 | 预期状态码 | 预期内容 |
|----------|------|------|------|------------|----------|
| TestHealthCheck | GET | /health | - | 200 | `{"status":"ok"}` |
| TestIndexPage | GET | / | - | 200 | 包含 `<form` |
| TestConvert_Success | POST | /convert | url=有效URL | 200 | 包含 Markdown |
| TestConvert_EmptyURL | POST | /convert | url= | 400 | 错误提示 |
| TestConvert_InvalidURL | POST | /convert | url=invalid | 400 | 错误提示 |
| TestConvert_NotFound | POST | /convert | url=不存在 | 404 | 错误提示 |

**验收标准:**
- 所有测试运行并失败 (红色)
- 测试使用表格驱动风格

---

### Task 1.3: 实现 Handler (TDD Green Phase)
**优先级:** P0
**依赖:** Task 1.2

- [ ] 实现 `Handler` 结构体
- [ ] 实现 `ServeHTTP` 方法，路由到各处理函数
- [ ] 实现 `handleIndex` - 渲染首页表单
- [ ] 实现 `handleHealth` - 返回健康检查响应
- [ ] 实现 `handleConvert` - 处理转换请求

**验收标准:**
- 所有 Task 1.2 的测试通过 (绿色)
- 代码遵循项目宪法的错误处理规范

---

## Phase 2: 核心功能实现

### Task 2.1: 实现 HTML 模板
**优先级:** P0
**依赖:** Task 1.3

- [ ] 创建 `templates.go` 使用 `embed` 指令
- [ ] 实现首页模板 (表单)
- [ ] 实现结果页模板 (显示 Markdown)
- [ ] 实现错误页模板

**模板数据结构:**

```go
type IndexData struct {
    Error string // 错误消息 (可选)
}

type ResultData struct {
    URL      string // 原始 URL
    Markdown string // 转换后的 Markdown
}
```

**验收标准:**
- 模板内嵌到二进制文件中
- 无外部文件依赖

---

### Task 2.2: 实现 Server 配置
**优先级:** P1
**依赖:** Task 2.1

- [ ] 创建 `Server` 结构体
- [ ] 实现 `NewServer` 构造函数
- [ ] 实现 `Start` 方法
- [ ] 实现优雅关闭

**验收标准:**
- 支持通过环境变量配置端口
- 支持优雅关闭 (处理 SIGINT/SIGTERM)

---

### Task 2.3: 实现 Web 入口
**优先级:** P1
**依赖:** Task 2.2

- [ ] 创建 `cmd/issue2md-web/main.go`
- [ ] 解析命令行参数
- [ ] 初始化并启动服务器

**验收标准:**
- 可通过 `go run cmd/issue2md-web/main.go` 启动
- 启动时打印监听地址

---

### Task 2.4: 更新 Makefile
**优先级:** P1
**依赖:** Task 2.3

- [ ] 添加 `web` 目标构建 Web 服务
- [ ] 添加 `run-web` 目标运行 Web 服务

**新增目标:**

```makefile
web:
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/issue2md-web ./cmd/issue2md-web

run-web: web
	./$(BUILD_DIR)/issue2md-web
```

**验收标准:**
- `make web` 成功构建
- `make run-web` 成功启动服务

---

## Phase 3: 集成测试与优化

### Task 3.1: 端到端测试
**优先级:** P1
**依赖:** Phase 2 完成

- [ ] 使用 `httptest.Server` 进行集成测试
- [ ] 测试完整的转换流程
- [ ] 测试错误处理流程

**验收标准:**
- 集成测试覆盖主要用户流程
- 测试使用真实的 GitHub API (可选跳过)

---

### Task 3.2: 文档更新
**优先级:** P2
**依赖:** Task 3.1

- [ ] 更新 README 添加 Web 服务使用说明
- [ ] 添加截图 (可选)

**验收标准:**
- README 包含 Web 服务启动和使用说明

---

## 完成定义

当满足以下条件时，Web 界面功能被视为"完成"：

1. ✅ 所有测试通过
2. ✅ `make web` 成功构建
3. ✅ Web 界面可以转换 GitHub Issue URL
4. ✅ 错误情况正确处理并显示友好提示
5. ✅ 代码遵循项目宪法

---

**任务清单结束**