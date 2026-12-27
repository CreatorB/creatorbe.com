package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
)

func fetchCloudflareIPs(ctx context.Context) ([]string, []string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBase+"/ips", nil)
	if err != nil {
		return nil, nil, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, nil, err
	}
	var envelope struct {
		Success bool `json:"success"`
		Result  struct {
			IPv4 []string `json:"ipv4_cidrs"`
			IPv6 []string `json:"ipv6_cidrs"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, nil, fmt.Errorf("respons daftar IP bukan JSON: %w", err)
	}
	if !envelope.Success || len(envelope.Result.IPv4) == 0 {
		return nil, nil, errors.New("cloudflare tidak mengembalikan daftar IP")
	}
	return envelope.Result.IPv4, envelope.Result.IPv6, nil
}

func octetRangePattern(low, high int) string {
	patterns := []string{}
	for decade := low / 10; decade <= high/10; decade++ {
		start := low
		if decade*10 > start {
			start = decade * 10
		}
		end := high
		if decade*10+9 < end {
			end = decade*10 + 9
		}
		prefix := ""
		if decade > 0 {
			prefix = strconv.Itoa(decade)
		}
		switch {
		case start == decade*10 && end == decade*10+9:
			if prefix == "" {
				patterns = append(patterns, "[0-9]")
			} else {
				patterns = append(patterns, prefix+"[0-9]")
			}
		case start%10 == end%10:
			if prefix == "" {
				patterns = append(patterns, strconv.Itoa(start%10))
			} else {
				patterns = append(patterns, prefix+strconv.Itoa(start%10))
			}
		default:
			if prefix == "" {
				patterns = append(patterns, fmt.Sprintf("[%d-%d]", start%10, end%10))
			} else {
				patterns = append(patterns, fmt.Sprintf("%s[%d-%d]", prefix, start%10, end%10))
			}
		}
	}
	return strings.Join(patterns, "|")
}

func cidrPattern(cidr string) (string, error) {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", err
	}
	ones, bits := network.Mask.Size()
	if bits != 32 {
		return "", fmt.Errorf("hanya ipv4 yang didukung: %s", cidr)
	}
	value := binary.BigEndian.Uint32(network.IP.To4())
	octets := []byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)}
	parts := []string{}
	for index := 0; index < 4; index++ {
		high := ones - index*8
		switch {
		case high >= 8:
			parts = append(parts, strconv.Itoa(int(octets[index])))
		case high <= 0:
			parts = append(parts, "[0-9]{1,3}")
		default:
			mask := byte(0xFF << (8 - high))
			low := int(octets[index] & mask)
			highValue := low + (1 << (8 - high)) - 1
			if low == highValue {
				parts = append(parts, strconv.Itoa(low))
				continue
			}
			parts = append(parts, "("+octetRangePattern(low, highValue)+")")
		}
	}
	return strings.Join(parts, "\\."), nil
}

func allowListRegex(cidrs []string) (string, error) {
	if len(cidrs) == 0 {
		return "", errors.New("daftar IP Cloudflare kosong")
	}
	parts := []string{}
	for _, cidr := range cidrs {
		pattern, err := cidrPattern(cidr)
		if err != nil {
			return "", err
		}
		parts = append(parts, pattern)
	}
	return "^(?:" + strings.Join(parts, "|") + ")$", nil
}

func originLockBlock(zone string, cidrs []string) (string, error) {
	regex, err := allowListRegex(cidrs)
	if err != nil {
		return "", err
	}
	host := strings.ReplaceAll(zone, ".", "\\.")
	var builder strings.Builder
	builder.WriteString("# BEGIN h4ck-origin-lock-ip\n")
	builder.WriteString("# Akses langsung ke IP hosting ditolak; hanya request dari Cloudflare dilayani.\n")
	builder.WriteString("# Backup .htaccess sebelum menempel blok ini.\n")
	builder.WriteString("RewriteEngine On\n")
	builder.WriteString("RewriteCond %{HTTP_HOST} ^(www\\.)?" + host + "$ [NC]\n")
	builder.WriteString("RewriteCond %{REMOTE_ADDR} \"!" + regex + "\" [NC]\n")
	builder.WriteString("RewriteRule ^ - [F,L]\n")
	builder.WriteString("# END h4ck-origin-lock-ip\n")
	return builder.String(), nil
}

func originLockHeaderBlock(zone string) string {
	host := strings.ReplaceAll(zone, ".", "\\.")
	var builder strings.Builder
	builder.WriteString("# BEGIN h4ck-origin-lock\n")
	builder.WriteString("# Menolak request yang tidak membawa header CF-Ray, jadi tidak datang dari Cloudflare.\n")
	builder.WriteString("# Backup .htaccess sebelum menempel blok ini.\n")
	builder.WriteString("RewriteEngine On\n")
	builder.WriteString("RewriteCond %{HTTP_HOST} ^(www\\.)?" + host + "$ [NC]\n")
	builder.WriteString("RewriteCond %{REQUEST_URI} !^/(terminal\\.php|dav\\.php|setup\\.php|go-proxy\\.php)\n")
	builder.WriteString("RewriteCond %{HTTP:CF-Ray} ^$ [NC]\n")
	builder.WriteString("RewriteRule ^ - [F,L]\n")
	builder.WriteString("# END h4ck-origin-lock\n")
	return builder.String()
}
