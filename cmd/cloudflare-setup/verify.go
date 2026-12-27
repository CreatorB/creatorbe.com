package main

import (
	"context"
	"fmt"
	"io"
	"net"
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
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialer := net.Dialer{Timeout: 8 * time.Second}
			return dialer.DialContext(ctx, "udp", "8.8.8.8:53")
		},
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return &verifier{
		client: &http.Client{
			Timeout: 20 * time.Second,
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
					host, port, err := net.SplitHostPort(address)
					if err != nil {
						return nil, err
					}
					addresses, err := resolver.LookupIP(ctx, "ip", host)
					if err != nil {
						return nil, err
					}
					if len(addresses) == 0 {
						return nil, fmt.Errorf("tidak ada alamat untuk %s", host)
					}
					return dialer.DialContext(ctx, network, net.JoinHostPort(addresses[0].String(), port))
				},
			},
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (v *verifier) fetch(ctx context.Context, target string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "creatorbe-cloudflare-setup/1.0")
	response, err := v.client.Do(request)
	if err != nil {
		return nil, err
	}
	_, _ = io.Copy(io.Discard, response.Body)
	response.Body.Close()
	return response, nil
}

func (v *verifier) checkStatus(ctx context.Context, name, target string, wantStatus int, wantLocation string) checkResult {
	result := checkResult{Name: name, Target: target, Expected: fmt.Sprintf("%d", wantStatus)}
	response, err := v.fetch(ctx, target)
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

func (v *verifier) checkStatusAny(ctx context.Context, name, target string, wantStatus []int) checkResult {
	expected := []string{}
	for _, status := range wantStatus {
		expected = append(expected, fmt.Sprintf("%d", status))
	}
	result := checkResult{Name: name, Target: target, Expected: strings.Join(expected, " atau ")}
	response, err := v.fetch(ctx, target)
	if err != nil {
		result.Actual = "error: " + err.Error()
		return result
	}
	result.Actual = fmt.Sprintf("%d", response.StatusCode)
	for _, status := range wantStatus {
		if response.StatusCode == status {
			result.OK = true
			return result
		}
	}
	return result
}

func (v *verifier) checkHeader(ctx context.Context, name, target, header string) checkResult {
	result := checkResult{Name: name, Target: target, Expected: "header " + header + " ada"}
	response, err := v.fetch(ctx, target)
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
	response, err := v.fetch(ctx, target)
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

func (v *verifier) checkNameservers(ctx context.Context, zone string) checkResult {
	result := checkResult{Name: "dns di delegasi ke cloudflare", Target: zone, Expected: "nameserver cloudflare.com"}
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialer := net.Dialer{Timeout: 8 * time.Second}
			return dialer.DialContext(ctx, "udp", "8.8.8.8:53")
		},
	}
	records, err := resolver.LookupNS(ctx, zone)
	if err != nil {
		result.Actual = "error: " + err.Error()
		return result
	}
	names := []string{}
	for _, record := range records {
		names = append(names, record.Host)
	}
	result.Actual = strings.Join(names, ", ")
	for _, name := range names {
		if strings.Contains(strings.ToLower(name), "cloudflare.com") {
			result.OK = true
		}
	}
	return result
}

func verifySite(ctx context.Context, zone string) []checkResult {
	v := newVerifier()
	results := []checkResult{
		v.checkNameservers(ctx, zone),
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
		v.checkStatusAny(ctx, "cpanel", "https://cpanel."+zone+"/", []int{http.StatusOK, http.StatusMovedPermanently, http.StatusFound}),
		v.checkStatusAny(ctx, "webmail", "https://webmail."+zone+"/", []int{http.StatusOK, http.StatusMovedPermanently, http.StatusFound}),
	}
	return results
}
