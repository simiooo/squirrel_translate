package theme

import "testing"

func TestContrastRatio(t *testing.T) {
	ratio, err := ContrastRatio("#000000", "#FFFFFF")
	if err != nil {
		t.Fatal(err)
	}
	if ratio < 20.9 || ratio > 21.1 {
		t.Fatalf("black on white contrast = %.2f, want 21", ratio)
	}
}

func TestBestContrastAgainstPicksReadableCandidate(t *testing.T) {
	best, err := BestContrastAgainst([]string{"#B5E61D"}, "#111014", "#FFFFFF")
	if err != nil {
		t.Fatal(err)
	}
	if best != "#111014" {
		t.Fatalf("best color on bright lime = %s, want neutral ink #111014", best)
	}
	ratio, err := MinContrast(best, []string{"#B5E61D"})
	if err != nil {
		t.Fatal(err)
	}
	if ratio < 4.5 {
		t.Fatalf("selected foreground contrast = %.2f, want >= 4.5", ratio)
	}
}

func TestContrastRejectsInvalidColor(t *testing.T) {
	if _, err := ContrastRatio("blue", "#FFFFFF"); err == nil {
		t.Fatal("invalid color was accepted")
	}
}
