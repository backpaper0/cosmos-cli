package version_test

import (
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/version"
)

func TestVersionDefaults(t *testing.T) {
	if version.Version == "" {
		t.Error("Version は空であってはならない")
	}
	if version.Commit == "" {
		t.Error("Commit は空であってはならない")
	}
	if version.BuildDate == "" {
		t.Error("BuildDate は空であってはならない")
	}
}

func TestVersionString(t *testing.T) {
	s := version.String()
	if s == "" {
		t.Error("String() は空文字列を返してはならない")
	}
}
