package main

import (
	"net"
	"testing"
)

func TestExpandEnvVars(t *testing.T) {
	t.Setenv("TEST_VAR", "hello")
	t.Setenv("TEST_EMPTY", "")
	t.Setenv("LOCAL_IP", "10.9.9.9")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"plain placeholder", "url: ${TEST_VAR}", "url: hello"},
		{"with default used", "url: ${TEST_MISSING:-http://localhost:8080}", "url: http://localhost:8080"},
		{"default ignored when set", "url: ${TEST_VAR:-fallback}", "url: hello"},
		{"undefined without default", "url: ${TEST_MISSING}", "url: "},
		{"empty env falls back to default", "url: ${TEST_EMPTY:-fallback}", "url: fallback"},
		{"multiple variables", "${TEST_VAR}:${TEST_VAR}", "hello:hello"},
		{"no placeholder untouched", "url: http://192.168.1.1:5000 $plain", "url: http://192.168.1.1:5000 $plain"},
		{"default containing colon", "url: ${TEST_MISSING:-http://a:1}", "url: http://a:1"},
		{"builtin overridden by env", "url: ${LOCAL_IP}", "url: 10.9.9.9"},
		{"builtin default ignored when env set", "url: ${LOCAL_IP:-fallback}", "url: 10.9.9.9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(expandEnvVars([]byte(tt.input)))
			if got != tt.want {
				t.Errorf("expandEnvVars(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestLocalIPBuiltin(t *testing.T) {
	got := expandEnvVars([]byte("url: http://${LOCAL_IP}:5000"))
	if got == nil || len(got) == 0 {
		t.Fatal("LOCAL_IP placeholder was removed entirely")
	}
	ip := getLocalIP()
	if ip == "" {
		t.Log("no non-loopback IPv4 address available in this environment")
		return
	}
	if net.ParseIP(ip) == nil || net.ParseIP(ip).To4() == nil {
		t.Errorf("getLocalIP() = %q, want a valid IPv4 address", ip)
	}
}
