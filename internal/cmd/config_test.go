package cmd_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/cmd"
	"github.com/cosmos-cli/cosmos-cli/internal/config"
)

// mockConfigStore は config.ConfigStore のモック実装
type mockConfigStore struct {
	contexts      map[string]config.Context
	activeContext string
	forcedErr     error
}

func newMockConfigStore() *mockConfigStore {
	return &mockConfigStore{
		contexts: make(map[string]config.Context),
	}
}

func (m *mockConfigStore) GetActiveContext() (*config.Context, error) {
	if m.forcedErr != nil {
		return nil, m.forcedErr
	}
	if m.activeContext == "" {
		return nil, fmt.Errorf("アクティブなコンテキストが設定されていません")
	}
	ctx, ok := m.contexts[m.activeContext]
	if !ok {
		return nil, fmt.Errorf("コンテキストが見つかりません: %q", m.activeContext)
	}
	return &ctx, nil
}

func (m *mockConfigStore) GetContext(name string) (*config.Context, error) {
	if m.forcedErr != nil {
		return nil, m.forcedErr
	}
	ctx, ok := m.contexts[name]
	if !ok {
		return nil, fmt.Errorf("コンテキストが見つかりません: %q", name)
	}
	return &ctx, nil
}

func (m *mockConfigStore) SetContext(name string, ctx config.Context) error {
	if m.forcedErr != nil {
		return m.forcedErr
	}
	ctx.Name = name
	m.contexts[name] = ctx
	return nil
}

func (m *mockConfigStore) UseContext(name string) error {
	if m.forcedErr != nil {
		return m.forcedErr
	}
	if _, ok := m.contexts[name]; !ok {
		return fmt.Errorf("コンテキストが見つかりません: %q", name)
	}
	m.activeContext = name
	return nil
}

func (m *mockConfigStore) ListContexts() ([]config.Context, error) {
	if m.forcedErr != nil {
		return nil, m.forcedErr
	}
	result := make([]config.Context, 0, len(m.contexts))
	for _, ctx := range m.contexts {
		result = append(result, ctx)
	}
	return result, nil
}

// runConfigCmd はコマンドを実行し、stdout の内容とエラーを返すヘルパー
func runConfigCmd(store config.ConfigStore, args ...string) (string, error) {
	configCmd := cmd.NewConfigCmd(store)
	configCmd.SilenceErrors = true
	configCmd.SilenceUsage = true
	buf := &bytes.Buffer{}
	configCmd.SetOut(buf)
	configCmd.SetErr(&bytes.Buffer{})
	configCmd.SetArgs(args)
	err := configCmd.Execute()
	return buf.String(), err
}

// TestConfigSetContext_Success はコンテキストをキー認証で正常に設定できることを確認する
func TestConfigSetContext_Success(t *testing.T) {
	store := newMockConfigStore()
	out, err := runConfigCmd(store,
		"set-context", "myctx",
		"--endpoint", "https://myaccount.documents.azure.com:443/",
		"--key", "mykey",
	)
	if err != nil {
		t.Fatalf("set-context error = %v", err)
	}
	if !strings.Contains(out, "myctx") {
		t.Errorf("出力にコンテキスト名が含まれていない: %q", out)
	}

	ctx, err := store.GetContext("myctx")
	if err != nil {
		t.Fatalf("GetContext() error = %v", err)
	}
	if ctx.Endpoint != "https://myaccount.documents.azure.com:443/" {
		t.Errorf("endpoint = %q, want %q", ctx.Endpoint, "https://myaccount.documents.azure.com:443/")
	}
	if ctx.Key != "mykey" {
		t.Errorf("key = %q, want %q", ctx.Key, "mykey")
	}
	if ctx.AuthType != "key" {
		t.Errorf("auth-type = %q, want %q", ctx.AuthType, "key")
	}
}

// TestConfigSetContext_AADAuthType はキーなしで設定するとAAD認証になることを確認する
func TestConfigSetContext_AADAuthType(t *testing.T) {
	store := newMockConfigStore()
	_, err := runConfigCmd(store,
		"set-context", "aadctx",
		"--endpoint", "https://myaccount.documents.azure.com:443/",
	)
	if err != nil {
		t.Fatalf("set-context error = %v", err)
	}

	ctx, err := store.GetContext("aadctx")
	if err != nil {
		t.Fatalf("GetContext() error = %v", err)
	}
	if ctx.AuthType != "aad" {
		t.Errorf("auth-type = %q, want %q", ctx.AuthType, "aad")
	}
}

// TestConfigSetContext_MissingEndpoint は --endpoint が未指定の場合にエラーを返すことを確認する
func TestConfigSetContext_MissingEndpoint(t *testing.T) {
	store := newMockConfigStore()
	_, err := runConfigCmd(store, "set-context", "myctx")
	if err == nil {
		t.Error("--endpoint 未指定で set-context を実行するとエラーが返るはず")
	}
}

// TestConfigUseContext_Success は正常にアクティブコンテキストを切り替えられることを確認する
func TestConfigUseContext_Success(t *testing.T) {
	store := newMockConfigStore()
	_ = store.SetContext("myctx", config.Context{
		Name:     "myctx",
		Endpoint: "https://myaccount.documents.azure.com:443/",
		AuthType: "aad",
	})

	out, err := runConfigCmd(store, "use-context", "myctx")
	if err != nil {
		t.Fatalf("use-context error = %v", err)
	}
	if !strings.Contains(out, "myctx") {
		t.Errorf("出力にコンテキスト名が含まれていない: %q", out)
	}
	if store.activeContext != "myctx" {
		t.Errorf("activeContext = %q, want %q", store.activeContext, "myctx")
	}
}

// TestConfigUseContext_NotFound は存在しないコンテキストへの切り替えでエラーを返すことを確認する
func TestConfigUseContext_NotFound(t *testing.T) {
	store := newMockConfigStore()
	_, err := runConfigCmd(store, "use-context", "nonexistent")
	if err == nil {
		t.Error("存在しないコンテキストを use-context するとエラーが返るはず")
	}
}

// TestConfigGetContexts_Empty はコンテキストが未登録の場合にメッセージを表示することを確認する
func TestConfigGetContexts_Empty(t *testing.T) {
	store := newMockConfigStore()
	out, err := runConfigCmd(store, "get-contexts")
	if err != nil {
		t.Fatalf("get-contexts error = %v", err)
	}
	if !strings.Contains(out, "ありません") {
		t.Errorf("コンテキスト未登録時のメッセージが出力されていない: %q", out)
	}
}

// TestConfigGetContexts_WithContexts はコンテキスト一覧を表示できることを確認する
func TestConfigGetContexts_WithContexts(t *testing.T) {
	store := newMockConfigStore()
	_ = store.SetContext("prod", config.Context{
		Name:     "prod",
		Endpoint: "https://prod.documents.azure.com:443/",
		Key:      "prodkey",
		AuthType: "key",
	})

	out, err := runConfigCmd(store, "get-contexts")
	if err != nil {
		t.Fatalf("get-contexts error = %v", err)
	}
	if !strings.Contains(out, "prod") {
		t.Errorf("出力にコンテキスト名 'prod' が含まれていない: %q", out)
	}
	if !strings.Contains(out, "https://prod.documents.azure.com:443/") {
		t.Errorf("出力にエンドポイントが含まれていない: %q", out)
	}
}

// TestConfigGetContexts_WithActiveContext はアクティブコンテキストが '*' でマークされることを確認する
func TestConfigGetContexts_WithActiveContext(t *testing.T) {
	store := newMockConfigStore()
	_ = store.SetContext("myctx", config.Context{
		Name:     "myctx",
		Endpoint: "https://myaccount.documents.azure.com:443/",
		AuthType: "aad",
	})
	store.activeContext = "myctx"

	out, err := runConfigCmd(store, "get-contexts")
	if err != nil {
		t.Fatalf("get-contexts error = %v", err)
	}
	if !strings.Contains(out, "*") {
		t.Errorf("アクティブコンテキストが '*' でマークされていない: %q", out)
	}
}
