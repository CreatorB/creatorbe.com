package main

import "fmt"

type dnsTarget struct {
	Type     string
	Name     string
	Content  string
	Proxied  bool
	Priority int
	Data     map[string]any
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
	targets := []dnsTarget{
		{Type: "A", Name: "@", Content: originIP, Proxied: true},
		{Type: "A", Name: "www", Content: originIP, Proxied: true},
		{Type: "MX", Name: "@", Content: "mail." + zone, Priority: 10},
	}
	for _, name := range []string{
		"mail", "ftp", "cpanel", "webmail", "webdisk", "cpcontacts",
		"autodiscover", "autoconfig", "cpcalendars", "whm",
	} {
		targets = append(targets, dnsTarget{Type: "A", Name: name, Content: originIP})
	}
	for _, srv := range []struct {
		name string
		port int
	}{
		{"_caldav._tcp", 2079},
		{"_carddav._tcp", 2079},
		{"_caldavs._tcp", 2080},
		{"_carddavs._tcp", 2080},
	} {
		targets = append(targets, dnsTarget{
			Type:    "SRV",
			Name:    srv.name,
			Content: fmt.Sprintf("0 %d mail.%s", srv.port, zone),
			Data: map[string]any{
				"port": srv.port, "priority": 0, "weight": 0, "target": "mail." + zone,
			},
		})
	}
	return targets
}

func spfTarget(originIP string) dnsTarget {
	return dnsTarget{
		Type:    "TXT",
		Name:    "@",
		Content: "\"v=spf1 +mx +ip4:" + originIP + " include:relay.mailbaby.net ~all\"",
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
			Phase:       "http_request_dynamic_redirect",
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
			Phase:       "http_request_dynamic_redirect",
			Ref:         "cb-https",
			Description: "Paksa HTTPS",
			Expression:  `starts_with(lower(http.request.full_uri), "http://")`,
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
			Expression:  `http.host eq "` + zone + `" and starts_with(http.request.uri.path, "/static/")`,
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
			Expression: `(lower(http.user_agent) contains "googlebot" or lower(http.user_agent) contains "bingbot") ` +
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
			Expression: `(lower(http.user_agent) contains "semrush" or lower(http.user_agent) contains "ahrefs" ` +
				`or lower(http.user_agent) contains "mj12bot" or lower(http.user_agent) contains "dotbot" ` +
				`or lower(http.user_agent) contains "petalbot") ` +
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
