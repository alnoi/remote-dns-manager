package dns

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseResolvConfPreservesRawLinesAndParsesNameservers(t *testing.T) {
	input := strings.Join([]string{
		"# comment",
		"",
		"search example.local",
		"  nameserver   1.1.1.1  ",
		"options rotate",
		"nameserver 2001:4860:4860::8888",
		"",
	}, "\n")

	lines, err := parseResolvConf([]byte(input))
	require.NoError(t, err)
	require.Len(t, lines, 6)

	wantRawLines := []string{"# comment", "", "search example.local", "options rotate"}
	rawLines := []string{lines[0].raw, lines[1].raw, lines[2].raw, lines[4].raw}
	require.Equal(t, wantRawLines, rawLines)

	wantServers := []netip.Addr{
		netip.MustParseAddr("1.1.1.1"),
		netip.MustParseAddr("2001:4860:4860::8888"),
	}
	gotServers := []netip.Addr{lines[3].server, lines[5].server}
	require.True(t, lines[3].hasServer)
	require.True(t, lines[5].hasServer)
	require.Equal(t, wantServers, gotServers)
}

func TestRenderResolvConfPreservesRawLinesAndNormalizesNameservers(t *testing.T) {
	lines := []resolvLine{
		{raw: "# comment"},
		{raw: ""},
		{raw: "search example.local"},
		{raw: "  nameserver   1.1.1.1  ", server: netip.MustParseAddr("1.1.1.1"), hasServer: true},
		{raw: "options rotate"},
		{server: netip.MustParseAddr("2001:4860:4860::8888"), hasServer: true},
	}

	got := string(renderResolvConf(lines))
	want := strings.Join([]string{
		"# comment",
		"",
		"search example.local",
		"nameserver 1.1.1.1",
		"options rotate",
		"nameserver 2001:4860:4860::8888",
		"",
	}, "\n")
	require.Equal(t, want, got)
}

func TestParseResolvConfRejectsInvalidNameserver(t *testing.T) {
	_, err := parseResolvConf([]byte("nameserver not-an-ip\n"))
	require.ErrorContains(t, err, "parse nameserver")
}
