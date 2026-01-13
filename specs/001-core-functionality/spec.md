# issue2md - 核心功能规格说明

**版本：** 1.0
**状态：** 草稿
**创建日期：** 2026-01-14

---

## 1. 用户故事

### 1.1 MVP: CLI 工具（主要）

> **作为** 一名开发者或知识工作者
> **我想要** 将 GitHub Issues/PRs/Discussions 转换为 Markdown 文件
> **以便** 我可以归档重要的讨论内容，供离线查阅和知识管理使用

**验收标准：**
- CLI 工具接受 GitHub URL 并输出格式良好的 Markdown
- 可在无需认证的情况下访问公开仓库
- 可选择通过环境变量进行认证，以获得更高的速率限制

### 1.2 未来规划: Web 界面（MVP 之外）

> **作为** 非技术用户
> **我想要** 使用 Web 界面将 GitHub URL 转换为 Markdown
> **以便** 我无需安装或操作 CLI 工具

**注意：** 此用户故事已记录供未来参考，**不在 MVP 范围内**。

---

## 2. 功能性需求

### 2.1 支持的 GitHub 资源

工具**必须**支持以下 GitHub 资源类型：

| 资源类型 | URL 模式 | 核心内容 | 排除项 |
|--------------|-------------|--------------|------------|
| **Issue** | `/issues/<number>` | 标题、作者、创建时间、状态、正文、评论 | - |
| **Pull Request** | `/pull/<number>` | 标题、作者、创建时间、状态、正文、评论（含审查评论） | 不包含 diff、不包含提交历史 |
| **Discussion** | `/discussions/<number>` | 标题、作者、创建时间、状态、正文、评论 | - |

**要求：** 工具**必须**从 URL 结构中自动检测资源类型。用户**不应**需要手动指定类型。

### 2.2 核心内容要求

对于每个资源，**必须**捕获以下字段：

- **Title（标题）** - 资源标题
- **Author（作者）** - 创建者的用户名
- **Created At（创建时间）** - ISO 8601 时间戳
- **State（状态）** - `open`、`closed`、`merged`（PR）、`draft`（PR）
- **Body（正文）** - 主要描述/内容（Markdown 格式）
- **Comments（评论）** - 与资源关联的所有评论

**附加元数据：**

| 字段 | 要求 | 显示位置 |
|-------|-------------|------------------|
| 标签（Labels） | 在标题下方显示 | `[bug] [enhancement] [priority-high]` |
| 里程碑（Milestone） | 如果存在则显示 | `Milestone: v1.2.3` |
| 受理人（Assignees） | 如果存在则显示 | `Assignees: @user1, @user2` |

### 2.3 评论处理

| 要求 | 规格 |
|-------------|----------------|
| **排序** | 所有评论**必须**按**时间正序**（从早到晚）显示 |
| **PR 审查评论** | 与普通评论同等对待；按时间线展示，**不**按审查分组 |
| **Discussion 答案** | 如果评论被标记为已接受答案，用引用块包裹并添加 `✅ Accepted Answer` 前缀 |
| **嵌套回复** | 将所有回复展平为时间顺序；使用 Markdown 引用块（`>`）表示回复深度 |
| **隐藏评论** | 跳过/最小化 GitHub 标记为垃圾邮件或滥用的评论 |
| **空评论** | 跳过正文内容为空的评论 |

### 2.4 可选功能（Flags）

| Flag | 类型 | 默认值 | 描述 |
|------|------|---------|-------------|
| `-enable-reactions` | bool | `false` | 包含每个评论的反应计数（👍 👎 😄 🎉 😕 ❤️ 🚀 👀） |
| `-enable-user-links` | bool | `false` | 将用户名渲染为指向 GitHub 个人资料的可点击链接 |
| `-output` / `-o` | string | stdout | 输出文件路径；如未指定，写入 stdout |

**安全要求：** GitHub Token **必须**仅通过 `GITHUB_TOKEN` 环境变量接受。工具**不应**提供 `--token` 标志，以防止凭证在 Shell 历史记录中泄露。

### 2.5 命令行接口

```bash
# 基本用法 - 输出到 stdout
issue2md <url>

# 输出到文件
issue2md <url> -o output.md

# 启用可选功能
issue2md <url> -o output.md -enable-reactions -enable-user-links

# 用于认证的环境变量（可选）
GITHUB_TOKEN=ghp_xxxxxxxxx issue2md <url>
```

**位置参数：**
1. `<url>` - 必需；GitHub Issue/PR/Discussion URL
2. `[output_file]` - 可选；输出文件路径（与 `-o` 相同）

### 2.6 URL 格式支持

工具**必须**接受并正确解析以下 URL 格式：

```
# 标准格式
https://github.com/owner/repo/issues/123
https://github.com/owner/repo/pull/456
https://github.com/owner/repo/discussions/789

# 带片段的 URL
https://github.com/owner/repo/issues/123#issue-1234567890

# 带尾部斜杠的 URL
https://github.com/owner/repo/issues/123/
```

**无效 URL 处理：** 如果 URL 无法解析或不匹配预期模式，工具**必须**以非零状态码退出并向 stderr 打印描述性错误消息。

### 2.7 认证与速率限制

| 场景 | 行为 |
|----------|----------|
| **无 Token（公开仓库）** | 无认证继续；受 GitHub 公开 API 速率限制（60 请求/小时） |
| **有 Token** | 使用 `GITHUB_TOKEN` 环境变量；更高的速率限制（5000 请求/小时） |
| **无效 Token** | 视为无 token；以未认证访问继续 |
| **达到速率限制** | 直接在 stderr 中向用户返回 GitHub 的 429 错误消息；**不**实现自动重试 |

---

## 3. 输出格式规格

### 3.1 YAML Frontmatter（必需）

每个生成的 Markdown 文件**必须**在开头包含 YAML frontmatter：

```yaml
---
title: "Issue #123: Fix memory leak in connection pool"
url: "https://github.com/owner/repo/issues/123"
author: "username"
created_at: "2026-01-14T10:30:00Z"
state: "closed"
labels: ["bug", "high-priority"]
milestone: "v1.2.0"
assignees: ["user1", "user2"]
---
```

### 3.2 Markdown 正文结构

```markdown
# [State] Title

**Metadata:** [Labels] | Milestone: X | Assignees: @user1, @user2

**Created by** @author **on** YYYY-MM-DD HH:MM:SS UTC | **[View Original](<url>)**

---

## Body

[Issue/PR/Discussion 的主要内容/正文]

---

## Comments

### @commenter1 - YYYY-MM-DD HH:MM:SS UTC

[评论内容]

> [回复渲染为引用块]

### @commenter2 - YYYY-MM-DD HH:MM:SS UTC

[评论内容]

> ✅ **Accepted Answer**
>
> [For Discussions: 此评论被标记为已接受答案]
```

### 3.3 Reactions 格式（当设置 `-enable-reactions` 时）

Reactions 应显示在每个评论下方：

```markdown
[评论内容]

**Reactions:** 👍 5 | 👎 1 | 😄 3 | 🎉 2 | ❤️ 8 | 🚀 1
```

### 3.4 用户链接格式（当设置 `-enable-user-links` 时）

启用时，用户名应渲染为：

```markdown
[@username](https://github.com/username)
```

---

## 4. 非功能性需求

### 4.1 架构与设计

| 要求 | 规格 |
|------------|----------------|
| **简单性** | 遵循 Go 的"少即是多"哲学；无不必要的抽象 |
| **标准库优先** | 优先使用 Go 标准库；仅在绝对必要时添加依赖 |
| **模块化** | 将 GitHub API 客户端、Markdown 生成器和 CLI 逻辑分离到不同的包 |
| **无全局状态** | 所有依赖必须显式注入；无全局变量 |

### 4.2 错误处理

| 错误条件 | 退出码 | 行为 |
|-----------------|-----------|----------|
| 无效 URL 格式 | 1 | 向 stderr 打印描述性错误 |
| 资源未找到（404） | 2 | 向 stderr 打印"资源未找到"错误 |
| 认证失败（401） | 3 | 向 stderr 打印认证错误 |
| 超过速率限制（429） | 4 | 向 stderr 打印 GitHub 的速率限制错误 |
| 网络超时 | 5 | 向 stderr 打印超时错误 |
| 输出文件写入失败 | 6 | 向 stderr 打印文件 I/O 错误 |
| API 部分失败 | 7 | 打印特定错误；尽可能返回部分结果 |

**错误消息格式：**
```bash
$ issue2md https://github.com/owner/repo/issues/999999
error: resource not found: https://github.com/owner/repo/issues/999999
```

### 4.3 性能要求

| 指标 | 要求 |
|--------|-------------|
| **启动时间** | 工具应在 100ms 内启动并开始获取 |
| **输出生成** | 对于典型 Issue（≤ 50 条评论），Markdown 生成应在 500ms 内完成 |
| **内存使用** | 典型用例的内存占用保持在 50MB 以下 |
| **无缓存** | 不需要本地缓存；每次运行获取新数据 |

### 4.4 测试策略

遵循项目宪法：

1. **测试先行开发：** 所有功能必须从失败的测试开始
2. **表格驱动测试：** 单元测试应使用 Go 的表格驱动测试模式
3. **集成测试：** 优先使用真实 GitHub API 的集成测试，而非 mock
4. **无 Golden 文件：** 避免脆弱的 golden 文件测试；使用结构化断言

---

## 5. 验收标准

### 5.1 快乐路径测试

| 测试用例 | 输入 | 预期输出 |
|-----------|-------|-----------------|
| 基本 Issue 转换 | 有效的 GitHub Issue URL | 有效的 Markdown，包含所有内容，输出到 stdout |
| 带审查评论的 PR | 有效的 GitHub PR URL | Markdown，审查评论按时间顺序排列 |
| 带答案的 Discussion | 有效的 Discussion URL | Markdown，已接受的答案已标记 |
| 输出到文件 | URL + `-o file.md` | 创建包含内容的文件 |
| 启用 Reactions | URL + `-enable-reactions` | 评论包含反应计数 |
| 启用用户链接 | URL + `-enable-user-links` | 用户名渲染为链接 |
| 使用认证 Token | `GITHUB_TOKEN=xxx issue2md <url>` | 使用 token 进行 API 调用 |

### 5.2 错误路径测试

| 测试用例 | 输入 | 预期行为 |
|-----------|-------|-------------------|
| 无效 URL | `https://example.com/not-github` | 退出码 1，错误消息 |
| 不存在的资源 | 有效 URL 模式，错误 ID | 退出码 2，"未找到"错误 |
| 无 Token 访问私有仓库 | 私有仓库 URL，无 token | 退出码 2 或 3，认证错误 |
| 网络超时 | 模拟超时 | 退出码 5，超时错误 |
| 写入无效路径 | `-o /root/file.md`（无权限） | 退出码 6，权限错误 |

### 5.3 边界情况测试

| 测试用例 | 输入 | 预期输出 |
|-----------|-------|-----------------|
| 无评论的 Issue | 有效的 Issue URL，无评论 | Markdown 包含正文，空的评论部分 |
| 多评论的 Issue | 有 100+ 条评论的 Issue | 所有评论按时间顺序排列 |
| 特殊字符的 Issue | 标题/正文包含表情符号、unicode | 在输出中正确编码 |
| 深层嵌套的 Discussion | 5+ 层嵌套回复 | 正确展平，带引用块嵌套 |
| 草稿状态的 PR | 草稿 PR URL | 状态显示为 "draft" |

---

## 6. 输出示例

### 6.1 Issue 示例

**输入：** `https://github.com/golang/go/issues/12345`

**输出：**
```yaml
---
title: "proposal: go2: generic programming suffix"
url: "https://github.com/golang/go/issues/12345"
author: "gopher"
created_at: "2026-01-14T10:30:00Z"
state: "open"
labels: ["proposal", "language-design"]
milestone: "Go2"
assignees: ["rsc", "iant"]
---

# [Open] proposal: go2: generic programming suffix

**Metadata:** [proposal] [language-design] | Milestone: Go2 | Assignees: @rsc, @iant

**Created by** @gopher **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/golang/go/issues/12345)**

---

## Body

This is a proposal for adding generic programming to Go 2...

---

## Comments

### @dev1 - 2026-01-14 11:00:00 UTC

I think this is a great proposal! Have you considered...

> ### @gopher - 2026-01-14 11:15:00 UTC
>
> Yes, we considered that approach but...

### @dev2 - 2026-01-14 12:30:00 UTC

What about the performance implications?
```

### 6.2 Pull Request 示例

**输入：** `https://github.com/owner/repo/pull/42`

**输出：**
```yaml
---
title: "PR: Implement user authentication"
url: "https://github.com/owner/repo/pull/42"
author: "contributor"
created_at: "2026-01-14T09:00:00Z"
state: "merged"
labels: ["enhancement", "security"]
assignees: ["maintainer"]
---

# [Merged] PR: Implement user authentication

**Metadata:** [enhancement] [security] | Assignees: @maintainer

**Created by** @contributor **on** 2026-01-14 09:00:00 UTC | **[View Original](https://github.com/owner/repo/pull/42)**

---

## Body

This PR adds OAuth2 authentication using...

---

## Comments

### @reviewer1 - 2026-01-14 09:30:00 UTC

Great work! I have a few suggestions on the token validation logic.

> ### @contributor - 2026-01-14 09:45:00 UTC
>
> Thanks! I'll address those in the next commit.

### @bot - 2026-01-14 10:00:00 UTC

❌ CI failed on test-linux-amd64

### @reviewer1 - 2026-01-14 10:15:00 UTC

Approved! LGTM
```

### 6.3 Discussion 示例

**输入：** `https://github.com/community/discussions/789`

**输出：**
```yaml
---
title: "Best practices for error handling in 2026?"
url: "https://github.com/community/discussions/789"
author: "newbie"
created_at: "2026-01-14T08:00:00Z"
state: "open"
labels: ["question"]
---

# [Open] Best practices for error handling in 2026?

**Metadata:** [question]

**Created by** @newbie **on** 2026-01-14 08:00:00 UTC | **[View Original](https://github.com/community/discussions/789)**

---

## Body

I'm starting a new Go project and wondering...

---

## Comments

### @expert1 - 2026-01-14 08:30:00 UTC

The standard approach in Go is to return errors...

> ### @newbie - 2026-01-14 08:45:00 UTC
>
> What about wrapping errors?

### @expert2 - 2026-01-14 09:00:00 UTC

> ✅ **Accepted Answer**
>
> For modern Go (1.24+), you should use `fmt.Errorf` with `%w` for wrapping:

> ```go
> if err != nil {
>     return fmt.Errorf("operation failed: %w", err)
> }
> ```

> This preserves the error chain and allows `errors.Is` and `errors.As` to work properly.

### @expert1 - 2026-01-14 09:15:00 UTC

Great answer! I'd also add that...
```

---

## 7. 技术约束

### 7.1 Go 版本
- 最低 Go 版本：**1.24**
- 在适当的地方使用现代 Go 特性

### 7.2 外部依赖

遵循项目宪法，优先使用标准库。允许的依赖：

| 依赖 | 用途 | 理由 |
|------------|---------|-----------|
| `net/http` | HTTP 客户端 | 标准库 |
| `encoding/json` | JSON 解析 | 标准库 |
| `text/template` | Markdown 生成 | 标准库 |

**未来可能添加的内容**（仅在必要时）：
- GitHub API 客户端库（如果标准库证明不足）

### 7.3 构建工具
- 使用 `Makefile` 进行所有构建操作
- `make test` - 运行所有测试
- `make build` - 构建 CLI 二进制文件
- `make lint` - 运行 linter

---

## 8. 完成定义

当满足以下条件时，功能被视为"完成"：

1. ✅ 第 5 节中的所有验收标准通过
2. ✅ 代码遵循项目宪法（简单性、测试先行、显式错误处理）
3. ✅ 所有测试都是表格驱动测试（第 4.4 节）
4. ✅ 错误消息清晰且可操作
5. ✅ 文档已更新（README、使用示例）
6. ✅ 代码通过 `go vet`、`gofmt` 和任何配置的 linter
7. ✅ 手动测试确认快乐路径端到端工作

---

**规格说明结束**
