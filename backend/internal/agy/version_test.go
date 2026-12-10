package agy

import "testing"

func TestExtractSemverAndCompareVersions(t *testing.T) {
	if got := ExtractSemver("agy 1.5.20 (abc123)"); got != "1.5.20" {
		t.Fatalf("ExtractSemver got %q, want 1.5.20", got)
	}
	if got := ExtractSemver("v1.5.28"); got != "1.5.28" {
		t.Fatalf("ExtractSemver got %q, want 1.5.28", got)
	}
	if CompareVersions("agy 1.5.20", "1.5.28") >= 0 {
		t.Fatalf("expected 1.5.20 < 1.5.28")
	}
	if CompareVersions("agy 1.5.28", "1.5.28") != 0 {
		t.Fatalf("expected 1.5.28 == 1.5.28")
	}
	if CompareVersions("v1.6.0", "1.5.28") <= 0 {
		t.Fatalf("expected 1.6.0 > 1.5.28")
	}
}
