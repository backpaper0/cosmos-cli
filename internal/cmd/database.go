package cmd

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
)

// NewDatabaseCmd は database サブコマンドグループを生成して返す。(要件 5.1–5.6)
func NewDatabaseCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "database",
		Short: "データベース操作を行う",
		Long:  "Azure Cosmos DB のデータベースの一覧表示・作成・削除を行う。",
	}
	c.AddCommand(newDatabaseListCmd())
	c.AddCommand(newDatabaseCreateCmd())
	c.AddCommand(newDatabaseDeleteCmd())
	return c
}

// newDatabaseListCmd は database list サブコマンドを生成する。
// cosmos database list でデータベース一覧（ID・スループット設定）を出力する。(要件 5.1)
func newDatabaseListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "データベース一覧を表示する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			rctx.Formatter.StartProgress("データベース一覧を取得中")
			databases, err := rctx.Client.ListDatabases(cmd.Context())
			rctx.Formatter.StopProgress()
			if err != nil {
				return err
			}

			items := make([]interface{}, len(databases))
			for i, db := range databases {
				items[i] = db
			}
			return rctx.Formatter.PrintList(items)
		},
	}
}

// newDatabaseCreateCmd は database create サブコマンドを生成する。
// cosmos database create <name> [--throughput <RU>] でデータベースを作成する。(要件 5.2)
func newDatabaseCreateCmd() *cobra.Command {
	var throughput int32

	c := &cobra.Command{
		Use:   "create <name>",
		Short: "データベースを作成する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			name := args[0]
			var tp *int32
			if cmd.Flags().Changed("throughput") {
				tp = &throughput
			}

			rctx.Formatter.StartProgress(fmt.Sprintf("データベース %q を作成中", name))
			err := rctx.Client.CreateDatabase(cmd.Context(), name, tp)
			rctx.Formatter.StopProgress()
			if err != nil {
				return err
			}

			rctx.Formatter.PrintMessage(fmt.Sprintf("データベース %q を作成しました。", name))
			return nil
		},
	}
	c.Flags().Int32Var(&throughput, "throughput", 0, "スループット (RU/s)")
	return c
}

// newDatabaseDeleteCmd は database delete サブコマンドを生成する。
// cosmos database delete <name> で削除確認プロンプトを表示し、確認後に削除する。
// --yes で確認をスキップできる。(要件 5.3, 5.4, 5.5)
func newDatabaseDeleteCmd() *cobra.Command {
	var yes bool

	c := &cobra.Command{
		Use:   "delete <name>",
		Short: "データベースを削除する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			name := args[0]

			if !yes {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "データベース %q を削除しますか？ (yes/no): ", name)
				scanner := bufio.NewScanner(cmd.InOrStdin())
				if scanner.Scan() {
					answer := strings.TrimSpace(scanner.Text())
					if answer != "yes" && answer != "y" {
						rctx.Formatter.PrintMessage("削除を中止しました。")
						return nil
					}
				}
			}

			rctx.Formatter.StartProgress(fmt.Sprintf("データベース %q を削除中", name))
			err := rctx.Client.DeleteDatabase(cmd.Context(), name)
			rctx.Formatter.StopProgress()
			if err != nil {
				// 404 Not Found は専用メッセージを返す (要件 5.5)
				if cosErr, ok := err.(*client.CosmosError); ok && cosErr.StatusCode == 404 {
					return fmt.Errorf("データベースが見つかりません: %q", name)
				}
				return err
			}

			rctx.Formatter.PrintMessage(fmt.Sprintf("データベース %q を削除しました。", name))
			return nil
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "確認プロンプトをスキップする")
	return c
}
