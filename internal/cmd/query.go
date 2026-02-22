package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// NewQueryCmd は query サブコマンドを生成して返す。(要件 8.1–8.5)
func NewQueryCmd() *cobra.Command {
	var database, container, queryStr, queryFile string

	c := &cobra.Command{
		Use:   "query",
		Short: "SQL クエリを実行する",
		Long:  "Azure Cosmos DB コンテナに対して SQL クエリを実行し、結果を JSON 配列で出力する。",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			// --query と --query-file の相互排他チェック (要件 8.3)
			queryProvided := cmd.Flags().Changed("query")
			fileProvided := cmd.Flags().Changed("query-file")

			if queryProvided && fileProvided {
				return fmt.Errorf("--query と --query-file は同時に指定できません")
			}

			// クエリ文字列の解決: --query-file → --query の優先順位 (要件 8.3)
			var resolvedQuery string
			switch {
			case fileProvided:
				data, err := os.ReadFile(queryFile) //nolint:gosec // ユーザーが明示的に指定したファイルパス
				if err != nil {
					return fmt.Errorf("クエリファイルの読み込みに失敗しました (%s): %w", queryFile, err)
				}
				resolvedQuery = strings.TrimSpace(string(data))
			case queryProvided:
				resolvedQuery = queryStr
			default:
				return fmt.Errorf("--query または --query-file のいずれかを指定してください")
			}

			rctx.Formatter.StartProgress("クエリを実行中")
			results, err := rctx.Client.Query(cmd.Context(), database, container, resolvedQuery)
			rctx.Formatter.StopProgress()
			if err != nil {
				return err
			}

			// []json.RawMessage を []interface{} に変換して PrintList に渡す (要件 8.1)
			items := make([]interface{}, len(results))
			for i, r := range results {
				items[i] = r
			}
			return rctx.Formatter.PrintList(items)
		},
	}

	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&container, "container", "", "コンテナ名（必須）")
	c.Flags().StringVar(&queryStr, "query", "", "実行する SQL クエリ")
	c.Flags().StringVar(&queryFile, "query-file", "", "SQL クエリを読み込むファイルパス")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("container")

	return c
}
