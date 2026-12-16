package site

import (
	"compress/gzip"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer() http.Handler {
	return New("https://creatorbe.com")
}

func TestIndexPunyaElemenSEO(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status halaman = %d,-harus 200", recorder.Code)
	}
	body := recorder.Body.String()

	wajib := []string{
		`<html lang="id">`,
		`<title>Hasan IT - Fullstack Developer &amp; IT Generalist</title>`,
		`<meta name="description" content="Hasan IT - Fullstack Developer &amp; IT Generalist di Bogor.`,
		`<link rel="canonical" href="https://creatorbe.com/">`,
		`<meta property="og:title"`,
		`<meta property="og:description"`,
		`<meta property="og:image"`,
		`<meta name="twitter:card"`,
		`application/ld+json`,
		`<h1>Hasan IT</h1>`,
		`https://github.com/CreatorB`,
	}
	for _, needle := range wajib {
		if !strings.Contains(body, needle) {
			t.Errorf("halaman tidak memuat %q", needle)
		}
	}
}

func TestJSONLDBisaDibaca(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	body := recorder.Body.String()
	mulai := strings.Index(body, "application/ld+json")
	if mulai < 0 {
		t.Fatal("blok JSON-LD tidak ada")
	}
	mulai = strings.Index(body[mulai:], ">") + mulai + 1
	selesai := strings.Index(body[mulai:], "</script>")
	if selesai < 0 {
		t.Fatal("blok JSON-LD tidak ditutup")
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(body[mulai:mulai+selesai]), &parsed); err != nil {
		t.Fatalf("JSON-LD tidak valid: %v", err)
	}
	if parsed["@type"] != "Person" {
		t.Errorf("@type = %v, harus Person", parsed["@type"])
	}
	if parsed["name"] != "Hasan Basri" {
		t.Errorf("name = %v, harus Hasan Basri", parsed["name"])
	}
}

func TestHanyaSatuH1(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	body := recorder.Body.String()
	if jumlah := strings.Count(body, "<h1"); jumlah != 1 {
		t.Errorf("jumlah h1 = %d, harus 1", jumlah)
	}
}

func TestRobotsDanSitemap(t *testing.T) {
	handler := newTestServer()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	robots := recorder.Body.String()
	if !strings.Contains(robots, "Sitemap: https://creatorbe.com/sitemap.xml") {
		t.Errorf("robots.txt tidak menyebut sitemap: %s", robots)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status sitemap = %d, harus 200", recorder.Code)
	}
	var parsed urlSet
	if err := xml.Unmarshal(recorder.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("sitemap tidak valid XML: %v", err)
	}
	if len(parsed.Urls) == 0 {
		t.Fatal("sitemap tidak punya url")
	}
	if parsed.Urls[0].Loc != "https://creatorbe.com/" {
		t.Errorf("url sitemap = %q, harus https://creatorbe.com/", parsed.Urls[0].Loc)
	}
}

func TestHealthz(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status healthz = %d, harus 200", recorder.Code)
	}
	var parsed map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("healthz tidak valid JSON: %v", err)
	}
	if parsed["status"] != "ok" {
		t.Errorf("status = %q, harus ok", parsed["status"])
	}
}

func TestHeaderKeamanan(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	header := recorder.Header()
	wajib := []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Permissions-Policy"}
	for _, name := range wajib {
		if header.Get(name) == "" {
			t.Errorf("header %s tidak ada", name)
		}
	}
}

func TestGzipDitekanDanBisaDibuka(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	newTestServer().ServeHTTP(recorder, request)

	if recorder.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("header Content-Encoding gzip tidak ada")
	}
	reader, err := gzip.NewReader(recorder.Body)
	if err != nil {
		t.Fatalf("gzip tidak bisa dibuka: %v", err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("isi gzip gagal dibaca: %v", err)
	}
	if !strings.Contains(string(body), "<h1>Hasan IT</h1>") {
		t.Error("isi gzip tidak memuat judul halaman")
	}
}

func TestTanpaGzipIsiMentah(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "identity")
	newTestServer().ServeHTTP(recorder, request)
	if recorder.Header().Get("Content-Encoding") != "" {
		t.Error("tanpa Accept-Encoding gzip, body tidak boleh dikompres")
	}
	if !strings.Contains(recorder.Body.String(), "<h1>Hasan IT</h1>") {
		t.Error("isi mentah tidak memuat judul halaman")
	}
}

func TestHalamanTidakAdaBalik404(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tidak-ada", nil))
	if recorder.Code != http.StatusNotFound {
		t.Errorf("status halaman tak ada = %d, harus 404", recorder.Code)
	}
}

func TestStatisTersedia(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status style.css = %d, harus 200", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "--accent") {
		t.Error("isi style.css tidak sesuai")
	}
}

func TestFeedRSS(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/feed.xml", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status feed = %d, harus 200", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "<rss version=\"2.0\">") {
		t.Error("feed bukan RSS 2.0")
	}
	if !strings.Contains(body, "creatorbe.github.io") {
		t.Error("feed tidak memuat tautan blog")
	}
}
