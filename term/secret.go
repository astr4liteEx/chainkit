package term

import "fmt"

// SecretPreview is the only form a secret may be shown in (T9.6): its first
// four characters and its length, as in q7Rz…(31 chars). A short secret
// shows no characters at all. Callers must use this instead of drawing the
// value.
func SecretPreview(secret string) string {
	if secret == "" {
		return ""
	}
	runes := []rune(secret)
	if len(runes) <= 4 {
		return fmt.Sprintf("…(%d chars)", len(runes))
	}
	return string(runes[:4]) + fmt.Sprintf("…(%d chars)", len(runes))
}
