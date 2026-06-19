package scan

import "testing"

func TestScanCatchesAWSKey(t *testing.T) {
	f := Scan("setup\nAWS_KEY = \"AKIAIOSFODNN7EXAMPLE\"\nok\n")
	if len(f) == 0 {
		t.Fatal("expected a finding for the AWS key")
	}
}

func TestScanCleanIsEmpty(t *testing.T) {
	if f := Scan("# Title\n\nJust prose, nothing secret.\n"); len(f) != 0 {
		t.Fatalf("expected clean, got %v", f)
	}
}
