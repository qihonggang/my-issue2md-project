# issue2md - API 接口草图

**版本：** 1.0
**状态：** 设计草稿
**创建日期：** 2026-01-14

本文档描述 `internal/` 下各包对外暴露的主要接口签名，作为后续开发的参考。

---

## 1. `internal/parser` - URL 解析与类型识别

### 1.1 核心类型

```go
// ResourceType 表示 GitHub 资源的类型
type ResourceType int

const (
    ResourceTypeUnknown ResourceType = iota
    ResourceTypeIssue
    ResourceTypePullRequest
    ResourceTypeDiscussion
)

// String 返回资源类型的字符串表示
func (t ResourceType) String() string

// ParsedURL 表示解析后的 GitHub URL
type ParsedURL struct {
    BaseURL     string          // 原始 URL
    Owner       string          // 仓库所有者
    Repo        string          // 仓库名称
    Type        ResourceType    // 资源类型
    Number      int             // Issue/PR/Discussion 编号
}
```

### 1.2 主要函数

```go
// ParseURL 解析 GitHub URL 并返回 ParsedURL
// 如果 URL 格式无效或不是 GitHub URL，返回错误
func ParseURL(urlStr string) (*ParsedURL, error)

// IsValidGitHubURL 检查字符串是否是有效的 GitHub URL
func IsValidGitHubURL(urlStr string) bool

// BuildAPIURL 根据 ParsedURL 构建 GitHub API endpoint URL
func BuildAPIURL(parsed *ParsedURL) string
```

### 1.3 错误处理

```go
// InvalidURLError 表示 URL 格式无效
type InvalidURLError struct {
    URL string
    Err error
}

func (e *InvalidURLError) Error() string
func (e *InvalidURLError) Unwrap() error
```

---

## 2. `internal/github` - GitHub API 交互

### 2.1 核心类型

```go
// Client 表示 GitHub API 客户端
type Client struct {
    httpClient  *http.Client
    token       string           // GitHub Personal Access Token（可选）
    baseURL     string           // GitHub API base URL
}

// Comment 表示 GitHub 评论
type Comment struct {
    ID        int64
    Author    string
    Body      string
    CreatedAt time.Time
    UpdatedAt time.Time
    Reactions *ReactionCounts   // 可选
    IsAnswer  bool              // 仅 Discussion，是否为已接受答案
}

// ReactionCounts 表示评论的反应计数
type ReactionCounts struct {
    ThumbsUp   int
    ThumbsDown int
    Laugh      int
    Hooray     int
    Confused   int
    Heart      int
    Rocket     int
    Eyes       int
}

// Resource 表示 GitHub 资源（Issue/PR/Discussion）的完整数据
type Resource struct {
    Type        ResourceType
    Number      int
    Title       string
    Author      string
    Body        string
    State       string           // "open", "closed", "merged", "draft"
    CreatedAt   time.Time
    UpdatedAt   time.Time
    URL         string           // 原始 URL
    Labels      []string
    Milestone   *string
    Assignees   []string
    Comments    []Comment
}
```

### 2.2 主要接口

```go
// NewClient 创建一个新的 GitHub API 客户端
// token 为可选的 GitHub Personal Access Token，从环境变量 GITHUB_TOKEN 读取
func NewClient(token string) *Client

// FetchResource 根据 ParsedURL 获取完整的资源数据
// enableReactions 控制是否获取 reactions 数据
func (c *Client) FetchResource(ctx context.Context, parsed *parser.ParsedURL, enableReactions bool) (*Resource, error)
```

### 2.3 内部方法（不对外暴露）

```go
// fetchIssueComments 获取 Issue 的评论
func (c *Client) fetchIssueComments(ctx context.Context, owner, repo string, number int, enableReactions bool) ([]Comment, error)

// fetchPRComments 获取 PR 的评论（包括 review comments）
func (c *Client) fetchPRComments(ctx context.Context, owner, repo string, number int, enableReactions bool) ([]Comment, error)

// fetchDiscussionComments 获取 Discussion 的评论
func (c *Client) fetchDiscussionComments(ctx context.Context, owner, repo string, number int, enableReactions bool) ([]Comment, error)

// makeRequest 发送 HTTP 请求到 GitHub API
func (c *Client) makeRequest(ctx context.Context, method, url string) (*http.Response, error)
```

### 2.4 错误处理

```go
// APIError 表示 GitHub API 返回的错误
type APIError struct {
    StatusCode int
    Message    string
    URL        string
}

func (e *APIError) Error() string

// IsNotFound 检查错误是否为 404
func (e *APIError) IsNotFound() bool

// IsUnauthorized 检查错误是否为 401
func (e *APIError) IsUnauthorized() bool

// IsRateLimited 检查错误是否为 429
func (e *APIError) IsRateLimited() bool
```

---

## 3. `internal/converter` - 数据转换为 Markdown

### 3.1 核心类型

```go
// Options 控制 Markdown 转换行为
type Options struct {
    EnableReactions    bool     // 是否包含 reactions
    EnableUserLinks    bool     // 是否将用户名渲染为链接
    TimeZone           string   // 时区（如 "UTC", "Asia/Shanghai"），默认 UTC
}

// Converter 负责将 Resource 转换为 Markdown
type Converter struct {
    options Options
}
```

### 3.2 主要接口

```go
// NewConverter 创建一个新的 Converter
func NewConverter(opts Options) *Converter

// Convert 将 Resource 转换为 Markdown 格式的字节数组
func (c *Converter) Convert(resource *github.Resource) ([]byte, error)

// ConvertToString 将 Resource 转换为 Markdown 字符串
func (c *Converter) ConvertToString(resource *github.Resource) (string, error)

// WriteToFile 将 Resource 转换为 Markdown 并写入文件
func (c *Converter) WriteToFile(resource *github.Resource, filepath string) error
```

### 3.3 内部方法（模板相关）

```go
// generateFrontmatter 生成 YAML frontmatter
func (c *Converter) generateFrontmatter(r *github.Resource) string

// generateBody 生成 Markdown 正文
func (c *Converter) generateBody(r *github.Resource) string

// generateComments 生成评论部分
func (c *Converter) generateComments(r *github.Resource) string

// formatUser 格式化用户名（根据选项决定是否渲染为链接）
func (c *Converter) formatUser(username string) string

// formatTime 格式化时间戳
func (c *Converter) formatTime(t time.Time) string

// formatReactions 格式化 reactions
func (c *Converter) formatReactions(reactions *github.ReactionCounts) string
```

---

## 4. `internal/config` - 配置管理

### 4.1 核心类型

```go
// Config 表示应用的配置
type Config struct {
    GitHubToken     string      // 从环境变量 GITHUB_TOKEN 读取
    OutputFile      string      // 输出文件路径，空字符串表示 stdout
    EnableReactions bool        // 是否启用 reactions
    EnableUserLinks bool        // 是否启用用户链接
}

// ExitCode 定义错误退出码
type ExitCode int

const (
    ExitCodeSuccess       ExitCode = 0
    ExitCodeInvalidURL    ExitCode = 1
    ExitCodeNotFound      ExitCode = 2
    ExitCodeUnauthorized  ExitCode = 3
    ExitCodeRateLimited   ExitCode = 4
    ExitCodeTimeout       ExitCode = 5
    ExitCodeWriteError    ExitCode = 6
    ExitCodeAPIError      ExitCode = 7
)
```

### 4.2 主要函数

```go
// LoadConfig 从命令行参数和环境变量加载配置
func LoadConfig(args []string) (*Config, error)

// Validate 验证配置是否有效
func (c *Config) Validate() error
```

---

## 5. `internal/cli` - 命令行接口

### 5.1 核心类型

```go
// App 表示 CLI 应用
type App struct {
    config *config.Config
    stdout io.Writer
    stderr io.Writer
}

// RunResult 表示应用的运行结果
type RunResult struct {
    ExitCode config.ExitCode
    Error    error
}
```

### 5.2 主要接口

```go
// NewApp 创建一个新的 CLI 应用
func NewApp(cfg *config.Config, stdout, stderr io.Writer) *App

// Run 运行 CLI 应用
func (a *App) Run(ctx context.Context) *RunResult

// printError 向 stderr 打印格式化的错误消息
func (a *App) printError(err error)

// printUsage 打印使用说明
func (a *App) printUsage()
```

---

## 6. 包依赖关系

```
cmd/issue2md
    └── internal/cli
            ├── internal/config
            ├── internal/parser
            ├── internal/github
            │       └── internal/parser
            └── internal/converter
                    └── internal/github
                            └── internal/parser
```

**依赖原则：**
- `parser` 不依赖任何其他 internal 包
- `github` 仅依赖 `parser`
- `converter` 仅依赖 `github`（间接依赖 `parser`）
- `config` 不依赖任何其他 internal 包
- `cli` 依赖 `config`、`parser`、`github`、`converter`

---

## 7. 接口使用示例

### 7.1 典型的使用流程

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/user/issue2md/internal/cli"
    "github.com/user/issue2md/internal/config"
)

func main() {
    // 1. 加载配置
    cfg, err := config.LoadConfig(os.Args[1:])
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\n", err)
        os.Exit(1)
    }

    // 2. 创建并运行 CLI 应用
    app := cli.NewApp(cfg, os.Stdout, os.Stderr)
    result := app.Run(context.Background())

    // 3. 退出
    os.Exit(int(result.ExitCode))
}
```

### 7.2 直接使用各个包

```go
// 解析 URL
parsed, err := parser.ParseURL("https://github.com/golang/go/issues/12345")
if err != nil {
    log.Fatal(err)
}

// 获取资源数据
client := github.NewClient(os.Getenv("GITHUB_TOKEN"))
resource, err := client.FetchResource(context.Background(), parsed, true)
if err != nil {
    log.Fatal(err)
}

// 转换为 Markdown
converter := converter.NewConverter(converter.Options{
    EnableReactions: true,
    EnableUserLinks: true,
})
markdown, err := converter.ConvertToString(resource)
if err != nil {
    log.Fatal(err)
}

fmt.Println(markdown)
```

---

## 8. 测试策略

### 8.1 单元测试

每个包都应包含表格驱动的单元测试：

```go
func TestParseURL(t *testing.T) {
    tests := []struct {
        name    string
        url     string
        want    *parser.ParsedURL
        wantErr bool
    }{
        // ...
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // ...
        })
    }
}
```

### 8.2 集成测试

`internal/github` 包应包含真实的 GitHub API 集成测试（使用公开仓库）：

```go
func TestClient_FetchResource_RealAPI(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    client := NewClient("")
    parsed, _ := parser.ParseURL("https://github.com/golang/go/issues/12345")

    resource, err := client.FetchResource(context.Background(), parsed, false)
    if err != nil {
        t.Fatalf("FetchResource failed: %v", err)
    }

    // 断言
}
```

---

## 9. 待定事项

以下问题需要在实现过程中决定：

1. **时区处理**：是否需要支持非 UTC 时区？
2. **错误重试**：网络错误是否需要重试？目前设计为不重试。
3. **并发获取**：评论获取是否需要并发？（可能不必要，保持简单）
4. **模板引擎**：是否使用 `text/template` 还是简单的字符串拼接？

---

**API 草图结束**
