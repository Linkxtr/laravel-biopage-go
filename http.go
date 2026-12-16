package biopage

import (
	"errors"
	"net/http"
	"strings"
)

// HandlerOption customizes standard net/http bio page handlers.
type HandlerOption func(*handlerConfig)

type handlerConfig struct {
	tenantResolver func(*http.Request) *string
	appRootURL     string
}

// WithTenantResolver extracts an optional tenant ID from each incoming HTTP request.
func WithTenantResolver(fn func(*http.Request) *string) HandlerOption {
	return func(h *handlerConfig) { h.tenantResolver = fn }
}

// WithAppRootURL overrides the fallback application root URL used when BaseURL and Domain are empty.
func WithAppRootURL(rootURL string) HandlerOption {
	return func(h *handlerConfig) { h.appRootURL = strings.TrimRight(strings.TrimSpace(rootURL), "/") }
}

func buildHandlerConfig(opts ...HandlerOption) handlerConfig {
	var cfg handlerConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// ShowHandler returns a standard net/http handler serving public bio pages per SPEC.md sections 3 & 4.
func ShowHandler(engine *Engine, opts ...HandlerOption) http.Handler {
	hcfg := buildHandlerConfig(opts...)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handle, ok := extractHandleFromRequest(r, engine.Config().Prefix)
		if !ok {
			http.NotFound(w, r)
			return
		}

		var tenantID *string
		if hcfg.tenantResolver != nil {
			tenantID = hcfg.tenantResolver(r)
		}

		cached, err := engine.ResolvePublishedByHandle(r.Context(), handle, tenantID)
		if err != nil {
			writeBioResolveError(w, err)
			return
		}

		engine.RecordViewAsync(BuildViewEventFromHTTP(cached, r, engine.Config()))

		appRoot := hcfg.appRootURL
		if appRoot == "" {
			appRoot = requestRootURL(r)
		}
		htmlOut, err := engine.RenderPage(cached, appRoot)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(htmlOut))
	})
}

// NewServeMux registers the public bio page route matching engine.Config().Prefix.
func NewServeMux(engine *Engine, opts ...HandlerOption) *http.ServeMux {
	mux := http.NewServeMux()
	pattern := ServeMuxPattern(engine.Config().Prefix)
	mux.Handle("GET "+pattern, ShowHandler(engine, opts...))
	return mux
}

// ServeMuxPattern returns the Go 1.22+ ServeMux path pattern for prefix ('@', ”, or path).
func ServeMuxPattern(prefix string) string {
	trimmed := strings.Trim(strings.TrimSpace(prefix), "/")
	if trimmed == "" || trimmed == "@" {
		return "/{handle}"
	}
	return "/" + trimmed + "/{handle}"
}

func extractHandleFromRequest(r *http.Request, prefix string) (string, bool) {
	trimmedPrefix := strings.Trim(strings.TrimSpace(prefix), "/")
	raw := r.PathValue("handle")
	if raw == "" {
		path := strings.Trim(r.URL.Path, "/")
		if trimmedPrefix != "" && trimmedPrefix != "@" {
			if !strings.HasPrefix(path, trimmedPrefix+"/") {
				return "", false
			}
			path = strings.TrimPrefix(path, trimmedPrefix+"/")
		}
		if strings.Contains(path, "/") || path == "" {
			return "", false
		}
		raw = path
	}

	if trimmedPrefix == "@" {
		if !strings.HasPrefix(raw, "@") {
			return "", false
		}
		raw = strings.TrimPrefix(raw, "@")
	}

	normalized := NormalizeHandle(raw)
	if !IsValidHandleFormat(normalized) {
		return "", false
	}
	return normalized, true
}

func writeBioResolveError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBioPageNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrBioPageArchived):
		http.Error(w, err.Error(), http.StatusGone)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func requestRootURL(r *http.Request) string {
	if r == nil || r.Host == "" {
		return ""
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
