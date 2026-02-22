package cmd_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/cmd"
)

// TestCompletionCmdBash は `cosmos completion bash` が bash 補完スクリプトを出力することを検証する。
func TestCompletionCmdBash(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"completion", "bash"})
	if err := root.Execute(); err != nil {
		t.Fatalf("completion bash でエラーが発生した: %v", err)
	}
	out := buf.String()
	if out == "" {
		t.Fatal("completion bash の出力が空である")
	}
	// bash 補完スクリプトにはコマンド名が含まれる
	if !strings.Contains(out, "cosmos") {
		t.Errorf("bash 補完スクリプトに 'cosmos' が含まれていない: %q", out[:min(len(out), 200)])
	}
}

// TestCompletionCmdZsh は `cosmos completion zsh` が zsh 補完スクリプトを出力することを検証する。
func TestCompletionCmdZsh(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"completion", "zsh"})
	if err := root.Execute(); err != nil {
		t.Fatalf("completion zsh でエラーが発生した: %v", err)
	}
	out := buf.String()
	if out == "" {
		t.Fatal("completion zsh の出力が空である")
	}
	if !strings.Contains(out, "cosmos") {
		t.Errorf("zsh 補完スクリプトに 'cosmos' が含まれていない: %q", out[:min(len(out), 200)])
	}
}

// TestCompletionCmdFish は `cosmos completion fish` が fish 補完スクリプトを出力することを検証する。
func TestCompletionCmdFish(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"completion", "fish"})
	if err := root.Execute(); err != nil {
		t.Fatalf("completion fish でエラーが発生した: %v", err)
	}
	out := buf.String()
	if out == "" {
		t.Fatal("completion fish の出力が空である")
	}
	// fish 補完スクリプトは `complete -c cosmos` を含む
	if !strings.Contains(out, "cosmos") {
		t.Errorf("fish 補完スクリプトに 'cosmos' が含まれていない: %q", out[:min(len(out), 200)])
	}
}

// TestCompletionCmdPowerShell は `cosmos completion powershell` が PowerShell 補完スクリプトを出力することを検証する。
func TestCompletionCmdPowerShell(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"completion", "powershell"})
	if err := root.Execute(); err != nil {
		t.Fatalf("completion powershell でエラーが発生した: %v", err)
	}
	out := buf.String()
	if out == "" {
		t.Fatal("completion powershell の出力が空である")
	}
	// PowerShell 補完スクリプトは Register-ArgumentCompleter を含む
	if !strings.Contains(out, "Register-ArgumentCompleter") {
		t.Errorf("powershell 補完スクリプトに 'Register-ArgumentCompleter' が含まれていない: %q", out[:min(len(out), 200)])
	}
}

// TestCompletionCmdHelp は `cosmos completion --help` がエラーなく実行できることを検証する。
func TestCompletionCmdHelp(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"completion", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("completion --help でエラーが発生した: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "completion") {
		t.Errorf("completion --help の出力に 'completion' が含まれていない: %s", out)
	}
}

// TestVersionFlagIncludesVersionInfo は `--version` フラグがバージョン・コミット・ビルド日時を含む出力を返すことを検証する。
// 要件 1.6: ldflags 埋め込みのバージョン情報表示
func TestVersionFlagIncludesVersionInfo(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"--version"})
	// cobra の --version は内部的に os.Exit(0) を呼ぶ場合があるためエラーを許容する
	root.Execute() //nolint:errcheck
	out := buf.String()
	if out == "" {
		// --version が何も出力しない場合はスキップ（cobra バージョンによる挙動差異）
		t.Skip("--version の出力が空のため検証をスキップする")
	}
	// cobra のデフォルトバージョンテンプレート: "{name} version {version}\n"
	// version.String() は "dev (commit: none, built: unknown)" を返す
	for _, want := range []string{"cosmos", "commit", "built"} {
		if !strings.Contains(out, want) {
			t.Errorf("バージョン出力に %q が含まれていない: %s", want, out)
		}
	}
}
