package site

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"encoding/xml"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

type Server struct {
	tmpl    *template.Template
	baseURL string
}

type urlEntry struct {
	Loc      string `xml:"loc"`
	LastMod  string `xml:"lastmod"`
	ChngFreq string `xml:"changefreq"`
	Priority string `xml:"priority"`
}

type urlSet struct {
	XMLName xml.Name   `xml:"urlset"`
	Xmlns   string     `xml:"xmlns,attr"`
	Urls    []urlEntry `xml:"url"`
}

func New(baseURL string) http.Handler {
	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		panic(err)
	}
	server := &Server{tmpl: tmpl, baseURL: strings.TrimRight(baseURL, "/")}

	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", server.index)
	mux.HandleFunc("GET /robots.txt", server.robots)
	mux.HandleFunc("GET /sitemap.xml", server.sitemap)
	mux.HandleFunc("GET /healthz", server.healthz)
	mux.HandleFunc("GET /feed.xml", server.feed)
	mux.HandleFunc("GET /open/{slug}", server.openApp)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))

	return server.withSecurityHeaders(server.withGzip(server.withCanonicalHost(mux)))
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	data := pageData(s.baseURL)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if err := s.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, "failed to render the page", http.StatusInternalServerError)
	}
}

func (s *Server) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	io.WriteString(w, "User-agent: *\nAllow: /\n\nSitemap: "+s.baseURL+"/sitemap.xml\n")
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	lastMod := time.Now().Format("2006-01-02")
	set := urlSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		Urls: []urlEntry{
			{Loc: s.baseURL + "/", LastMod: lastMod, ChngFreq: "weekly", Priority: "1.0"},
		},
	}
	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		http.Error(w, "failed to build the sitemap", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write([]byte(xml.Header))
	w.Write(body)
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	payload, _ := json.Marshal(map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
	w.Write(payload)
}

func (s *Server) feed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n")
	io.WriteString(w, `<rss version="2.0"><channel>`)
	io.WriteString(w, `<title>`+template.HTMLEscapeString(profile.Title)+`</title>`)
	io.WriteString(w, `<link>`+template.HTMLEscapeString(s.baseURL)+`</link>`)
	io.WriteString(w, `<description>`+template.HTMLEscapeString(profile.Description)+`</description>`)
	for _, post := range blogPosts {
		io.WriteString(w, `<item><title>`+template.HTMLEscapeString(post.Title)+`</title>`)
		io.WriteString(w, `<link>`+template.HTMLEscapeString(post.URL)+`</link>`)
		io.WriteString(w, `<guid>`+template.HTMLEscapeString(post.URL)+`</guid></item>`)
	}
	io.WriteString(w, `</channel></rss>`)
}

func (s *Server) openApp(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	target, ok := openTargets[slug]
	if !ok {
		http.NotFound(w, r)
		return
	}
	settings := openSettings(slug, r.URL.Query())
	w.Header().Set("Cache-Control", "no-store")
	if len(settings) == 0 {
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	http.Redirect(w, r, target+"?"+settings.Encode(), http.StatusFound)
}

func openSettings(slug string, values url.Values) url.Values {
	if slug == "game-be-readr" {
		return openReadrSettings(values)
	}
	settings := url.Values{}
	timerSeconds := 0

	for key, list := range values {
		if len(list) == 0 {
			continue
		}
		raw := strings.TrimSpace(list[0])
		switch key {
		case "from", "to":
			if number, ok := openNumber(raw); ok {
				settings.Set(key, strconv.Itoa(number))
			}
		case "ops":
			if operators, ok := openOperators(raw); ok {
				settings.Set(key, operators)
			}
		case "mix":
			switch raw {
			case "1", "true":
				settings.Set(key, "1")
			case "0", "false":
				settings.Set(key, "0")
			}
		case "mode":
			if slices.Contains(openAnswerModes, raw) {
				settings.Set(key, raw)
			}
		case "fmt":
			if slices.Contains(openAnswerFormats, raw) {
				settings.Set(key, raw)
			}
		case "timer":
			if slices.Contains(openTimerModes, raw) {
				settings.Set(key, raw)
			} else if seconds, ok := openTimerSeconds(raw); ok {
				timerSeconds = seconds
			}
		case "limit":
			if seconds, ok := openTimerSeconds(raw); ok {
				settings.Set(key, strconv.Itoa(seconds))
			}
		case "score":
			if score, ok := openScore(raw); ok {
				settings.Set(key, score)
			}
		}
	}

	if from, to, ok := openRangeAlias(values.Get("range")); ok {
		settings.Set("from", strconv.Itoa(from))
		settings.Set("to", strconv.Itoa(to))
	}

	if timerSeconds > 0 {
		settings.Set("timer", "count")
		settings.Set("limit", strconv.Itoa(timerSeconds))
	}

	return settings
}

func openReadrSettings(values url.Values) url.Values {
	settings := url.Values{}
	for key, list := range values {
		if len(list) == 0 {
			continue
		}
		raw := strings.TrimSpace(list[0])
		switch key {
		case "count":
			if number, ok := openReadrCount(raw); ok {
				settings.Set(key, strconv.Itoa(number))
			}
		case "tier":
			if slices.Contains(openReadrTiers, raw) {
				settings.Set(key, raw)
			}
		case "src":
			if slices.Contains(openReadrSources, raw) {
				settings.Set(key, raw)
			}
		case "sh":
			switch raw {
			case "1", "true":
				settings.Set(key, "1")
			case "0", "false":
				settings.Set(key, "0")
			}
		case "score":
			if score, ok := openReadrScore(raw); ok {
				settings.Set(key, score)
			}
		case "seed":
			if seed, ok := openReadrSeed(raw); ok {
				settings.Set(key, seed)
			}
		case "name":
			if name, ok := openReadrName(raw); ok {
				settings.Set(key, name)
			}
		case "lang":
			if raw == "id" || raw == "en" {
				settings.Set(key, raw)
			}
		}
	}
	return settings
}

func openReadrCount(raw string) (int, bool) {
	value, ok := openDigits(raw)
	if !ok || value < openReadrCountMin || value > openReadrCountMax {
		return 0, false
	}
	return value, true
}

func openReadrScore(raw string) (string, bool) {
	value, ok := openDigits(raw)
	if !ok || value > 100 {
		return "", false
	}
	return strconv.Itoa(value), true
}

func openReadrSeed(raw string) (string, bool) {
	if raw == "" || len(raw) > 24 {
		return "", false
	}
	for _, char := range raw {
		switch {
		case char >= 'a' && char <= 'z':
		case char >= 'A' && char <= 'Z':
		case char >= '0' && char <= '9':
		case char == '-' || char == '_':
		default:
			return "", false
		}
	}
	return raw, true
}

func openReadrName(raw string) (string, bool) {
	if raw == "" || len(raw) > 24 {
		return "", false
	}
	for _, char := range raw {
		switch {
		case char >= 'a' && char <= 'z':
		case char >= 'A' && char <= 'Z':
		case char >= '0' && char <= '9':
		case char == ' ' || char == '-' || char == '.' || char == '\'':
		default:
			return "", false
		}
	}
	return raw, true
}

func openNumber(raw string) (int, bool) {
	value, ok := openDigits(raw)
	if !ok || value < openRangeMin || value > openRangeMax {
		return 0, false
	}
	return value, true
}

func openDigits(raw string) (int, bool) {
	if raw == "" {
		return 0, false
	}
	for _, char := range raw {
		if char < '0' || char > '9' {
			return 0, false
		}
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	return value, true
}

func openOperators(raw string) (string, bool) {
	seen := map[string]bool{}
	chosen := []string{}
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if !slices.Contains(openOperatorNames, item) || seen[item] {
			continue
		}
		seen[item] = true
		chosen = append(chosen, item)
	}
	if len(chosen) == 0 {
		return "", false
	}
	return strings.Join(chosen, ","), true
}

func openTimerSeconds(raw string) (int, bool) {
	value, ok := openDigits(raw)
	if !ok || !slices.Contains(openTimerLimits, value) {
		return 0, false
	}
	return value, true
}

func openRangeAlias(raw string) (int, int, bool) {
	parts := strings.Split(raw, "-")
	if len(parts) != 2 {
		return 0, 0, false
	}
	from, ok := openNumber(parts[0])
	if !ok {
		return 0, 0, false
	}
	to, ok := openNumber(parts[1])
	if !ok {
		return 0, 0, false
	}
	return from, to, true
}

func openScore(raw string) (string, bool) {
	parts := strings.Split(raw, "/")
	if len(parts) != 2 {
		return "", false
	}
	correct, ok := openDigits(parts[0])
	if !ok {
		return "", false
	}
	total, ok := openDigits(parts[1])
	if !ok {
		return "", false
	}
	if total == 0 || correct > total {
		return "", false
	}
	return strconv.Itoa(correct) + "/" + strconv.Itoa(total), true
}

func (s *Server) withCanonicalHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(strings.Split(r.Host, ":")[0])
		if host == "www."+strings.TrimPrefix(strings.ToLower(s.baseURL), "https://") {
			target := s.baseURL + r.URL.RequestURI()
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "SAMEORIGIN")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		next.ServeHTTP(w, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	writer *gzip.Writer
}

func (g gzipResponseWriter) Write(data []byte) (int, error) {
	return g.writer.Write(data)
}

func (s *Server) withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		compressed := gzip.NewWriter(w)
		defer compressed.Close()
		next.ServeHTTP(gzipResponseWriter{ResponseWriter: w, writer: compressed}, r)
	})
}
