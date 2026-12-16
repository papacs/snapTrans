package codex

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows/registry"
)

func TestReadLoopbackProxy(t *testing.T) {
	for _, tc := range []struct{ server, pac, bypass, want string }{
		{"127.0.0.1:7890", "", "", "http://127.0.0.1:7890"},
		{"[::1]:8080", "", "", "http://[::1]:8080"},
		{"127.0.0.1:7890", "https://example.org/proxy.pac", "", ""},
		{"127.0.0.1:7890", "", "*.example.org", ""},
		{"192.0.2.1:8080", "", "", ""},
		{"http=127.0.0.1:7890;https=127.0.0.1:7891", "", "", ""},
		{"127.0.0.1:0", "", "", ""},
		{"", "", "", ""},
	} {
		values := map[string]string{"ProxyServer": tc.server, "AutoConfigURL": tc.pac, "ProxyOverride": tc.bypass}
		got := readLoopbackProxy(func(name string) (string, uint32, error) {
			if values[name] == "" {
				return "", 0, registry.ErrNotExist
			}
			return values[name], registry.SZ, nil
		})
		require.Equal(t, tc.want, got, "%+v", tc)
	}
}

func TestCodexProxyRespectsChildEnvironment(t *testing.T) {
	const proxy = "http://127.0.0.1:7890"
	for _, entry := range []string{"https_proxy=other", "Http_Proxy=", "ALL_PROXY=other"} {
		env := []string{"PATH=tools", entry}
		require.Equal(t, env, withCodexProxy(env, proxy))
	}
	env := []string{"PATH=tools", "NO_PROXY=localhost"}
	require.Equal(t, []string{"PATH=tools", "NO_PROXY=localhost", "HTTPS_PROXY=" + proxy, "HTTP_PROXY=" + proxy}, withCodexProxy(env, proxy))
}
