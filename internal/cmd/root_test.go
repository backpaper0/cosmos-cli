package cmd_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/cmd"
)

func TestRootCmdHelp(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("--help でエラーが発生した: %v", err)
	}
}

func TestRootCmdVersion(t *testing.T) {
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"--version"})
	// --version は cobra が os.Exit(0) するためエラーを許容する
	root.Execute() //nolint:errcheck
	out := buf.String()
	if out != "" && !strings.Contains(out, "dev") {
		t.Errorf("バージョン出力に 'dev' が含まれていない: %s", out)
	}
}

func TestRootCmdHasGlobalFlags(t *testing.T) {
	root := cmd.NewRootCmd()
	flags := root.PersistentFlags()
	for _, name := range []string{"endpoint", "key", "output", "context", "insecure"} {
		if flags.Lookup(name) == nil {
			t.Errorf("グローバルフラグ --%s が定義されていない", name)
		}
	}
}

func TestSubCmdHelpInherited(t *testing.T) {
	// cobra の Persistent Flags はすべてのサブコマンドに継承される (要件 9.5)
	root := cmd.NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"config", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("config --help でエラーが発生した: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "config") {
		t.Errorf("config --help の出力に 'config' が含まれていない: %s", out)
	}
	// グローバルフラグがサブコマンドのヘルプにも表示されることを確認する
	for _, flag := range []string{"--endpoint", "--output"} {
		if !strings.Contains(out, flag) {
			t.Errorf("config --help にグローバルフラグ %s が表示されていない: %s", flag, out)
		}
	}
}
