package biopage

import "html/template"

var bioPageHTMLTemplate = template.Must(template.New("biopage-show").Parse(`<!DOCTYPE html>
<html lang="en" data-theme="{{.ThemeMode}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.SEOTitle}}</title>
    {{- if .SEODescription}}
    <meta name="description" content="{{.SEODescription}}">
    {{- end}}
    <meta property="og:title" content="{{.SEOTitle}}">
    {{- if .SEODescription}}
    <meta property="og:description" content="{{.SEODescription}}">
    {{- end}}
    <meta property="og:url" content="{{.CanonicalURL}}">
    <link rel="canonical" href="{{.CanonicalURL}}">
    <style>
        :root {
            --bp-primary: {{.PrimaryColor}};
            --bp-bg: #ffffff;
            --bp-surface: #f4f4f5;
            --bp-surface-hover: #e4e4e7;
            --bp-border: #e4e4e7;
            --bp-text: #09090b;
            --bp-muted: #52525b;
            --bp-on-primary: #ffffff;
        }
        [data-theme="dark"] {
            --bp-bg: #09090b;
            --bp-surface: #18181b;
            --bp-surface-hover: #27272a;
            --bp-border: #27272a;
            --bp-text: #fafafa;
            --bp-muted: #a1a1aa;
        }
        @media (prefers-color-scheme: dark) {
            [data-theme="system"] {
                --bp-bg: #09090b;
                --bp-surface: #18181b;
                --bp-surface-hover: #27272a;
                --bp-border: #27272a;
                --bp-text: #fafafa;
                --bp-muted: #a1a1aa;
            }
        }
        * { box-sizing: border-box; }
        body {
            margin: 0;
            min-height: 100vh;
            background: var(--bp-bg);
            color: var(--bp-text);
            font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            line-height: 1.5;
            -webkit-font-smoothing: antialiased;
        }
        .bp-wrap { max-width: 520px; margin: 0 auto; padding: 3rem 1.25rem 4rem; }
        .bp-header { text-align: center; margin-bottom: 2rem; }
        .bp-avatar {
            width: 88px; height: 88px; border-radius: 9999px; object-fit: cover;
            border: 2px solid var(--bp-primary); display: inline-flex; align-items: center;
            justify-content: center; margin-bottom: 1rem; font-weight: 700; font-size: 1.5rem;
            background: var(--bp-primary); color: var(--bp-on-primary);
        }
        .bp-name { margin: 0; font-size: 1.5rem; font-weight: 700; letter-spacing: -0.02em; }
        .bp-handle { margin: 0.25rem 0 0; font-size: 0.9375rem; color: var(--bp-muted); }
        .bp-bio { margin: 0.875rem auto 0; max-width: 42ch; font-size: 0.95rem; color: var(--bp-muted); }
        .bp-blocks { display: flex; flex-direction: column; gap: 0.875rem; }
        .bp-link-btn {
            display: block; width: 100%; padding: 0.95rem 1.25rem; text-align: center;
            text-decoration: none; color: var(--bp-text); background: var(--bp-surface);
            border: 1px solid var(--bp-border); border-radius: 0.875rem; font-weight: 600;
            transition: transform 150ms ease, border-color 150ms ease, background-color 150ms ease;
        }
        .bp-link-btn:hover, .bp-link-btn:focus-visible {
            background: var(--bp-surface-hover); border-color: var(--bp-primary);
            outline: 2px solid transparent; transform: translateY(-1px);
        }
        .bp-link-btn:focus-visible { box-shadow: 0 0 0 2px var(--bp-primary); }
        .bp-link-sub { display: block; margin-top: 0.2rem; font-size: 0.8125rem; font-weight: 400; color: var(--bp-muted); }
        .bp-social-chip {
            display: flex; align-items: center; justify-content: center; gap: 0.6rem;
            padding: 0.8rem 1.1rem; border-radius: 0.875rem; text-decoration: none;
            color: var(--bp-text); background: var(--bp-surface); border: 1px solid var(--bp-border);
            font-weight: 500;
        }
        .bp-social-chip:hover { border-color: var(--bp-primary); background: var(--bp-surface-hover); }
        .bp-card {
            background: var(--bp-surface); border: 1px solid var(--bp-border);
            border-radius: 0.875rem; padding: 1rem 1.125rem;
        }
        .bp-card-title { margin: 0 0 0.65rem; font-size: 0.875rem; font-weight: 600; color: var(--bp-muted); text-transform: uppercase; letter-spacing: 0.04em; }
        .bp-contact-list { display: flex; flex-direction: column; gap: 0.5rem; }
        .bp-contact-item {
            display: flex; align-items: center; gap: 0.65rem; color: var(--bp-text);
            text-decoration: none; font-size: 0.9375rem; padding: 0.35rem 0;
        }
        a.bp-contact-item:hover { color: var(--bp-primary); }
        .bp-heading { margin: 0.75rem 0 0.1rem; font-size: 0.95rem; font-weight: 700; color: var(--bp-text); }
        .bp-heading-sub { margin: 0; font-size: 0.875rem; color: var(--bp-muted); }
        .bp-text-body { margin: 0; font-size: 0.9375rem; color: var(--bp-text); }
        .bp-divider { border: 0; border-top: 1px solid var(--bp-border); margin: 0.5rem 0; width: 100%; }
        .bp-qr-card { text-align: center; }
        .bp-qr-box { display: inline-block; padding: 0.75rem; background: #ffffff; border-radius: 0.75rem; border: 1px solid var(--bp-border); }
        .bp-qr-box svg { display: block; max-width: 100%; height: auto; }
        .bp-qr-caption { margin: 0.65rem 0 0; font-size: 0.85rem; color: var(--bp-muted); }
    </style>
    {{.PixelsHTML}}
</head>
<body>
    <main class="bp-wrap">
        <header class="bp-header">
            {{- if .HasAvatar}}
            <img class="bp-avatar" {{.AvatarAttr}} alt="{{.DisplayName}}">
            {{- else}}
            <div class="bp-avatar" aria-hidden="true">{{.Initials}}</div>
            {{- end}}
            <h1 class="bp-name">{{.DisplayName}}</h1>
            <p class="bp-handle">@{{.Handle}}</p>
            {{- if .Bio}}
            <p class="bp-bio">{{.Bio}}</p>
            {{- end}}
        </header>

        <section class="bp-blocks" aria-label="Links">
            {{- range .Blocks}}
                {{- if eq .Type "link"}}
                <a class="bp-link-btn" {{.HrefAttr}} rel="noopener noreferrer">
                    <span>{{.Label}}</span>
                    {{- if .Subtitle}}
                    <span class="bp-link-sub">{{.Subtitle}}</span>
                    {{- end}}
                </a>
                {{- else if eq .Type "social"}}
                <a class="bp-social-chip" {{.HrefAttr}} target="_blank" rel="noopener noreferrer" aria-label="{{.Label}}">
                    {{.IconSVG}}
                    <span>{{.Label}}</span>
                </a>
                {{- else if eq .Type "contact"}}
                <div class="bp-card">
                    {{- if .HasLabel}}
                    <p class="bp-card-title">{{.Label}}</p>
                    {{- end}}
                    <div class="bp-contact-list">
                        {{- range .Items}}
                            {{- if .HasHref}}
                            <a class="bp-contact-item" {{.HrefAttr}} rel="noopener noreferrer">
                                {{.IconSVG}}
                                <span>{{.Display}}</span>
                            </a>
                            {{- else}}
                            <div class="bp-contact-item">
                                {{.IconSVG}}
                                <span>{{.Display}}</span>
                            </div>
                            {{- end}}
                        {{- end}}
                    </div>
                </div>
                {{- else if eq .Type "heading"}}
                <div>
                    <h2 class="bp-heading">{{.Label}}</h2>
                    {{- if .Subtitle}}
                    <p class="bp-heading-sub">{{.Subtitle}}</p>
                    {{- end}}
                </div>
                {{- else if eq .Type "text"}}
                <div class="bp-card">
                    {{- if .HasLabel}}
                    <p class="bp-card-title">{{.Label}}</p>
                    {{- end}}
                    <p class="bp-text-body">{{.BodyHTML}}</p>
                </div>
                {{- else if eq .Type "divider"}}
                <hr class="bp-divider">
                {{- else if eq .Type "qr_card"}}
                <div class="bp-card bp-qr-card">
                    {{- if .HasLabel}}
                    <p class="bp-card-title">{{.Label}}</p>
                    {{- end}}
                    <div class="bp-qr-box">{{.QRSVG}}</div>
                    {{- if .Caption}}
                    <p class="bp-qr-caption">{{.Caption}}</p>
                    {{- end}}
                </div>
                {{- end}}
            {{- end}}
        </section>
    </main>
</body>
</html>`))
