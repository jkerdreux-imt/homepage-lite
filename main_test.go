package main

import "testing"

func TestExpandEnvVars(t *testing.T) {
	t.Setenv("TEST_VAR", "hello")
	t.Setenv("TEST_EMPTY", "")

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
