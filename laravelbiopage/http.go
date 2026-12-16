package laravelbiopage

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"

	biopage "github.com/Linkxtr/laravel-biopage-go"
)

// HandlerOption customizes Laravel web handlers in laravelbiopage.
type HandlerOption func(*handlerOptions)

type handlerOptions struct {
	tenantResolver func(*web.Request) *string
	appRootURL     string
}

// WithTenantResolver extracts an optional tenant ID from each incoming *web.Request.
func WithTenantResolver(fn func(*web.Request) *string) HandlerOption {
	return func(o *handlerOptions) { o.tenantResolver = fn }
}

// WithAppRootURL overrides the fallback root URL when BaseURL and Domain are empty.
func WithAppRootURL(rootURL string) HandlerOption {
	return func(o *handlerOptions) { o.appRootURL = strings.TrimRight(strings.TrimSpace(rootURL), "/") }
}

// ShowHandler creates a Laravel web.Handler serving public bio pages.
func ShowHandler(engine *biopage.Engine, opts ...HandlerOption) web.Handler {
	hopts := buildHandlerOpts(opts...)
	return func(r *web.Request) *web.Response {
		raw := r.PathValue("handle")
		if strings.Trim(engine.Config().Prefix, "/") == "@" {
			if !strings.HasPrefix(raw, "@") {
				return web.Abort(http.StatusNotFound)
			}
			raw = strings.TrimPrefix(raw, "@")
		}
		handle := biopage.NormalizeHandle(raw)
		if !biopage.IsValidHandleFormat(handle) {
			return web.Abort(http.StatusNotFound)
		}

		var tenantID *string
		if hopts.tenantResolver != nil {
			tenantID = hopts.tenantResolver(r)
		}

		cached, err := engine.ResolvePublishedByHandle(r, handle, tenantID)
		if err != nil {
			return failResolve(err)
		}

		event := biopage.BuildViewEventFromHTTP(cached, r.Request, engine.Config())
		if ip := strings.TrimSpace(r.IP()); ip != "" {
			event.ClientIP = ip
		}
		engine.RecordViewAsync(event)

		appRoot := hopts.appRootURL
		if appRoot == "" {
			appRoot = requestRoot(r.Request)
		}
		htmlOut, err := engine.RenderPage(cached, appRoot)
		if err != nil {
			return web.Fail(err)
		}
		return web.HTML(htmlOut)
	}
}

func buildHandlerOpts(opts ...HandlerOption) handlerOptions {
	var out handlerOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&out)
		}
	}
	return out
}

func failResolve(err error) *web.Response {
	switch {
	case errors.Is(err, biopage.ErrBioPageNotFound):
		return web.Fail(&web.Error{Status: http.StatusNotFound, Message: err.Error(), Err: err})
	case errors.Is(err, biopage.ErrBioPageArchived):
		return web.Fail(&web.Error{Status: http.StatusGone, Message: err.Error(), Err: err})
	default:
		return web.Fail(err)
	}
}

func requestRoot(r *http.Request) string {
	if r == nil || r.Host == "" {
		return ""
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
