package laravelbiopage

import (
	"html/template"

	biopage "github.com/Linkxtr/laravel-biopage-go"
)

// TemplateFuncs returns an html/template.FuncMap exposing `biopage_url` and `biopage_path`.
func TemplateFuncs(cfg biopage.Config) template.FuncMap {
	normalized := cfg.WithDefaults()
	return template.FuncMap{
		"biopage_url": func(handle string, qr ...bool) string {
			isQR := len(qr) > 0 && qr[0]
			return biopage.PublicURL(normalized, handle, isQR)
		},
		"biopage_path": func(handle string) string {
			return "/" + biopage.PublicPath(normalized.Prefix, handle)
		},
	}
}
