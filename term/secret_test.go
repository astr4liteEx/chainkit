package term

import "testing"

func TestSecretPreview(t *testing.T) {
	tests := []struct {
		secret, want string
	}{
		{"", ""},
		{"abc", "…(3 chars)"},
		{"abcd", "…(4 chars)"},
		{"q7Rz-fake-token-0123456789", "q7Rz…(26 chars)"},
		{"日本語の秘密", "日本語の…(6 chars)"},
	}
	for _, tt := range tests {
		if got := SecretPreview(tt.secret); got != tt.want {
			t.Errorf("SecretPreview(%q) = %q, want %q", tt.secret, got, tt.want)
		}
	}
}
