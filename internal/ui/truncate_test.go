package ui

import "testing"

func TestTruncate(t *testing.T) {
	cases := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"below max", "hello", 10, "hello"},
		{"at max", "hello", 5, "hello"},
		{"above max", "hello world", 6, "hello…"},
		{"max=1", "hello", 1, "…"},
		{"max=0", "hello", 0, ""},
		{"max negative", "hello", -3, ""},
		{"empty in", "", 5, ""},
		{"unicode", "héllo wörld", 7, "héllo …"},
		{"emoji wide", "👋🏻 wave", 6, "👋🏻 wa…"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Truncate(tc.in, tc.max)
			if got != tc.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tc.in, tc.max, got, tc.want)
			}
		})
	}
}
