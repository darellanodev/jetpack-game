package main

import (
	"regexp"
	"testing"
)

func TestAppVersionHasThreeParts(t *testing.T) {
	pattern := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !pattern.MatchString(appVersion) {
		t.Fatalf("appVersion = %q, want MAJOR.MINOR.PATCH", appVersion)
	}
}
