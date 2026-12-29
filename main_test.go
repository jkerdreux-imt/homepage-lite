package main

import (
	"net"
	"testing"
)

func TestExpandEnvVars(t *testing.T) {
	t.Setenv("TEST_VAR", "hello")
	t.Setenv("TEST_EMPTY", "")
	t.Setenv("LOCAL_IP", "10.9.9.9")

	origCliVars := cliVars
	cliVars = map[string]string{"TEST_FLAG": "from-flag", "FLAG_ONLY": "flagged"}
	t.Cleanup(func() { cliVars = origCliVars })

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
		{"flag overrides env", "url: ${TEST_FLAG:-fallback}", "url: from-flag"},
		{"flag without env", "url: ${FLAG_ONLY}", "url: flagged"},
		{"flag default ignored", "url: ${FLAG_ONLY:-fallback}", "url: flagged"},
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

func TestVarFlagSet(t *testing.T) {
	origCliVars := cliVars
	cliVars = make(map[string]string)
	t.Cleanup(func() { cliVars = origCliVars })

	f := varFlag{}
	if err := f.Set("PORT=9090"); err != nil {
		t.Fatalf("Set(valid) error: %v", err)
	}
	if err := f.Set("EMPTY="); err != nil {
		t.Fatalf("Set(empty value) error: %v", err)
	}
	if err := f.Set("no-equals"); err == nil {
		t.Error("Set(missing equals) should return an error")
	}
	if err := f.Set("=novalue"); err == nil {
		t.Error("Set(empty key) should return an error")
	}
	if cliVars["PORT"] != "9090" || cliVars["EMPTY"] != "" {
		t.Errorf("cliVars = %v, want PORT=9090 and EMPTY set", cliVars)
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
