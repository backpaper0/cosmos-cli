// Package cmd は cosmos CLI のコマンド定義を提供する。
package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
	"github.com/cosmos-cli/cosmos-cli/internal/config"
	"github.com/cosmos-cli/cosmos-cli/internal/output"
	"github.com/cosmos-cli/cosmos-cli/internal/version"
)

// RootContext はサブコマンドへ DI される実行コンテキスト。
// PersistentPreRunE フックで認証が解決された後に設定される。
type RootContext struct {
	Client    client.CosmosClient
	Formatter output.Formatter
	Output    output.Format
}

// ClientFactory は CosmosClient を生成するファクトリ関数の型。
// テスト時にモック実装を注入できるようにする。
type ClientFactory func(endpoint, key string, insecure bool, stderr io.Writer) (client.CosmosClient, error)

// rctxKey はコブラコンテキストへの RootContext 保存キー
type rctxKey struct{}

// GetRootContext はコマンドコンテキストから RootContext を取り出す。
// サブコマンドの RunE 内で使用する。
func GetRootContext(cmd *cobra.Command) *RootContext {
	if cmd.Context() == nil {
		return nil
	}
	rctx, _ := cmd.Context().Value(rctxKey{}).(*RootContext)
	return rctx
}

// defaultClientFactory は実際の CosmosClient を生成するデフォルト実装。
var defaultClientFactory ClientFactory = func(endpoint, key string, insecure bool, stderr io.Writer) (client.CosmosClient, error) {
	if insecure {
		return client.NewInsecureClient(endpoint, key, stderr)
	}
	return client.NewClient(endpoint, key)
}

// NewRootCmd は cobra の root コマンドを生成して返す。
func NewRootCmd() *cobra.Command {
	var cfgStore config.ConfigStore
	if s, err := config.NewFileStore(defaultConfigPath()); err == nil {
		cfgStore = s
	}
	return NewRootCmdWithOptions(defaultClientFactory, cfgStore)
}

// NewRootCmdWithFactory はカスタム ClientFactory を使って root コマンドを生成する。
// テスト時にモッククライアントを注入するために使用する。
func NewRootCmdWithFactory(factory ClientFactory) *cobra.Command {
	var cfgStore config.ConfigStore
	if s, err := config.NewFileStore(defaultConfigPath()); err == nil {
		cfgStore = s
	}
	return NewRootCmdWithOptions(factory, cfgStore)
}

// NewRootCmdWithOptions はファクトリと設定ストアの両方を指定して root コマンドを生成する。
// テスト時にモッククライアントとモック設定ストアの両方を注入するために使用する。
func NewRootCmdWithOptions(factory ClientFactory, store config.ConfigStore) *cobra.Command {
	root := &cobra.Command{
		Use:   "cosmos",
		Short: "Azure Cosmos DB を操作する CLI ツール",
		Long: `cosmos は Azure Cosmos DB NoSQL API のリソース（データベース・コンテナ・ドキュメント・クエリ）を
ターミナルから効率的に管理・操作するためのシングルバイナリ CLI ツールです。`,
		Version:      version.String(),
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return resolveAuth(cmd, store, factory)
		},
	}

	// グローバル永続フラグ (要件 1.2, 9.5)
	pf := root.PersistentFlags()
	pf.String("endpoint", "", "Azure Cosmos DB エンドポイント URL")
	pf.String("key", "", "Azure Cosmos DB アカウントキー")
	pf.String("output", "pretty", "出力フォーマット (pretty|json|table|yaml)")
	pf.String("context", "", "使用するコンテキスト名")
	pf.Bool("insecure", false, "TLS 検証をスキップする（エミュレーター専用）")

	// 設定管理コマンドを登録する (要件 4.2, 4.3, 4.4)
	root.AddCommand(NewConfigCmd(store))

	// データベース操作コマンドを登録する (要件 5.1–5.6)
	root.AddCommand(NewDatabaseCmd())

	// コンテナ操作コマンドを登録する (要件 6.1–6.5)
	root.AddCommand(NewContainerCmd())

	// アイテム操作コマンドを登録する (要件 7.1–7.5)
	root.AddCommand(NewItemCmd())

	// クエリ実行コマンドを登録する (要件 8.1–8.5)
	root.AddCommand(NewQueryCmd())

	return root
}

// resolveAuth は認証優先順位に従って CosmosClient を生成し、RootContext をコマンドコンテキストに格納する。
// 優先順位: CLI フラグ → 環境変数（COSMOS_ENDPOINT / COSMOS_KEY）→ 設定ファイルコンテキスト → DefaultAzureCredential
func resolveAuth(cmd *cobra.Command, store config.ConfigStore, factory ClientFactory) error {
	// 出力フォーマットを解決して Formatter を生成する (要件 9.1–9.4)
	outputStr, _ := cmd.Root().PersistentFlags().GetString("output")
	format, err := output.ParseFormat(outputStr)
	if err != nil {
		return err
	}

	rctx := &RootContext{
		Output:    format,
		Formatter: output.New(format, cmd.OutOrStdout(), cmd.ErrOrStderr()),
	}

	// 認証情報（エンドポイント + キー）を優先順位に従って解決する
	insecure, _ := cmd.Root().PersistentFlags().GetBool("insecure")
	endpoint, key := resolveEndpointKey(cmd, store)

	if endpoint != "" {
		// エンドポイントが解決できた場合のみクライアントを生成する (要件 3.2, 3.4, 3.5)
		c, err := factory(endpoint, key, insecure, cmd.ErrOrStderr())
		if err != nil {
			return fmt.Errorf("接続に失敗しました: %w", err)
		}
		rctx.Client = c
	}

	// RootContext をコマンドコンテキストに格納してサブコマンドから参照できるようにする
	ctx := context.WithValue(cmd.Context(), rctxKey{}, rctx)
	cmd.SetContext(ctx)

	return nil
}

// resolveEndpointKey は認証優先順位に従ってエンドポイントとキーを返す。
// 優先順位: CLI フラグ → 環境変数（COSMOS_ENDPOINT / COSMOS_KEY）→ 設定ファイルコンテキスト
func resolveEndpointKey(cmd *cobra.Command, store config.ConfigStore) (endpoint, key string) {
	rootFlags := cmd.Root().PersistentFlags()

	// 1. CLI フラグ (最優先) (要件 3.2)
	if ep, _ := rootFlags.GetString("endpoint"); ep != "" {
		endpoint = ep
		key, _ = rootFlags.GetString("key")
		return
	}

	// 2. 環境変数 (要件 3.3)
	if ep := os.Getenv("COSMOS_ENDPOINT"); ep != "" {
		endpoint = ep
		key = os.Getenv("COSMOS_KEY")
		return
	}

	// 3. 設定ファイルコンテキスト (要件 4.1–4.6)
	if store == nil {
		return
	}

	var ctx *config.Context
	if ctxName, _ := rootFlags.GetString("context"); ctxName != "" {
		// --context フラグで指定したコンテキストを使用する
		ctx, _ = store.GetContext(ctxName)
	} else {
		// アクティブコンテキストを使用する
		ctx, _ = store.GetActiveContext()
	}

	if ctx != nil {
		endpoint = ctx.Endpoint
		if ctx.AuthType == "key" {
			key = ctx.Key
		}
		// auth-type が "aad" の場合はキーを空にして DefaultAzureCredential を使用 (要件 3.4)
	}

	return
}

// defaultConfigPath は設定ファイルのデフォルトパスを返す。
// XDG_CONFIG_HOME / AppData を優先し、フォールバックとして ~/.config を使用する。
func defaultConfigPath() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "cosmos", "config.yaml")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "cosmos", "config.yaml")
	}
	return filepath.Join(".config", "cosmos", "config.yaml")
}
