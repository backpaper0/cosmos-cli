package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/spf13/cobra"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
	"github.com/cosmos-cli/cosmos-cli/internal/cmd"
	"github.com/cosmos-cli/cosmos-cli/internal/config"
)

// mockCosmosClient はテスト用の CosmosClient モック
type mockCosmosClient struct{}

func (m *mockCosmosClient) ListDatabases(_ context.Context) ([]client.DatabaseInfo, error) {
	return nil, nil
}
func (m *mockCosmosClient) CreateDatabase(_ context.Context, _ string, _ *int32) error { return nil }
func (m *mockCosmosClient) DeleteDatabase(_ context.Context, _ string) error           { return nil }
func (m *mockCosmosClient) ListContainers(_ context.Context, _ string) ([]client.ContainerInfo, error) {
	return nil, nil
}
func (m *mockCosmosClient) CreateContainer(_ context.Context, _ string, _ client.ContainerProperties) error {
	return nil
}
func (m *mockCosmosClient) DescribeContainer(_ context.Context, _, _ string) (*client.ContainerDetails, error) {
	return nil, nil
}
func (m *mockCosmosClient) DeleteContainer(_ context.Context, _, _ string) error { return nil }
func (m *mockCosmosClient) GetItem(_ context.Context, _, _, _, _ string) (json.RawMessage, error) {
	return nil, nil
}
func (m *mockCosmosClient) CreateItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *mockCosmosClient) UpsertItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *mockCosmosClient) DeleteItem(_ context.Context, _, _, _, _ string) error { return nil }
func (m *mockCosmosClient) Query(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
	return nil, nil
}

// captureState はダミーコマンド実行時の RootContext をキャプチャする
type captureState struct {
	rctx *cmd.RootContext
}

// buildRootWithCapture はファクトリの呼び出しをキャプチャできるルートコマンドを構築する
func buildRootWithCapture(factory cmd.ClientFactory, store config.ConfigStore) (*cobra.Command, *captureState) {
	state := &captureState{}
	root := cmd.NewRootCmdWithOptions(factory, store)
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})

	// RootContext をキャプチャするダミーサブコマンドを追加
	dummyCmd := &cobra.Command{
		Use: "dummy",
		RunE: func(c *cobra.Command, args []string) error {
			state.rctx = cmd.GetRootContext(c)
			return nil
		},
	}
	root.AddCommand(dummyCmd)
	return root, state
}

// TestAuthResolution_CLIFlags は --endpoint / --key フラグが最優先で使われることを確認する (要件 3.2)
func TestAuthResolution_CLIFlags(t *testing.T) {
	var gotEndpoint, gotKey string
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotEndpoint = endpoint
		gotKey = key
		return &mockCosmosClient{}, nil
	}

	root, state := buildRootWithCapture(factory, nil)
	root.SetArgs([]string{"--endpoint", "https://test.documents.azure.com:443/", "--key", "testkey", "dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if gotEndpoint != "https://test.documents.azure.com:443/" {
		t.Errorf("endpoint = %q, want %q", gotEndpoint, "https://test.documents.azure.com:443/")
	}
	if gotKey != "testkey" {
		t.Errorf("key = %q, want %q", gotKey, "testkey")
	}
	if state.rctx == nil || state.rctx.Client == nil {
		t.Error("RootContext.Client が nil")
	}
}

// TestAuthResolution_EnvVars は COSMOS_ENDPOINT / COSMOS_KEY 環境変数が使われることを確認する (要件 3.3)
func TestAuthResolution_EnvVars(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "https://env.documents.azure.com:443/")
	t.Setenv("COSMOS_KEY", "envkey")

	var gotEndpoint, gotKey string
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotEndpoint = endpoint
		gotKey = key
		return &mockCosmosClient{}, nil
	}

	root, state := buildRootWithCapture(factory, nil)
	root.SetArgs([]string{"dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if gotEndpoint != "https://env.documents.azure.com:443/" {
		t.Errorf("endpoint = %q, want %q", gotEndpoint, "https://env.documents.azure.com:443/")
	}
	if gotKey != "envkey" {
		t.Errorf("key = %q, want %q", gotKey, "envkey")
	}
	if state.rctx == nil || state.rctx.Client == nil {
		t.Error("RootContext.Client が nil")
	}
}

// TestAuthResolution_CLIFlagsOverrideEnvVars は CLI フラグが環境変数より優先されることを確認する (要件 3.2, 3.3)
func TestAuthResolution_CLIFlagsOverrideEnvVars(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "https://env.documents.azure.com:443/")
	t.Setenv("COSMOS_KEY", "envkey")

	var gotEndpoint, gotKey string
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotEndpoint = endpoint
		gotKey = key
		return &mockCosmosClient{}, nil
	}

	root, _ := buildRootWithCapture(factory, nil)
	root.SetArgs([]string{"--endpoint", "https://flag.documents.azure.com:443/", "--key", "flagkey", "dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if gotEndpoint != "https://flag.documents.azure.com:443/" {
		t.Errorf("CLI フラグが環境変数に優先されていない: endpoint = %q", gotEndpoint)
	}
	if gotKey != "flagkey" {
		t.Errorf("CLI フラグが環境変数に優先されていない: key = %q", gotKey)
	}
}

// TestAuthResolution_ConfigContext_KeyAuth は設定ファイルのコンテキスト (key 認証) が使われることを確認する (要件 3.2)
func TestAuthResolution_ConfigContext_KeyAuth(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "")
	t.Setenv("COSMOS_KEY", "")

	store := newMockConfigStore()
	_ = store.SetContext("myctx", config.Context{
		Name:     "myctx",
		Endpoint: "https://config.documents.azure.com:443/",
		Key:      "configkey",
		AuthType: "key",
	})
	store.activeContext = "myctx"

	var gotEndpoint, gotKey string
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotEndpoint = endpoint
		gotKey = key
		return &mockCosmosClient{}, nil
	}

	root, state := buildRootWithCapture(factory, store)
	root.SetArgs([]string{"dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if gotEndpoint != "https://config.documents.azure.com:443/" {
		t.Errorf("endpoint = %q, want %q", gotEndpoint, "https://config.documents.azure.com:443/")
	}
	if gotKey != "configkey" {
		t.Errorf("key = %q, want %q", gotKey, "configkey")
	}
	if state.rctx == nil || state.rctx.Client == nil {
		t.Error("RootContext.Client が nil")
	}
}

// TestAuthResolution_ConfigContext_AADAuth は設定ファイルの AAD 認証コンテキストでキーが空になることを確認する (要件 3.4)
func TestAuthResolution_ConfigContext_AADAuth(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "")
	t.Setenv("COSMOS_KEY", "")

	store := newMockConfigStore()
	_ = store.SetContext("aadctx", config.Context{
		Name:     "aadctx",
		Endpoint: "https://aad.documents.azure.com:443/",
		AuthType: "aad",
	})
	store.activeContext = "aadctx"

	var gotEndpoint, gotKey string
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotEndpoint = endpoint
		gotKey = key
		return &mockCosmosClient{}, nil
	}

	root, state := buildRootWithCapture(factory, store)
	root.SetArgs([]string{"dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if gotEndpoint != "https://aad.documents.azure.com:443/" {
		t.Errorf("endpoint = %q, want %q", gotEndpoint, "https://aad.documents.azure.com:443/")
	}
	if gotKey != "" {
		t.Errorf("AAD 認証なのでキーは空のはず: key = %q", gotKey)
	}
	if state.rctx == nil || state.rctx.Client == nil {
		t.Error("RootContext.Client が nil")
	}
}

// TestAuthResolution_NamedContext は --context フラグで指定したコンテキストが使われることを確認する
func TestAuthResolution_NamedContext(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "")
	t.Setenv("COSMOS_KEY", "")

	store := newMockConfigStore()
	_ = store.SetContext("prodctx", config.Context{
		Name:     "prodctx",
		Endpoint: "https://prod.documents.azure.com:443/",
		Key:      "prodkey",
		AuthType: "key",
	})
	_ = store.SetContext("devctx", config.Context{
		Name:     "devctx",
		Endpoint: "https://dev.documents.azure.com:443/",
		Key:      "devkey",
		AuthType: "key",
	})
	store.activeContext = "prodctx"

	var gotEndpoint string
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotEndpoint = endpoint
		return &mockCosmosClient{}, nil
	}

	root, _ := buildRootWithCapture(factory, store)
	root.SetArgs([]string{"--context", "devctx", "dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if gotEndpoint != "https://dev.documents.azure.com:443/" {
		t.Errorf("--context フラグで指定したコンテキストが使われていない: endpoint = %q", gotEndpoint)
	}
}

// TestAuthResolution_EnvVarsOverrideConfig は環境変数が設定ファイルより優先されることを確認する (要件 3.3)
func TestAuthResolution_EnvVarsOverrideConfig(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "https://env.documents.azure.com:443/")
	t.Setenv("COSMOS_KEY", "envkey")

	store := newMockConfigStore()
	_ = store.SetContext("myctx", config.Context{
		Name:     "myctx",
		Endpoint: "https://config.documents.azure.com:443/",
		Key:      "configkey",
		AuthType: "key",
	})
	store.activeContext = "myctx"

	var gotEndpoint string
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotEndpoint = endpoint
		return &mockCosmosClient{}, nil
	}

	root, _ := buildRootWithCapture(factory, store)
	root.SetArgs([]string{"dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if gotEndpoint != "https://env.documents.azure.com:443/" {
		t.Errorf("環境変数がコンフィグより優先されていない: endpoint = %q", gotEndpoint)
	}
}

// TestAuthResolution_NoAuthInfo は接続情報なしの場合にエラーなしで Client が nil になることを確認する
func TestAuthResolution_NoAuthInfo(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "")
	t.Setenv("COSMOS_KEY", "")

	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		t.Error("接続情報なしでファクトリが呼び出された")
		return nil, nil
	}

	root, state := buildRootWithCapture(factory, nil)
	root.SetArgs([]string{"dummy"})

	if err := root.Execute(); err != nil {
		t.Fatalf("接続情報なしの場合はエラーにならないはず: %v", err)
	}

	if state.rctx == nil {
		t.Fatal("RootContext は nil でないはず")
	}
	if state.rctx.Client != nil {
		t.Error("接続情報なしの場合 Client は nil のはず")
	}
}

// TestAuthResolution_ClientCreationError はクライアント生成失敗時に Execute がエラーを返すことを確認する (要件 3.5)
func TestAuthResolution_ClientCreationError(t *testing.T) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return nil, errors.New("接続に失敗しました")
	}

	root, _ := buildRootWithCapture(factory, nil)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"--endpoint", "https://test.documents.azure.com:443/", "--key", "badkey", "dummy"})

	err := root.Execute()
	if err == nil {
		t.Error("クライアント生成エラー時は Execute() がエラーを返すはず")
	}
}

// TestAuthResolution_Insecure は --insecure フラグがファクトリに伝達されることを確認する (要件 3.6)
func TestAuthResolution_Insecure(t *testing.T) {
	var gotInsecure bool
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		gotInsecure = insecure
		return &mockCosmosClient{}, nil
	}

	root, _ := buildRootWithCapture(factory, nil)
	root.SetArgs([]string{
		"--endpoint", "https://localhost:8081/",
		"--key", "emulatorkey",
		"--insecure",
		"dummy",
	})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if !gotInsecure {
		t.Error("--insecure フラグが factory に伝達されていない")
	}
}

// TestAuthResolution_OutputFormatter は --output フラグに応じて Formatter が設定されることを確認する (要件 9.1)
func TestAuthResolution_OutputFormatter(t *testing.T) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return &mockCosmosClient{}, nil
	}

	root, state := buildRootWithCapture(factory, nil)
	root.SetArgs([]string{
		"--endpoint", "https://test.documents.azure.com:443/",
		"--key", "key",
		"--output", "json",
		"dummy",
	})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() エラー: %v", err)
	}

	if state.rctx == nil {
		t.Fatal("RootContext が nil")
	}
	if state.rctx.Formatter == nil {
		t.Error("Formatter が nil")
	}
}

// TestConfigCmdSkipsAuthResolution は config サブコマンドで認証解決がスキップされることを確認する
func TestConfigCmdSkipsAuthResolution(t *testing.T) {
	t.Setenv("COSMOS_ENDPOINT", "")
	t.Setenv("COSMOS_KEY", "")

	// config サブコマンドでは factory が呼ばれないはず
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		t.Error("config サブコマンドでファクトリが呼び出された（スキップされるべき）")
		return nil, nil
	}

	store := newMockConfigStore()
	_ = store.SetContext("myctx", config.Context{
		Name:     "myctx",
		Endpoint: "https://config.documents.azure.com:443/",
		Key:      "configkey",
		AuthType: "key",
	})
	store.activeContext = "myctx"

	root := cmd.NewRootCmdWithOptions(factory, store)
	outBuf := &bytes.Buffer{}
	root.SetOut(outBuf)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"config", "get-contexts"})

	if err := root.Execute(); err != nil {
		t.Fatalf("config get-contexts エラー: %v", err)
	}
}
