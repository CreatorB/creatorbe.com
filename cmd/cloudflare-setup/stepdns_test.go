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

func TestStepDNSRestoresDeletedRecordWhenCreateFails(t *testing.T) {
	created := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, `{"success":true,"result":[{"id":"cname1","type":"CNAME","name":"www","content":"creatorbe.com"}]}`)
		case http.MethodDelete:
			fmt.Fprint(w, `{"success":true,"result":{}}`)
		case http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			created = append(created, string(body))
			if strings.Contains(string(body), `"name":"www"`) && strings.Contains(string(body), `"type":"A"`) {
				fmt.Fprint(w, `{"success":false,"errors":[{"code":81044,"message":"record already exists"}]}`)
				return
			}
			fmt.Fprint(w, `{"success":true,"result":{"id":"baru"}}`)
		}
	}))
	defer server.Close()
	previous := apiBase
	apiBase = server.URL
	defer func() { apiBase = previous }()

	api := newClient("token-uji")
	report := stepDNS(context.Background(), api, "zone1", options{zone: "creatorbe.com", originIP: "1.2.3.4", apply: true})
	if report.OK {
		t.Fatal("langkah dns harus gagal karena pembuatan record ditolak")
	}
	restored := []string{}
	for _, body := range created {
		if strings.Contains(body, `"type":"CNAME"`) && strings.Contains(body, `"name":"www"`) {
			restored = append(restored, body)
		}
	}
	if len(restored) != 1 {
		t.Fatalf("record lama harus dipulihkan tepat satu kali, dapat %d", len(restored))
	}
	if !strings.Contains(restored[0], "creatorbe.com") {
		t.Fatalf("pemulihan tidak memuat isi record lama: %s", restored[0])
	}
	found := false
	for _, line := range report.Detail {
		if strings.Contains(line, "dipulihkan") {
			found = true
		}
	}
	if !found {
		t.Fatalf("pemulihan tidak dilaporkan: %v", report.Detail)
	}
}

func TestStepDNSKeepsTextRecords(t *testing.T) {
	deleted := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, `{"success":true,"result":[{"id":"txt1","type":"TXT","name":"@","content":"v=spf1 +mx ~all"}]}`)
		case http.MethodDelete:
			deleted = append(deleted, r.URL.Path)
			fmt.Fprint(w, `{"success":true,"result":{}}`)
		case http.MethodPost, http.MethodPut:
			fmt.Fprint(w, `{"success":true,"result":{"id":"baru"}}`)
		}
	}))
	defer server.Close()
	previous := apiBase
	apiBase = server.URL
	defer func() { apiBase = previous }()

	api := newClient("token-uji")
	report := stepDNS(context.Background(), api, "zone1", options{zone: "creatorbe.com", originIP: "1.2.3.4", apply: true})
	if !report.OK {
		t.Fatalf("langkah dns harus berhasil: %v", report.Errors)
	}
	for _, path := range deleted {
		if strings.Contains(path, "txt1") {
			t.Fatalf("record TXT tidak boleh dihapus: %s", path)
		}
	}
}
