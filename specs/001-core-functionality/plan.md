# issue2md - 技术实现方案

**版本：** 1.0
**状态：** 技术方案草案
**创建日期：** 2026-01-14
**首席架构师：** AI Agent

---

## 1. 技术上下文总结

### 1.1 项目概述

`issue2md` 是一个命令行工具，用于将 GitHub Issues、Pull Requests 和 Discussions 转换为格式良好的 Markdown 文件，供离线归档和知识管理使用。

### 1.2 技术栈选型

| 类别 | 技术选型 | 理由 |
|------|---------|------|
| **编程语言** | Go 1.24+ | 项目宪法要求，支持现代 Go 特性 |
| **Web 框架** | 标准库 `net/http` | 仅未来 Web 版本使用，符合简单性原则 |
| **GitHub API 客户端** | `google/go-github` v70+ | 成熟的 GitHub API 客户端库，支持 REST 和 GraphQL |
| **Markdown 生成** | 标准库 `strings`、`fmt` | 手动拼接，避免引入不必要的依赖 |
| **HTTP 客户端** | 标准库 `net/http` | 配合 go-github 使用 |
| **数据存储** | 无（实时获取） | 每次运行从 GitHub API 获取数据 |
| **构建工具** | `Makefile` + `go build` | 标准化构建流程 |

### 1.3 外部依赖

```go
// go.mod
module github.com/user/issue2md

go 1.24

require (
    github.com/google/go-github v70.0.0
    golang.org/x/oauth2 v0.24.0 // 用于 GitHub Token 认证
)
```

**依赖审查：**
- `google/go-github`：GitHub 官方推荐的 Go 客户端库，维护活跃
- `golang.org/x/oauth2`：Google 维护的 OAuth2 库，与 go-github 配合使用
- 两个依赖都是 Google 维护，质量有保证

---

## 2. "合宪性"审查

本技术方案逐条对照 `constitution.md` 进行审查：

### 2.1 第一条：简单性原则

| 条款 | 要求 | 本方案实现 | 审查结果 |
|------|------|-----------|---------|
| 1.1 YAGNI | 只实现 spec.md 明确要求的功能 | ✅ 严格按照 spec.md 实现，不添加额外功能 | **通过** |
| 1.2 标准库优先 | 优先使用 Go 标准库 | ✅ Markdown 生成使用 strings/fmt，HTTP 使用 net/http | **通过** |
| 1.3 反过度工程 | 简单函数优于复杂接口 | ✅ 数据结构简单直接，函数签名清晰 | **通过** |

**审查意见：** 本方案仅引入 2 个外部依赖（go-github、oauth2），且都有明确必要性（GitHub API 交互和 Token 认证）。Markdown 生成采用手动拼接，符合"简单性原则"。

### 2.2 第二条：测试先行铁律

| 条款 | 要求 | 本方案实现 | 审查结果 |
|------|------|-----------|---------|
| 2.1 TDD 循环 | Red-Green-Refactor | ✅ 每个功能从失败的测试开始 | **通过** |
| 2.2 表格驱动 | 单元测试使用表格驱动 | ✅ 所有单元测试采用表格驱动模式 | **通过** |
| 2.3 拒绝 Mocks | 优先集成测试 | ✅ GitHub API 测试使用真实公开仓库 | **通过** |

**审查意见：** 本方案明确了测试策略，将在实现阶段严格执行 TDD 流程。

### 2.3 第三条：明确性原则

| 条款 | 要求 | 本方案实现 | 审查结果 |
|------|------|-----------|---------|
| 3.1 错误处理 | 所有错误显式处理，使用 %w 包装 | ✅ 定义了清晰的错误类型和退出码 | **通过** |
| 3.2 无全局变量 | 依赖显式注入 | ✅ 所有依赖通过函数参数或结构体构造注入 | **通过** |

**审查意见：** 本方案的核心数据结构不包含任何全局状态，所有配置通过 `Config` 结构体传递。

### 2.4 审查结论

**本技术方案完全符合 `constitution.md` 的所有条款，可以进入实施阶段。**

---

## 3. 项目结构细化

### 3.1 目录结构

```
issue2md/
├── cmd/
│   ├── issue2md/
│   │   └── main.go                 # CLI 入口点
│   └── issue2mdweb/                # Web 版本（未来）
│       └── main.go
├── internal/
│   ├── parser/                     # URL 解析与类型识别
│   │   ├── parser.go
│   │   ├── parser_test.go
│   │   └── types.go
│   ├── github/                     # GitHub API 交互
│   │   ├── client.go
│   │   ├── client_test.go
│   │   ├── types.go                # 核心数据结构
│   │   ├── issues.go               # Issue 相关 API
│   │   ├── pulls.go                # PR 相关 API
│   │   └── discussions.go          # Discussion 相关 API
│   ├── converter/                  # Markdown 转换
│   │   ├── converter.go
│   │   ├── converter_test.go
│   │   ├── frontmatter.go          # YAML frontmatter 生成
│   │   ├── body.go                 # 正文生成
│   │   └── comments.go             # 评论部分生成
│   ├── cli/                        # 命令行接口
│   │   ├── app.go
│   │   ├── app_test.go
│   │   └── errors.go
│   └── config/                     # 配置管理
│       ├── config.go
│       └── config_test.go
├── web/                            # Web 资源（未来）
│   ├── templates/
│   └── static/
├── specs/
│   └── 001-core-functionality/
│       ├── spec.md
│       ├── api-sketch.md
│       └── plan.md                 # 本文档
├── Makefile
├── go.mod
├── go.sum
├── CLAUDE.md
├── constitution.md
└── README.md
```

### 3.2 包职责与依赖关系

```
┌─────────────────────────────────────────────────────────────────┐
│                        cmd/issue2md                             │
│                           │                                     │
│                           ▼                                     │
│ ┌─────────────────────────────────────────────────────────────┐ │
│ │                      internal/cli                            │ │
│ │  职责：命令行参数解析、应用流程编排、错误处理                 │ │
│ │  依赖：config、parser、github、converter                      │ │
│ └─────────────────────────────────────────────────────────────┘ │
│           │              │              │              │        │
│           ▼              ▼              ▼              ▼        │
│ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────┐ │
│ │config       │ │parser       │ │github       │ │converter│ │
│ │配置加载      │ │URL 解析      │ │API 调用      │ │Markdown  │ │
│ │无依赖        │ │无依赖        │ │→ parser      │ │→ github  │ │
│ └──────────────┘ └──────────────┘ └──────────────┘ └──────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

**依赖原则（单向，无循环）：**
1. `config` - 独立，无依赖
2. `parser` - 独立，无依赖
3. `github` - 仅依赖 `parser`
4. `converter` - 仅依赖 `github`（间接依赖 `parser`）
5. `cli` - 依赖上述所有包

### 3.3 包接口设计原则

每个包仅对外暴露必要的接口，内部实现细节隐藏：

```go
// 每个包的导出接口
package parser → ParseURL(url) (*ParsedURL, error)
package github → FetchResource(ctx, parsed) (*Resource, error)
package converter → Convert(resource) ([]byte, error)
package config → LoadConfig(args) (*Config, error)
package cli → NewApp(cfg) *App; Run(ctx) ExitCode
```

---

## 4. 核心数据结构

### 4.1 数据流转图

```
用户输入 URL
      │
      ▼
┌─────────────┐
│  ParsedURL  │ (parser 包)
│  - Type     │
│  - Owner    │
│  - Repo     │
│  - Number   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Resource   │ (github 包)
│  - Type     │
│  - Title    │
│  - Author   │
│  - State    │
│  - Body     │
│  - Labels   │
│  - Comments │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  []byte     │ (Markdown 输出)
└─────────────┘
```

### 4.2 核心数据结构定义

```go
// internal/parser/types.go
package parser

// ResourceType 表示 GitHub 资源的类型
type ResourceType int

const (
    ResourceTypeUnknown ResourceType = iota
    ResourceTypeIssue
    ResourceTypePullRequest
    ResourceTypeDiscussion
)

// String 返回资源类型的字符串表示
func (t ResourceType) String() string {
    switch t {
    case ResourceTypeIssue:
        return "issue"
    case ResourceTypePullRequest:
        return "pull"
    case ResourceTypeDiscussion:
        return "discussion"
    default:
        return "unknown"
    }
}

// ParsedURL 表示解析后的 GitHub URL
type ParsedURL struct {
    BaseURL string       // 原始 URL
    Owner   string       // 仓库所有者
    Repo    string       // 仓库名称
    Type    ResourceType // 资源类型
    Number  int          // Issue/PR/Discussion 编号
}

// InvalidURLError 表示 URL 格式无效
type InvalidURLError struct {
    URL string
    Err error
}

func (e *InvalidURLError) Error() string {
    return fmt.Sprintf("invalid GitHub URL: %s: %v", e.URL, e.Err)
}

func (e *InvalidURLError) Unwrap() error {
    return e.Err
}
```

```go
// internal/github/types.go
package github

import "time"

// Comment 表示 GitHub 评论
type Comment struct {
    ID        int64            // 评论 ID
    Author    string           // 作者用户名
    Body      string           // 评论内容（Markdown 格式）
    CreatedAt time.Time        // 创建时间
    UpdatedAt time.Time        // 更新时间
    Reactions *ReactionCounts  // 反应计数（可选）
    IsAnswer  bool             // 是否为已接受答案（仅 Discussion）
}

// ReactionCounts 表示评论的反应计数
type ReactionCounts struct {
    ThumbsUp   int // 👍
    ThumbsDown int // 👎
    Laugh      int // 😄
    Hooray     int // 🎉
    Confused   int // 😕
    Heart      int // ❤️
    Rocket     int // 🚀
    Eyes       int // 👀
}

// Resource 表示 GitHub 资源的完整数据
type Resource struct {
    Type      parser.ResourceType // 资源类型
    Number    int                  // 编号
    Title     string               // 标题
    Author    string               // 创建者用户名
    Body      string               // 正文内容（Markdown 格式）
    State     string               // 状态: "open", "closed", "merged", "draft"
    CreatedAt time.Time            // 创建时间
    UpdatedAt time.Time            // 更新时间
    URL       string               // 原始 URL
    Labels    []string             // 标签列表
    Milestone *string              // 里程碑（可选）
    Assignees []string             // 受理人列表
    Comments  []Comment            // 评论列表（按时间正序）
}

// APIError 表示 GitHub API 返回的错误
type APIError struct {
    StatusCode int               // HTTP 状态码
    Message    string            // 错误消息
    URL        string            // 请求的 URL
    Err        error             // 原始错误
}

func (e *APIError) Error() string {
    return fmt.Sprintf("GitHub API error (status %d): %s for %s", e.StatusCode, e.Message, e.URL)
}

func (e *APIError) Unwrap() error {
    return e.Err
}

func (e *APIError) IsNotFound() bool    { return e.StatusCode == 404 }
func (e *APIError) IsUnauthorized() bool { return e.StatusCode == 401 }
func (e *APIError) IsRateLimited() bool  { return e.StatusCode == 429 }
```

```go
// internal/config/config.go
package config

// ExitCode 定义错误退出码（对应 spec.md 4.2 节）
type ExitCode int

const (
    ExitCodeSuccess      ExitCode = 0
    ExitCodeInvalidURL   ExitCode = 1
    ExitCodeNotFound     ExitCode = 2
    ExitCodeUnauthorized ExitCode = 3
    ExitCodeRateLimited  ExitCode = 4
    ExitCodeTimeout      ExitCode = 5
    ExitCodeWriteError   ExitCode = 6
    ExitCodeAPIError     ExitCode = 7
)

// Config 表示应用的配置
type Config struct {
    GitHubToken     string  // GitHub Personal Access Token（从环境变量读取）
    URL             string  // 待转换的 GitHub URL
    OutputFile      string  // 输出文件路径，空字符串表示 stdout
    EnableReactions bool    // 是否包含 reactions
    EnableUserLinks bool    // 是否将用户名渲染为链接
}
```

```go
// internal/converter/converter.go
package converter

// Options 控制 Markdown 转换行为
type Options struct {
    EnableReactions bool   // 是否包含 reactions
    EnableUserLinks bool   // 是否将用户名渲染为链接
    TimeZone        string // 时区（如 "UTC", "Asia/Shanghai"），默认 UTC
}

// Converter 负责将 Resource 转换为 Markdown
type Converter struct {
    options Options
}
```

---

## 5. 接口设计

### 5.1 `internal/parser` 包

```go
// Package parser 提供 GitHub URL 解析功能
package parser

// ParseURL 解析 GitHub URL 并返回 ParsedURL
//
// 支持的 URL 格式：
//   - https://github.com/owner/repo/issues/123
//   - https://github.com/owner/repo/pull/456
//   - https://github.com/owner/repo/discussions/789
//
// 如果 URL 格式无效或不是 GitHub URL，返回 *InvalidURLError
func ParseURL(urlStr string) (*ParsedURL, error) {
    // 实现细节...
}

// IsValidGitHubURL 检查字符串是否是有效的 GitHub URL
func IsValidGitHubURL(urlStr string) bool {
    _, err := ParseURL(urlStr)
    return err == nil
}

// BuildAPIURL 根据 ParsedURL 构建 GitHub API endpoint URL
// 返回格式：https://api.github.com/repos/owner/repo/issues/123
func BuildAPIURL(parsed *ParsedURL) string {
    return fmt.Sprintf("https://api.github.com/repos/%s/%s/%s/%d",
        parsed.Owner, parsed.Repo, apiPath(parsed.Type), parsed.Number)
}

// apiPath 返回资源类型对应的 API 路径
func apiPath(t ResourceType) string {
    switch t {
    case ResourceTypeIssue:
        return "issues"
    case ResourceTypePullRequest:
        return "pulls"
    case ResourceTypeDiscussion:
        return "discussions"
    default:
        return ""
    }
}
```

### 5.2 `internal/github` 包

```go
// Package github 提供 GitHub API 交互功能
package github

import (
    "context"
    "github.com/google/go-github/github"
    "golang.org/x/oauth2"
    "github.com/user/issue2md/internal/parser"
)

// NewClient 创建一个新的 GitHub API 客户端
//
// token 参数为可选的 GitHub Personal Access Token。
// 如果 token 为空字符串，将以未认证方式访问（受速率限制）。
func NewClient(token string) *Client {
    httpClient := &http.Client{Timeout: 30 * time.Second}

    if token != "" {
        ts := oauth2.StaticTokenSource(
            &oauth2.Token{AccessToken: token},
        )
        httpClient = oauth2.NewClient(context.Background(), ts)
    }

    ghClient := github.NewClient(httpClient)
    return &Client{
        client: ghClient,
        token:  token,
    }
}

// Client 表示 GitHub API 客户端
type Client struct {
    client *github.Client
    token  string
}

// FetchResource 根据 ParsedURL 获取完整的资源数据
//
// enableReactions 控制是否获取 reactions 数据。
// 如果资源不存在，返回 *APIError with IsNotFound() == true。
func (c *Client) FetchResource(ctx context.Context, parsed *parser.ParsedURL, enableReactions bool) (*Resource, error) {
    switch parsed.Type {
    case parser.ResourceTypeIssue:
        return c.fetchIssue(ctx, parsed.Owner, parsed.Repo, parsed.Number, enableReactions)
    case parser.ResourceTypePullRequest:
        return c.fetchPullRequest(ctx, parsed.Owner, parsed.Repo, parsed.Number, enableReactions)
    case parser.ResourceTypeDiscussion:
        return c.fetchDiscussion(ctx, parsed.Owner, parsed.Repo, parsed.Number, enableReactions)
    default:
        return nil, fmt.Errorf("unsupported resource type: %s", parsed.Type)
    }
}

// fetchIssue 获取 Issue 及其评论
func (c *Client) fetchIssue(ctx context.Context, owner, repo string, number int, enableReactions bool) (*Resource, error) {
    // 使用 go-github 的 IssuesService.Get
    issue, _, err := c.client.Issues.Get(ctx, owner, repo, number)
    if err != nil {
        return nil, &APIError{StatusCode: 404, Message: err.Error(), URL: buildURL(owner, repo, "issues", number), Err: err}
    }

    // 获取评论
    comments, _, err := c.client.Issues.ListComments(ctx, owner, repo, number, &github.IssueListCommentsOptions{
        // 按时间正序
    })
    if err != nil {
        return nil, fmt.Errorf("failed to fetch comments: %w", err)
    }

    // 转换为 Resource 结构
    resource := &Resource{
        Type:      parser.ResourceTypeIssue,
        Number:    number,
        Title:     issue.GetTitle(),
        Author:    issue.GetUser().GetLogin(),
        Body:      issue.GetBody(),
        State:     issue.GetState(),
        CreatedAt: issue.GetCreatedAt(),
        UpdatedAt: issue.GetUpdatedAt(),
        URL:       issue.GetHTMLURL(),
        Labels:    extractLabels(issue.Labels),
        Comments:  convertComments(comments, enableReactions),
    }

    return resource, nil
}

// fetchPullRequest 获取 PR 及其评论（包括 review comments）
func (c *Client) fetchPullRequest(ctx context.Context, owner, repo string, number int, enableReactions bool) (*Resource, error) {
    // 类似 fetchIssue，但需要合并 PR 评论和 Review Comments
    // ...
}

// fetchDiscussion 获取 Discussion 及其评论
func (c *Client) fetchDiscussion(ctx context.Context, owner, repo string, number int, enableReactions bool) (*Resource, error) {
    // 使用 go-github 的 Discussions API
    // ...
}
```

### 5.3 `internal/converter` 包

```go
// Package converter 提供 Resource 到 Markdown 的转换功能
package converter

import (
    "bytes"
    "fmt"
    "strings"
    "time"

    "github.com/user/issue2md/internal/github"
)

// NewConverter 创建一个新的 Converter
func NewConverter(opts Options) *Converter {
    if opts.TimeZone == "" {
        opts.TimeZone = "UTC"
    }
    return &Converter{options: opts}
}

// Convert 将 Resource 转换为 Markdown 格式的字节数组
func (c *Converter) Convert(resource *github.Resource) ([]byte, error) {
    var buf bytes.Buffer

    // 1. 写入 YAML frontmatter
    buf.WriteString(c.generateFrontmatter(resource))
    buf.WriteString("\n\n")

    // 2. 写入正文
    buf.WriteString(c.generateBody(resource))
    buf.WriteString("\n\n")

    // 3. 写入评论
    buf.WriteString(c.generateComments(resource))

    return buf.Bytes(), nil
}

// generateFrontmatter 生成 YAML frontmatter
func (c *Converter) generateFrontmatter(r *github.Resource) string {
    var b strings.Builder

    b.WriteString("---\n")
    b.WriteString(fmt.Sprintf("title: %q\n", r.Title))
    b.WriteString(fmt.Sprintf("url: %q\n", r.URL))
    b.WriteString(fmt.Sprintf("author: %q\n", r.Author))
    b.WriteString(fmt.Sprintf("created_at: %q\n", r.CreatedAt.Format(time.RFC3339)))
    b.WriteString(fmt.Sprintf("state: %q\n", r.State))

    if len(r.Labels) > 0 {
        b.WriteString("labels: [")
        for i, label := range r.Labels {
            if i > 0 {
                b.WriteString(", ")
            }
            b.WriteString(fmt.Sprintf("%q", label))
        }
        b.WriteString("]\n")
    }

    if r.Milestone != nil {
        b.WriteString(fmt.Sprintf("milestone: %q\n", *r.Milestone))
    }

    if len(r.Assignees) > 0 {
        b.WriteString("assignees: [")
        for i, assignee := range r.Assignees {
            if i > 0 {
                b.WriteString(", ")
            }
            b.WriteString(fmt.Sprintf("%q", assignee))
        }
        b.WriteString("]\n")
    }

    b.WriteString("---")
    return b.String()
}

// generateBody 生成 Markdown 正文
func (c *Converter) generateBody(r *github.Resource) string {
    var b strings.Builder

    // 标题行
    stateIcon := stateToIcon(r.State)
    b.WriteString(fmt.Sprintf("# %s %s\n\n", stateIcon, r.Title))

    // 元数据行
    var metadata []string
    if len(r.Labels) > 0 {
        var labels []string
        for _, label := range r.Labels {
            labels = append(labels, fmt.Sprintf("[%s]", label))
        }
        metadata = append(metadata, strings.Join(labels, " "))
    }
    if r.Milestone != nil {
        metadata = append(metadata, fmt.Sprintf("Milestone: %s", *r.Milestone))
    }
    if len(r.Assignees) > 0 {
        assignees := make([]string, len(r.Assignees))
        for i, a := range r.Assignees {
            assignees[i] = "@" + a
        }
        metadata = append(metadata, fmt.Sprintf("Assignees: %s", strings.Join(assignees, ", ")))
    }

    if len(metadata) > 0 {
        b.WriteString(fmt.Sprintf("**Metadata:** %s\n\n", strings.Join(metadata, " | ")))
    }

    // 创建信息行
    author := c.formatUser(r.Author)
    createdAt := c.formatTime(r.CreatedAt)
    b.WriteString(fmt.Sprintf("**Created by** %s **on** %s | **[View Original](%s)**\n\n",
        author, createdAt, r.URL))

    b.WriteString("---\n\n")
    b.WriteString("## Body\n\n")
    b.WriteString(r.Body)
    if r.Body != "" && !strings.HasSuffix(r.Body, "\n") {
        b.WriteString("\n")
    }

    return b.String()
}

// generateComments 生成评论部分
func (c *Converter) generateComments(r *github.Resource) string {
    if len(r.Comments) == 0 {
        return ""
    }

    var b strings.Builder
    b.WriteString("\n---\n\n")
    b.WriteString("## Comments\n\n")

    for _, comment := range r.Comments {
        // 跳过空评论
        if strings.TrimSpace(comment.Body) == "" {
            continue
        }

        author := c.formatUser(comment.Author)
        createdAt := c.formatTime(comment.CreatedAt)
        b.WriteString(fmt.Sprintf("### %s - %s\n\n", author, createdAt))
        b.WriteString(comment.Body)
        if !strings.HasSuffix(comment.Body, "\n") {
            b.WriteString("\n")
        }
        b.WriteString("\n")

        // Reactions
        if c.options.EnableReactions && comment.Reactions != nil {
            reactions := c.formatReactions(comment.Reactions)
            if reactions != "" {
                b.WriteString(fmt.Sprintf("**Reactions:** %s\n\n", reactions))
            }
        }
    }

    return b.String()
}

// formatUser 格式化用户名
func (c *Converter) formatUser(username string) string {
    if c.options.EnableUserLinks {
        return fmt.Sprintf("[@%s](https://github.com/%s)", username, username)
    }
    return "@" + username
}

// formatTime 格式化时间戳
func (c *Converter) formatTime(t time.Time) string {
    return t.UTC().Format("2006-01-02 15:04:05 UTC")
}

// formatReactions 格式化 reactions
func (c *Converter) formatReactions(r *github.ReactionCounts) string {
    var parts []string

    if r.ThumbsUp > 0 {
        parts = append(parts, fmt.Sprintf("👍 %d", r.ThumbsUp))
    }
    if r.ThumbsDown > 0 {
        parts = append(parts, fmt.Sprintf("👎 %d", r.ThumbsDown))
    }
    if r.Laugh > 0 {
        parts = append(parts, fmt.Sprintf("😄 %d", r.Laugh))
    }
    if r.Hooray > 0 {
        parts = append(parts, fmt.Sprintf("🎉 %d", r.Hooray))
    }
    if r.Confused > 0 {
        parts = append(parts, fmt.Sprintf("😕 %d", r.Confused))
    }
    if r.Heart > 0 {
        parts = append(parts, fmt.Sprintf("❤️ %d", r.Heart))
    }
    if r.Rocket > 0 {
        parts = append(parts, fmt.Sprintf("🚀 %d", r.Rocket))
    }
    if r.Eyes > 0 {
        parts = append(parts, fmt.Sprintf("👀 %d", r.Eyes))
    }

    return strings.Join(parts, " | ")
}

// stateToIcon 将状态转换为图标
func stateToIcon(state string) string {
    switch state {
    case "open":
        return "[Open]"
    case "closed":
        return "[Closed]"
    case "merged":
        return "[Merged]"
    case "draft":
        return "[Draft]"
    default:
        return fmt.Sprintf("[%s]", state)
    }
}
```

### 5.4 `internal/config` 包

```go
// Package config 提供配置管理功能
package config

import (
    "flag"
    "fmt"
    "os"
    "strings"
)

// LoadConfig 从命令行参数和环境变量加载配置
func LoadConfig(args []string) (*Config, error) {
    cfg := &Config{}

    // 定义 flag set
    fs := flag.NewFlagSet("issue2md", flag.ContinueOnError)
    fs.BoolVar(&cfg.EnableReactions, "enable-reactions", false, "Include reaction counts")
    fs.BoolVar(&cfg.EnableUserLinks, "enable-user-links", false, "Render usernames as links")
    fs.StringVar(&cfg.OutputFile, "o", "", "Output file path (default: stdout)")
    fs.StringVar(&cfg.OutputFile, "output", "", "Output file path (default: stdout)")

    // 解析参数
    if err := fs.Parse(args); err != nil {
        return nil, fmt.Errorf("failed to parse flags: %w", err)
    }

    // 获取位置参数（URL）
    remaining := fs.Args()
    if len(remaining) == 0 {
        return nil, fmt.Errorf("missing required argument: <url>")
    }

    cfg.URL = remaining[0]

    // 检查是否有第二个位置参数（输出文件）
    if len(remaining) > 1 {
        if cfg.OutputFile != "" {
            return nil, fmt.Errorf("output file specified both as flag and positional argument")
        }
        cfg.OutputFile = remaining[1]
    }

    // 从环境变量读取 GitHub Token
    cfg.GitHubToken = os.Getenv("GITHUB_TOKEN")

    // 验证配置
    if err := cfg.Validate(); err != nil {
        return nil, err
    }

    return cfg, nil
}

// Validate 验证配置是否有效
func (cfg *Config) Validate() error {
    if cfg.URL == "" {
        return fmt.Errorf("URL cannot be empty")
    }

    if !strings.HasPrefix(cfg.URL, "https://github.com/") {
        return fmt.Errorf("invalid GitHub URL: %s", cfg.URL)
    }

    return nil
}
```

### 5.5 `internal/cli` 包

```go
// Package cli 提供命令行接口
package cli

import (
    "context"
    "fmt"
    "io"
    "os"

    "github.com/user/issue2md/internal/config"
    "github.com/user/issue2md/internal/converter"
    "github.com/user/issue2md/internal/github"
    "github.com/user/issue2md/internal/parser"
)

// App 表示 CLI 应用
type App struct {
    config *config.Config
    stdout io.Writer
    stderr io.Writer
}

// NewApp 创建一个新的 CLI 应用
func NewApp(cfg *config.Config, stdout, stderr io.Writer) *App {
    return &App{
        config: cfg,
        stdout: stdout,
        stderr: stderr,
    }
}

// Run 运行 CLI 应用
func (a *App) Run(ctx context.Context) config.ExitCode {
    // 1. 解析 URL
    parsed, err := parser.ParseURL(a.config.URL)
    if err != nil {
        a.printError(err)
        return config.ExitCodeInvalidURL
    }

    // 2. 创建 GitHub 客户端
    client := github.NewClient(a.config.GitHubToken)

    // 3. 获取资源
    resource, err := client.FetchResource(ctx, parsed, a.config.EnableReactions)
    if err != nil {
        a.printError(err)
        return a.handleAPIError(err)
    }

    // 4. 转换为 Markdown
    conv := converter.NewConverter(converter.Options{
        EnableReactions: a.config.EnableReactions,
        EnableUserLinks: a.config.EnableUserLinks,
    })

    markdown, err := conv.Convert(resource)
    if err != nil {
        a.printError(fmt.Errorf("failed to convert to markdown: %w", err))
        return config.ExitCodeAPIError
    }

    // 5. 输出
    if a.config.OutputFile != "" {
        if err := os.WriteFile(a.config.OutputFile, markdown, 0644); err != nil {
            a.printError(fmt.Errorf("failed to write output file: %w", err))
            return config.ExitCodeWriteError
        }
    } else {
        if _, err := a.stdout.Write(markdown); err != nil {
            a.printError(fmt.Errorf("failed to write output: %w", err))
            return config.ExitCodeWriteError
        }
    }

    return config.ExitCodeSuccess
}

// handleAPIError 将 API 错误转换为退出码
func (a *App) handleAPIError(err error) config.ExitCode {
    if apiErr, ok := err.(*github.APIError); ok {
        if apiErr.IsNotFound() {
            return config.ExitCodeNotFound
        }
        if apiErr.IsUnauthorized() {
            return config.ExitCodeUnauthorized
        }
        if apiErr.IsRateLimited() {
            return config.ExitCodeRateLimited
        }
    }
    return config.ExitCodeAPIError
}

// printError 向 stderr 打印格式化的错误消息
func (a *App) printError(err error) {
    fmt.Fprintf(a.stderr, "error: %v\n", err)
}
```

### 5.6 `cmd/issue2md/main.go`

```go
// Command line tool to convert GitHub Issues/PRs/Discussions to Markdown
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/user/issue2md/internal/cli"
    "github.com/user/issue2md/internal/config"
)

func main() {
    // 加载配置
    cfg, err := config.LoadConfig(os.Args[1:])
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\n", err)
        os.Exit(1)
    }

    // 创建并运行应用
    app := cli.NewApp(cfg, os.Stdout, os.Stderr)
    exitCode := app.Run(context.Background())

    os.Exit(int(exitCode))
}
```

---

## 6. 测试策略

### 6.1 单元测试（表格驱动）

```go
// internal/parser/parser_test.go
func TestParseURL(t *testing.T) {
    tests := []struct {
        name    string
        url     string
        want    *parser.ParsedURL
        wantErr bool
        errType error
    }{
        {
            name: "valid issue URL",
            url:  "https://github.com/golang/go/issues/12345",
            want: &parser.ParsedURL{
                BaseURL: "https://github.com/golang/go/issues/12345",
                Owner:   "golang",
                Repo:    "go",
                Type:    parser.ResourceTypeIssue,
                Number:  12345,
            },
            wantErr: false,
        },
        {
            name:    "invalid URL",
            url:     "https://example.com/not-github",
            want:    nil,
            wantErr: true,
            errType: &parser.InvalidURLError{},
        },
        // ... 更多测试用例
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := parser.ParseURL(tt.url)
            if (err != nil) != tt.wantErr {
                t.Errorf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if tt.wantErr && tt.errType != nil {
                if !errors.As(err, &tt.errType) {
                    t.Errorf("ParseURL() error type = %T, want %T", err, tt.errType)
                }
                return
            }
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("ParseURL() = %+v, want %+v", got, tt.want)
            }
        })
    }
}
```

### 6.2 集成测试（真实 GitHub API）

```go
// internal/github/client_integration_test.go
//go:build integration
// +build integration

func TestClient_FetchIssue_RealAPI(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    client := NewClient("")
    parsed, _ := parser.ParseURL("https://github.com/golang/go/issues/12345")

    resource, err := client.FetchResource(context.Background(), parsed, false)
    if err != nil {
        t.Fatalf("FetchResource failed: %v", err)
    }

    // 基本断言
    if resource.Title == "" {
        t.Error("Title should not be empty")
    }
    if resource.Author == "" {
        t.Error("Author should not be empty")
    }
}
```

### 6.3 测试覆盖目标

| 包 | 目标覆盖率 | 测试类型 |
|---|-----------|---------|
| parser | 90%+ | 单元测试（表格驱动） |
| github | 80%+ | 单元测试 + 集成测试 |
| converter | 85%+ | 单元测试（表格驱动） |
| config | 80%+ | 单元测试 |
| cli | 70%+ | 单元测试 + E2E 测试 |

---

## 7. 构建与部署

### 7.1 Makefile

```makefile
# Makefile for issue2md

.PHONY: all build test lint clean integration

# 变量
BINARY_NAME=issue2md
BUILD_DIR=bin
GO=go
GOFLAGS=-v

# 默认目标
all: build

# 构建
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/issue2md

# 测试
test:
	@echo "Running tests..."
	$(GO) test -v -race -short ./...

# 集成测试
integration:
	@echo "Running integration tests..."
	$(GO) test -v -tags=integration ./...

# Lint
lint:
	@echo "Running linters..."
	$(GO) vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	fi

# 格式检查
fmt:
	@echo "Checking formatting..."
	@test -z $$($(GO) fmt ./...)

# 清理
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

# 安装
install: build
	@echo "Installing $(BINARY_NAME)..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/

# 帮助
help:
	@echo "Available targets:"
	@echo "  all         - Build the binary (default)"
	@echo "  build       - Build the binary"
	@echo "  test        - Run unit tests"
	@echo "  integration - Run integration tests"
	@echo "  lint        - Run linters"
	@echo "  fmt         - Check code formatting"
	@echo "  clean       - Remove build artifacts"
	@echo "  install     - Install binary to GOPATH/bin"
```

### 7.2 构建产物

```
bin/
└── issue2md          # macOS/Linux 可执行文件
```

### 7.3 交叉编译（可选）

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o bin/issue2md-linux ./cmd/issue2md

# Windows
GOOS=windows GOARCH=amd64 go build -o bin/issue2md.exe ./cmd/issue2md

# macOS ARM64
GOOS=darwin GOARCH=arm64 go build -o bin/issue2md-darwin-arm64 ./cmd/issue2md
```

---

## 8. 实施计划

### 8.1 开发阶段

| 阶段 | 任务 | 交付物 |
|------|------|-------|
| **Phase 1** | URL 解析器 | `internal/parser` 包及测试 |
| **Phase 2** | GitHub API 客户端 | `internal/github` 包及测试 |
| **Phase 3** | Markdown 转换器 | `internal/converter` 包及测试 |
| **Phase 4** | 配置管理 | `internal/config` 包及测试 |
| **Phase 5** | CLI 集成 | `internal/cli` 包及测试 |
| **Phase 6** | 主入口 | `cmd/issue2md/main.go` |
| **Phase 7** | 端到端测试 | E2E 测试套件 |

### 8.2 里程碑

| 里程碑 | 标准 |
|--------|------|
| M1: URL 解析完成 | 所有 ParseURL 测试通过 |
| M2: API 集成完成 | 可以从真实 GitHub 获取数据 |
| M3: 转换完成 | 可以生成完整的 Markdown |
| M4: MVP 就绪 | 所有验收标准测试通过 |

---

## 9. 风险与缓解

| 风险 | 影响 | 缓解措施 |
|------|------|---------|
| GitHub API 速率限制 | 开发和测试受限 | 使用 Token 进行开发，集成测试使用公开仓库 |
| go-github API 变更 | 代码需要更新 | 固定依赖版本，关注 GitHub 发布公告 |
| Discussion API 差异 | 实现复杂度增加 | 单独实现 `fetchDiscussion` 方法 |

---

## 10. 后续优化方向（MVP 之外）

1. **Web 界面** - `cmd/issue2mdweb`
2. **批量处理** - 支持一次转换多个 URL
3. **缓存机制** - 本地缓存已获取的数据
4. **自定义模板** - 支持用户自定义 Markdown 模板
5. **更多格式** - 支持导出为 JSON、HTML 等格式

---

**技术方案结束**
