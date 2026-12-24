package network

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadWatchdogPing_DefaultsAndFallbacks(t *testing.T) {
	cases := []struct {
		name    string
		content string
		missing bool
		host1   string
		host2   string
		timeout int
	}{
		{name: "no file", missing: true, host1: "8.8.8.8", host2: "1.1.1.1", timeout: 5},
		{name: "invalid json", content: `{broken`, host1: "8.8.8.8", host2: "1.1.1.1", timeout: 5},
		{name: "only ping_host", content: `{"watchdog":{"ping_host":"8.8.4.4"}}`, host1: "8.8.4.4", host2: "1.1.1.1", timeout: 5},
		{name: "nested custom host2", content: `{"watchdog":{"ping_host":"8.8.8.8","ping_host2":"9.9.9.9","ping_timeout":7}}`, host1: "8.8.8.8", host2: "9.9.9.9", timeout: 7},
		{name: "nested empty host2 disables", content: `{"watchdog":{"ping_host":"8.8.8.8","ping_host2":""}}`, host1: "8.8.8.8", host2: "", timeout: 5},
		{name: "nested null host2 falls back", content: `{"watchdog":{"ping_host":"8.8.8.8","ping_host2":null}}`, host1: "8.8.8.8", host2: "1.1.1.1", timeout: 5},
		{name: "nested non-string host2 falls back", content: `{"watchdog":{"ping_host":"8.8.8.8","ping_host2":123}}`, host1: "8.8.8.8", host2: "1.1.1.1", timeout: 5},
		{name: "legacy flat host2", content: `{"ping_host2":"9.9.9.9"}`, host1: "8.8.8.8", host2: "9.9.9.9", timeout: 5},
		{name: "nested wins over flat", content: `{"ping_host2":"9.9.9.9","watchdog":{"ping_host2":"8.8.4.4"}}`, host1: "8.8.8.8", host2: "8.8.4.4", timeout: 5},
		{name: "timeout clamp low", content: `{"watchdog":{"ping_timeout":0}}`, host1: "8.8.8.8", host2: "1.1.1.1", timeout: 5},
		{name: "timeout clamp high", content: `{"watchdog":{"ping_timeout":11}}`, host1: "8.8.8.8", host2: "1.1.1.1", timeout: 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "network_config.json")
			if !tc.missing {
				if err := os.WriteFile(path, []byte(tc.content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("EWM_NET_CONFIG", path)

			var host1, host2 string
			var timeout int
			readWatchdogPing(&host1, &host2, &timeout)

			if host1 != tc.host1 {
				t.Errorf("host1 = %q, want %q", host1, tc.host1)
			}
			if host2 != tc.host2 {
				t.Errorf("host2 = %q, want %q", host2, tc.host2)
			}
			if timeout != tc.timeout {
				t.Errorf("timeout = %d, want %d", timeout, tc.timeout)
			}
		})
	}
}
