# issue2md - 开发任务列表

**版本：** 1.0
**创建日期：** 2026-01-14
**基于：** spec.md v1.0, plan.md v1.0

---

## 任务说明

- **任务编号格式：** `P{阶段}-{序号}`
- **[P] 标记：** 表示该任务可与同阶段其他任务并行开发
- **TDD 顺序：** 测试任务（Test）始终先于实现任务（Impl）
- **依赖关系：** 明确标注每个任务的前置依赖

---

## Phase 1: Foundation (数据结构定义)

**目标：** 定义所有核心数据结构，为后续开发奠定基础。

### 1.1 parser 包 - 基础类型

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P1-01-T | [Test] 编写 ResourceType.String() 的表格驱动测试 | `internal/parser/types_test.go` | - | 测试 String() 方法返回正确字符串 |
| P1-01-I | [Impl] 实现 ResourceType 枚举和 String() 方法 | `internal/parser/types.go` | P1-01-T | 定义 ResourceType 常量和 String 方法 |
| P1-02-T | [Test] 编写 InvalidURLError 的表格驱动测试 | `internal/parser/types_test.go` | P1-01-I | 测试 Error() 和 Unwrap() 方法 |
| P1-02-I | [Impl] 实现 InvalidURLError 类型 | `internal/parser/types.go` | P1-02-T | 定义错误类型和错误处理方法 |
| P1-03-T | [Test] 编写 ParsedURL 结构体定义验证 | `internal/parser/types_test.go` | - | 验证结构体字段定义正确 |
| P1-03-I | [Impl] 定义 ParsedURL 结构体 | `internal/parser/types.go` | P1-03-T | 定义解析后的 URL 结构 |

### 1.2 [P] github 包 - 基础类型

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P1-04-T | [Test] 编写 ReactionCounts 结构体测试 | `internal/github/types_test.go` | - | 验证结构体定义 |
| P1-04-I | [Impl] 定义 ReactionCounts 结构体 | `internal/github/types.go` | P1-04-T | 定义反应计数结构 |
| P1-05-T | [Test] 编写 Comment 结构体测试 | `internal/github/types_test.go` | P1-04-I | 验证评论结构定义 |
| P1-05-I | [Impl] 定义 Comment 结构体 | `internal/github/types.go` | P1-05-T | 定义评论数据结构 |
| P1-06-T | [Test] 编写 Resource 结构体测试 | `internal/github/types_test.go` | P1-05-I | 验证资源结构定义 |
| P1-06-I | [Impl] 定义 Resource 结构体 | `internal/github/types.go` | P1-06-T | 定义资源数据结构 |
| P1-07-T | [Test] 编写 APIError 的表格驱动测试 | `internal/github/types_test.go` | P1-06-I | 测试 Error()、Unwrap()、IsNotFound() 等方法 |
| P1-07-I | [Impl] 实现 APIError 类型及方法 | `internal/github/types.go` | P1-07-T | 定义 API 错误类型和判断方法 |

### 1.3 [P] config 包 - 基础类型

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P1-08-T | [Test] 编写 ExitCode 常量验证测试 | `internal/config/config_test.go` | - | 验证所有退出码定义 |
| P1-08-I | [Impl] 定义 ExitCode 类型和常量 | `internal/config/config.go` | P1-08-T | 定义错误退出码常量 |
| P1-09-T | [Test] 编写 Config 结构体测试 | `internal/config/config_test.go` | P1-08-I | 验证配置结构定义 |
| P1-09-I | [Impl] 定义 Config 结构体 | `internal/config/config.go` | P1-09-T | 定义配置数据结构 |

### 1.4 [P] converter 包 - 基础类型

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P1-10-T | [Test] 编写 Options 结构体测试 | `internal/converter/converter_test.go` | - | 验证选项结构定义 |
| P1-10-I | [Impl] 定义 Options 和 Converter 结构体 | `internal/converter/converter.go` | P1-10-T | 定义转换器选项和结构 |

---

## Phase 2: GitHub Fetcher (API 交互逻辑)

**目标：** 实现 GitHub API 交互，获取 Issue/PR/Discussion 数据。

### 2.1 parser 包 - URL 解析

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P2-01-T | [Test] 编写 ParseURL() 的表格驱动测试（含正常/边界/错误用例） | `internal/parser/parser_test.go` | P1-03-I | 测试各种 URL 格式解析 |
| P2-01-I | [Impl] 实现 ParseURL() 函数 | `internal/parser/parser.go` | P2-01-T | 使用正则或 net/url 解析 GitHub URL |
| P2-02-T | [Test] 编写 IsValidGitHubURL() 测试 | `internal/parser/parser_test.go` | P2-01-I | 测试 URL 验证功能 |
| P2-02-I | [Impl] 实现 IsValidGitHubURL() 函数 | `internal/parser/parser.go` | P2-02-T | 复用 ParseURL 实现 |
| P2-03-T | [Test] 编写 BuildAPIURL() 测试 | `internal/parser/parser_test.go` | P2-01-I | 测试 API URL 构建 |
| P2-03-I | [Impl] 实现 BuildAPIURL() 函数 | `internal/parser/parser.go` | P2-03-T | 构建 GitHub API endpoint URL |

### 2.2 github 包 - 客户端初始化

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P2-04-T | [Test] 编写 NewClient() 的表格驱动测试 | `internal/github/client_test.go` | P1-07-I | 测试有/无 token 的客户端创建 |
| P2-04-I | [Impl] 实现 NewClient() 函数 | `internal/github/client.go` | P2-04-T | 创建带认证的 HTTP 客户端 |
| P2-05-T | [Test] 编写 Client 结构体验证 | `internal/github/client_test.go` | P2-04-I | 验证客户端结构 |
| P2-05-I | [Impl] 定义 Client 结构体 | `internal/github/client.go` | P2-05-T | 定义客户端字段 |

### 2.3 github 包 - Issue 获取

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P2-06-T | [Test] 编写 fetchIssue() 单元测试（使用 httptest mock） | `internal/github/issues_test.go` | P2-05-I, P2-03-I | Mock GitHub API 响应 |
| P2-06-I | [Impl] 实现 fetchIssue() 方法 | `internal/github/issues.go` | P2-06-T | 调用 go-github Issues API |
| P2-07-T | [Test] 编写 convertComments() 测试 | `internal/github/issues_test.go` | P2-06-I | 测试评论数据转换 |
| P2-07-I | [Impl] 实现 convertComments() 辅助函数 | `internal/github/issues.go` | P2-07-T | 将 GitHub 评论转为内部结构 |
| P2-08-T | [Test] 编写 extractLabels() 测试 | `internal/github/issues_test.go` | P2-06-I | 测试标签提取 |
| P2-08-I | [Impl] 实现 extractLabels() 辅助函数 | `internal/github/issues.go` | P2-08-T | 提取标签名称列表 |
| P2-09-T | [Test] 编写 fetchIssue() 集成测试（真实 API） | `internal/github/client_integration_test.go` | P2-06-I | 使用真实公开仓库测试 |
| P2-09-I | [Impl] 添加集成测试 build tag | `internal/github/client_integration_test.go` | P2-09-T | 标记为集成测试 |

### 2.4 github 包 - PR 获取

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P2-10-T | [Test] 编写 fetchPullRequest() 单元测试（使用 httptest） | `internal/github/pulls_test.go` | P2-05-I, P2-03-I | Mock PR API 响应 |
| P2-10-I | [Impl] 实现 fetchPullRequest() 方法 | `internal/github/pulls.go` | P2-10-T | 调用 go-github PullRequests API |
| P2-11-T | [Test] 编写 PR 评论合并逻辑测试 | `internal/github/pulls_test.go` | P2-10-I | 测试普通评论和 Review Comments 合并 |
| P2-11-I | [Impl] 实现 mergePRComments() 辅助函数 | `internal/github/pulls.go` | P2-11-T | 按时间合并 PR 评论 |
| P2-12-T | [Test] 编写 fetchPullRequest() 集成测试 | `internal/github/client_integration_test.go` | P2-10-I | 使用真实 PR 测试 |
| P2-12-I | [Impl] 添加 PR 集成测试 | `internal/github/client_integration_test.go` | P2-12-T | 标记为集成测试 |

### 2.5 github 包 - Discussion 获取

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P2-13-T | [Test] 编写 fetchDiscussion() 单元测试（使用 httptest） | `internal/github/discussions_test.go` | P2-05-I, P2-03-I | Mock Discussion API 响应 |
| P2-13-I | [Impl] 实现 fetchDiscussion() 方法 | `internal/github/discussions.go` | P2-13-T | 调用 go-github Discussions API |
| P2-14-T | [Test] 编写 Discussion Answer 标记测试 | `internal/github/discussions_test.go` | P2-13-I | 测试答案标记逻辑 |
| P2-14-I | [Impl] 实现 markAnswer() 辅助函数 | `internal/github/discussions.go` | P2-14-T | 标记已接受的答案 |
| P2-15-T | [Test] 编写 fetchDiscussion() 集成测试 | `internal/github/client_integration_test.go` | P2-13-I | 使用真实 Discussion 测试 |
| P2-15-I | [Impl] 添加 Discussion 集成测试 | `internal/github/client_integration_test.go` | P2-15-T | 标记为集成测试 |

### 2.6 github 包 - 统一入口

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P2-16-T | [Test] 编写 FetchResource() 的表格驱动测试 | `internal/github/client_test.go` | P2-09-I, P2-12-I, P2-15-I | 测试所有资源类型分发 |
| P2-16-I | [Impl] 实现 FetchResource() 方法 | `internal/github/client.go` | P2-16-T | 根据 ResourceType 分发到对应 fetch 方法 |

---

## Phase 3: Markdown Converter (转换逻辑)

**目标：** 将 Resource 数据转换为格式良好的 Markdown。

### 3.1 converter 包 - Frontmatter 生成

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P3-01-T | [Test] 编写 generateFrontmatter() 表格驱动测试 | `internal/converter/frontmatter_test.go` | P1-10-I | 测试各种元数据组合 |
| P3-01-I | [Impl] 实现 generateFrontmatter() 方法 | `internal/converter/frontmatter.go` | P3-01-T | 生成 YAML frontmatter |
| P3-02-T | [Test] 编写空标签/空里程碑处理测试 | `internal/converter/frontmatter_test.go` | P3-01-I | 测试边界情况 |
| P3-02-I | [Impl] 优化 generateFrontmatter() 边界处理 | `internal/converter/frontmatter.go` | P3-02-T | 处理可选字段为空的情况 |

### 3.2 converter 包 - Body 生成

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P3-03-T | [Test] 编写 generateBody() 表格驱动测试 | `internal/converter/body_test.go` | P1-10-I | 测试各种状态和元数据 |
| P3-03-I | [Impl] 实现 generateBody() 方法 | `internal/converter/body.go` | P3-03-T | 生成 Markdown 正文部分 |
| P3-04-T | [Test] 编写 stateToIcon() 测试 | `internal/converter/body_test.go` | P3-03-I | 测试状态到图标的转换 |
| P3-04-I | [Impl] 实现 stateToIcon() 函数 | `internal/converter/body.go` | P3-04-T | 状态转图标映射 |
| P3-05-T | [Test] 编写 formatUser() 测试 | `internal/converter/body_test.go` | P3-03-I | 测试用户链接开关 |
| P3-05-I | [Impl] 实现 formatUser() 方法 | `internal/converter/body.go` | P3-05-T | 根据选项格式化用户名 |
| P3-06-T | [Test] 编写 formatTime() 测试 | `internal/converter/body_test.go` | P3-03-I | 测试时间格式化 |
| P3-06-I | [Impl] 实现 formatTime() 方法 | `internal/converter/body.go` | P3-06-T | UTC 时间格式化 |

### 3.3 converter 包 - Comments 生成

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P3-07-T | [Test] 编写 generateComments() 表格驱动测试 | `internal/converter/comments_test.go` | P1-10-I | 测试空评论/多评论/答案标记 |
| P3-07-I | [Impl] 实现 generateComments() 方法 | `internal/converter/comments.go` | P3-07-T | 生成评论部分 Markdown |
| P3-08-T | [Test] 编写 formatReactions() 测试 | `internal/converter/comments_test.go` | P3-07-I | 测试 Reactions 格式化 |
| P3-08-I | [Impl] 实现 formatReactions() 方法 | `internal/converter/comments.go` | P3-08-T | 反应计数转 Markdown |
| P3-09-T | [Test] 编写空评论跳过逻辑测试 | `internal/converter/comments_test.go` | P3-07-I | 测试空评论过滤 |
| P3-09-I | [Impl] 优化 generateComments() 过滤逻辑 | `internal/converter/comments.go` | P3-09-T | 跳过空评论 |

### 3.4 converter 包 - 转换入口

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P3-10-T | [Test] 编写 NewConverter() 测试 | `internal/converter/converter_test.go` | P1-10-I | 测试默认时区设置 |
| P3-10-I | [Impl] 实现 NewConverter() 函数 | `internal/converter/converter.go` | P3-10-T | 创建转换器实例 |
| P3-11-T | [Test] 编写 Convert() 表格驱动测试 | `internal/converter/converter_test.go` | P3-01-I, P3-03-I, P3-07-I | 测试完整转换流程 |
| P3-11-I | [Impl] 实现 Convert() 方法 | `internal/converter/converter.go` | P3-11-T | 整合 frontmatter、body、comments |

---

## Phase 4: CLI Assembly (命令行入口集成)

**目标：** 集成所有组件，实现完整的 CLI 工具。

### 4.1 config 包 - 配置加载

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P4-01-T | [Test] 编写 LoadConfig() 表格驱动测试 | `internal/config/config_test.go` | P1-09-I | 测试各种参数组合 |
| P4-01-I | [Impl] 实现 LoadConfig() 函数 | `internal/config/config.go` | P4-01-T | 解析命令行参数和环境变量 |
| P4-02-T | [Test] 编写 Validate() 测试 | `internal/config/config_test.go` | P4-01-I | 测试配置验证逻辑 |
| P4-02-I | [Impl] 实现 Validate() 方法 | `internal/config/config.go` | P4-02-T | 验证 URL 格式等 |

### 4.2 cli 包 - 应用主体

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P4-03-T | [Test] 编写 NewApp() 测试 | `internal/cli/app_test.go` | P4-02-I | 测试应用创建 |
| P4-03-I | [Impl] 实现 NewApp() 函数 | `internal/cli/app.go` | P4-03-T | 创建应用实例 |
| P4-04-T | [Test] 编写 App 结构体验证 | `internal/cli/app_test.go` | P4-03-I | 验证应用结构 |
| P4-04-I | [Impl] 定义 App 结构体 | `internal/cli/app.go` | P4-04-T | 定义应用字段 |
| P4-05-T | [Test] 编写 printError() 测试 | `internal/cli/app_test.go` | P4-04-I | 测试错误输出 |
| P4-05-I | [Impl] 实现 printError() 方法 | `internal/cli/errors.go` | P4-05-T | 格式化错误消息 |
| P4-06-T | [Test] 编写 handleAPIError() 表格驱动测试 | `internal/cli/errors_test.go` | P1-07-I | 测试各种 API 错误转换 |
| P4-06-I | [Impl] 实现 handleAPIError() 方法 | `internal/cli/errors.go` | P4-06-T | API 错误转退出码 |
| P4-07-T | [Test] 编写 Run() 快乐路径测试 | `internal/cli/app_test.go` | P3-11-I, P4-06-I | 使用 mock 测试完整流程 |
| P4-07-I | [Impl] 实现 Run() 方法 | `internal/cli/app.go` | P4-07-T | 集成 parser、github、converter |

### 4.3 主入口

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P4-08-T | [Test] 编写 main() E2E 测试 | `cmd/issue2md/main_test.go` | P4-07-I | 端到端测试 |
| P4-08-I | [Impl] 实现 main() 函数 | `cmd/issue2md/main.go` | P4-08-T | CLI 入口点 |

### 4.4 构建工具

| ID | 任务 | 文件 | 依赖 | 说明 |
|----|------|------|------|------|
| P4-09-T | [Test] 验证 Makefile 目标 | 手动测试 | P4-08-I | 确认所有 make 目标工作 |
| P4-09-I | [Impl] 创建 Makefile | `Makefile` | P4-09-T | 定义 build/test/lint 目标 |
| P4-10-T | [Test] 验证 go.mod 依赖 | 手动测试 | P4-09-I | 确认依赖正确 |
| P4-10-I | [Impl] 更新 go.mod 和 go.sum | `go.mod`, `go.sum` | P4-10-T | 添加 go-github 和 oauth2 依赖 |

---

## 任务统计

| 阶段 | 测试任务 | 实现任务 | 总计 |
|------|---------|---------|------|
| Phase 1 | 10 | 10 | 20 |
| Phase 2 | 16 | 16 | 32 |
| Phase 3 | 11 | 11 | 22 |
| Phase 4 | 10 | 10 | 20 |
| **总计** | **47** | **47** | **94** |

---

## 里程碑检查点

### M1: Foundation Complete
**完成条件：** P1-01-I 到 P1-10-I 全部完成
- 所有核心数据结构定义完成
- 编译通过，无语法错误

### M2: GitHub Fetcher Complete
**完成条件：** P2-01-I 到 P2-16-I 全部完成
- 可从真实 GitHub API 获取 Issue/PR/Discussion 数据
- 所有单元测试和集成测试通过

### M3: Markdown Converter Complete
**完成条件：** P3-01-I 到 P3-11-I 全部完成
- 可将 Resource 转换为完整 Markdown
- 输出格式符合 spec.md 第 3 节要求

### M4: MVP Ready
**完成条件：** P4-01-I 到 P4-10-I 全部完成
- CLI 工具可端到端运行
- 所有验收标准（spec.md 第 5 节）测试通过
- 可通过 `make build` 构建可执行文件

---

## 开发建议

1. **严格遵循 TDD：** 每个实现任务前必须先完成对应的测试任务
2. **小步提交：** 每完成 1-2 个任务就提交一次，保持代码可回滚
3. **并行开发：** 标记 [P] 的任务可以与其他任务并行开发
4. **集成测试：** Phase 2 的集成测试需要真实的 GitHub Token 或使用公开仓库
5. **错误处理：** 所有错误必须使用 `fmt.Errorf("...: %w", err)` 包装

---

**任务列表结束**
