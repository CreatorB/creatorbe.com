package main

import "testing"

func TestPlanDNSCreatesMissingRecord(t *testing.T) {
	actions := planDNS(nil, []dnsTarget{{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}})
	if len(actions) != 1 {
		t.Fatalf("harus ada 1 aksi, dapat %d", len(actions))
	}
	if actions[0].Kind != dnsCreate {
		t.Fatalf("harus create, dapat %s", actions[0].Kind)
	}
}

func TestPlanDNSKeepsMatchingRecord(t *testing.T) {
	existing := []dnsRecord{{ID: "1", Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}}
	actions := planDNS(existing, []dnsTarget{{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}})
	if actions[0].Kind != dnsKeep {
		t.Fatalf("harus keep, dapat %s", actions[0].Kind)
	}
}

func TestPlanDNSUpdatesProxiedFlag(t *testing.T) {
	existing := []dnsRecord{{ID: "1", Type: "A", Name: "@", Content: "1.2.3.4", Proxied: false}}
	actions := planDNS(existing, []dnsTarget{{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}})
	if actions[0].Kind != dnsUpdate {
		t.Fatalf("harus update, dapat %s", actions[0].Kind)
	}
	if actions[0].RecordID != "1" {
		t.Fatalf("id record harus ikut, dapat %q", actions[0].RecordID)
	}
}

func TestPlanDNSReplacesConflictingType(t *testing.T) {
	existing := []dnsRecord{{ID: "9", Type: "CNAME", Name: "www", Content: "creatorbe.com"}}
	actions := planDNS(existing, []dnsTarget{{Type: "A", Name: "www", Content: "1.2.3.4", Proxied: true}})
	if actions[0].Kind != dnsReplace {
		t.Fatalf("harus replace, dapat %s", actions[0].Kind)
	}
	if actions[0].ConflictID != "9" {
		t.Fatalf("id record konflik harus ikut, dapat %q", actions[0].ConflictID)
	}
}

func TestPlanDNSLeavesTextRecordsAlone(t *testing.T) {
	existing := []dnsRecord{
		{ID: "t1", Type: "TXT", Name: "@", Content: "v=spf1 +mx ~all"},
		{ID: "t2", Type: "TXT", Name: "_dmarc", Content: "v=DMARC1; p=none;"},
	}
	targets := []dnsTarget{
		{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true},
		{Type: "A", Name: "www", Content: "1.2.3.4", Proxied: true},
	}
	actions := planDNS(existing, targets)
	for _, action := range actions {
		if action.Type == "TXT" {
			t.Fatalf("record TXT tidak boleh disentuh: %s", action)
		}
	}
	if len(actions) != 2 {
		t.Fatalf("harus ada 2 aksi, dapat %d", len(actions))
	}
}

func TestPlanDNSComparesMxPriority(t *testing.T) {
	priority := 0
	existing := []dnsRecord{{ID: "m1", Type: "MX", Name: "@", Content: "creatorbe.com", Priority: &priority}}
	actions := planDNS(existing, []dnsTarget{{Type: "MX", Name: "@", Content: "mail.creatorbe.com", Priority: 10}})
	if actions[0].Kind != dnsUpdate {
		t.Fatalf("harus update, dapat %s", actions[0].Kind)
	}
}

func TestPlanPhaseKeepsForeignRules(t *testing.T) {
	existing := []map[string]any{
		{"ref": "milik-pemilik", "action": "block", "expression": "ip.src eq 1.1.1.1"},
		{"ref": "cb-https", "action": "redirect", "expression": "lama"},
	}
	specs := ruleTargets("creatorbe.com")
	plan := planPhase("http_request_redirect", existing, specs)
	if len(plan.Foreign) != 1 {
		t.Fatalf("aturan milik pemilik harus dipertahankan, dapat %d", len(plan.Foreign))
	}
	if len(plan.Managed) != 2 {
		t.Fatalf("fase redirect harus punya 2 aturan terkelola, dapat %d", len(plan.Managed))
	}
	merged := plan.merged()
	if len(merged) != 3 {
		t.Fatalf("gabungan harus memuat 3 aturan, dapat %d", len(merged))
	}
	for _, rule := range merged {
		ref, _ := rule["ref"].(string)
		if ref == "cb-https" {
			if rule["expression"] == "lama" {
				t.Fatal("aturan terkelola harus diganti dengan definisi baru")
			}
		}
	}
}

func TestRuleTargetsCoverAllPhases(t *testing.T) {
	phases := map[string]int{}
	for _, spec := range ruleTargets("creatorbe.com") {
		phases[spec.Phase]++
		if spec.Expression == "" {
			t.Fatalf("ekspresi kosong pada %s", spec.Ref)
		}
		if spec.Ref == "" {
			t.Fatalf("ref kosong pada fase %s", spec.Phase)
		}
	}
	for _, phase := range []string{
		"http_request_redirect",
		"http_request_cache_settings",
		"http_request_firewall_custom",
	} {
		if phases[phase] == 0 {
			t.Fatalf("fase %s tidak punya aturan", phase)
		}
	}
}

func TestMergedWithAlternativeSwapsParameters(t *testing.T) {
	specs := ruleTargets("creatorbe.com")
	plan := planPhase("http_request_firewall_custom", nil, specs)
	if plan.alternativeCount() != 2 {
		t.Fatalf("fase WAF punya 2 bentuk alternatif, dapat %d", plan.alternativeCount())
	}
	merged := plan.mergedWithAlternative(0)
	skipRules := 0
	for _, rule := range merged {
		ref, _ := rule["ref"].(string)
		if ref != "cb-terminal-skip" && ref != "cb-bot-skip" {
			continue
		}
		skipRules++
		parameters, ok := rule["action_parameters"].(map[string]any)
		if !ok {
			t.Fatalf("%s: action_parameters harus map", ref)
		}
		if _, has := parameters["phases"]; has {
			t.Fatalf("%s: bentuk alternatif pertama tidak boleh memuat phases", ref)
		}
		if _, has := parameters["products"]; !has {
			t.Fatalf("%s: bentuk alternatif pertama harus memuat products", ref)
		}
	}
	if skipRules != 2 {
		t.Fatalf("harus ada 2 aturan skip, dapat %d", skipRules)
	}
}

func TestCidrToRegex(t *testing.T) {
	cases := map[string]string{
		"173.245.48.0/20": `^173\.245\.(4[8-9]|5[0-9]|6[0-3])\.[0-9]{1,3}`,
		"104.16.0.0/13":   `^104\.(1[6-9]|2[0-3])\.[0-9]{1,3}\.[0-9]{1,3}`,
		"131.0.72.0/22":   `^131\.0\.(7[2-5])\.[0-9]{1,3}`,
		"103.21.244.0/22": `^103\.21\.(24[4-7])\.[0-9]{1,3}`,
	}
	for cidr, want := range cases {
		got, err := cidrToRegex(cidr)
		if err != nil {
			t.Fatalf("%s: %v", cidr, err)
		}
		if got != want {
			t.Fatalf("%s: dapat %q, harap %q", cidr, got, want)
		}
	}
}

func TestOriginLockBlockKeepsHostScope(t *testing.T) {
	block, err := originLockBlock("creatorbe.com", []string{"173.245.48.0/20", "103.21.244.0/22"})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(block, "RewriteCond %{HTTP_HOST} ^(www\\.)?creatorbe\\.com$ [NC]") {
		t.Fatalf("blok harus membatasi host apex dan www:\n%s", block)
	}
	if !contains(block, "RewriteRule ^ - [F,L]") {
		t.Fatalf("blok harus menolak request:\n%s", block)
	}
	if !contains(block, "!^173\\.245\\.") {
		t.Fatalf("blok harus memuat pola IP Cloudflare:\n%s", block)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
