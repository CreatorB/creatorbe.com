package main

import (
	"fmt"
	"sort"
	"strings"
)

type dnsActionKind string

const (
	dnsKeep    dnsActionKind = "keep"
	dnsCreate  dnsActionKind = "create"
	dnsUpdate  dnsActionKind = "update"
	dnsReplace dnsActionKind = "replace"
)

type dnsAction struct {
	Kind       dnsActionKind
	Type       string
	Name       string
	From       string
	To         dnsTarget
	Reason     string
	RecordID   string
	ConflictID string
}

func (a dnsAction) String() string {
	switch a.Kind {
	case dnsKeep:
		return fmt.Sprintf("keep %s %s -> %s", a.Type, a.Name, a.To.Content)
	case dnsCreate:
		return fmt.Sprintf("create %s %s -> %s (proxied=%t) [%s]", a.Type, a.Name, a.To.Content, a.To.Proxied, a.Reason)
	case dnsUpdate:
		return fmt.Sprintf("update %s %s: %s -> %s (proxied=%t)", a.Type, a.Name, a.From, a.To.Content, a.To.Proxied)
	case dnsReplace:
		return fmt.Sprintf("replace %s %s: %s -> %s [%s]", a.Name, a.From, a.To.Type, a.To.Content, a.Reason)
	}
	return string(a.Kind)
}

func sameRecord(existing dnsRecord, target dnsTarget) bool {
	if existing.Content != target.Content {
		return false
	}
	if existing.Proxied != target.Proxied {
		return false
	}
	if target.Type == "MX" {
		priority := 0
		if existing.Priority != nil {
			priority = *existing.Priority
		}
		return priority == target.Priority
	}
	return true
}

func blocksName(existingType, targetType string) bool {
	return existingType == "CNAME" && targetType != "CNAME"
}

func relativeName(name, zone string) string {
	trimmed := strings.TrimSuffix(name, ".")
	zone = strings.TrimSuffix(zone, ".")
	if trimmed == zone {
		return "@"
	}
	if strings.HasSuffix(trimmed, "."+zone) {
		return strings.TrimSuffix(trimmed, "."+zone)
	}
	return trimmed
}

func planDNS(existing []dnsRecord, targets []dnsTarget, zone string) []dnsAction {
	byName := map[string][]dnsRecord{}
	for _, record := range existing {
		relative := relativeName(record.Name, zone)
		byName[relative] = append(byName[relative], record)
	}
	claimed := map[string]bool{}
	actions := []dnsAction{}
	for _, target := range targets {
		candidates := byName[target.Name]
		match := dnsRecord{}
		found := false
		conflict := dnsRecord{}
		hasConflict := false
		for _, candidate := range candidates {
			if candidate.Type == target.Type {
				match = candidate
				found = true
				continue
			}
			if !hasConflict && blocksName(candidate.Type, target.Type) && !claimed[candidate.ID] {
				conflict = candidate
				hasConflict = true
			}
		}
		switch {
		case found && sameRecord(match, target):
			actions = append(actions, dnsAction{
				Kind: dnsKeep, Type: target.Type, Name: target.Name,
				From: match.Content, To: target, Reason: "sudah sesuai target",
				RecordID: match.ID,
			})
		case found:
			actions = append(actions, dnsAction{
				Kind: dnsUpdate, Type: target.Type, Name: target.Name,
				From: match.Content, To: target, Reason: "nilai berbeda dari target",
				RecordID: match.ID,
			})
		case hasConflict:
			claimed[conflict.ID] = true
			actions = append(actions, dnsAction{
				Kind: dnsReplace, Type: target.Type, Name: target.Name,
				From: fmt.Sprintf("%s %s", conflict.Type, conflict.Content),
				To:   target, Reason: "CNAME menghalangi record dengan tipe lain",
				ConflictID: conflict.ID,
			})
		default:
			actions = append(actions, dnsAction{
				Kind: dnsCreate, Type: target.Type, Name: target.Name,
				To: target, Reason: "record belum ada",
			})
		}
	}
	sort.SliceStable(actions, func(i, j int) bool {
		return actions[i].Name < actions[j].Name
	})
	return actions
}

func duplicateRecords(existing []dnsRecord) []string {
	counts := map[string]int{}
	for _, record := range existing {
		counts[record.Type+"|"+record.Name]++
	}
	notes := []string{}
	for key, count := range counts {
		if count > 1 {
			parts := strings.SplitN(key, "|", 2)
			notes = append(notes, fmt.Sprintf("%d record %s %s; hanya record pertama yang ikut diperbarui", count, parts[0], parts[1]))
		}
	}
	sort.Strings(notes)
	return notes
}

func planSPF(existing []dnsRecord, target dnsTarget, zone string) []dnsAction {
	actions := []dnsAction{}
	match := dnsRecord{}
	found := false
	for _, record := range existing {
		if record.Type != "TXT" || relativeName(record.Name, zone) != target.Name {
			continue
		}
		if !strings.Contains(strings.ToLower(record.Content), "v=spf1") {
			continue
		}
		match = record
		found = true
		break
	}
	switch {
	case found && match.Content == target.Content:
		actions = append(actions, dnsAction{
			Kind: dnsKeep, Type: "TXT", Name: target.Name,
			From: match.Content, To: target, Reason: "SPF sudah sesuai", RecordID: match.ID,
		})
	case found:
		actions = append(actions, dnsAction{
			Kind: dnsUpdate, Type: "TXT", Name: target.Name,
			From: match.Content, To: target, Reason: "isi SPF berbeda", RecordID: match.ID,
		})
	default:
		actions = append(actions, dnsAction{
			Kind: dnsCreate, Type: "TXT", Name: target.Name,
			To: target, Reason: "record SPF belum ada",
		})
	}
	return actions
}

type phasePlan struct {
	Phase       string
	Foreign     []map[string]any
	Managed     []map[string]any
	ManagedSkip []map[string]any
	Specs       []ruleSpec
}

func planPhase(phase string, existing []map[string]any, specs []ruleSpec) phasePlan {
	plan := phasePlan{Phase: phase}
	for _, rule := range existing {
		ref, _ := rule["ref"].(string)
		if isManagedRef(ref) {
			continue
		}
		plan.Foreign = append(plan.Foreign, rule)
	}
	for _, spec := range specs {
		if spec.Phase != phase {
			continue
		}
		plan.Specs = append(plan.Specs, spec)
		if spec.Action == "skip" {
			plan.ManagedSkip = append(plan.ManagedSkip, ruleMap(spec, spec.ActionParameters))
			continue
		}
		plan.Managed = append(plan.Managed, ruleMap(spec, spec.ActionParameters))
	}
	return plan
}

func ruleMap(spec ruleSpec, parameters map[string]any) map[string]any {
	return map[string]any{
		"ref":               spec.Ref,
		"description":       spec.Description,
		"enabled":           true,
		"expression":        spec.Expression,
		"action":            spec.Action,
		"action_parameters": parameters,
	}
}

func (p phasePlan) merged() []map[string]any {
	merged := make([]map[string]any, 0, len(p.Foreign)+len(p.Managed)+len(p.ManagedSkip))
	merged = append(merged, p.ManagedSkip...)
	merged = append(merged, p.Foreign...)
	merged = append(merged, p.Managed...)
	return merged
}

func (p phasePlan) mergedWithAlternative(index int) []map[string]any {
	managed := make([]map[string]any, 0, len(p.Specs))
	skip := make([]map[string]any, 0, len(p.Specs))
	for _, spec := range p.Specs {
		parameters := spec.ActionParameters
		if index < len(spec.Alternatives) {
			parameters = spec.Alternatives[index]
		}
		if spec.Action == "skip" {
			skip = append(skip, ruleMap(spec, parameters))
			continue
		}
		managed = append(managed, ruleMap(spec, parameters))
	}
	merged := make([]map[string]any, 0, len(p.Foreign)+len(managed)+len(skip))
	merged = append(merged, skip...)
	merged = append(merged, p.Foreign...)
	merged = append(merged, managed...)
	return merged
}

func (p phasePlan) alternativeCount() int {
	count := 0
	for _, spec := range p.Specs {
		if len(spec.Alternatives) > count {
			count = len(spec.Alternatives)
		}
	}
	return count
}
