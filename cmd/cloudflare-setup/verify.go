package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type checkResult struct {
	Name     string `json:"name"`
	Target   string `json:"target"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	OK       bool   `json:"ok"`
}

type verifier struct {
	client *http.Client
}

func newVerifier() *verifier {
	return &verifier{
		client: &http.Client{
			Timeout: 20 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (v *verifier) fetch(ctx context.Context, method, target string) (*http.Response, string, error) {
	request, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("User-Agent", "creatorbe-cloudflare-setup/1.0")
	response, err := v.client.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	body := make([]byte, 4096)
	count, _ := response.Body.Read(body)
	return response, string(body[:count]), nil
}

func (v *verifier) checkStatus(ctx context.Context, name, target string, wantStatus int, wantLocation string) checkResult {
	result := checkResult{Name: name, Target: target, Expected: fmt.Sprintf("%d", wantStatus)}
	response, _, err := v.fetch(ctx, http.MethodGet, target)
	if err != nil {
		result.Actual = "error: " + err.Error()
		return result
	}
	result.Actual = fmt.Sprintf("%d", response.StatusCode)
	if response.StatusCode != wantStatus {
		return result
	}
	if wantLocation != "" {
		location := response.Header.Get("Location")
		result.Actual = fmt.Sprintf("%d -> %s", response.StatusCode, location)
		if !strings.HasPrefix(location, wantLocation) {
			return result
		}
	}
	result.OK = true
	return result
}

func (v *verifier) checkHeader(ctx context.Context, name, target, header string) checkResult {
	result := checkResult{Name: name, Target: target, Expected: "header " + header + " ada"}
	response, _, err := v.fetch(ctx, http.MethodGet, target)
	if err != nil {
		result.Actual = "error: " + err.Error()
		return result
	}
	value := response.Header.Get(header)
	result.Actual = fmt.Sprintf("%d, %s=%s", response.StatusCode, header, value)
	if value != "" {
		result.OK = true
	}
	return result
}

func (v *verifier) checkContentType(ctx context.Context, name, target, wantType string) checkResult {
	result := checkResult{Name: name, Target: target, Expected: wantType}
	response, _, err := v.fetch(ctx, http.MethodGet, target)
	if err != nil {
		result.Actual = "error: " + err.Error()
		return result
	}
	contentType := response.Header.Get("Content-Type")
	result.Actual = fmt.Sprintf("%d, content-type=%s", response.StatusCode, contentType)
	if strings.Contains(contentType, wantType) {
		result.OK = true
	}
	return result
}

func verifySite(ctx context.Context, zone string) []checkResult {
	v := newVerifier()
	results := []checkResult{
		v.checkStatus(ctx, "apex https", "https://"+zone+"/", http.StatusOK, ""),
		v.checkHeader(ctx, "trafik lewat cloudflare", "https://"+zone+"/", "Cf-Ray"),
		v.checkStatus(ctx, "http ke https", "http://"+zone+"/", http.StatusMovedPermanently, "https://"+zone),
		v.checkStatus(ctx, "www ke apex", "https://www."+zone+"/", http.StatusMovedPermanently, "https://"+zone),
		v.checkStatus(ctx, "www ke apex path", "https://www."+zone+"/robots.txt", http.StatusMovedPermanently, "https://"+zone+"/robots.txt"),
		v.checkStatus(ctx, "www ke apex query", "https://www."+zone+"/sitemap.xml?a=1", http.StatusMovedPermanently, "https://"+zone+"/sitemap.xml?a=1"),
		v.checkStatus(ctx, "sitemap", "https://"+zone+"/sitemap.xml", http.StatusOK, ""),
		v.checkContentType(ctx, "sitemap bertipe xml", "https://"+zone+"/sitemap.xml", "xml"),
		v.checkStatus(ctx, "robots.txt", "https://"+zone+"/robots.txt", http.StatusOK, ""),
		v.checkStatus(ctx, "terminal.php", "https://"+zone+"/terminal.php", http.StatusOK, ""),
		v.checkStatus(ctx, "cpanel", "https://cpanel."+zone+"/", http.StatusOK, ""),
		v.checkStatus(ctx, "webmail", "https://webmail."+zone+"/", http.StatusOK, ""),
	}
	return results
}
