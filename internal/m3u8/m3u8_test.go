package m3u8

import "testing"

func TestM3u8Segments(t *testing.T) {
	playlist := M3u8{
		Segments: []Segment{
			{flow: 1, Length: 4.0, URI: "https://example.com/segment.ts"},
		},
	}

	if len(playlist.Segments) != 1 {
		t.Fatalf("got %d segments, want 1", len(playlist.Segments))
	}
	if got := playlist.Segments[0].URI; got != "https://example.com/segment.ts" {
		t.Errorf("got URI %q", got)
	}
}
