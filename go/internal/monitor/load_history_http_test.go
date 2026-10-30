package monitor

import (
	"strings"
	"testing"
)

func getLoadHistory(t *testing.T, method, query string) string {
	t.Helper()
	t.Setenv("REQUEST_METHOD", method)
	if query != "" {
		t.Setenv("QUERY_STRING", query)
	} else {
		t.Setenv("QUERY_STRING", "")
	}
	return captureMonitorOut(t, HandleLoadHistory)
}

func TestLoadHistoryGETReturnsPoints(t *testing.T) {
	tempHistoryDir(t)
	withHost(t, "http://192.168.3.1:8087")
	saveTempPoint("load", "42")
	out := getLoadHistory(t, "GET", "")
	if !strings.Contains(out, `"points"`) {
		t.Fatalf("ожидался points в JSON, получено: %q", out)
	}
	if !strings.Contains(out, `"pct":42`) && !strings.Contains(out, `"pct": 42`) {
		t.Fatalf("ожидалось pct=42 в ответе, получено: %q", out)
	}
}

func TestLoadHistoryCrossSiteDeny(t *testing.T) {
	tempHistoryDir(t)
	withHost(t, "http://evil.example")
	out := getLoadHistory(t, "GET", "")
	if !strings.Contains(out, "недоверенного") && !strings.Contains(out, "error") {
		t.Fatalf("кросс-сайт должен отказывать, получено: %q", out)
	}
}

func TestLoadHistoryRejectsNonGET(t *testing.T) {
	tempHistoryDir(t)
	withHost(t, "http://192.168.3.1:8087")
	out := getLoadHistory(t, "POST", "")
	if !strings.Contains(out, "Method not allowed") {
		t.Fatalf("POST должен отказывать, получено: %q", out)
	}
}
