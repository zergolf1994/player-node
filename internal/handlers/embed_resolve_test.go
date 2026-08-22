package handlers

import (
	"testing"

	"player-node/internal/db/models"
	"player-node/internal/services"
)

func TestSubtitleTracksForHostUsesStaticDomain(t *testing.T) {
	tracks := []services.EmbedTrack{{File: "/subtitle-media/subtitle.vtt", Kind: "captions"}}
	got := subtitleTracksForHost(tracks, "https", subtitleDomain("static.example.com", "cdn.example.com"))

	if len(got) != 1 || got[0].File != "https://static.example.com/subtitle-media/subtitle.vtt" {
		t.Fatalf("unexpected tracks: %#v", got)
	}
	if tracks[0].File != "/subtitle-media/subtitle.vtt" {
		t.Fatalf("input tracks were mutated: %#v", tracks)
	}
}

func TestSubtitleDomainFallsBackToContentDomain(t *testing.T) {
	if got := subtitleDomain("", "cdn.example.com"); got != "cdn.example.com" {
		t.Fatalf("unexpected fallback domain: %q", got)
	}
}

func TestResolvePosterConfigUsesStoredMediaSlug(t *testing.T) {
	mode, slug, extension := "custom", "poster-slug", ".webp"
	file := models.File{Slug: "video-slug", Metadata: &models.FileMetadata{
		PosterMode: &mode, PosterMediaSlug: &slug, PosterMediaExt: &extension,
	}}

	image, posterURL := resolvePosterConfig(file, "https", "static.example.com", "")
	if image != "https://static.example.com/poster-slug.webp" || posterURL != image {
		t.Fatalf("unexpected custom poster: image=%#v url=%q", image, posterURL)
	}
}

func TestResolvePosterConfigUsesSelectedSecond(t *testing.T) {
	mode, second := "default", 15
	file := models.File{Slug: "video-slug", Metadata: &models.FileMetadata{
		PosterMode: &mode, PosterSecond: &second,
	}}

	image, posterURL := resolvePosterConfig(file, "https", "static.example.com", "")
	if image != 15 || posterURL != "https://static.example.com/thumb/video-slug/15.jpg" {
		t.Fatalf("unexpected default poster: image=%#v url=%q", image, posterURL)
	}
}
