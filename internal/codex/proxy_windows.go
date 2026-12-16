package codex

import (
	"net/netip"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Codex can read account metadata while its model transport misses the
// Windows proxy. Only mirror a single local endpoint for this child process.
func windowsLoopbackProxy() string {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings", registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	enabled, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil || enabled != 1 {
		return ""
	}
	return readLoopbackProxy(key.GetStringValue)
}

func readLoopbackProxy(read func(string) (string, uint32, error)) string {
	// Let the native client handle PAC and bypass rules rather than
	// flattening them into an unconditional environment variable.
	for _, name := range []string{"AutoConfigURL", "ProxyOverride"} {
		value, _, err := read(name)
		if (err != nil && err != registry.ErrNotExist) || strings.TrimSpace(value) != "" {
			return ""
		}
	}
	server, _, err := read("ProxyServer")
	if err != nil {
		return ""
	}
	addr, err := netip.ParseAddrPort(strings.TrimSpace(server))
	if err != nil || !addr.Addr().IsLoopback() || addr.Addr().Zone() != "" || addr.Port() == 0 {
		return ""
	}
	return "http://" + addr.String()
}

func withCodexProxy(env []string, proxy string) []string {
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(name) {
		case "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY":
			return env
		}
	}
	return append(env, "HTTPS_PROXY="+proxy, "HTTP_PROXY="+proxy)
}
