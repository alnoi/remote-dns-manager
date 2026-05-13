package dns

import (
	"bytes"
	"fmt"
	"net/netip"
	"strings"
)

const nameserverDirective = "nameserver"

type resolvLine struct {
	raw       string
	server    netip.Addr
	hasServer bool
}

func parseResolvConf(data []byte) ([]resolvLine, error) {
	if len(data) == 0 {
		return nil, nil
	}

	text := strings.TrimSuffix(string(data), "\n")
	parts := strings.Split(text, "\n")
	lines := make([]resolvLine, 0, len(parts))

	for _, part := range parts {
		line := resolvLine{raw: part}

		server, ok, err := parseNameserver(part)
		if err != nil {
			return nil, err
		}
		if ok {
			line.server = server
			line.hasServer = true
		}

		lines = append(lines, line)
	}

	return lines, nil
}

func parseNameserver(line string) (netip.Addr, bool, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return netip.Addr{}, false, nil
	}

	fields := strings.Fields(trimmed)
	if len(fields) < 2 || fields[0] != nameserverDirective {
		return netip.Addr{}, false, nil
	}

	server, err := netip.ParseAddr(fields[1])
	if err != nil {
		return netip.Addr{}, false, fmt.Errorf("parse nameserver %q: %w", fields[1], err)
	}

	return server, true, nil
}

func renderResolvConf(lines []resolvLine) []byte {
	if len(lines) == 0 {
		return nil
	}

	var buf bytes.Buffer
	for _, line := range lines {
		if line.hasServer {
			buf.WriteString(nameserverDirective)
			buf.WriteByte(' ')
			buf.WriteString(line.server.String())
		} else {
			buf.WriteString(line.raw)
		}
		buf.WriteByte('\n')
	}

	return buf.Bytes()
}
