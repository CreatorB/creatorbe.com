package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var apiBase = "https://api.cloudflare.com/client/v4"

type apiError struct {
	Status int
	Errors []map[string]any
}

func (e *apiError) Error() string {
	parts := make([]string, 0, len(e.Errors))
	for _, item := range e.Errors {
		code, _ := item["code"].(float64)
		message, _ := item["message"].(string)
		parts = append(parts, fmt.Sprintf("%v %s", int(code), message))
	}
	if len(parts) == 0 {
		return fmt.Sprintf("cloudflare api status %d", e.Status)
	}
	return fmt.Sprintf("cloudflare api status %d: %s", e.Status, strings.Join(parts, " | "))
}

type client struct {
	token string
	http  *http.Client
}

func newClient(token string) *client {
	return &client{
		token: token,
		http: &http.Client{
			Timeout:   30 * time.Second,
			Transport: &http.Transport{},
		},
	}
}

func (c *client) do(ctx context.Context, method, path string, body any) (json.RawMessage, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, apiBase+path, reader)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	var envelope struct {
		Success bool             `json:"success"`
		Errors  []map[string]any `json:"errors"`
		Result  json.RawMessage  `json:"result"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("cloudflare api status %d: body bukan JSON", response.StatusCode)
	}
	if !envelope.Success {
		return nil, &apiError{Status: response.StatusCode, Errors: envelope.Errors}
	}
	return envelope.Result, nil
}

func (c *client) verifyToken(ctx context.Context) error {
	_, err := c.do(ctx, http.MethodGet, "/user/tokens/verify", nil)
	return err
}

type nameServerList []string

func (l *nameServerList) UnmarshalJSON(data []byte) error {
	var objects []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &objects); err == nil {
		names := make([]string, 0, len(objects))
		for _, object := range objects {
			names = append(names, object.Name)
		}
		*l = names
		return nil
	}
	var plain []string
	if err := json.Unmarshal(data, &plain); err != nil {
		return err
	}
	*l = plain
	return nil
}

type zoneInfo struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	Nameservers nameServerList `json:"name_servers"`
}

func (c *client) findZone(ctx context.Context, name string) (zoneInfo, error) {
	path := "/zones?name=" + url.QueryEscape(name) + "&per_page=50"
	raw, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return zoneInfo{}, err
	}
	var zones []zoneInfo
	if err := json.Unmarshal(raw, &zones); err != nil {
		return zoneInfo{}, err
	}
	for _, zone := range zones {
		if zone.Name == name {
			return zone, nil
		}
	}
	return zoneInfo{}, fmt.Errorf("zone %s tidak ditemukan di akun ini", name)
}

type dnsRecord struct {
	ID       string         `json:"id,omitempty"`
	Type     string         `json:"type"`
	Name     string         `json:"name"`
	Content  string         `json:"content"`
	Proxied  bool           `json:"proxied"`
	Priority *int           `json:"priority,omitempty"`
	TTL      int            `json:"ttl,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
}

func (c *client) listDNS(ctx context.Context, zoneID string) ([]dnsRecord, error) {
	records := []dnsRecord{}
	for page := 1; ; page++ {
		path := fmt.Sprintf("/zones/%s/dns_records?per_page=500&page=%d", zoneID, page)
		raw, err := c.do(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, err
		}
		var batch []dnsRecord
		if err := json.Unmarshal(raw, &batch); err != nil {
			return nil, err
		}
		records = append(records, batch...)
		if len(batch) < 500 {
			return records, nil
		}
	}
}

func (c *client) createDNS(ctx context.Context, zoneID string, record dnsRecord) (dnsRecord, error) {
	raw, err := c.do(ctx, http.MethodPost, "/zones/"+zoneID+"/dns_records", record)
	if err != nil {
		return dnsRecord{}, err
	}
	var created dnsRecord
	if err := json.Unmarshal(raw, &created); err != nil {
		return dnsRecord{}, err
	}
	return created, nil
}

func (c *client) updateDNS(ctx context.Context, zoneID, recordID string, record dnsRecord) error {
	_, err := c.do(ctx, http.MethodPut, "/zones/"+zoneID+"/dns_records/"+recordID, record)
	return err
}

func (c *client) deleteDNS(ctx context.Context, zoneID, recordID string) error {
	_, err := c.do(ctx, http.MethodDelete, "/zones/"+zoneID+"/dns_records/"+recordID, nil)
	return err
}

func (c *client) setZoneSetting(ctx context.Context, zoneID, id, value string) error {
	_, err := c.do(ctx, http.MethodPatch, "/zones/"+zoneID+"/settings/"+id, map[string]any{"value": value})
	return err
}

type ruleset struct {
	ID    string           `json:"id,omitempty"`
	Name  string           `json:"name"`
	Kind  string           `json:"kind"`
	Phase string           `json:"phase"`
	Rules []map[string]any `json:"rules"`
}

func (r ruleset) kind() string {
	if r.Kind == "" {
		return "zone"
	}
	return r.Kind
}

func (c *client) entrypoint(ctx context.Context, zoneID, phase string) (ruleset, bool, error) {
	raw, err := c.do(ctx, http.MethodGet, "/zones/"+zoneID+"/rulesets/phases/"+phase+"/entrypoint", nil)
	if err != nil {
		if isMissing(err) {
			return ruleset{}, false, nil
		}
		return ruleset{}, false, err
	}
	var set ruleset
	if err := json.Unmarshal(raw, &set); err != nil {
		return ruleset{}, false, err
	}
	return set, true, nil
}

func (c *client) putEntrypoint(ctx context.Context, zoneID, phase, name, kind string, rules []map[string]any, exists bool) error {
	createBody := map[string]any{
		"name":  name,
		"kind":  kind,
		"phase": phase,
		"rules": rules,
	}
	updateBody := map[string]any{
		"name":  name,
		"rules": rules,
	}
	entrypointPath := "/zones/" + zoneID + "/rulesets/phases/" + phase + "/entrypoint"
	if exists {
		_, err := c.do(ctx, http.MethodPut, entrypointPath, updateBody)
		if err == nil {
			return nil
		}
		if !isMissing(err) {
			return err
		}
		_, err = c.do(ctx, http.MethodPost, "/zones/"+zoneID+"/rulesets", createBody)
		return err
	}
	_, err := c.do(ctx, http.MethodPost, "/zones/"+zoneID+"/rulesets", createBody)
	if err == nil {
		return nil
	}
	if !isAlreadyExists(err) {
		return err
	}
	_, err = c.do(ctx, http.MethodPut, entrypointPath, updateBody)
	return err
}

func errorMessage(err error) string {
	var apiErr *apiError
	if !errors.As(err, &apiErr) {
		return err.Error()
	}
	messages := make([]string, 0, len(apiErr.Errors))
	for _, item := range apiErr.Errors {
		message, _ := item["message"].(string)
		messages = append(messages, message)
	}
	return strings.Join(messages, " ")
}

func errorCodes(err error) []int {
	var apiErr *apiError
	if !errors.As(err, &apiErr) {
		return nil
	}
	codes := make([]int, 0, len(apiErr.Errors))
	for _, item := range apiErr.Errors {
		if code, ok := item["code"].(float64); ok {
			codes = append(codes, int(code))
		}
	}
	return codes
}

func isMissing(err error) bool {
	var apiErr *apiError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
		return true
	}
	for _, code := range errorCodes(err) {
		if code == 1003 || code == 10003 {
			return true
		}
	}
	message := strings.ToLower(errorMessage(err))
	return strings.Contains(message, "not found") ||
		strings.Contains(message, "does not exist") ||
		strings.Contains(message, "no ruleset")
}

func isAlreadyExists(err error) bool {
	message := strings.ToLower(errorMessage(err))
	return strings.Contains(message, "already exists") ||
		strings.Contains(message, "already has") ||
		strings.Contains(message, "duplicate")
}

func (c *client) setBotFightMode(ctx context.Context, zoneID string, enabled bool) error {
	_, err := c.do(ctx, http.MethodPut, "/zones/"+zoneID+"/bot_management", map[string]any{"fight_mode": enabled})
	return err
}

func isValidationError(err error) bool {
	var apiErr *apiError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusBadRequest {
		return true
	}
	for _, code := range errorCodes(err) {
		if code == 1004 {
			return true
		}
	}
	message := strings.ToLower(errorMessage(err))
	return strings.Contains(message, "invalid")
}
