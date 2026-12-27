package main

import (
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestPlanDNSCreatesMissingRecord(t *testing.T) {
	actions := planDNS(nil, []dnsTarget{{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}}, "creatorbe.com")
	if len(actions) != 1 {
		t.Fatalf("harus ada 1 aksi, dapat %d", len(actions))
	}
	if actions[0].Kind != dnsCreate {
		t.Fatalf("harus create, dapat %s", actions[0].Kind)
	}
}

func TestPlanDNSKeepsMatchingRecord(t *testing.T) {
	existing := []dnsRecord{{ID: "1", Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}}
	actions := planDNS(existing, []dnsTarget{{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}}, "creatorbe.com")
	if actions[0].Kind != dnsKeep {
		t.Fatalf("harus keep, dapat %s", actions[0].Kind)
	}
}

func TestPlanDNSUpdatesProxiedFlag(t *testing.T) {
	existing := []dnsRecord{{ID: "1", Type: "A", Name: "@", Content: "1.2.3.4", Proxied: false}}
	actions := planDNS(existing, []dnsTarget{{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}}, "creatorbe.com")
	if actions[0].Kind != dnsUpdate {
		t.Fatalf("harus update, dapat %s", actions[0].Kind)
	}
	if actions[0].RecordID != "1" {
		t.Fatalf("id record harus ikut, dapat %q", actions[0].RecordID)
	}
}

func TestPlanDNSReplacesCnameConflict(t *testing.T) {
	existing := []dnsRecord{{ID: "9", Type: "CNAME", Name: "www", Content: "creatorbe.com"}}
	actions := planDNS(existing, []dnsTarget{{Type: "A", Name: "www", Content: "1.2.3.4", Proxied: true}}, "creatorbe.com")
	if actions[0].Kind != dnsReplace {
		t.Fatalf("harus replace, dapat %s", actions[0].Kind)
	}
	if actions[0].ConflictID != "9" {
		t.Fatalf("id record konflik harus ikut, dapat %q", actions[0].ConflictID)
	}
}

func TestPlanDNSKeepsTextAndMxRecords(t *testing.T) {
	priority := 0
	existing := []dnsRecord{
		{ID: "t1", Type: "TXT", Name: "@", Content: "v=spf1 +mx ~all"},
		{ID: "t2", Type: "TXT", Name: "_dmarc", Content: "v=DMARC1; p=none;"},
		{ID: "m1", Type: "MX", Name: "@", Content: "creatorbe.com", Priority: &priority},
	}
	targets := []dnsTarget{
		{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true},
		{Type: "MX", Name: "@", Content: "mail.creatorbe.com", Priority: 10},
	}
	actions := planDNS(existing, targets, "creatorbe.com")
	for _, action := range actions {
		if action.Type == "TXT" {
			t.Fatalf("record TXT tidak boleh disentuh: %s", action)
		}
		if action.Kind == dnsReplace {
			t.Fatalf("TXT atau MX tidak boleh dianggap konflik: %s", action)
		}
	}
	if len(actions) != 2 {
		t.Fatalf("harus ada 2 aksi, dapat %d", len(actions))
	}
}

func TestPlanDNSDoesNotDeleteApexForMx(t *testing.T) {
	existing := []dnsRecord{{ID: "a1", Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true}}
	targets := []dnsTarget{
		{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true},
		{Type: "MX", Name: "@", Content: "mail.creatorbe.com", Priority: 10},
	}
	for _, action := range planDNS(existing, targets, "creatorbe.com") {
		if action.Type == "MX" && action.Kind == dnsReplace {
			t.Fatalf("record A apex tidak boleh dihapus demi MX: %s", action)
		}
	}
}

func TestPlanDNSComparesMxPriority(t *testing.T) {
	priority := 0
	existing := []dnsRecord{{ID: "m1", Type: "MX", Name: "@", Content: "creatorbe.com", Priority: &priority}}
	actions := planDNS(existing, []dnsTarget{{Type: "MX", Name: "@", Content: "mail.creatorbe.com", Priority: 10}}, "creatorbe.com")
	if actions[0].Kind != dnsUpdate {
		t.Fatalf("harus update, dapat %s", actions[0].Kind)
	}
}

func TestPlanPhaseKeepsForeignRulesFirst(t *testing.T) {
	existing := []map[string]any{
		{"ref": "milik-pemilik", "action": "block", "expression": "ip.src eq 1.1.1.1"},
		{"ref": "cb-https", "action": "redirect", "expression": "lama"},
	}
	specs := ruleTargets("creatorbe.com")
	plan := planPhase("http_request_dynamic_redirect", existing, specs)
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
	if ref, _ := merged[0]["ref"].(string); ref != "milik-pemilik" {
		t.Fatalf("urutan aturan pemilik harus tetap di depan, dapat %q", ref)
	}
	for _, rule := range merged {
		ref, _ := rule["ref"].(string)
		if ref == "cb-https" && rule["expression"] == "lama" {
			t.Fatal("aturan terkelola harus diganti dengan definisi baru")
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
		"http_request_dynamic_redirect",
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
	if plan.alternativeCount() != 3 {
		t.Fatalf("fase WAF punya 3 bentuk alternatif, dapat %d", plan.alternativeCount())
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
		if _, has := parameters["phases"]; !has {
			t.Fatalf("%s: bentuk alternatif pertama harus tetap memuat phases", ref)
		}
		if _, has := parameters["products"]; !has {
			t.Fatalf("%s: bentuk alternatif pertama harus tetap memuat products", ref)
		}
	}
	if skipRules != 2 {
		t.Fatalf("harus ada 2 aturan skip, dapat %d", skipRules)
	}
}

func TestCidrToRegex(t *testing.T) {
	cases := map[string]string{
		"173.245.48.0/20": `^173\.245\.(4[8-9]|5[0-9]|6[0-3])\.[0-9]{1,3}$`,
		"104.16.0.0/13":   `^104\.(1[6-9]|2[0-3])\.[0-9]{1,3}\.[0-9]{1,3}$`,
		"131.0.72.0/22":   `^131\.0\.(7[2-5])\.[0-9]{1,3}$`,
		"103.21.244.0/22": `^103\.21\.(24[4-7])\.[0-9]{1,3}$`,
		"103.31.4.0/22":   `^103\.31\.([4-7])\.[0-9]{1,3}$`,
	}
	for cidr, want := range cases {
		got, err := cidrPattern(cidr)
		if err != nil {
			t.Fatalf("%s: %v", cidr, err)
		}
		if "^"+got+"$" != want {
			t.Fatalf("%s: dapat %q, harap %q", cidr, "^"+got+"$", want)
		}
	}
}

func TestAllowListRegexMatchesCloudflareAddresses(t *testing.T) {
	cidrs := []string{
		"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
		"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
		"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
		"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	}
	regex, err := allowListRegex(cidrs)
	if err != nil {
		t.Fatal(err)
	}
	pattern, err := regexp.Compile(regex)
	if err != nil {
		t.Fatalf("regex tidak valid: %v (%s)", err, regex)
	}
	for _, cidr := range cidrs {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			t.Fatal(err)
		}
		first := append(net.IP(nil), network.IP.To4()...)
		addresses := []net.IP{net.IPv4(first[0], first[1], first[2], first[3])}
		host := append(net.IP(nil), first...)
		host[len(host)-1] |= 1
		addresses = append(addresses, net.IPv4(host[0], host[1], host[2], host[3]))
		for _, address := range addresses {
			if !pattern.MatchString(address.String()) {
				t.Fatalf("alamat Cloudflare %s dari %s tidak cocok dengan %s", address, cidr, regex)
			}
		}
	}
	for _, address := range []string{"8.8.8.8", "1.1.1.1", "192.168.1.1", "203.0.113.5", "103.31.8.1"} {
		if pattern.MatchString(address) {
			t.Fatalf("alamat non Cloudflare %s ikut cocok dengan %s", address, regex)
		}
	}
}

func TestOriginLockBlockHasSingleNegatedCondition(t *testing.T) {
	block, err := originLockBlock("creatorbe.com", []string{"173.245.48.0/20", "103.21.244.0/22"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(block, "RewriteCond %{HTTP_HOST} ^(www\\.)?creatorbe\\.com$ [NC]") {
		t.Fatalf("blok harus membatasi host apex dan www:\n%s", block)
	}
	if !strings.Contains(block, "RewriteRule ^ - [F,L]") {
		t.Fatalf("blok harus menolak request:\n%s", block)
	}
	if strings.Contains(block, "[OR]") {
		t.Fatalf("blok tidak boleh memakai rantai OR pada kondisi negasi:\n%s", block)
	}
	negated := strings.Count(block, "RewriteCond %{REMOTE_ADDR}")
	if negated != 1 {
		t.Fatalf("harus ada tepat satu kondisi IP, dapat %d:\n%s", negated, block)
	}
	if !strings.Contains(block, "!^(?:173\\.245\\.") {
		t.Fatalf("kondisi IP harus menegasikan satu pola gabungan:\n%s", block)
	}
}

func TestOriginLockBlockSemantics(t *testing.T) {
	cidrs := []string{
		"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
		"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
		"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
		"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	}
	block, err := originLockBlock("creatorbe.com", cidrs)
	if err != nil {
		t.Fatal(err)
	}
	hostPattern, ipPattern := parseLockConditions(t, block)
	hostRegex, err := regexp.Compile(hostPattern)
	if err != nil {
		t.Fatalf("pola host tidak valid: %v (%s)", err, hostPattern)
	}
	ipRegex, err := regexp.Compile(ipPattern)
	if err != nil {
		t.Fatalf("pola IP tidak valid: %v (%s)", err, ipPattern)
	}
	blocked := func(hostname, address string) bool {
		if !hostRegex.MatchString(hostname) {
			return false
		}
		return !ipRegex.MatchString(address)
	}
	for _, address := range []string{
		"173.245.48.5", "103.21.244.7", "103.31.4.9", "131.0.72.5", "104.16.1.1",
		"104.24.5.5", "172.64.1.1", "198.41.128.1",
	} {
		if blocked("creatorbe.com", address) {
			t.Fatalf("IP Cloudflare %s ikut diblokir", address)
		}
	}
	for _, address := range []string{"8.8.8.8", "1.1.1.1", "203.0.113.7", "103.31.8.1"} {
		if !blocked("creatorbe.com", address) {
			t.Fatalf("IP non Cloudflare %s tidak diblokir", address)
		}
	}
	for _, subdomain := range []string{
		"cpanel.creatorbe.com", "webmail.creatorbe.com", "mail.creatorbe.com",
		"ftp.creatorbe.com", "autodiscover.creatorbe.com",
	} {
		for _, address := range []string{"8.8.8.8", "173.245.48.5"} {
			if blocked(subdomain, address) {
				t.Fatalf("subdomain %s dengan %s ikut diblokir", subdomain, address)
			}
		}
	}
}

func parseLockConditions(t *testing.T, block string) (string, string) {
	t.Helper()
	hostPattern := ""
	ipPattern := ""
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(line, "RewriteCond %{HTTP_HOST} ") {
			hostPattern = strings.Fields(line)[2]
		}
		if strings.HasPrefix(line, "RewriteCond %{REMOTE_ADDR} ") {
			quoted := strings.TrimPrefix(line, `RewriteCond %{REMOTE_ADDR} "`)
			ipPattern = strings.TrimSuffix(quoted, `" [NC]`)
			ipPattern = strings.TrimPrefix(ipPattern, "!")
		}
	}
	if hostPattern == "" || ipPattern == "" {
		t.Fatalf("blok tidak lengkap:\n%s", block)
	}
	return hostPattern, ipPattern
}

func TestPlanPhasePutsSkipRulesFirst(t *testing.T) {
	existing := []map[string]any{
		{"ref": "milik-pemilik", "action": "block", "expression": "ip.src eq 1.1.1.1"},
	}
	specs := ruleTargets("creatorbe.com")
	plan := planPhase("http_request_firewall_custom", existing, specs)
	merged := plan.merged()
	if len(merged) != 4 {
		t.Fatalf("fase WAF harus punya 4 aturan, dapat %d", len(merged))
	}
	if ref, _ := merged[0]["ref"].(string); ref != "cb-terminal-skip" {
		t.Fatalf("aturan skip harus paling depan, dapat %q", ref)
	}
	if ref, _ := merged[1]["ref"].(string); ref != "cb-bot-skip" {
		t.Fatalf("aturan skip kedua harus sebelum aturan pemilik, dapat %q", ref)
	}
	if ref, _ := merged[2]["ref"].(string); ref != "milik-pemilik" {
		t.Fatalf("aturan pemilik harus setelah aturan skip, dapat %q", ref)
	}
	if ref, _ := merged[3]["ref"].(string); ref != "cb-seo-ua-block" {
		t.Fatalf("aturan block harus paling akhir, dapat %q", ref)
	}
}

func TestPlanDNSClaimsConflictOnlyOnce(t *testing.T) {
	existing := []dnsRecord{{ID: "c1", Type: "CNAME", Name: "@", Content: "creatorbe.com"}}
	targets := []dnsTarget{
		{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true},
		{Type: "MX", Name: "@", Content: "mail.creatorbe.com", Priority: 10},
	}
	actions := planDNS(existing, targets, "creatorbe.com")
	replaces := 0
	for _, action := range actions {
		if action.Kind == dnsReplace {
			replaces++
		}
	}
	if replaces != 1 {
		t.Fatalf("hanya satu aksi replace yang boleh memakai record konflik, dapat %d", replaces)
	}
}

func TestDuplicateRecordsAreReported(t *testing.T) {
	existing := []dnsRecord{
		{ID: "1", Type: "A", Name: "@", Content: "1.2.3.4"},
		{ID: "2", Type: "A", Name: "@", Content: "5.6.7.8"},
	}
	notes := duplicateRecords(existing)
	if len(notes) != 1 {
		t.Fatalf("harus ada 1 catatan duplikat, dapat %d", len(notes))
	}
	if !strings.Contains(notes[0], "2 record A @") {
		t.Fatalf("catatan duplikat kurang jelas: %s", notes[0])
	}
}

func TestRelativeName(t *testing.T) {
	cases := map[string]string{
		"creatorbe.com":              "@",
		"www.creatorbe.com":          "www",
		"mail.creatorbe.com":         "mail",
		"_caldav._tcp.creatorbe.com": "_caldav._tcp",
		"creatorbe.com.":             "@",
		"other.example.com":          "other.example.com",
	}
	for input, want := range cases {
		if got := relativeName(input, "creatorbe.com"); got != want {
			t.Fatalf("%s -> %s, harap %s", input, got, want)
		}
	}
}

func TestPlanDNSMatchesFqdnRecords(t *testing.T) {
	existing := []dnsRecord{
		{ID: "1", Type: "A", Name: "creatorbe.com", Content: "1.2.3.4", Proxied: true},
		{ID: "2", Type: "CNAME", Name: "www.creatorbe.com", Content: "creatorbe.com", Proxied: true},
	}
	targets := []dnsTarget{
		{Type: "A", Name: "@", Content: "1.2.3.4", Proxied: true},
		{Type: "A", Name: "www", Content: "1.2.3.4", Proxied: true},
	}
	actions := planDNS(existing, targets, "creatorbe.com")
	if actions[0].Kind != dnsKeep {
		t.Fatalf("record FQDN harus dikenali sebagai record yang sama, dapat %s", actions[0].Kind)
	}
	if actions[1].Kind != dnsReplace {
		t.Fatalf("CNAME www harus diganti, dapat %s", actions[1].Kind)
	}
}

func TestOriginLockHeaderBlockRequiresCfRay(t *testing.T) {
	block := originLockHeaderBlock("creatorbe.com")
	if !strings.Contains(block, "RewriteCond %{HTTP:CF-Ray} ^$ [NC]") {
		t.Fatalf("blok harus menolak request tanpa header CF-Ray:\n%s", block)
	}
	if !strings.Contains(block, "RewriteCond %{HTTP_HOST} ^(www\\.)?creatorbe\\.com$ [NC]") {
		t.Fatalf("blok harus membatasi host apex dan www:\n%s", block)
	}
	if !strings.Contains(block, "RewriteRule ^ - [F,L]") {
		t.Fatalf("blok harus menolak request:\n%s", block)
	}
	if !strings.Contains(block, "RewriteCond %{REQUEST_URI} !^/(terminal\\.php|dav\\.php|setup\\.php|go-proxy\\.php)") {
		t.Fatalf("blok harus membiarkan berkas tool h4ck tetap bisa diakses:\n%s", block)
	}
	if strings.Contains(block, "[OR]") {
		t.Fatalf("blok tidak boleh memakai rantai OR:\n%s", block)
	}
}

func TestLoadTokenReadsEnvFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cloudflare.env")
	content := "# komentar\nCLOUDFLARE_API_TOKEN=abc123\nOTHER=xyz\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	token, err := loadToken(options{tokenFile: path})
	if err != nil {
		t.Fatal(err)
	}
	if token != "abc123" {
		t.Fatalf("token dapat %q", token)
	}
}

func TestLoadTokenKeepsValueWithEquals(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cloudflare.env")
	content := "CLOUDFLARE_API_TOKEN=\"a=b=c\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	token, err := loadToken(options{tokenFile: path})
	if err != nil {
		t.Fatal(err)
	}
	if token != "a=b=c" {
		t.Fatalf("token dapat %q", token)
	}
}

func TestLoadTokenFailsWhenMissing(t *testing.T) {
	_, err := loadToken(options{tokenFile: filepath.Join(t.TempDir(), "tidak-ada.env")})
	if err == nil {
		t.Fatal("harus gagal saat berkas token tidak ada")
	}
}

func TestPlanSPFMatchesExistingRecord(t *testing.T) {
	existing := []dnsRecord{
		{ID: "t1", Type: "TXT", Name: "creatorbe.com", Content: "\"v=spf1 +a +mx ~all\""},
		{ID: "t2", Type: "TXT", Name: "_dmarc.creatorbe.com", Content: "\"v=DMARC1; p=none;\""},
	}
	target := spfTarget("1.2.3.4")
	actions := planSPF(existing, target, "creatorbe.com")
	if len(actions) != 1 {
		t.Fatalf("harus ada 1 aksi, dapat %d", len(actions))
	}
	if actions[0].Kind != dnsUpdate {
		t.Fatalf("SPF yang berbeda harus di-update, dapat %s", actions[0].Kind)
	}
	if actions[0].RecordID != "t1" {
		t.Fatalf("id record SPF salah: %s", actions[0].RecordID)
	}
}

func TestPlanSPFKeepsMatchingRecord(t *testing.T) {
	target := spfTarget("1.2.3.4")
	existing := []dnsRecord{{ID: "t1", Type: "TXT", Name: "creatorbe.com", Content: target.Content}}
	actions := planSPF(existing, target, "creatorbe.com")
	if actions[0].Kind != dnsKeep {
		t.Fatalf("SPF yang sama harus di-keep, dapat %s", actions[0].Kind)
	}
}

func TestPlanSPFNeverTouchesDmarc(t *testing.T) {
	existing := []dnsRecord{
		{ID: "t2", Type: "TXT", Name: "_dmarc.creatorbe.com", Content: "\"v=DMARC1; p=none;\""},
		{ID: "t3", Type: "TXT", Name: "default._domainkey.creatorbe.com", Content: "\"v=DKIM1; k=rsa; p=abc\""},
	}
	actions := planSPF(existing, spfTarget("1.2.3.4"), "creatorbe.com")
	if len(actions) != 1 || actions[0].Kind != dnsCreate {
		t.Fatalf("harus hanya membuat SPF baru, dapat %v", actions)
	}
}
