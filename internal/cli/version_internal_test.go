package cli

import "testing"

func TestVersion_prefersTheReleaseVersion(t *testing.T) {
	defer func(saved string) { releaseVersion = saved }(releaseVersion)
	releaseVersion = "v1.2.3"

	if got := version(); got != "v1.2.3" {
		t.Fatalf("version() = %q, want the release version", got)
	}
}
