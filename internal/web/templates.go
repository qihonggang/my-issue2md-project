// Package web provides HTTP server functionality for issue2md.
package web

import (
	"html/template"
	"io"
)

// IndexData represents data passed to the index template.
type IndexData struct {
	Error           string // Error message to display (empty if no error)
	URL             string // Previously entered URL (for form persistence)
	EnableReactions bool   // Whether reactions checkbox was checked
	EnableUserLinks bool   // Whether user links checkbox was checked
}

// ResultData represents data passed to the result template.
type ResultData struct {
	URL      string // Original GitHub URL
	Markdown string // Converted Markdown content
}

// Templates holds parsed HTML templates.
type Templates struct {
	index  *template.Template
	result *template.Template
}

// NewTemplates creates and parses all templates.
func NewTemplates() *Templates {
	return &Templates{
		index:  template.Must(template.New("index").Parse(indexTemplate)),
		result: template.Must(template.New("result").Parse(resultTemplate)),
	}
}

// RenderIndex renders the index page template.
func (t *Templates) RenderIndex(w io.Writer, data IndexData) error {
	return t.index.Execute(w, data)
}

// RenderResult renders the result page template.
func (t *Templates) RenderResult(w io.Writer, data ResultData) error {
	return t.result.Execute(w, data)
}

const indexTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>issue2md - GitHub Issue 转 Markdown 工具</title>
    <style>
        * {
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            line-height: 1.6;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            background: white;
            padding: 30px;
            border-radius: 8px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            text-align: center;
            margin-bottom: 10px;
        }
        .subtitle {
            text-align: center;
            color: #666;
            margin-bottom: 30px;
        }
        .form-group {
            margin-bottom: 20px;
        }
        label {
            display: block;
            margin-bottom: 5px;
            font-weight: 500;
            color: #333;
        }
        input[type="text"],
        input[type="url"] {
            width: 100%;
            padding: 12px;
            border: 1px solid #ddd;
            border-radius: 4px;
            font-size: 16px;
        }
        input[type="text"]:focus,
        input[type="url"]:focus {
            outline: none;
            border-color: #0366d6;
            box-shadow: 0 0 0 3px rgba(3,102,214,0.1);
        }
        .checkbox-group {
            display: flex;
            flex-direction: column;
            gap: 10px;
            margin-bottom: 20px;
        }
        .checkbox-item {
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .checkbox-item input[type="checkbox"] {
            width: 18px;
            height: 18px;
        }
        .checkbox-item label {
            margin-bottom: 0;
            font-weight: normal;
        }
        button {
            width: 100%;
            padding: 12px 24px;
            background-color: #0366d6;
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 16px;
            cursor: pointer;
            transition: background-color 0.2s;
        }
        button:hover {
            background-color: #0256b9;
        }
        .error {
            background-color: #fef2f2;
            border: 1px solid #fecaca;
            color: #dc2626;
            padding: 12px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        .footer {
            text-align: center;
            margin-top: 30px;
            color: #666;
            font-size: 14px;
        }
        .footer a {
            color: #0366d6;
            text-decoration: none;
        }
        .footer a:hover {
            text-decoration: underline;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>issue2md</h1>
        <p class="subtitle">GitHub Issue/PR/Discussion 转 Markdown 工具</p>

        {{if .Error}}
        <div class="error">{{.Error}}</div>
        {{end}}

        <form action="/convert" method="POST">
            <div class="form-group">
                <label for="url">GitHub URL</label>
                <input type="url" id="url" name="url"
                       placeholder="https://github.com/owner/repo/issues/123"
                       value="{{.URL}}" required>
            </div>

            <div class="checkbox-group">
                <div class="checkbox-item">
                    <input type="checkbox" id="enable_reactions" name="enable_reactions"
                           {{if .EnableReactions}}checked{{end}}>
                    <label for="enable_reactions">包含 Reactions (表情反应计数)</label>
                </div>
                <div class="checkbox-item">
                    <input type="checkbox" id="enable_user_links" name="enable_user_links"
                           {{if .EnableUserLinks}}checked{{end}}>
                    <label for="enable_user_links">将用户名渲染为 GitHub 链接</label>
                </div>
            </div>

            <button type="submit">转换为 Markdown</button>
        </form>

        <div class="footer">
            <p>支持 Issue、Pull Request 和 Discussion</p>
            <p><a href="https://github.com/qihonggang/issue2md" target="_blank">GitHub</a></p>
        </div>
    </div>
</body>
</html>`

const resultTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>转换结果 - issue2md</title>
    <style>
        * {
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            line-height: 1.6;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            background: white;
            padding: 30px;
            border-radius: 8px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            text-align: center;
            margin-bottom: 10px;
        }
        .source-url {
            text-align: center;
            margin-bottom: 20px;
        }
        .source-url a {
            color: #0366d6;
            text-decoration: none;
            word-break: break-all;
        }
        .source-url a:hover {
            text-decoration: underline;
        }
        .markdown-output {
            position: relative;
            margin-bottom: 20px;
        }
        textarea {
            width: 100%;
            height: 400px;
            padding: 15px;
            border: 1px solid #ddd;
            border-radius: 4px;
            font-family: "SFMono-Regular", Consolas, "Liberation Mono", Menlo, Courier, monospace;
            font-size: 13px;
            line-height: 1.5;
            resize: vertical;
            background-color: #fafafa;
        }
        textarea:focus {
            outline: none;
            border-color: #0366d6;
        }
        .actions {
            display: flex;
            gap: 10px;
            flex-wrap: wrap;
        }
        button, .btn {
            flex: 1;
            min-width: 150px;
            padding: 12px 24px;
            background-color: #0366d6;
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 14px;
            cursor: pointer;
            text-align: center;
            text-decoration: none;
            transition: background-color 0.2s;
        }
        button:hover, .btn:hover {
            background-color: #0256b9;
        }
        .btn-secondary {
            background-color: #6c757d;
        }
        .btn-secondary:hover {
            background-color: #5a6268;
        }
        .back-link {
            display: block;
            text-align: center;
            margin-top: 20px;
            color: #0366d6;
            text-decoration: none;
        }
        .back-link:hover {
            text-decoration: underline;
        }
        .copy-success {
            display: none;
            position: fixed;
            top: 20px;
            right: 20px;
            background-color: #28a745;
            color: white;
            padding: 10px 20px;
            border-radius: 4px;
            z-index: 1000;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>转换成功</h1>
        <p class="source-url">
            原始链接: <a href="{{.URL}}" target="_blank">{{.URL}}</a>
        </p>

        <div class="markdown-output">
            <textarea id="markdown-content" readonly>{{.Markdown}}</textarea>
        </div>

        <div class="actions">
            <button onclick="copyToClipboard()">复制到剪贴板</button>
            <button class="btn-secondary" onclick="downloadMarkdown()">下载 .md 文件</button>
        </div>

        <a href="/" class="back-link">返回转换更多</a>
    </div>

    <div id="copy-success" class="copy-success">已复制到剪贴板</div>

    <script>
        function copyToClipboard() {
            const textarea = document.getElementById('markdown-content');
            textarea.select();
            document.execCommand('copy');

            const successMsg = document.getElementById('copy-success');
            successMsg.style.display = 'block';
            setTimeout(function() {
                successMsg.style.display = 'none';
            }, 2000);
        }

        function downloadMarkdown() {
            const content = document.getElementById('markdown-content').value;
            const blob = new Blob([content], { type: 'text/markdown;charset=utf-8' });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = 'issue.md';
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
            URL.revokeObjectURL(url);
        }
    </script>
</body>
</html>`