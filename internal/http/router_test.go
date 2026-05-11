package http

import (
	"testing"

	"github.com/devang/Gitartha-Engine/internal/data"
)

func TestParseSearchWeightsNormalizes(t *testing.T) {
	keyword, semantic, err := parseSearchWeights("2", "3")
	if err == nil {
		t.Fatalf("expected out-of-range weights to fail")
	}

	keyword, semantic, err = parseSearchWeights("0.25", "0.75")
	if err != nil {
		t.Fatalf("expected valid weights: %v", err)
	}
	if keyword != 0.25 || semantic != 0.75 {
		t.Fatalf("expected weights to stay normalized, got %v and %v", keyword, semantic)
	}

	keyword, semantic, err = parseSearchWeights("0.2", "0.2")
	if err != nil {
		t.Fatalf("expected valid weights: %v", err)
	}
	if keyword != 0.5 || semantic != 0.5 {
		t.Fatalf("expected weights to normalize to 0.5/0.5, got %v and %v", keyword, semantic)
	}
}

func TestBuildExtractiveAnswer(t *testing.T) {
	answer := buildExtractiveAnswer([]data.SearchHit{
		{
			Verse: data.Verse{
				ChapterID:   2,
				VerseNumber: 47,
				English:     "You have a right to perform your prescribed duties.",
			},
		},
	})

	want := "The strongest matching passage is Bhagavad Gita 2.47: You have a right to perform your prescribed duties."
	if answer != want {
		t.Fatalf("expected %q, got %q", want, answer)
	}
}
