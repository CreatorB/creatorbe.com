package main

type dnsTarget struct {
	Type     string
	Name     string
	Content  string
	Proxied  bool
	Priority int
}

type zoneSetting struct {
	ID    string
	Value string
}

type ruleSpec struct {
	Phase            string
	Ref              string
	Description      string
	Expression       string
	Action           string
	ActionParameters map[string]any
	Alternatives     []map[string]any
}

func dnsTargets(zone, originIP string) []dnsTarget {
	return []dnsTarget{
		{Type: "A", Name: "@", Content: originIP, Proxied: true},
		{Type: "A", Name: "www", Content: originIP, Proxied: true},
		{Type: "A", Name: "mail", Content: originIP},
		{Type: "A", Name: "cpanel", Content: originIP},
		{Type: "A", Name: "webmail", Content: originIP},
		{Type: "A", Name: "autodiscover", Content: originIP},
		{Type: "A", Name: "cpcontacts", Content: originIP},
		{Type: "A", Name: "webdisk", Content: originIP},
		{Type: "CNAME", Name: "ftp", Content: zone},
		{Type: "MX", Name: "@", Content: "mail." + zone, Priority: 10},
	}
}

func zoneSettingTargets() []zoneSetting {
	return []zoneSetting{
		{ID: "ssl", Value: "strict"},
		{ID: "always_use_https", Value: "on"},
		{ID: "automatic_https_rewrites", Value: "on"},
		{ID: "min_tls_version", Value: "1.2"},
		{ID: "tls_1_3", Value: "on"},
		{ID: "brotli", Value: "on"},
	}
}

var skipPhases = []string{
	"http_request_firewall_managed",
	"http_ratelimit",
}

var skipProducts = []string{
	"bic", "hot", "rateLimit", "securityLevel", "uaBlock", "waf", "zoneLockdown",
}

func skipParameters() map[string]any {
	return map[string]any{
		"phases":   skipPhases,
		"products": skipProducts,
	}
}

func skipParametersFull() map[string]any {
	return map[string]any{
		"phases":   skipPhases,
		"products": skipProducts,
		"ruleset":  "current",
	}
}

func skipParametersProducts() map[string]any {
	return map[string]any{"products": skipProducts}
}

func skipParametersCurrent() map[string]any {
	return map[string]any{"ruleset": "current"}
}

func ruleTargets(zone string) []ruleSpec {
	return []ruleSpec{
		{
			Phase:       "http_request_redirect",
			Ref:         "cb-www-apex",
			Description: "Redirect www ke apex",
			Expression:  `http.host eq "www.` + zone + `"`,
			Action:      "redirect",
			ActionParameters: map[string]any{
				"from_value": map[string]any{
					"target_url": map[string]any{
						"expression": `concat("https://` + zone + `", http.request.uri.path)`,
					},
					"preserve_query_string": true,
					"status_code":           301,
				},
			},
		},
		{
			Phase:       "http_request_redirect",
			Ref:         "cb-https",
			Description: "Paksa HTTPS",
			Expression:  `http.scheme eq "http"`,
			Action:      "redirect",
			ActionParameters: map[string]any{
				"from_value": map[string]any{
					"target_url": map[string]any{
						"expression": `concat("https://", http.host, http.request.uri.path)`,
					},
					"preserve_query_string": true,
					"status_code":           301,
				},
			},
		},
		{
			Phase:       "http_request_cache_settings",
			Ref:         "cb-cache-bypass",
			Description: "Bypass cache untuk rute dinamis",
			Expression: `(http.request.uri.path in {"/terminal.php" "/dav.php" "/setup.php" ` +
				`"/healthz" "/feed.xml" "/sitemap.xml" "/robots.txt"}) or (http.host ne "` + zone + `")`,
			Action:           "set_cache_settings",
			ActionParameters: map[string]any{"cache": false},
		},
		{
			Phase:       "http_request_cache_settings",
			Ref:         "cb-cache-static",
			Description: "Cache aset statis",
			Expression:  `http.host eq "` + zone + `" and http.request.uri.path starts_with "/static/"`,
			Action:      "set_cache_settings",
			ActionParameters: map[string]any{
				"cache":    true,
				"edge_ttl": map[string]any{"mode": "respect_origin"},
			},
		},
		{
			Phase:            "http_request_firewall_custom",
			Ref:              "cb-terminal-skip",
			Description:      "Terminal tanpa challenge",
			Expression:       `http.request.uri.path eq "/terminal.php"`,
			Action:           "skip",
			ActionParameters: skipParameters(),
			Alternatives: []map[string]any{
				skipParametersFull(),
				skipParametersProducts(),
				skipParametersCurrent(),
			},
		},
		{
			Phase:       "http_request_firewall_custom",
			Ref:         "cb-bot-skip",
			Description: "Googlebot dan bingbot tanpa challenge",
			Expression: `(http.user_agent contains "Googlebot" or http.user_agent contains "bingbot") ` +
				`and (http.request.uri.path in {"/robots.txt" "/sitemap.xml"})`,
			Action:           "skip",
			ActionParameters: skipParameters(),
			Alternatives: []map[string]any{
				skipParametersFull(),
				skipParametersProducts(),
				skipParametersCurrent(),
			},
		},
		{
			Phase:       "http_request_firewall_custom",
			Ref:         "cb-seo-ua-block",
			Description: "Blokir pemindai SEO pihak ketiga",
			Expression: `(http.user_agent matches "(?i)semrush|ahrefs|mj12bot|dotbot|petalbot") ` +
				`and not (http.request.uri.path in {"/robots.txt" "/sitemap.xml"})`,
			Action:           "block",
			ActionParameters: map[string]any{},
		},
	}
}

func managedRefs() []string {
	return []string{
		"cb-www-apex",
		"cb-https",
		"cb-cache-bypass",
		"cb-cache-static",
		"cb-terminal-skip",
		"cb-bot-skip",
		"cb-seo-ua-block",
	}
}

func isManagedRef(ref string) bool {
	for _, managed := range managedRefs() {
		if ref == managed {
			return true
		}
	}
	return false
}
