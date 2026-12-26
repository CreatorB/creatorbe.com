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
