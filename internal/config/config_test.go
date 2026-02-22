package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/config"
)

// setupTempDir はテスト用の一時ディレクトリを作成し、クリーンアップ関数を返す
func setupTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return dir
}

// TestNewFileStore_CreatesDirectoryIfNotExists は設定ディレクトリが存在しない場合に自動作成されることを確認する
func TestNewFileStore_CreatesDirectoryIfNotExists(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "subdir", "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v, want nil", err)
	}
	if store == nil {
		t.Fatal("NewFileStore() returned nil store")
	}

	// ディレクトリが作成されていることを確認
	if _, err := os.Stat(filepath.Dir(configPath)); os.IsNotExist(err) {
		t.Error("directory was not created")
	}
}

// TestNewFileStore_EmptyConfigWhenFileNotExists は設定ファイルが存在しない場合に空の設定で起動することを確認する
func TestNewFileStore_EmptyConfigWhenFileNotExists(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v, want nil", err)
	}

	contexts, err := store.ListContexts()
	if err != nil {
		t.Fatalf("ListContexts() error = %v, want nil", err)
	}
	if len(contexts) != 0 {
		t.Errorf("ListContexts() len = %d, want 0", len(contexts))
	}
}

// TestSetContext_StoresContext はコンテキストを設定ファイルに保存できることを確認する
func TestSetContext_StoresContext(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	ctx := config.Context{
		Name:     "production",
		Endpoint: "https://my-account.documents.azure.com:443/",
		Key:      "mykey",
		AuthType: "key",
	}
	if err := store.SetContext("production", ctx); err != nil {
		t.Fatalf("SetContext() error = %v", err)
	}

	got, err := store.GetContext("production")
	if err != nil {
		t.Fatalf("GetContext() error = %v", err)
	}
	if got.Name != "production" {
		t.Errorf("GetContext().Name = %q, want %q", got.Name, "production")
	}
	if got.Endpoint != ctx.Endpoint {
		t.Errorf("GetContext().Endpoint = %q, want %q", got.Endpoint, ctx.Endpoint)
	}
	if got.Key != ctx.Key {
		t.Errorf("GetContext().Key = %q, want %q", got.Key, ctx.Key)
	}
	if got.AuthType != ctx.AuthType {
		t.Errorf("GetContext().AuthType = %q, want %q", got.AuthType, ctx.AuthType)
	}
}

// TestSetContext_UpdatesExistingContext は既存コンテキストを上書きできることを確認する
func TestSetContext_UpdatesExistingContext(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	ctx := config.Context{
		Name:     "dev",
		Endpoint: "https://dev.documents.azure.com:443/",
		Key:      "oldkey",
		AuthType: "key",
	}
	if err := store.SetContext("dev", ctx); err != nil {
		t.Fatalf("SetContext() first error = %v", err)
	}

	ctx.Key = "newkey"
	if err := store.SetContext("dev", ctx); err != nil {
		t.Fatalf("SetContext() second error = %v", err)
	}

	got, err := store.GetContext("dev")
	if err != nil {
		t.Fatalf("GetContext() error = %v", err)
	}
	if got.Key != "newkey" {
		t.Errorf("GetContext().Key = %q, want %q", got.Key, "newkey")
	}
}

// TestGetContext_ReturnsErrorForMissingContext は存在しないコンテキストへのアクセスでエラーを返すことを確認する
func TestGetContext_ReturnsErrorForMissingContext(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	_, err = store.GetContext("nonexistent")
	if err == nil {
		t.Error("GetContext() expected error for missing context, got nil")
	}
}

// TestUseContext_SetsActiveContext はアクティブコンテキストを切り替えられることを確認する
func TestUseContext_SetsActiveContext(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	ctx := config.Context{
		Name:     "staging",
		Endpoint: "https://staging.documents.azure.com:443/",
		AuthType: "aad",
	}
	if err := store.SetContext("staging", ctx); err != nil {
		t.Fatalf("SetContext() error = %v", err)
	}

	if err := store.UseContext("staging"); err != nil {
		t.Fatalf("UseContext() error = %v", err)
	}

	active, err := store.GetActiveContext()
	if err != nil {
		t.Fatalf("GetActiveContext() error = %v", err)
	}
	if active.Name != "staging" {
		t.Errorf("GetActiveContext().Name = %q, want %q", active.Name, "staging")
	}
}

// TestUseContext_ReturnsErrorForMissingContext は存在しないコンテキストへの切り替えでエラーを返すことを確認する
func TestUseContext_ReturnsErrorForMissingContext(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	err = store.UseContext("nonexistent")
	if err == nil {
		t.Error("UseContext() expected error for missing context, got nil")
	}
}

// TestGetActiveContext_ReturnsErrorWhenNoActiveContext はアクティブコンテキストが未設定の場合にエラーを返すことを確認する
func TestGetActiveContext_ReturnsErrorWhenNoActiveContext(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	_, err = store.GetActiveContext()
	if err == nil {
		t.Error("GetActiveContext() expected error when no active context, got nil")
	}
}

// TestListContexts_ReturnsAllContexts は全コンテキストを一覧表示できることを確認する
func TestListContexts_ReturnsAllContexts(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	ctx1 := config.Context{Name: "prod", Endpoint: "https://prod.documents.azure.com:443/", AuthType: "key", Key: "k1"}
	ctx2 := config.Context{Name: "dev", Endpoint: "https://dev.documents.azure.com:443/", AuthType: "aad"}

	if err := store.SetContext("prod", ctx1); err != nil {
		t.Fatalf("SetContext(prod) error = %v", err)
	}
	if err := store.SetContext("dev", ctx2); err != nil {
		t.Fatalf("SetContext(dev) error = %v", err)
	}

	contexts, err := store.ListContexts()
	if err != nil {
		t.Fatalf("ListContexts() error = %v", err)
	}
	if len(contexts) != 2 {
		t.Errorf("ListContexts() len = %d, want 2", len(contexts))
	}
}

// TestSetContext_FilePermission は設定ファイルが 0600 パーミッションで保存されることを確認する
func TestSetContext_FilePermission(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	ctx := config.Context{
		Name:     "test",
		Endpoint: "https://test.documents.azure.com:443/",
		Key:      "secretkey",
		AuthType: "key",
	}
	if err := store.SetContext("test", ctx); err != nil {
		t.Fatalf("SetContext() error = %v", err)
	}

	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("os.Stat() error = %v", err)
	}
	perm := info.Mode().Perm()
	if perm != 0o600 {
		t.Errorf("file permission = %o, want %o", perm, 0o600)
	}
}

// TestSetContext_PersistsToDisk はデータが永続化されることを確認する（新しい FileStore インスタンスで読み込める）
func TestSetContext_PersistsToDisk(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	// 最初のインスタンスで書き込む
	store1, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}
	ctx := config.Context{
		Name:     "persistent",
		Endpoint: "https://persistent.documents.azure.com:443/",
		Key:      "persistentkey",
		AuthType: "key",
	}
	if err := store1.SetContext("persistent", ctx); err != nil {
		t.Fatalf("SetContext() error = %v", err)
	}

	// 新しいインスタンスで読み込む
	store2, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() (second) error = %v", err)
	}
	got, err := store2.GetContext("persistent")
	if err != nil {
		t.Fatalf("GetContext() error = %v", err)
	}
	if got.Endpoint != ctx.Endpoint {
		t.Errorf("GetContext().Endpoint = %q, want %q", got.Endpoint, ctx.Endpoint)
	}
}

// TestUseContext_PersistsToDisk はアクティブコンテキストの変更が永続化されることを確認する
func TestUseContext_PersistsToDisk(t *testing.T) {
	dir := setupTempDir(t)
	configPath := filepath.Join(dir, "config.yaml")

	store1, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}
	ctx := config.Context{Name: "ctx1", Endpoint: "https://ctx1.documents.azure.com:443/", AuthType: "aad"}
	if err := store1.SetContext("ctx1", ctx); err != nil {
		t.Fatalf("SetContext() error = %v", err)
	}
	if err := store1.UseContext("ctx1"); err != nil {
		t.Fatalf("UseContext() error = %v", err)
	}

	// 新しいインスタンスで確認
	store2, err := config.NewFileStore(configPath)
	if err != nil {
		t.Fatalf("NewFileStore() (second) error = %v", err)
	}
	active, err := store2.GetActiveContext()
	if err != nil {
		t.Fatalf("GetActiveContext() error = %v", err)
	}
	if active.Name != "ctx1" {
		t.Errorf("GetActiveContext().Name = %q, want %q", active.Name, "ctx1")
	}
}
