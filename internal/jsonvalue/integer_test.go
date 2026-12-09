package jsonvalue

import "testing"

func TestInteger(t *testing.T) {
	for _, tt := range []struct {
		raw  string
		want int
		ok   bool
	}{
		{"1", 1, true}, {"1.0", 1, true}, {"10e-1", 1, true},
		{"-1.000", -1, true}, {"0e999999999999999999999999", 0, true},
		{"0.0001e4", 1, true}, {"9223372036854775807", 9223372036854775807, true},
		{"-9223372036854775808", -9223372036854775808, true},
		{"9223372036854775808", 0, false}, {"-9223372036854775809", 0, false},
		{"1e-30", 0, false}, {"1e30", 0, false}, {"1.2", 0, false},
		{"1e-9223372036854775808", 0, false}, {"1e9223372036854775807", 0, false},
		{"true", 0, false}, {"null", 0, false}, {"01", 0, false},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := Integer([]byte(tt.raw))
			if got != tt.want || (err == nil) != tt.ok {
				t.Fatalf("Integer(%s) = %d, %v; want %d, ok=%v", tt.raw, got, err, tt.want, tt.ok)
			}
		})
	}
}
