// Package buildconfig_test はプロジェクトのビルド設定ファイルを検証するテストを提供する。
package buildconfig_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// projectRoot は internal/buildconfig から2階層上がりプロジェクトルートを返す。
func projectRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../../")
	if err != nil {
		t.Fatalf("プロジェクトルートの解決に失敗: %v", err)
	}
	return dir
}

// readMiseToml は mise.toml の内容を読み込む。
func readMiseToml(t *testing.T) string {
	t.Helper()
	path := filepath.Join(projectRoot(t), "mise.toml")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("mise.toml の読み込みに失敗: %v", err)
	}
	return string(content)
}

// TestMiseTomlExists は mise.toml がプロジェクトルートに存在することを検証する。
func TestMiseTomlExists(t *testing.T) {
	path := filepath.Join(projectRoot(t), "mise.toml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("mise.toml が存在しない: %s", path)
	}
}

// TestMiseTomlHasGoVersion は [tools] セクションに go = "1.23.0" が定義されていることを検証する。
func TestMiseTomlHasGoVersion(t *testing.T) {
	content := readMiseToml(t)
	if !strings.Contains(content, `go = "1.23.0"`) {
		t.Errorf(`mise.toml の [tools] セクションに go = "1.23.0" が含まれていない\n実際の内容:\n%s`, content)
	}
}

// TestMiseTomlHasRequiredTasks は必要なタスクが全て定義されていることを検証する。
func TestMiseTomlHasRequiredTasks(t *testing.T) {
	content := readMiseToml(t)

	requiredTasks := []struct {
		key  string
		desc string
	}{
		{"[tasks.build]", "ローカルビルドタスク"},
		{"[tasks.build-all]", "全プラットフォームビルドタスク"},
		{"[tasks.test]", "テスト実行タスク"},
		{"[tasks.lint]", "リント実行タスク"},
		{"[tasks.clean]", "クリーンアップタスク"},
	}

	for _, tc := range requiredTasks {
		if !strings.Contains(content, tc.key) {
			t.Errorf("mise.toml に %s (%s) が含まれていない", tc.key, tc.desc)
		}
	}
}

// TestMiseTomlBuildTaskOutputsBinary は build タスクが ./bin/cosmos を生成することを検証する。
func TestMiseTomlBuildTaskOutputsBinary(t *testing.T) {
	content := readMiseToml(t)
	if !strings.Contains(content, "bin/cosmos") {
		t.Error("mise.toml の build タスクが ./bin/cosmos を出力先としていない")
	}
}

// TestMiseTomlTestTaskRunsCoverageFlag は test タスクが go test -cover を実行することを検証する。
func TestMiseTomlTestTaskRunsCoverageFlag(t *testing.T) {
	content := readMiseToml(t)
	if !strings.Contains(content, "go test") {
		t.Error("mise.toml の test タスクが go test を実行していない")
	}
	if !strings.Contains(content, "-cover") {
		t.Error("mise.toml の test タスクが -cover フラグを含んでいない")
	}
}
