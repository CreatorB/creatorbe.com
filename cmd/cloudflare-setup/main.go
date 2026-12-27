package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type options struct {
	token            string
	tokenFile        string
	zone             string
	originIP         string
	steps            string
	apply            bool
	report           string
	skipBot          bool
	originLockIPList bool
}

type stepReport struct {
	Step   string        `json:"step"`
	OK     bool          `json:"ok"`
	Fatal  bool          `json:"fatal"`
	Detail []string      `json:"detail,omitempty"`
	Errors []string      `json:"errors,omitempty"`
	Checks []checkResult `json:"checks,omitempty"`
}

func main() {
	opts := parseOptions()
	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "gagal: "+err.Error())
		os.Exit(1)
	}
}

func parseOptions() options {
	defaultTokenFile := filepath.Join("..", "..", "work", "secrets", "cloudflare.env")
	opts := options{}
	flag.StringVar(&opts.token, "token", "", "API token Cloudflare; default dari env CLOUDFLARE_API_TOKEN atau berkas token (flag ini menyimpan token di riwayat shell)")
	flag.StringVar(&opts.tokenFile, "token-file", defaultTokenFile, "berkas .env yang memuat CLOUDFLARE_API_TOKEN")
	flag.StringVar(&opts.zone, "zone", "creatorbe.com", "nama zone yang dikelola")
	flag.StringVar(&opts.originIP, "origin-ip", "103.178.146.156", "IP hosting cPanel sebagai target record A")
	flag.StringVar(&opts.steps, "steps", "dns,ssl,rules,bot,mail,verify", "langkah yang dijalankan, dipisah koma")
	flag.BoolVar(&opts.apply, "apply", false, "jalankan perubahan; tanpa flag ini hanya menampilkan rencana")
	flag.StringVar(&opts.report, "report", "", "tulis laporan JSON ke berkas ini")
	flag.BoolVar(&opts.skipBot, "skip-bot", false, "lewati pengaturan bot fight mode")
	flag.BoolVar(&opts.originLockIPList, "origin-lock-ip-list", false, "cetak blok kunci origin berbasis daftar IP Cloudflare, bukan header CF-Ray")
	flag.Parse()
	return opts
}

func loadToken(opts options) (string, error) {
	if opts.token != "" {
		return strings.TrimSpace(opts.token), nil
	}
	if env := strings.TrimSpace(os.Getenv("CLOUDFLARE_API_TOKEN")); env != "" {
		return env, nil
	}
	candidates := []string{opts.tokenFile}
	if !filepath.IsAbs(opts.tokenFile) {
		candidates = append(candidates,
			filepath.Join("work", "secrets", "cloudflare.env"),
			filepath.Join("..", "..", "work", "secrets", "cloudflare.env"),
		)
	}
	for _, candidate := range candidates {
		raw, err := os.ReadFile(candidate)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			key, value, found := strings.Cut(trimmed, "=")
			if !found || strings.TrimSpace(key) != "CLOUDFLARE_API_TOKEN" {
				continue
			}
			value = strings.TrimSpace(value)
			value = strings.Trim(value, `"'`)
			if value != "" {
				return value, nil
			}
		}
	}
	return "", errors.New("token API Cloudflare tidak ditemukan; isi CLOUDFLARE_API_TOKEN di work/secrets/cloudflare.env atau pakai --token")
}

func selectedSteps(steps string) []string {
	out := []string{}
	for _, step := range strings.Split(steps, ",") {
		trimmed := strings.ToLower(strings.TrimSpace(step))
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func hasStep(steps []string, name string) bool {
	for _, step := range steps {
		if step == name {
			return true
		}
	}
	return false
}

func run(opts options) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	steps := selectedSteps(opts.steps)
	if len(steps) == 0 {
		return errors.New("tidak ada langkah yang dipilih")
	}

	if hasStep(steps, "origin-lock") {
		v4, v6, err := fetchCloudflareIPs(ctx)
		if err != nil {
			return fmt.Errorf("gagal mengambil daftar IP Cloudflare: %w", err)
		}
		fmt.Println("PERINGATAN: jangan menempel blok daftar IP tanpa mengukur REMOTE_ADDR di origin.")
		fmt.Println("Pada hosting cPanel yang memakai proxy depan, REMOTE_ADDR selalu berisi IP proxy,")
		fmt.Println("bukan IP peer. Blokir berbasis daftar IP Cloudflare akan menolak semua traffic.")
		fmt.Println("Ukur dulu dengan file PHP sementara: REMOTE_ADDR, HTTP_CF_CONNECTING_IP, HTTP_X_FORWARDED_FOR.")
		fmt.Println()
		if opts.originLockIPList {
			block, err := originLockBlock(opts.zone, v4)
			if err != nil {
				return err
			}
			fmt.Println(block)
			fmt.Printf("# IPv6 Cloudflare (%d blok) tidak dipasang di .htaccess; origin memakai A record IPv4.\n", len(v6))
			return nil
		}
		fmt.Println(originLockHeaderBlock(opts.zone))
		fmt.Println("# Pakai --origin-lock-ip-list hanya bila REMOTE_ADDR di origin sudah terbukti")
		fmt.Println("# sama dengan IP peer dan berada di salah satu blok IP Cloudflare di atas.")
		return nil
	}

	needsAPI := false
	for _, step := range steps {
		switch step {
		case "dns", "ssl", "rules", "bot", "mail":
			needsAPI = true
		}
	}

	api := (*client)(nil)
	zone := zoneInfo{Name: opts.zone}
	if needsAPI {
		token, err := loadToken(opts)
		if err != nil {
			return err
		}
		api = newClient(token)
		if err := api.verifyToken(ctx); err != nil {
			fmt.Println("peringatan: endpoint verifikasi token tidak bisa diakses: " + err.Error())
		}
		found, err := api.findZone(ctx, opts.zone)
		if err != nil {
			return fmt.Errorf("zona %s tidak dapat diakses dengan token ini: %w", opts.zone, err)
		}
		zone = found
		fmt.Printf("zone %s (id %s) status %s\n", zone.Name, zone.ID, zone.Status)
		if len(zone.Nameservers) > 0 {
			fmt.Println("nameserver Cloudflare: " + strings.Join(zone.Nameservers, ", "))
		}
	}

	mode := "RENCANA"
	if opts.apply {
		mode = "Terapkan"
	}
	fmt.Printf("mode: %s\n\n", mode)

	reports := []stepReport{}
	for _, step := range steps {
		var report stepReport
		switch step {
		case "dns":
			report = stepDNS(ctx, api, zone.ID, opts)
		case "ssl":
			report = stepSettings(ctx, api, zone.ID, opts)
		case "rules":
			report = stepRules(ctx, api, zone.ID, opts)
		case "bot":
			report = stepBot(ctx, api, zone.ID, opts)
		case "mail":
			report = stepMail(ctx, api, zone.ID, opts)
		case "verify":
			report = stepVerify(ctx, zone.Name)
		default:
			return fmt.Errorf("langkah tidak dikenal: %s", step)
		}
		printReport(report)
		reports = append(reports, report)
	}

	failed := 0
	for _, report := range reports {
		if !report.OK && report.Fatal {
			failed++
		}
	}

	if opts.report != "" {
		payload, err := json.MarshalIndent(reports, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(opts.report, payload, 0o644); err != nil {
			return err
		}
		fmt.Printf("\nlaporan ditulis ke %s\n", opts.report)
	}

	if failed > 0 {
		return fmt.Errorf("%d langkah belum tuntas", failed)
	}
	return nil
}

func printReport(report stepReport) {
	status := "selesai"
	if !report.OK {
		status = "perlu perhatian"
	}
	fmt.Printf("== %s (%s)\n", report.Step, status)
	for _, line := range report.Detail {
		fmt.Println("  " + line)
	}
	for _, message := range report.Errors {
		fmt.Println("  ! " + message)
	}
	fmt.Println()
}

func buildRecord(target dnsTarget) dnsRecord {
	priority := target.Priority
	record := dnsRecord{
		Type: target.Type, Name: target.Name, Content: target.Content,
		Proxied: target.Proxied, TTL: 1, Priority: &priority, Data: target.Data,
	}
	if target.Type != "MX" {
		record.Priority = nil
	}
	return record
}

func findRecord(records []dnsRecord, id string) *dnsRecord {
	for index := range records {
		if records[index].ID == id {
			found := records[index]
			found.ID = ""
			return &found
		}
	}
	return nil
}

func stepDNS(ctx context.Context, api *client, zoneID string, opts options) stepReport {
	report := stepReport{Step: "dns", Fatal: true}
	existing, err := api.listDNS(ctx, zoneID)
	if err != nil {
		report.Errors = append(report.Errors, err.Error())
		return report
	}
	targets := dnsTargets(opts.zone, opts.originIP)
	actions := planDNS(existing, targets, opts.zone)
	for _, note := range duplicateRecords(existing) {
		report.Detail = append(report.Detail, "perhatian: "+note)
	}
	for _, action := range actions {
		line := action.String()
		switch action.Kind {
		case dnsKeep:
			report.Detail = append(report.Detail, line)
			continue
		case dnsCreate:
			if !opts.apply {
				report.Detail = append(report.Detail, line)
				continue
			}
			if _, err := api.createDNS(ctx, zoneID, buildRecord(action.To)); err != nil {
				report.Errors = append(report.Errors, err.Error())
				continue
			}
			report.Detail = append(report.Detail, line)
		case dnsUpdate:
			if !opts.apply {
				report.Detail = append(report.Detail, line)
				continue
			}
			if err := api.updateDNS(ctx, zoneID, action.RecordID, buildRecord(action.To)); err != nil {
				report.Errors = append(report.Errors, err.Error())
				continue
			}
			report.Detail = append(report.Detail, line)
		case dnsReplace:
			if !opts.apply {
				report.Detail = append(report.Detail, line)
				continue
			}
			removed := findRecord(existing, action.ConflictID)
			if err := api.deleteDNS(ctx, zoneID, action.ConflictID); err != nil {
				report.Errors = append(report.Errors, err.Error())
				continue
			}
			if _, err := api.createDNS(ctx, zoneID, buildRecord(action.To)); err != nil {
				report.Errors = append(report.Errors, "gagal membuat record baru: "+err.Error())
				if removed != nil {
					if _, restoreErr := api.createDNS(ctx, zoneID, *removed); restoreErr != nil {
						report.Errors = append(report.Errors, "gagal memulihkan record lama: "+restoreErr.Error())
					} else {
						report.Detail = append(report.Detail,
							"record lama dipulihkan: "+removed.Type+" "+removed.Name+" "+removed.Content)
					}
				}
				continue
			}
			report.Detail = append(report.Detail, line)
		}
	}
	report.OK = len(report.Errors) == 0
	return report
}

func stepSettings(ctx context.Context, api *client, zoneID string, opts options) stepReport {
	report := stepReport{Step: "ssl", Fatal: true}
	for _, setting := range zoneSettingTargets() {
		line := fmt.Sprintf("%s = %s", setting.ID, setting.Value)
		if !opts.apply {
			report.Detail = append(report.Detail, line)
			continue
		}
		if err := api.setZoneSetting(ctx, zoneID, setting.ID, setting.Value); err != nil {
			report.Errors = append(report.Errors, setting.ID+": "+err.Error())
			continue
		}
		report.Detail = append(report.Detail, line)
	}
	report.OK = len(report.Errors) == 0
	return report
}

func stepRules(ctx context.Context, api *client, zoneID string, opts options) stepReport {
	report := stepReport{Step: "rules", Fatal: true}
	specs := ruleTargets(opts.zone)
	phases := []string{}
	seen := map[string]bool{}
	for _, spec := range specs {
		if !seen[spec.Phase] {
			seen[spec.Phase] = true
			phases = append(phases, spec.Phase)
		}
	}
	for _, phase := range phases {
		existing, found, err := api.entrypoint(ctx, zoneID, phase)
		if err != nil {
			report.Errors = append(report.Errors, phase+": "+err.Error())
			continue
		}
		plan := planPhase(phase, existing.Rules, specs)
		name := existing.Name
		if name == "" {
			name = "creatorbe " + phase
		}
		if len(plan.Foreign) > 0 {
			report.Detail = append(report.Detail,
				fmt.Sprintf("%s: %d aturan lain dipertahankan dan urutannya tidak diubah", phase, len(plan.Foreign)))
		}
		for _, rule := range append(append([]map[string]any{}, plan.ManagedSkip...), plan.Managed...) {
			ref, _ := rule["ref"].(string)
			report.Detail = append(report.Detail, fmt.Sprintf("%s: %s (%s)", phase, ref, rule["action"]))
		}
		if !opts.apply {
			continue
		}
		firstErr := api.putEntrypoint(ctx, zoneID, phase, name, existing.kind(), plan.merged(), found)
		if firstErr != nil {
			applied := false
			if isValidationError(firstErr) {
				for index := 0; index < plan.alternativeCount(); index++ {
					retry := api.putEntrypoint(ctx, zoneID, phase, name, existing.kind(), plan.mergedWithAlternative(index), found)
					if retry == nil {
						firstErr = nil
						applied = true
						report.Detail = append(report.Detail,
							fmt.Sprintf("%s: memakai bentuk action_parameters alternatif %d", phase, index+1))
						break
					}
				}
			}
			if !applied {
				report.Errors = append(report.Errors, phase+": "+firstErr.Error())
				continue
			}
		}
		if !found {
			report.Detail = append(report.Detail, phase+": ruleset dibuat")
		} else {
			report.Detail = append(report.Detail, phase+": ruleset diperbarui")
		}
	}
	report.OK = len(report.Errors) == 0
	return report
}

func stepBot(ctx context.Context, api *client, zoneID string, opts options) stepReport {
	report := stepReport{Step: "bot"}
	if opts.skipBot {
		report.Detail = append(report.Detail, "dilewati karena --skip-bot")
		report.OK = true
		return report
	}
	if !opts.apply {
		report.Detail = append(report.Detail, "fight_mode = false")
		report.OK = true
		return report
	}
	if err := api.setBotFightMode(ctx, zoneID, false); err != nil {
		report.Errors = append(report.Errors, "fight_mode tidak bisa diubah lewat API: "+err.Error())
		report.Detail = append(report.Detail, "ubah manual di dashboard: Security -> Bots")
		return report
	}
	report.Detail = append(report.Detail, "fight_mode = false")
	report.OK = true
	return report
}

func stepMail(ctx context.Context, api *client, zoneID string, opts options) stepReport {
	report := stepReport{Step: "mail", Fatal: true}
	existing, err := api.listDNS(ctx, zoneID)
	if err != nil {
		report.Errors = append(report.Errors, err.Error())
		return report
	}
	target := spfTarget(opts.originIP)
	for _, action := range planSPF(existing, target, opts.zone) {
		line := action.String()
		if action.Kind == dnsKeep {
			report.Detail = append(report.Detail, line)
			continue
		}
		if !opts.apply {
			report.Detail = append(report.Detail, line)
			continue
		}
		record := dnsRecord{
			Type: target.Type, Name: target.Name, Content: target.Content,
			TTL: 1, Proxied: false,
		}
		if action.Kind == dnsUpdate {
			if err := api.updateDNS(ctx, zoneID, action.RecordID, record); err != nil {
				report.Errors = append(report.Errors, err.Error())
				continue
			}
		} else {
			if _, err := api.createDNS(ctx, zoneID, record); err != nil {
				report.Errors = append(report.Errors, err.Error())
				continue
			}
		}
		report.Detail = append(report.Detail, line)
	}
	report.Detail = append(report.Detail, "record TXT lain (DMARC, DKIM, _acme-challenge) tidak disentuh")
	report.OK = len(report.Errors) == 0
	return report
}

func stepVerify(ctx context.Context, zone string) stepReport {
	report := stepReport{Step: "verify", Fatal: true}
	for _, check := range verifySite(ctx, zone) {
		status := "gagal"
		if check.OK {
			status = "ok"
		}
		report.Detail = append(report.Detail,
			fmt.Sprintf("%-26s %-5s %s (harap: %s)", check.Name, status, check.Actual, check.Expected))
		report.Checks = append(report.Checks, check)
	}
	report.OK = true
	for _, check := range report.Checks {
		if !check.OK {
			report.OK = false
		}
	}
	return report
}
