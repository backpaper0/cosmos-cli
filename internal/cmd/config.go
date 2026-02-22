package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/cosmos-cli/cosmos-cli/internal/config"
)

// NewConfigCmd は config サブコマンドを生成して返す。
// store には設定の読み書きに使用する ConfigStore を渡す。
func NewConfigCmd(store config.ConfigStore) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "接続コンテキストを管理する",
		Long:  "接続コンテキストの設定・切り替え・一覧表示を行う。",
		// Cosmos DB への接続が不要なため、root の PersistentPreRunE（認証解決）をスキップする。
		// cobra では子コマンドの PersistentPreRunE が定義されている場合、親の PersistentPreRunE は実行されない。
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error { return nil },
	}
	cmd.AddCommand(newSetContextCmd(store))
	cmd.AddCommand(newUseContextCmd(store))
	cmd.AddCommand(newGetContextsCmd(store))
	return cmd
}

// newSetContextCmd は set-context サブコマンドを生成する。
// cosmos config set-context <name> --endpoint <url> [--key <key>] [--auth-type <type>]
func newSetContextCmd(store config.ConfigStore) *cobra.Command {
	var endpoint, key, authType string

	cmd := &cobra.Command{
		Use:   "set-context <name>",
		Short: "接続プロファイルを設定ファイルに保存する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if store == nil {
				return fmt.Errorf("設定ストアを初期化できませんでした")
			}
			name := args[0]
			if endpoint == "" {
				return fmt.Errorf("--endpoint は必須です")
			}

			// --auth-type 未指定の場合は --key の有無で自動決定する
			if authType == "" {
				if key != "" {
					authType = "key"
				} else {
					authType = "aad"
				}
			}

			ctx := config.Context{
				Name:     name,
				Endpoint: endpoint,
				Key:      key,
				AuthType: authType,
			}
			if err := store.SetContext(name, ctx); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "コンテキスト %q を設定しました。\n", name)
			return nil
		},
	}
	cmd.Flags().StringVar(&endpoint, "endpoint", "", "Azure Cosmos DB エンドポイント URL（必須）")
	cmd.Flags().StringVar(&key, "key", "", "Azure Cosmos DB アカウントキー")
	cmd.Flags().StringVar(&authType, "auth-type", "", "認証タイプ (key|aad)")
	return cmd
}

// newUseContextCmd は use-context サブコマンドを生成する。
// cosmos config use-context <name>
func newUseContextCmd(store config.ConfigStore) *cobra.Command {
	return &cobra.Command{
		Use:   "use-context <name>",
		Short: "アクティブコンテキストを切り替える",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if store == nil {
				return fmt.Errorf("設定ストアを初期化できませんでした")
			}
			name := args[0]
			if err := store.UseContext(name); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "アクティブコンテキストを %q に切り替えました。\n", name)
			return nil
		},
	}
}

// newGetContextsCmd は get-contexts サブコマンドを生成する。
// cosmos config get-contexts
func newGetContextsCmd(store config.ConfigStore) *cobra.Command {
	return &cobra.Command{
		Use:   "get-contexts",
		Short: "登録済みコンテキスト一覧を表示する",
		RunE: func(cmd *cobra.Command, args []string) error {
			if store == nil {
				return fmt.Errorf("設定ストアを初期化できませんでした")
			}
			contexts, err := store.ListContexts()
			if err != nil {
				return err
			}

			if len(contexts) == 0 {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "登録済みコンテキストはありません。")
				return nil
			}

			// アクティブコンテキスト名を取得（未設定の場合は空文字列）
			activeName := ""
			if active, err := store.GetActiveContext(); err == nil && active != nil {
				activeName = active.Name
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "  %-20s %-50s %s\n", "NAME", "ENDPOINT", "AUTH-TYPE")
			for _, ctx := range contexts {
				marker := " "
				if ctx.Name == activeName {
					marker = "*"
				}
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s %-20s %-50s %s\n",
					marker, ctx.Name, ctx.Endpoint, ctx.AuthType)
			}
			return nil
		},
	}
}
