# issue2md

将 GitHub Issue、Pull Request 和 Discussion 转换为格式良好的 Markdown 文件。

## 项目简介

`issue2md` 是一个用 Go 编写的命令行工具和 Web 服务，可以将 GitHub 上的 Issue、Pull Request 和 Discussion 转换为 Markdown 格式，便于离线查阅、归档和知识管理。

## 核心特性

- **多资源支持**: 支持 GitHub Issue、Pull Request 和 Discussion
- **双模式运行**: 提供 CLI 命令行工具和 Web 界面两种使用方式
- **YAML Frontmatter**: 输出包含结构化元数据（标题、作者、标签、里程碑等）
- **评论处理**: 按时间顺序展示所有评论，支持嵌套回复
- **可选功能**:
  - 显示表情反应计数（Reactions）
  - 将用户名渲染为 GitHub 链接
- **零外部依赖**: 仅使用 Go 标准库
- **安全设计**: GitHub Token 仅通过环境变量传递，避免凭证泄露

## 安装指南

### 从源码构建

要求: Go 1.24 或更高版本

```bash
# 克隆仓库
git clone https://github.com/qihonggang/issue2md.git
cd issue2md

# 构建 CLI 工具
make build

# 构建 Web 服务
make web

# 二进制文件输出到 bin/ 目录
ls bin/
# issue2md      - CLI 工具
# issue2md-web  - Web 服务
```

### 安装到系统

```bash
make install
```

## 使用方法

### CLI 命令行工具

#### 基本用法

```bash
# 输出到 stdout
issue2md <github-url>

# 输出到文件
issue2md <github-url> -o output.md
# 或
issue2md <github-url> output.md
```

#### 命令行参数

| 参数 | 类型 | 默认值 | 描述 |
|------|------|--------|------|
| `<url>` | string | (必需) | GitHub Issue/PR/Discussion URL |
| `-o`, `--output` | string | stdout | 输出文件路径 |
| `-enable-reactions` | bool | false | 包含表情反应计数 |
| `-enable-user-links` | bool | false | 将用户名渲染为 GitHub 链接 |

#### 环境变量

| 变量 | 描述 |
|------|------|
| `GITHUB_TOKEN` | GitHub Personal Access Token（可选，用于提高 API 速率限制） |

#### 使用示例

```bash
# 基本转换
issue2md https://github.com/golang/go/issues/1

# 保存到文件
issue2md https://github.com/golang/go/issues/1 -o issue.md

# 启用所有可选功能
issue2md https://github.com/golang/go/issues/1 \
  -o issue.md \
  -enable-reactions \
  -enable-user-links

# 使用 GitHub Token（提高速率限制）
GITHUB_TOKEN=ghp_xxxx issue2md https://github.com/owner/repo/issues/123
```

#### 支持的 URL 格式

```
https://github.com/owner/repo/issues/123
https://github.com/owner/repo/pull/456
https://github.com/owner/repo/discussions/789
```

#### 退出码

| 退出码 | 含义 |
|--------|------|
| 0 | 成功 |
| 1 | 无效的 URL 格式 |
| 2 | 资源未找到 (404) |
| 3 | 认证失败 (401) |
| 4 | 超过速率限制 (429) |
| 5 | 网络超时 |
| 6 | 文件写入失败 |
| 7 | API 错误 |

### Web 界面

#### 启动服务

```bash
# 默认端口 8080
./bin/issue2md-web

# 指定端口
./bin/issue2md-web -port 3000

# 指定绑定地址
./bin/issue2md-web -addr 127.0.0.1 -port 8080

# 使用 GitHub Token
GITHUB_TOKEN=ghp_xxxx ./bin/issue2md-web
```

#### Web 服务参数

| 参数 | 类型 | 默认值 | 描述 |
|------|------|--------|------|
| `-port` | int | 8080 | 服务监听端口 |
| `-addr` | string | 0.0.0.0 | 绑定地址 |

#### 使用 Makefile 快速启动

```bash
make run-web
```

然后访问 `http://localhost:8080` 使用 Web 界面。

## 构建方法

项目使用 Makefile 管理构建流程。

### 可用命令

```bash
make help          # 显示所有可用命令

make build         # 构建 CLI 工具
make web           # 构建 Web 服务
make run-web       # 构建并运行 Web 服务

make test          # 运行单元测试
make integration   # 运行集成测试
make coverage      # 运行测试并生成覆盖率报告

make lint          # 运行代码检查
make fmt           # 格式化代码
make fmt-check     # 检查代码格式

make clean         # 清理构建产物
make install       # 安装到 GOPATH/bin
make check         # 运行所有检查 (test + lint + fmt-check)
```

## 输出格式示例

```yaml
---
title: "Issue #123: Fix memory leak"
url: "https://github.com/owner/repo/issues/123"
author: "username"
created_at: "2026-01-14T10:30:00Z"
state: "open"
labels: ["bug", "high-priority"]
milestone: "v1.2.0"
assignees: ["user1", "user2"]
---

# [Open] Issue #123: Fix memory leak

**Metadata:** [bug] [high-priority] | Milestone: v1.2.0 | Assignees: @user1, @user2

**Created by** @username **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/issues/123)**

---

## Body

Issue 正文内容...

---

## Comments

### @commenter1 - 2026-01-14 11:00:00 UTC

评论内容...
```

## 项目结构

```
.
├── cmd/
│   ├── issue2md/         # CLI 入口
│   └── issue2md-web/     # Web 服务入口
├── internal/
│   ├── cli/              # CLI 应用逻辑
│   ├── config/           # 配置管理
│   ├── converter/        # Markdown 转换器
│   ├── github/           # GitHub API 客户端
│   ├── parser/           # URL 解析器
│   └── web/              # Web 服务
├── specs/                # 设计规格文档
├── Makefile
└── README.md
```

## 许可证

MIT License