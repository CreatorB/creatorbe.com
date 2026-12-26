package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type capturedRequest struct {
	Method string
	Path   string
	Query  string
	Body   string
}

func withTestServer(t *testing.T, handler func(capturedRequest) string) (*client, *[]capturedRequest) {
	t.Helper()
	requests := &[]capturedRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		captured := capturedRequest{
			Method: r.Method,
			Path:   r.URL.Path,
			Query:  r.URL.RawQuery,
			Body:   string(raw),
		}
		*requests = append(*requests, captured)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, handler(captured))
	}))
	previous := apiBase
	apiBase = server.URL
	t.Cleanup(func() {
		apiBase = previous
		server.Close()
	})
	return newClient("token-uji"), requests
}

func TestClientCreateDNSPayload(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":true,"result":{"id":"r1","type":"A","name":"@","content":"1.2.3.4"}}`
	})
	priority := 10
	record := dnsRecord{Type: "MX", Name: "@", Content: "mail.creatorbe.com", Priority: &priority, TTL: 1}
	if _, err := api.createDNS(context.Background(), "zone1", record); err != nil {
		t.Fatal(err)
	}
	captured := (*requests)[0]
	if captured.Method != http.MethodPost {
		t.Fatalf("metode dapat %s", captured.Method)
	}
	if captured.Path != "/zones/zone1/dns_records" {
		t.Fatalf("path dapat %s", captured.Path)
	}
	if !strings.Contains(captured.Body, `"content":"mail.creatorbe.com"`) {
		t.Fatalf("body tidak memuat content: %s", captured.Body)
	}
	if !strings.Contains(captured.Body, `"priority":10`) {
		t.Fatalf("body tidak memuat priority: %s", captured.Body)
	}
}

func TestClientSetZoneSettingPayload(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":true,"result":{"id":"ssl","value":"strict"}}`
	})
	if err := api.setZoneSetting(context.Background(), "zone1", "ssl", "strict"); err != nil {
		t.Fatal(err)
	}
	captured := (*requests)[0]
	if captured.Method != http.MethodPatch {
		t.Fatalf("metode dapat %s", captured.Method)
	}
	if captured.Path != "/zones/zone1/settings/ssl" {
		t.Fatalf("path dapat %s", captured.Path)
	}
	if !strings.Contains(captured.Body, `"value":"strict"`) {
		t.Fatalf("body dapat %s", captured.Body)
	}
}

func TestClientPutEntrypointPayload(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":true,"result":{"id":"rs1"}}`
	})
	rules := []map[string]any{
		{
			"ref":               "cb-www-apex",
			"description":       "Redirect www ke apex",
			"enabled":           true,
			"expression":        `http.host eq "www.creatorbe.com"`,
			"action":            "redirect",
			"action_parameters": map[string]any{"from_value": map[string]any{"status_code": 301}},
		},
	}
	if err := api.putEntrypoint(context.Background(), "zone1", "http_request_redirect", "nama", "root", rules, true); err != nil {
		t.Fatal(err)
	}
	captured := (*requests)[0]
	if captured.Method != http.MethodPut {
		t.Fatalf("metode dapat %s", captured.Method)
	}
	if captured.Path != "/zones/zone1/rulesets/phases/http_request_redirect/entrypoint" {
		t.Fatalf("path dapat %s", captured.Path)
	}
	for _, want := range []string{`"ref":"cb-www-apex"`, `"action":"redirect"`, `"name":"nama"`} {
		if !strings.Contains(captured.Body, want) {
			t.Fatalf("body tidak memuat %s: %s", want, captured.Body)
		}
	}
	if strings.Contains(captured.Body, `"kind"`) {
		t.Fatalf("body update tidak boleh memuat kind: %s", captured.Body)
	}
}

func TestClientPutEntrypointCreatesWhenMissing(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":true,"result":{"id":"rs1"}}`
	})
	if err := api.putEntrypoint(context.Background(), "zone1", "http_request_redirect", "nama", "root", nil, false); err != nil {
		t.Fatal(err)
	}
	all := *requests
	if len(all) != 1 {
		t.Fatalf("harus ada 1 permintaan, dapat %d", len(all))
	}
	if all[0].Method != http.MethodPost {
		t.Fatalf("ruleset yang belum ada harus dibuat dengan POST, dapat %s", all[0].Method)
	}
	if all[0].Path != "/zones/zone1/rulesets" {
		t.Fatalf("path permintaan dapat %s", all[0].Path)
	}
}

func TestClientPutEntrypointUpdatesWhenPresent(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":true,"result":{"id":"rs1"}}`
	})
	if err := api.putEntrypoint(context.Background(), "zone1", "http_request_redirect", "nama", "root", nil, true); err != nil {
		t.Fatal(err)
	}
	all := *requests
	if len(all) != 1 {
		t.Fatalf("harus ada 1 permintaan, dapat %d", len(all))
	}
	if all[0].Method != http.MethodPut {
		t.Fatalf("ruleset yang ada harus diperbarui dengan PUT, dapat %s", all[0].Method)
	}
	if all[0].Path != "/zones/zone1/rulesets/phases/http_request_redirect/entrypoint" {
		t.Fatalf("path permintaan dapat %s", all[0].Path)
	}
}

func TestClientPutEntrypointFallsBackToPostWhenMissing(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		if captured.Method == http.MethodPut {
			return `{"success":false,"errors":[{"code":1000,"message":"ruleset not found"}]}`
		}
		return `{"success":true,"result":{"id":"rs1"}}`
	})
	if err := api.putEntrypoint(context.Background(), "zone1", "http_request_redirect", "nama", "root", nil, true); err != nil {
		t.Fatal(err)
	}
	all := *requests
	if len(all) != 2 {
		t.Fatalf("harus ada 2 permintaan, dapat %d", len(all))
	}
	if all[1].Method != http.MethodPost {
		t.Fatalf("permintaan kedua harus POST, dapat %s", all[1].Method)
	}
	if all[1].Path != "/zones/zone1/rulesets" {
		t.Fatalf("path permintaan kedua dapat %s", all[1].Path)
	}
}

func TestClientListDNSPaginates(t *testing.T) {
	api, _ := withTestServer(t, func(captured capturedRequest) string {
		if captured.Query == "per_page=500&page=1" {
			records := make([]string, 0, 500)
			for index := 0; index < 500; index++ {
				records = append(records, fmt.Sprintf(`{"id":"r%d","type":"A","name":"a%d","content":"1.2.3.4"}`, index, index))
			}
			return `{"success":true,"result":[` + strings.Join(records, ",") + `]}`
		}
		return `{"success":true,"result":[{"id":"last","type":"A","name":"last","content":"1.2.3.4"}]}`
	})
	records, err := api.listDNS(context.Background(), "zone1")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 501 {
		t.Fatalf("harus ada 501 record, dapat %d", len(records))
	}
	if records[500].ID != "last" {
		t.Fatalf("record terakhir dapat %s", records[500].ID)
	}
}

func TestClientReportsApiError(t *testing.T) {
	api, _ := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":false,"errors":[{"code":81044,"message":"record sudah ada"}]}`
	})
	_, err := api.createDNS(context.Background(), "zone1", dnsRecord{Type: "A", Name: "@", Content: "1.2.3.4"})
	if err == nil {
		t.Fatal("harus melaporkan error API")
	}
	if !strings.Contains(err.Error(), "record sudah ada") {
		t.Fatalf("pesan error tidak memuat detail API: %v", err)
	}
}

func TestClientPutEntrypointFallsBackToPutWhenAlreadyExists(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		if captured.Method == http.MethodPost {
			return `{"success":false,"errors":[{"code":1003,"message":"This phase already has a root ruleset"}]}`
		}
		return `{"success":true,"result":{"id":"rs1"}}`
	})
	if err := api.putEntrypoint(context.Background(), "zone1", "http_request_redirect", "nama", "root", nil, false); err != nil {
		t.Fatal(err)
	}
	all := *requests
	if len(all) != 2 {
		t.Fatalf("harus ada 2 permintaan, dapat %d", len(all))
	}
	if all[1].Method != http.MethodPut {
		t.Fatalf("permintaan kedua harus PUT, dapat %s", all[1].Method)
	}
}

func TestClientEntrypointTreatsMissingRulesetAsAbsent(t *testing.T) {
	api, _ := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":false,"errors":[{"code":1003,"message":"Ruleset does not exist"}]}`
	})
	_, found, err := api.entrypoint(context.Background(), "zone1", "http_request_firewall_custom")
	if err != nil {
		t.Fatalf("ruleset yang belum ada tidak boleh dianggap error: %v", err)
	}
	if found {
		t.Fatal("ruleset yang belum ada harus terdeteksi belum ada")
	}
}

func TestErrorClassification(t *testing.T) {
	missing := &apiError{Status: 200, Errors: []map[string]any{
		{"code": float64(1003), "message": "Ruleset does not exist"},
	}}
	if !isMissing(missing) {
		t.Fatal("kode 1003 harus terdeteksi sebagai ruleset belum ada")
	}
	if isAlreadyExists(missing) {
		t.Fatal("kode 1003 bukan duplikat")
	}
	duplicate := &apiError{Status: 200, Errors: []map[string]any{
		{"code": float64(1003), "message": "This phase already has a root ruleset"},
	}}
	if !isAlreadyExists(duplicate) {
		t.Fatal("pesan duplikat harus terdeteksi")
	}
	invalid := &apiError{Status: 200, Errors: []map[string]any{
		{"code": float64(1004), "message": "Invalid expression"},
	}}
	if !isValidationError(invalid) {
		t.Fatal("kode 1004 harus terdeteksi sebagai kesalahan validasi")
	}
	if isMissing(invalid) {
		t.Fatal("kesalahan validasi bukan ruleset yang hilang")
	}
	notFound := &apiError{Status: 404, Errors: []map[string]any{}}
	if !isMissing(notFound) {
		t.Fatal("status 404 harus terdeteksi sebagai ruleset yang hilang")
	}
}

func TestClientNeverSendsTokenInBody(t *testing.T) {
	api, requests := withTestServer(t, func(captured capturedRequest) string {
		return `{"success":true,"result":{}}`
	})
	if err := api.setZoneSetting(context.Background(), "zone1", "ssl", "strict"); err != nil {
		t.Fatal(err)
	}
	captured := (*requests)[0]
	if strings.Contains(captured.Body, "token-uji") {
		t.Fatalf("token bocor ke body permintaan: %s", captured.Body)
	}
}
