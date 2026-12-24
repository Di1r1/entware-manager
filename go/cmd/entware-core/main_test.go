package main

import "testing"

func TestResolveApp(t *testing.T) {
	cases := []struct {
		name    string
		argv0   string
		args    []string
		want    string
		wantErr bool
	}{
		{"alias pkg", "entware-pkg", nil, "pkg", false},
		{"alias services", "entware-services", nil, "services", false},
		{"alias smart", "entware-smart", nil, "smart", false},
		{"alias logger", "entware-logger", nil, "logger", false},
		{"path alias pkg", "/opt/web_entware/cgi-bin/go/entware-pkg", nil, "pkg", false},
		{"path alias smart", "/opt/web_entware/cgi-bin/go/entware-smart", nil, "smart", false},
		{"core pkg", "entware-core", []string{"pkg"}, "pkg", false},
		{"core services", "entware-core", []string{"services"}, "services", false},
		{"core smart", "entware-core", []string{"smart"}, "smart", false},
		{"core logger", "entware-core", []string{"logger"}, "logger", false},
		{"core full pkg", "entware-core", []string{"entware-pkg"}, "pkg", false},
		{"core full services", "/tmp/entware-core", []string{"entware-services"}, "services", false},
		{"core full smart", "entware-core", []string{"entware-smart"}, "smart", false},
		{"core full logger", "entware-core", []string{"entware-logger"}, "logger", false},
		{"core no args", "entware-core", nil, "", true},
		{"core unknown arg", "entware-core", []string{"stats"}, "", true},
		{"unknown alias", "entware-stats", nil, "", true},
		{"unknown binary", "totally-unknown", []string{"pkg"}, "", true},
	}
	for _, c := range cases {
		got, err := resolveApp(c.argv0, c.args)
		if c.wantErr {
			if err == nil {
				t.Errorf("%s: expected error, got %q", c.name, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
