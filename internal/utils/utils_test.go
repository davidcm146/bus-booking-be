package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEscapeLike(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", "ha noi", "ha noi"},
		{"percent", "50%", `50\%`},
		{"underscore", "a_b", `a\_b`},
		{"backslash", `a\b`, `a\\b`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, EscapeLike(tt.in))
		})
	}
}

func TestGenerateBookingCode(t *testing.T) {
	const n = 1000
	codes := make(map[string]struct{}, n)
	for range n {
		code := GenerateBookingCode()
		require.Regexp(t, `^BB-[A-HJ-NP-Z2-9]{6}$`, code)
		codes[code] = struct{}{}
	}
	require.GreaterOrEqual(t, len(codes), n-1, "codes must not repeat when generated back to back")
}

func TestNormalizePhone(t *testing.T) {
	for in, want := range map[string]string{
		"0901234567":   "+84901234567",
		"84901234567":  "+84901234567",
		"+84901234567": "+84901234567",
		"+12025550123": "+12025550123",
		"":             "",
	} {
		require.Equal(t, want, NormalizePhone(in), in)
	}
}
