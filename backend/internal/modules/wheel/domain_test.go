package wheel

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeLabel(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  string
		err   error
	}{
		{name: "trimmed", input: " \u3000羊肉面\t", want: "羊肉面"},
		{name: "unicode limit", input: strings.Repeat("🍜", 12), want: strings.Repeat("🍜", 12)},
		{name: "empty", input: "\t ", err: errInvalidLabel},
		{name: "too long", input: strings.Repeat("面", 13), err: errInvalidLabel},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeLabel(tc.input)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("normalizeLabel(%q) = %q, %v; want %q, %v", tc.input, got, err, tc.want, tc.err)
			}
		})
	}
}
