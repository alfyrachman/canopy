package rpc

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/canopy-network/canopy/lib"
	"github.com/stretchr/testify/require"
)

func TestAdminAllowedOrigins(t *testing.T) {
	tests := []struct {
		name     string
		config   lib.RPCConfig
		expected []string
	}{
		{
			name:   "defaults to the loopback wallet and explorer",
			config: lib.RPCConfig{WalletPort: "50000", ExplorerPort: "50001"},
			expected: []string{
				"http://localhost:50000", "http://localhost:50001",
				"http://127.0.0.1:50000", "http://127.0.0.1:50001",
			},
		},
		{
			name:     "explicit configuration wins",
			config:   lib.RPCConfig{WalletPort: "50000", AdminAllowedOrigins: []string{"https://wallet.example.com"}},
			expected: []string{"https://wallet.example.com"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := &Server{config: lib.Config{RPCConfig: test.config}}
			require.Equal(t, test.expected, s.adminAllowedOrigins())
		})
	}
}

func TestCheckWebsocketOrigin(t *testing.T) {
	tests := []struct {
		name     string
		origin   string
		expected bool
	}{
		{name: "no origin header (peer node client)", origin: "", expected: true},
		{name: "loopback origin", origin: "http://localhost:50000", expected: true},
		{name: "loopback ip origin", origin: "http://127.0.0.1:50000", expected: true},
		{name: "same host origin", origin: "http://node.example.com:50002", expected: true},
		{name: "cross origin", origin: "https://evil.example.com", expected: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://node.example.com:50002"+SubscribeRCInfoPath, nil)
			if test.origin != "" {
				req.Header.Set("Origin", test.origin)
			}
			require.Equal(t, test.expected, checkWebsocketOrigin(req))
		})
	}
}
