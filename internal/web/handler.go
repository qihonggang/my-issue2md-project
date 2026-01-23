// Package web provides HTTP server functionality for issue2md.
package web

import (
	"context"
	"fmt"
	"net/http"

	"github.com/qihonggang/issue2md/internal/converter"
	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/parser"
)

// ResourceFetcher defines the interface for fetching GitHub resources.
type ResourceFetcher interface {
	FetchResource(ctx context.Context, parsed *parser.ParsedURL, enableReactions bool) (*github.Resource, error)
}

// Handler handles HTTP requests for the web interface.
type Handler struct {
	fetcher   ResourceFetcher
	templates *Templates
}

// NewHandler creates a new Handler with the given resource fetcher.
// If fetcher is nil, a default GitHub client will be used.
func NewHandler(fetcher ResourceFetcher) *Handler {
	return &Handler{
		fetcher:   fetcher,
		templates: NewTemplates(),
	}
}

// ServeHTTP implements http.Handler interface.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		h.handleIndex(w, r)
	case "/convert":
		h.handleConvert(w, r)
	case "/health":
		h.handleHealth(w, r)
	default:
		http.NotFound(w, r)
	}
}

// handleIndex serves the main page with the URL input form.
func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.RenderIndex(w, IndexData{}); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// handleHealth serves the health check endpoint.
func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write([]byte(`{"status":"ok"}`))
}

// handleConvert processes the URL conversion request.
func (h *Handler) handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Redirect GET requests to the index page
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		h.renderError(w, http.StatusBadRequest, "无法解析表单数据")
		return
	}

	// Get URL from form
	urlStr := r.FormValue("url")
	if urlStr == "" {
		h.renderError(w, http.StatusBadRequest, "请输入 GitHub URL")
		return
	}

	// Parse GitHub URL
	parsed, err := parser.ParseURL(urlStr)
	if err != nil {
		h.renderError(w, http.StatusBadRequest, fmt.Sprintf("无效的 GitHub URL: %s", err.Error()))
		return
	}

	// Get options from form
	enableReactions := r.FormValue("enable_reactions") == "on"
	enableUserLinks := r.FormValue("enable_user_links") == "on"

	// Fetch resource
	if h.fetcher == nil {
		h.renderError(w, http.StatusInternalServerError, "服务器配置错误")
		return
	}

	resource, err := h.fetcher.FetchResource(r.Context(), parsed, enableReactions)
	if err != nil {
		h.handleFetchError(w, err)
		return
	}

	// Convert to Markdown
	conv := converter.NewConverter(converter.Options{
		EnableReactions: enableReactions,
		EnableUserLinks: enableUserLinks,
	})

	markdown, err := conv.Convert(resource)
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, fmt.Sprintf("转换失败: %s", err.Error()))
		return
	}

	// Render result
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := ResultData{
		URL:      urlStr,
		Markdown: string(markdown),
	}
	if err := h.templates.RenderResult(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// handleFetchError handles errors from the resource fetcher.
func (h *Handler) handleFetchError(w http.ResponseWriter, err error) {
	apiErr, ok := err.(*github.APIError)
	if !ok {
		h.renderError(w, http.StatusInternalServerError, fmt.Sprintf("获取资源失败: %s", err.Error()))
		return
	}

	switch {
	case apiErr.IsNotFound():
		h.renderError(w, http.StatusNotFound, "找不到该资源，请检查 URL 是否正确")
	case apiErr.IsUnauthorized():
		h.renderError(w, http.StatusUnauthorized, "认证失败，请检查 GitHub Token 配置")
	case apiErr.IsRateLimited():
		h.renderError(w, http.StatusTooManyRequests, "GitHub API 请求过于频繁，请稍后重试")
	default:
		h.renderError(w, http.StatusInternalServerError, fmt.Sprintf("GitHub API 错误: %s", apiErr.Message))
	}
}

// renderError renders an error page with the given status code and message.
func (h *Handler) renderError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	data := IndexData{Error: message}
	if err := h.templates.RenderIndex(w, data); err != nil {
		http.Error(w, message, statusCode)
	}
}