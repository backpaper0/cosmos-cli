// Package buildconfig_test はプロジェクトのビルド設定ファイルを検証するテストを提供する。
package buildconfig_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// readGoreleaserYaml は .goreleaser.yaml の内容を読み込む。
func readGoreleaserYaml(t *testing.T) string {
	t.Helper()
	path := filepath.Join(projectRoot(t), ".goreleaser.yaml")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf(".goreleaser.yaml の読み込みに失敗: %v", err)
	}
	return string(content)
}

// TestGoreleaserYamlExists は .goreleaser.yaml がプロジェクトルートに存在することを検証する。
func TestGoreleaserYamlExists(t *testing.T) {
	path := filepath.Join(projectRoot(t), ".goreleaser.yaml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf(".goreleaser.yaml が存在しない: %s", path)
	}
}

// TestGoreleaserYamlUsesV2API は v2 API を使用していることを検証する。
func TestGoreleaserYamlUsesV2API(t *testing.T) {
	content := readGoreleaserYaml(t)
	if !strings.Contains(content, "version: 2") {
		t.Error(".goreleaser.yaml が v2 API (version: 2) を使用していない")
	}
}

// TestGoreleaserYamlHasRequiredTargets は必要なビルドターゲットが全て定義されていることを検証する。
func TestGoreleaserYamlHasRequiredTargets(t *testing.T) {
	content := readGoreleaserYaml(t)

	requiredTargets := []struct {
		os   string
		arch string
	}{
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
	}

	for _, target := range requiredTargets {
		if !strings.Contains(content, target.os) {
			t.Errorf(".goreleaser.yaml に OS '%s' が含まれていない", target.os)
		}
		if !strings.Contains(content, target.arch) {
			t.Errorf(".goreleaser.yaml にアーキテクチャ '%s' が含まれていない", target.arch)
		}
	}
}

// TestGoreleaserYamlHasCGODisabled は CGO_ENABLED=0 が設定されていることを検証する。
func TestGoreleaserYamlHasCGODisabled(t *testing.T) {
	content := readGoreleaserYaml(t)
	if !strings.Contains(content, "CGO_ENABLED") || !strings.Contains(content, "\"0\"") {
		t.Error(".goreleaser.yaml に CGO_ENABLED=0 の設定が含まれていない")
	}
}

// TestGoreleaserYamlHasLdflags は ldflags にバージョン情報の埋め込みが設定されていることを検証する。
func TestGoreleaserYamlHasLdflags(t *testing.T) {
	content := readGoreleaserYaml(t)
	if !strings.Contains(content, "ldflags") {
		t.Error(".goreleaser.yaml に ldflags 設定が含まれていない")
	}
	// バージョン変数の埋め込みを確認
	if !strings.Contains(content, "Version") {
		t.Error(".goreleaser.yaml の ldflags に Version 変数の埋め込みが含まれていない")
	}
}

// TestGoreleaserYamlHasVersionCommitBuildDateInLdflags は Version・Commit・BuildDate の全てが ldflags に含まれることを検証する。
func TestGoreleaserYamlHasVersionCommitBuildDateInLdflags(t *testing.T) {
	content := readGoreleaserYaml(t)
	required := []string{"Version", "Commit", "BuildDate"}
	for _, v := range required {
		if !strings.Contains(content, v) {
			t.Errorf(".goreleaser.yaml の ldflags に %s 変数の埋め込みが含まれていない", v)
		}
	}
}

// TestMiseTomlBuildAllUsesGoreleaser は build-all タスクが goreleaser を使用することを検証する。
func TestMiseTomlBuildAllUsesGoreleaser(t *testing.T) {
	content := readMiseToml(t)
	if !strings.Contains(content, "goreleaser") {
		t.Error("mise.toml の build-all タスクが goreleaser を使用していない")
	}
}

// TestMiseTomlBuildAllUsesSnapshot は build-all タスクが --snapshot フラグを使用することを検証する。
func TestMiseTomlBuildAllUsesSnapshot(t *testing.T) {
	content := readMiseToml(t)
	if !strings.Contains(content, "--snapshot") {
		t.Error("mise.toml の build-all タスクが --snapshot フラグを使用していない")
	}
}
