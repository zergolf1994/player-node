package handlers

import (
	"testing"

	"player-node/internal/services"
)

func TestSubtitleTracksForContentUsesContentDomain(t *testing.T) {
	tracks := []services.EmbedTrack{{File: "/subtitle-media/subtitle.vtt", Kind: "captions"}}
	got := subtitleTracksForContent(tracks, "https", "hls.example.com")

	if len(got) != 1 || got[0].File != "https://hls.example.com/subtitle-media/subtitle.vtt" {
		t.Fatalf("unexpected tracks: %#v", got)
	}
	if tracks[0].File != "/subtitle-media/subtitle.vtt" {
		t.Fatalf("input tracks were mutated: %#v", tracks)
	}
}
