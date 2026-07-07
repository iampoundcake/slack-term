package service

import "testing"

func TestPrettifyMpIMName(t *testing.T) {
	cases := []struct {
		name, currentUser, want string
	}{
		{"mpdm-joe--alice.smith--bob-1", "joe", "alice.smith, bob"},
		{"mpdm-joe--bob-1", "joe", "bob"},
		{"mpdm-alice--bob--carol-23", "joe", "alice, bob, carol"},
		{"general", "joe", "general"},   // not an mpdm: unchanged
		{"mpdm--1", "joe", "mpdm--1"},   // degenerate: fall back to raw
		{"mpdm-joe-1", "joe", "mpdm-joe-1"}, // only self: fall back to raw
	}

	for _, tc := range cases {
		if got := prettifyMpIMName(tc.name, tc.currentUser); got != tc.want {
			t.Errorf("prettifyMpIMName(%q, %q) = %q, want %q", tc.name, tc.currentUser, got, tc.want)
		}
	}
}
