package components

import "testing"

func TestTokenizeContent(t *testing.T) {
	c := &Chat{StyleMention: "fg-yellow", StyleLink: "fg-cyan", StyleCode: "fg-green"}

	got := c.tokenizeContent("hey @joe see `go build` and <https://x.io|docs> plus http://y.io end")

	want := []contentSegment{
		{"hey ", ""},
		{"@joe", "fg-yellow"},
		{" see ", ""},
		{"`go build`", "fg-green"},
		{" and ", ""},
		{"<https://x.io|docs>", "fg-cyan"},
		{" plus ", ""},
		{"http://y.io", "fg-cyan"},
		{" end", ""},
	}

	if len(got) != len(want) {
		t.Fatalf("segment count = %d, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("seg %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
