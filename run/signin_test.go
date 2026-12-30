package run

import (
	"strings"
	"testing"
)

// A person reads SignInHow's sentence, so it names no API address, with or
// without the machine's line (#935).
func TestSignInHowNamesNoAPIAddress(t *testing.T) {
	for _, line := range []string{"", "CLAUDE_CONFIG_DIR=/h/a claude /login"} {
		got := SignInHow("build-box", line)
		if strings.Contains(got, "/api/") || strings.Contains(got, "GET ") {
			t.Errorf("SignInHow(%q) names an API address: %q", line, got)
		}
		if !strings.Contains(got, "build-box") {
			t.Errorf("SignInHow(%q) does not name the machine: %q", line, got)
		}
		if line != "" && !strings.HasSuffix(got, line) {
			t.Errorf("SignInHow(%q) does not end with the line: %q", line, got)
		}
	}
	if got := SignInHow("build-box", ""); !strings.Contains(got, "agent's page in the cockpit") {
		t.Errorf("SignInHow with no line does not say where the line is: %q", got)
	}
}
