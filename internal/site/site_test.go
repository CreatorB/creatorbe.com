package site

import (
	"cmp"
	"compress/gzip"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func newTestServer() http.Handler {
	return New("https://creatorbe.com")
}

func TestIndexHasSeoElements(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status page = %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()

	required := []string{
		`<html lang="en"`,
		`<title>Hasan IT</title>`,
		`<meta name="description" content="Hasan Basri (creatorbe) is a software engineer and IT generalist.`,
		`<link rel="canonical" href="https://creatorbe.com/">`,
		`<meta name="google-site-verification" content="c1eP-amjnUW9-4C82pRE37xkDBzasCZzPHkt1jCJCAM" />`,
		`<meta property="og:title"`,
		`<meta property="og:description"`,
		`<meta property="og:image"`,
		`<meta name="twitter:card"`,
		`application/ld+json`,
		`<h1 class="name" aria-label="CreatoRbe">`,
		`Hasan B`,
		`https://github.com/CreatorB`,
	}
	for _, needle := range required {
		if !strings.Contains(body, needle) {
			t.Errorf("page is missing %q", needle)
		}
	}
}

func TestJsonLdParses(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	body := recorder.Body.String()
	start := strings.Index(body, "application/ld+json")
	if start < 0 {
		t.Fatal("JSON-LD block missing")
	}
	start = strings.Index(body[start:], ">") + start + 1
	end := strings.Index(body[start:], "</script>")
	if end < 0 {
		t.Fatal("JSON-LD block not closed")
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(body[start:start+end]), &parsed); err != nil {
		t.Fatalf("JSON-LD is not valid: %v", err)
	}
	if parsed["@type"] != "Person" {
		t.Errorf("@type = %v, want Person", parsed["@type"])
	}
	if parsed["name"] != "Hasan Basri" {
		t.Errorf("name = %v, want Hasan Basri", parsed["name"])
	}

	rest := body[start+end+len("</script>"):]
	start = strings.Index(rest, `application/ld+json">`)
	if start < 0 {
		t.Fatal("WebSite JSON-LD block missing")
	}
	rest = rest[start+len(`application/ld+json">`):]
	var website map[string]any
	if err := json.Unmarshal([]byte(rest[:strings.Index(rest, "</script>")]), &website); err != nil {
		t.Fatalf("WebSite JSON-LD is not valid: %v", err)
	}
	if website["@type"] != "WebSite" || website["name"] != "Hasan IT" {
		t.Errorf("WebSite JSON-LD = %v", website)
	}
	if website["description"] == "" {
		t.Error("WebSite JSON-LD has no description")
	}
}

func TestSingleH1(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	body := recorder.Body.String()
	if count := strings.Count(body, "<h1"); count != 1 {
		t.Errorf("h1 count = %d, want 1", count)
	}
}

func TestBannerHasLogoWordmarkAndThemeToggle(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	body := recorder.Body.String()
	required := []string{
		`<svg class="logo logo-c"`,
		`<svg class="logo logo-rust"`,
		`<span class="wm-text">reato</span>`,
		`<span class="wm-text">be</span>`,
		`id="theme-toggle"`,
		`<canvas id="neural"`,
		`/static/app.js`,
		`data-theme="dark"`,
	}
	for _, needle := range required {
		if !strings.Contains(body, needle) {
			t.Errorf("page is missing %q", needle)
		}
	}
}

func TestNoRepositoryCounters(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	body := recorder.Body.String()
	forbidden := []string{"repo publik", "pengikut", "gist", "followers", "stargazers", "pinned"}
	for _, needle := range forbidden {
		if strings.Contains(body, needle) {
			t.Errorf("page still contains counter %q", needle)
		}
	}
}

func TestHasanITOnlyInHead(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	body := recorder.Body.String()
	bodyStart := strings.Index(body, "<body>")
	if bodyStart < 0 {
		t.Fatal("body tag missing")
	}
	if strings.Contains(body[bodyStart:], "Hasan IT") {
		t.Error("visible page must not show Hasan IT")
	}
	for _, removed := range []string{`id="work"`, `id="writing"`} {
		if strings.Contains(body, removed) {
			t.Errorf("page still has section %q", removed)
		}
	}
}

func TestFaviconIsCLogo(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/static/favicon.svg", nil))
	body := recorder.Body.String()
	for _, needle := range []string{`viewBox="0 0 38 42"`, `#00599c`, `#659ad2`} {
		if !strings.Contains(body, needle) {
			t.Errorf("favicon is missing %q", needle)
		}
	}
}

func TestRolesAndConnectLinks(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	newTestServer().ServeHTTP(recorder, request)

	body := recorder.Body.String()
	required := []string{
		"Solve8",
		"HydSoft",
		"Wolftagon",
		"Omnisains",
		"Indoplatform",
		"nadisafar.tigo.co.id",
		`<a href="https://creatorbe.github.io/modules/ict/" target="_blank" rel="noopener noreferrer">ICT Teacher</a>`,
		"github.com/CreatorB/laravel-daurah",
		"Saudi Arabia",
		"linkedin.com/in/creatorbe",
		"wa.me/6289619060672",
		"youtube.com/@HasanBasriCreatorbe",
	}
	for _, needle := range required {
		if !strings.Contains(body, needle) {
			t.Errorf("page is missing %q", needle)
		}
	}
}

func TestRobotsAndSitemap(t *testing.T) {
	handler := newTestServer()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	robots := recorder.Body.String()
	if !strings.Contains(robots, "Sitemap: https://creatorbe.com/sitemap.xml") {
		t.Errorf("robots.txt has no sitemap entry: %s", robots)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("sitemap status = %d, want 200", recorder.Code)
	}
	var parsed urlSet
	if err := xml.Unmarshal(recorder.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("sitemap is not valid XML: %v", err)
	}
	if len(parsed.Urls) == 0 {
		t.Fatal("sitemap has no url")
	}
	if parsed.Urls[0].Loc != "https://creatorbe.com/" {
		t.Errorf("sitemap url = %q, want https://creatorbe.com/", parsed.Urls[0].Loc)
	}
}

func TestHealthz(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", recorder.Code)
	}
	var parsed map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("healthz is not valid JSON: %v", err)
	}
	if parsed["status"] != "ok" {
		t.Errorf("status = %q, want ok", parsed["status"])
	}
}

func TestSecurityHeaders(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	header := recorder.Header()
	required := []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Permissions-Policy"}
	for _, name := range required {
		if header.Get(name) == "" {
			t.Errorf("header %s missing", name)
		}
	}
}

func TestGzipIsCompressedAndReadable(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	newTestServer().ServeHTTP(recorder, request)

	if recorder.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("Content-Encoding gzip header missing")
	}
	reader, err := gzip.NewReader(recorder.Body)
	if err != nil {
		t.Fatalf("gzip cannot be opened: %v", err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("gzip body read failed: %v", err)
	}
	if !strings.Contains(string(body), `<h1 class="name" aria-label="CreatoRbe">`) {
		t.Error("gzip body has no page title")
	}
}

func TestPlainBodyWithoutGzip(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "identity")
	newTestServer().ServeHTTP(recorder, request)
	if recorder.Header().Get("Content-Encoding") != "" {
		t.Error("body must not be compressed without gzip accept header")
	}
	if !strings.Contains(recorder.Body.String(), `<h1 class="name" aria-label="CreatoRbe">`) {
		t.Error("plain body has no page title")
	}
}

func TestMissingPageReturns404(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/not-here", nil))
	if recorder.Code != http.StatusNotFound {
		t.Errorf("status for missing page = %d, want 404", recorder.Code)
	}
}

func TestStaticFilesAreServed(t *testing.T) {
	handler := newTestServer()
	for _, path := range []string{"/static/style.css", "/static/app.js", "/static/favicon.svg"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Errorf("status %s = %d, want 200", path, recorder.Code)
		}
	}
}

func TestFeedRss(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/feed.xml", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("feed status = %d, want 200", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "<rss version=\"2.0\">") {
		t.Error("feed is not RSS 2.0")
	}
	if !strings.Contains(body, "creatorbe.github.io") {
		t.Error("feed has no blog link")
	}
}

func TestThemeStorageKeyMatches(t *testing.T) {
	handler := newTestServer()
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	script := httptest.NewRecorder()
	handler.ServeHTTP(script, httptest.NewRequest(http.MethodGet, "/static/app.js", nil))

	const key = "'creatorbe-theme'"
	if !strings.Contains(page.Body.String(), key) {
		t.Errorf("inline theme bootstrap does not use %s", key)
	}
	if !strings.Contains(script.Body.String(), key) {
		t.Errorf("app.js does not use %s", key)
	}
}

func TestThemePickerIsOneButtonThatCyclesModes(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	for _, icon := range []string{"icon-sun", "icon-moon", "icon-system"} {
		if !strings.Contains(body, `class="`+icon+`"`) {
			t.Errorf("theme picker has no %s icon", icon)
		}
	}
	if !strings.Contains(body, `id="theme-toggle-button"`) {
		t.Error("theme picker must have one toggle button")
	}
	if strings.Contains(body, `id="theme-menu"`) {
		t.Error("theme picker must not open a floating menu that covers the hero")
	}
	if strings.Contains(body, `data-theme-choice=`) {
		t.Error("theme picker must not render a row of theme choices")
	}
	if strings.Contains(body, "aria-haspopup") {
		t.Error("the theme button must not advertise a popup menu")
	}
	if !strings.Contains(body, "prefers-color-scheme: light") {
		t.Error("the inline bootstrap must resolve the system preference")
	}
	if !strings.Contains(body, "data-theme-mode") {
		t.Error("the inline bootstrap must record the chosen mode")
	}
}

func TestThemeToggleCyclesLightDarkSystemInAppJs(t *testing.T) {
	handler := newTestServer()
	script := httptest.NewRecorder()
	handler.ServeHTTP(script, httptest.NewRequest(http.MethodGet, "/static/app.js", nil))
	body := script.Body.String()

	if !strings.Contains(body, "theme-toggle-button") {
		t.Error("app.js must bind the theme toggle button")
	}
	if !strings.Contains(body, "modes[(modes.indexOf(current) + 1) % modes.length]") {
		t.Error("app.js must cycle the theme through the three modes")
	}
	if strings.Contains(body, "theme-menu") {
		t.Error("app.js must not keep menu handling for the removed dropdown")
	}
	if strings.Contains(body, "aria-checked") {
		t.Error("app.js must not keep the removed menu radio state")
	}
}

func TestThemeButtonIsOpaqueAndDoesNotOverlapContent(t *testing.T) {
	handler := newTestServer()
	style := httptest.NewRecorder()
	handler.ServeHTTP(style, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))
	css := style.Body.String()

	if strings.Contains(css, ".theme-menu") {
		t.Error("stylesheet must not keep rules for the removed dropdown")
	}

	start := strings.Index(css, ".theme-toggle {")
	if start < 0 {
		t.Fatal("stylesheet has no .theme-toggle rule")
	}
	rule := css[start:]
	if end := strings.Index(rule, "}"); end >= 0 {
		rule = rule[:end]
	}
	if !strings.Contains(rule, "background: var(--surface)") {
		t.Errorf("the theme button must have a solid background: %q", rule)
	}
	if strings.Contains(rule, "backdrop-filter") {
		t.Errorf("the theme button must not blur the content behind it: %q", rule)
	}
	if !strings.Contains(rule, "width: 44px") || !strings.Contains(rule, "height: 44px") {
		t.Errorf("the theme button must keep a 44 px tap target: %q", rule)
	}
}

func TestAppListLinksBlink(t *testing.T) {
	handler := newTestServer()
	style := httptest.NewRecorder()
	handler.ServeHTTP(style, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))
	css := style.Body.String()

	for _, needle := range []string{"@keyframes ls-pulse", "@keyframes ls-caret"} {
		if !strings.Contains(css, needle) {
			t.Errorf("stylesheet has no %s keyframes", needle)
		}
	}
	if !strings.Contains(css, "animation: ls-pulse") {
		t.Error("app link names must pulse to invite a click")
	}
	if !strings.Contains(css, "animation: ls-caret") {
		t.Error("app link cursors must blink to invite a click")
	}
	reduced := strings.Index(css, "@media (prefers-reduced-motion: reduce)")
	if reduced < 0 {
		t.Fatal("stylesheet has no reduced motion block")
	}
	block := css[reduced:]
	start := strings.Index(block, ".ls-list a")
	if start < 0 {
		t.Fatal("the reduced motion block has no rule for the app links")
	}
	rule := block[start:]
	if end := strings.Index(rule, "}"); end >= 0 {
		rule = rule[:end]
	}
	if !strings.Contains(rule, "animation: none") {
		t.Errorf("the app links must stop blinking when reduced motion is requested: %q", rule)
	}
}

func TestWhoamiLinksBlogInNewTabAndShowsJobTitle(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	required := []string{
		`Software Engineer &amp; IT Generalist, Author at <a href="https://creatorbe.github.io" target="_blank" rel="noopener noreferrer">creatorbe.github.io</a>`,
	}
	for _, needle := range required {
		if !strings.Contains(body, needle) {
			t.Errorf("page is missing %q", needle)
		}
	}
	if !strings.Contains(body, `"jobTitle": "Software Engineer \u0026 IT Generalist"`) {
		t.Error("JSON-LD jobTitle is not the new job title")
	}
	if strings.Contains(body, "Software Engineer and Author") {
		t.Error("old job title is still on the page")
	}
}

func TestExternalLinksOpenInNewTab(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	anchors := regexp.MustCompile(`<a [^>]*href="https?://[^"]*"[^>]*>`).FindAllString(body, -1)
	if len(anchors) < 20 {
		t.Fatalf("found only %d external links", len(anchors))
	}
	for _, anchor := range anchors {
		if !strings.Contains(anchor, `target="_blank"`) || !strings.Contains(anchor, "noopener") || !strings.Contains(anchor, "noreferrer") {
			t.Errorf("external link does not open safely in a new tab: %s", anchor)
		}
	}
}

func TestFooterCraftedWithAndDownloadNow(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	footerStart := strings.Index(body, `<footer class="footer">`)
	if footerStart < 0 {
		t.Fatal("footer missing")
	}
	footer := body[footerStart:]

	required := []string{
		"Crafted with ",
		`class="heart"`,
		" in Go",
		"Download Now",
		`href="https://github.com/CreatorB/creatorbe.com/releases/latest"`,
	}
	for _, needle := range required {
		if !strings.Contains(footer, needle) {
			t.Errorf("footer is missing %q", needle)
		}
	}

	crafted := strings.Index(footer, "Crafted with ")
	mark := strings.Index(footer, `class="source-mark"`)
	download := strings.Index(footer, "Download Now")
	if mark < crafted {
		t.Error("the GitHub mark must not sit in front of the crafted text")
	}
	if mark > download {
		t.Error("the GitHub mark must belong to the download action")
	}
}

func TestBackToTopButton(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	required := []string{
		`id="to-top"`,
		`class="fab"`,
		`aria-label="Back to top"`,
		`type="button"`,
	}
	for _, needle := range required {
		if !strings.Contains(body, needle) {
			t.Errorf("page is missing %q", needle)
		}
	}
}

func TestFooterAndFabStylesAreShipped(t *testing.T) {
	handler := newTestServer()

	style := httptest.NewRecorder()
	handler.ServeHTTP(style, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))
	css := style.Body.String()
	for _, needle := range []string{".source-download", ".source-note .heart", ".fab.is-visible"} {
		if !strings.Contains(css, needle) {
			t.Errorf("stylesheet is missing %q", needle)
		}
	}

	fabStart := strings.Index(css, ".fab {")
	if fabStart < 0 {
		t.Fatal("stylesheet has no .fab rule")
	}
	fabEnd := strings.Index(css[fabStart:], "}")
	fab := css[fabStart : fabStart+fabEnd]
	for _, needle := range []string{"position: fixed", "width: 48px", "height: 48px", "visibility: hidden", "border-radius: 50%"} {
		if !strings.Contains(fab, needle) {
			t.Errorf(".fab rule is missing %q", needle)
		}
	}

	script := httptest.NewRecorder()
	handler.ServeHTTP(script, httptest.NewRequest(http.MethodGet, "/static/app.js", nil))
	js := script.Body.String()
	for _, needle := range []string{"to-top", "is-visible", "offset > 320", "preventScroll", "reduceMotion"} {
		if !strings.Contains(js, needle) {
			t.Errorf("app.js is missing %q", needle)
		}
	}
}

func TestBackToTopMovesFocusToContent(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	required := []string{
		`<main id="content" tabindex="-1">`,
		`role="img" aria-label="love"`,
	}
	for _, needle := range required {
		if !strings.Contains(body, needle) {
			t.Errorf("page is missing %q", needle)
		}
	}
}

func TestRolesDesktopPlacement(t *testing.T) {
	handler := newTestServer()

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	body := page.Body.String()

	keys := []string{
		"fullstack-developer",
		"programmer",
		"it-generalist",
		"mobile-developer",
		"devops",
		"ai-orchestrator",
		"ai-engineer",
	}

	rendered := regexp.MustCompile(`data-role="([a-z0-9-]+)"`).FindAllStringSubmatch(body, -1)
	if len(rendered) != len(keys) {
		t.Fatalf("page has %d role cards, want %d", len(rendered), len(keys))
	}
	for i, match := range rendered {
		if match[1] != keys[i] {
			t.Errorf("card %d has key %q, want %q", i, match[1], keys[i])
		}
	}

	style := httptest.NewRecorder()
	handler.ServeHTTP(style, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))
	css := style.Body.String()

	if !strings.Contains(css, "grid-template-rows: auto repeat(2, 1fr) auto;") {
		t.Error("cards next to the two-row card must share its height equally")
	}

	type spot struct {
		col  int
		row  int
		span int
	}
	want := map[string]spot{
		"fullstack-developer": {col: 1, row: 1, span: 1},
		"programmer":          {col: 2, row: 1, span: 1},
		"it-generalist":       {col: 1, row: 2, span: 2},
		"mobile-developer":    {col: 2, row: 2, span: 1},
		"devops":              {col: 2, row: 3, span: 1},
		"ai-orchestrator":     {col: 1, row: 4, span: 1},
		"ai-engineer":         {col: 2, row: 4, span: 1},
	}

	placed := map[string]spot{}
	for _, key := range keys {
		selector := `.roles > .card[data-role="` + key + `"]`
		start := strings.Index(css, selector)
		if start < 0 {
			t.Fatalf("stylesheet has no rule for %q", key)
		}
		block := css[start:]
		end := strings.Index(block, "}")
		if end < 0 {
			t.Fatalf("rule for %q is not closed", key)
		}
		block = block[:end]
		col := regexp.MustCompile(`grid-column:\s*(\d+)`).FindStringSubmatch(block)
		row := regexp.MustCompile(`grid-row:\s*(\d+)`).FindStringSubmatch(block)
		span := regexp.MustCompile(`span\s+(\d+)`).FindStringSubmatch(block)
		if col == nil || row == nil {
			t.Fatalf("rule for %q has no grid-column or grid-row", key)
		}
		spanValue := 1
		if span != nil {
			spanValue, _ = strconv.Atoi(span[1])
		}
		colValue, _ := strconv.Atoi(col[1])
		rowValue, _ := strconv.Atoi(row[1])
		placed[key] = spot{col: colValue, row: rowValue, span: spanValue}
	}

	for key, expected := range want {
		got := placed[key]
		if got != expected {
			t.Errorf("role %q placed at col %d row %d span %d, want col %d row %d span %d",
				key, got.col, got.row, got.span, expected.col, expected.row, expected.span)
		}
	}

	order := make([]string, 0, len(keys))
	for key := range placed {
		order = append(order, key)
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := placed[order[i]], placed[order[j]]
		if a.row != b.row {
			return a.row < b.row
		}
		return a.col < b.col
	})
	for i, key := range order {
		if key != keys[i] {
			t.Errorf("visual order differs from reading order at position %d: %q, want %q", i, key, keys[i])
		}
	}
}

func TestHelloTerminalAndAppListing(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	required := []string{
		`gcc hi.c -o hi &amp;&amp; ./hi`,
		"Ahlan wa sahlan - glad you stopped by.",
		"Feel free to use the apps below, may they be useful for you.",
		"jazakumullahu khayran wa barakallahufiikum",
		`<span class="prompt">$</span> ls`,
	}
	for _, needle := range required {
		if !strings.Contains(body, needle) {
			t.Errorf("page is missing %q", needle)
		}
	}

	if strings.Contains(body, "Hello! Welcome to my corner of the internet.") {
		t.Error("the extra greeting paragraph must be gone")
	}
	if count := strings.Count(body, `class="hello-line"`); count != 3 {
		t.Errorf("greeting paragraphs = %d, want 3", count)
	}

	for _, app := range apps {
		if !strings.Contains(body, `href="`+app.URL+`"`) {
			t.Errorf("app %q has no link to %s", app.Name, app.URL)
		}
		if !strings.Contains(body, `aria-label="`+app.Name+" - "+app.Note+`"`) {
			t.Errorf("app %q has no accessible label with its note", app.Name)
		}
	}
}

func TestHelloTerminalSitsBelowWordmarkAndBeforeIntroduction(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	wordmark := strings.Index(body, `<h1 class="name"`)
	hello := strings.Index(body, `class="terminal terminal-hello"`)
	role := strings.Index(body, `class="role"`)
	intro := strings.Index(body, `aria-label="Introduction"`)

	if wordmark < 0 || role < 0 || hello < 0 || intro < 0 {
		t.Fatalf("missing parts: wordmark=%d role=%d hello=%d intro=%d", wordmark, role, hello, intro)
	}
	if !(wordmark < hello && hello < role && role < intro) {
		t.Errorf("order is wrong: wordmark=%d hello=%d role=%d intro=%d", wordmark, hello, role, intro)
	}
}

func TestAppListingIsAlphabetical(t *testing.T) {
	data := pageData("https://creatorbe.com")
	if len(data.Apps) != len(apps) {
		t.Fatalf("apps count = %d, want %d", len(data.Apps), len(apps))
	}
	if !slices.IsSortedFunc(data.Apps, func(a, b App) int { return cmp.Compare(a.Name, b.Name) }) {
		t.Errorf("app list is not alphabetical: %v", data.Apps)
	}

	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	start := strings.Index(body, `<ul class="ls-list">`)
	end := strings.Index(body, `</ul>`)
	if start < 0 || end < start {
		t.Fatal("app list markup missing")
	}
	list := body[start:end]

	items := regexp.MustCompile(`<li><a href="([^"]+)"[^>]*><span class="ls-name"><span class="ls-text">([a-z0-9-]+)`).FindAllStringSubmatch(list, -1)
	if len(items) != len(data.Apps) {
		t.Fatalf("listed apps = %d, want %d", len(items), len(data.Apps))
	}
	for i, item := range items {
		if item[2] != data.Apps[i].Name {
			t.Errorf("listed app %d = %q, want %q", i, item[2], data.Apps[i].Name)
		}
		if item[1] != data.Apps[i].URL {
			t.Errorf("listed app %d links to %q, want %q", i, item[1], data.Apps[i].URL)
		}
	}
}

func TestEmptyAppListHidesLsLine(t *testing.T) {
	original := apps
	apps = nil
	defer func() { apps = original }()

	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	body := recorder.Body.String()

	if strings.Contains(body, `<span class="prompt">$</span> ls`) {
		t.Error("the ls line must be hidden when there is no app")
	}
	if strings.Contains(body, `class="ls-list"`) {
		t.Error("the app list must be hidden when there is no app")
	}
	if !strings.Contains(body, "gcc hi.c -o hi &amp;&amp; ./hi") {
		t.Error("the greeting must stay when there is no app")
	}
}

func TestWwwRedirectsToApex(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	request.Host = "www.creatorbe.com"

	newTestServer().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMovedPermanently {
		t.Errorf("status = %d, want 301", recorder.Code)
	}
	location := recorder.Header().Get("Location")
	if location != "https://creatorbe.com/sitemap.xml" {
		t.Errorf("Location = %q, want https://creatorbe.com/sitemap.xml", location)
	}
}

func TestApexIsNotRedirected(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Host = "creatorbe.com"

	newTestServer().ServeHTTP(recorder, request)

	if recorder.Code == http.StatusMovedPermanently {
		t.Error("apex host must not redirect")
	}
}

func openLocation(t *testing.T, target string) *url.URL {
	t.Helper()
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	if recorder.Code != http.StatusFound {
		t.Fatalf("status for %s = %d, want 302", target, recorder.Code)
	}
	location := recorder.Header().Get("Location")
	if location == "" {
		t.Fatalf("no Location header for %s", target)
	}
	parsed, err := url.Parse(location)
	if err != nil {
		t.Fatalf("Location %q is not a URL: %v", location, err)
	}
	return parsed
}

func TestOpenAppRedirectsToAppWithoutQuery(t *testing.T) {
	cases := map[string]string{
		"game-be-mathr":      "https://creatorbe.github.io/games/be-mathr/",
		"game-be-readr":      "https://creatorbe.github.io/games/be-readr/",
		"be-cleanr-markdown": "https://creatorbe.github.io/tools/be-cleanr-markdown/",
	}
	for slug, want := range cases {
		recorder := httptest.NewRecorder()
		newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/open/"+slug, nil))
		if recorder.Code != http.StatusFound {
			t.Errorf("status for %s = %d, want 302", slug, recorder.Code)
		}
		if location := recorder.Header().Get("Location"); location != want {
			t.Errorf("Location for %s = %q, want %q", slug, location, want)
		}
	}
}

func TestOpenAppConvertsRangeAlias(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?range=1-10").Query()
	if query.Get("from") != "1" || query.Get("to") != "10" {
		t.Errorf("range alias gave from=%q to=%q, want from=1 to=10", query.Get("from"), query.Get("to"))
	}
	if query.Has("range") {
		t.Error("the range alias must not reach the app")
	}
}

func TestOpenAppIgnoresInvalidRangeAlias(t *testing.T) {
	for _, alias := range []string{"range=abc", "range=0-10", "range=1-200", "range=1", "range=1-2-3"} {
		query := openLocation(t, "/open/game-be-mathr?"+alias).Query()
		if query.Has("from") || query.Has("to") {
			t.Errorf("%s gave %v, want no range", alias, query)
		}
	}
}

func TestOpenAppConvertsTimerAlias(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?timer=60").Query()
	if query.Get("timer") != "count" || query.Get("limit") != "60" {
		t.Errorf("timer alias gave timer=%q limit=%q, want timer=count limit=60", query.Get("timer"), query.Get("limit"))
	}
}

func TestOpenAppKeepsNativeTimerMode(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?timer=up&limit=180").Query()
	if query.Get("timer") != "up" || query.Get("limit") != "180" {
		t.Errorf("native timer gave timer=%q limit=%q, want timer=up limit=180", query.Get("timer"), query.Get("limit"))
	}
}

func TestOpenAppDropsInvalidValues(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?timer=45&limit=45&from=999&to=abc&mode=acak&fmt=pdf&ops=pow&score=5").Query()
	if len(query) != 0 {
		t.Errorf("query = %v, want empty", query)
	}
}

func TestOpenAppDropsUnknownParameters(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?from=3&next=https://evil.example&foo=bar").Query()
	if query.Get("from") != "3" {
		t.Errorf("from = %q, want 3", query.Get("from"))
	}
	if len(query) != 1 {
		t.Errorf("query = %v, want only from", query)
	}
}

func TestOpenAppKeepsNativeSettings(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?from=2&to=5&ops=add,subtract&mix=1&mode=end&fmt=essay&timer=count&limit=120&score=3/5").Query()
	want := url.Values{
		"from":  {"2"},
		"to":    {"5"},
		"ops":   {"add,subtract"},
		"mix":   {"1"},
		"mode":  {"end"},
		"fmt":   {"essay"},
		"timer": {"count"},
		"limit": {"120"},
		"score": {"3/5"},
	}
	if query.Encode() != want.Encode() {
		t.Errorf("query = %q, want %q", query.Encode(), want.Encode())
	}
}

func TestOpenAppKeepsNativeRange(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?from=2&to=5").Query()
	if query.Get("from") != "2" || query.Get("to") != "5" {
		t.Errorf("native range gave from=%q to=%q, want from=2 to=5", query.Get("from"), query.Get("to"))
	}
}

func TestOpenAppUnknownSlugReturns404(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/open/tidak-ada", nil))
	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", recorder.Code)
	}
	if location := recorder.Header().Get("Location"); location != "" {
		t.Errorf("Location = %q, want no redirect", location)
	}
}

func TestOpenAppHostileSlugDoesNotRedirect(t *testing.T) {
	for _, slug := range []string{"evil.example", "GAME-BE-MATHR", "game-be-mathr%00", "game-be-mathr/extra", "..%2f..%2fetc"} {
		recorder := httptest.NewRecorder()
		newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/open/"+slug, nil))
		if recorder.Code != http.StatusNotFound {
			t.Errorf("status for /open/%s = %d, want 404", slug, recorder.Code)
		}
		if location := recorder.Header().Get("Location"); location != "" {
			t.Errorf("Location for /open/%s = %q, want no redirect", slug, location)
		}
	}
}

func TestOpenAppNeverRedirectsToAnotherHost(t *testing.T) {
	for _, slug := range []string{"https://evil.example", "//evil.example", "evil.example"} {
		recorder := httptest.NewRecorder()
		newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/open/"+slug, nil))
		location := recorder.Header().Get("Location")
		if location == "" {
			continue
		}
		if !strings.HasPrefix(location, "/") || strings.Contains(location, "://") {
			t.Errorf("Location for /open/%s = %q, want a path on this host", slug, location)
		}
	}
}

func TestOpenAppUnknownSlugUsesTheSameNotFoundBody(t *testing.T) {
	open := httptest.NewRecorder()
	newTestServer().ServeHTTP(open, httptest.NewRequest(http.MethodGet, "/open/tidak-ada", nil))
	missing := httptest.NewRecorder()
	newTestServer().ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/tidak-ada", nil))
	if open.Body.String() != missing.Body.String() {
		t.Errorf("open 404 body = %q, want %q", open.Body.String(), missing.Body.String())
	}
}

func TestOpenAppRedirectIsNotCached(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/open/game-be-mathr", nil))
	if cache := recorder.Header().Get("Cache-Control"); cache != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cache)
	}
}

func TestOpenAppKeepsFirstDuplicateParameter(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?from=1&from=2").Query()
	if query.Get("from") != "1" {
		t.Errorf("from = %q, want 1", query.Get("from"))
	}
}

func TestOpenSettingsRules(t *testing.T) {
	cases := []struct {
		query string
		want  string
	}{
		{"", ""},
		{"from=1&to=100", "from=1&to=100"},
		{"from=0", ""},
		{"from=101", ""},
		{"from=abc", ""},
		{"from=%0d%0aX-Evil:%201", ""},
		{"next=https://evil.example", ""},
		{"mix=1", "mix=1"},
		{"mix=0", "mix=0"},
		{"mix=true", "mix=1"},
		{"mix=false", "mix=0"},
		{"mix=1&mix=0", "mix=1"},
		{"mix=maybe", ""},
		{"ops=add,pow,subtract", "ops=add%2Csubtract"},
		{"ops=pow", ""},
		{"mode=end", "mode=end"},
		{"mode=acak", ""},
		{"fmt=essay", "fmt=essay"},
		{"fmt=pdf", ""},
		{"timer=count", "timer=count"},
		{"timer=countdown", ""},
		{"limit=60", "limit=60"},
		{"limit=180", "limit=180"},
		{"limit=45", ""},
		{"score=0/5", "score=0%2F5"},
		{"score=5/3", ""},
		{"score=0/0", ""},
		{"score=5", ""},
		{"range=1-10", "from=1&to=10"},
		{"range=0-10", ""},
		{"range=1-200", ""},
		{"range=20-30&from=7", "from=20&to=30"},
		{"timer=60", "limit=60&timer=count"},
		{"timer=60&limit=180", "limit=60&timer=count"},
	}
	for _, item := range cases {
		values, err := url.ParseQuery(item.query)
		if err != nil {
			t.Fatalf("query %q is not parsable: %v", item.query, err)
		}
		if got := openSettings("game-be-mathr", values).Encode(); got != item.want {
			t.Errorf("openSettings(%q) = %q, want %q", item.query, got, item.want)
		}
	}
}

func TestOpenReadrSettingsRules(t *testing.T) {
	cases := []struct {
		query string
		want  string
	}{
		{"", ""},
		{"count=5", "count=5"},
		{"count=0", ""},
		{"count=21", ""},
		{"count=abc", ""},
		{"tier=easy", "tier=easy"},
		{"tier=hard", "tier=hard"},
		{"tier=sangat", ""},
		{"src=mix", "src=mix"},
		{"src=ayat", "src=ayat"},
		{"src=other", ""},
		{"sh=1", "sh=1"},
		{"sh=0", "sh=0"},
		{"sh=2", ""},
		{"score=88", "score=88"},
		{"score=101", ""},
		{"score=8%2F5", ""},
		{"seed=abc123", "seed=abc123"},
		{"seed=has%20space", ""},
		{"seed=%3Cscript%3E", ""},
		{"name=Aisyah", "name=Aisyah"},
		{"name=Zaki%20A", "name=Zaki+A"},
		{"name=%3Cscript%3E", ""},
		{"lang=en", "lang=en"},
		{"lang=fr", ""},
		{"next=https://evil.example", ""},
	}
	for _, item := range cases {
		values, err := url.ParseQuery(item.query)
		if err != nil {
			t.Fatalf("query %q is not parsable: %v", item.query, err)
		}
		if got := openSettings("game-be-readr", values).Encode(); got != item.want {
			t.Errorf("openReadrSettings(%q) = %q, want %q", item.query, got, item.want)
		}
	}
}

func TestOpenReadrRedirectsWithItsOwnSettings(t *testing.T) {
	query := openLocation(t, "/open/game-be-readr?count=5&tier=easy&src=mix&score=88").Query()
	if query.Get("count") != "5" {
		t.Errorf("count = %q, want 5", query.Get("count"))
	}
	if query.Get("tier") != "easy" {
		t.Errorf("tier = %q, want easy", query.Get("tier"))
	}
	if query.Get("score") != "88" {
		t.Errorf("score = %q, want 88", query.Get("score"))
	}
}

func TestOpenReadrIgnoresMathrParameters(t *testing.T) {
	query := openLocation(t, "/open/game-be-readr?from=1&to=10&ops=add&timer=60").Query()
	for _, key := range []string{"from", "to", "ops", "timer", "limit"} {
		if query.Has(key) {
			t.Errorf("%s = %q, want absent", key, query.Get(key))
		}
	}
}

func TestOpenMathrIgnoresReadrParameters(t *testing.T) {
	query := openLocation(t, "/open/game-be-mathr?count=5&tier=easy&src=mix&sh=1").Query()
	for _, key := range []string{"count", "tier", "src", "sh"} {
		if query.Has(key) {
			t.Errorf("%s = %q, want absent", key, query.Get(key))
		}
	}
}

func TestAppListIncludesBeReadr(t *testing.T) {
	found := false
	for _, app := range apps {
		if app.Name == "game-be-readr" {
			found = true
			if app.URL != "https://creatorbe.github.io/games/be-readr/" {
				t.Errorf("URL = %q", app.URL)
			}
		}
	}
	if !found {
		t.Error("game-be-readr is not listed")
	}
}
