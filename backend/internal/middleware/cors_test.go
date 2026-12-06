package middleware

import "testing"

func TestAllowedOriginsRequireExactNgrokOrigin(t *testing.T) {
	allowed := buildAllowedOrigins("https://autogis.example", "https://reptilian-recliner.ngrok-free.dev")
	for _, origin := range []string{"https://autogis.example", "https://reptilian-recliner.ngrok-free.dev", "http://localhost:5173"} {
		if _, ok := allowed[origin]; !ok {
			t.Errorf("expected %q to be allowed", origin)
		}
	}
	for _, origin := range []string{"https://random.ngrok-free.dev", "https://ngrok-free.dev.evil.test", "javascript://localhost"} {
		if _, ok := allowed[origin]; ok {
			t.Errorf("unexpectedly allowed origin %q", origin)
		}
	}
}
