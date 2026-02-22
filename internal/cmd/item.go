package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
)

// NewItemCmd は item サブコマンドグループを生成して返す。(要件 7.1–7.5)
func NewItemCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "item",
		Short: "ドキュメント操作を行う",
		Long:  "Azure Cosmos DB のドキュメントの取得・作成・upsert・削除を行う。",
	}
	c.AddCommand(newItemGetCmd())
	c.AddCommand(newItemCreateCmd())
	c.AddCommand(newItemUpsertCmd())
	c.AddCommand(newItemDeleteCmd())
	return c
}

// readBody は --body フラグ値からドキュメントを読み込む。
// 値が "@" で始まる場合はファイルパスとして読み込み、それ以外は JSON 文字列として扱う。
// 読み込んだ JSON の妥当性も検証する。
func readBody(body string) (json.RawMessage, error) {
	var data []byte

	if strings.HasPrefix(body, "@") {
		path := body[1:]
		var err error
		data, err = os.ReadFile(path) //nolint:gosec // ユーザーが明示的に指定したファイルパス
		if err != nil {
			return nil, fmt.Errorf("ファイルの読み込みに失敗しました (%s): %w", path, err)
		}
	} else {
		data = []byte(body)
	}

	// JSON 妥当性チェック
	if !json.Valid(data) {
		return nil, fmt.Errorf("無効な JSON です: %q", string(data))
	}

	return json.RawMessage(data), nil
}

// newItemGetCmd は item get サブコマンドを生成する。
// cosmos item get --database <db> --container <c> --id <id> --partition-key <pk> でドキュメントを取得する。(要件 7.1)
func newItemGetCmd() *cobra.Command {
	var database, container, itemID, partitionKey string

	c := &cobra.Command{
		Use:   "get",
		Short: "ドキュメントを取得する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			rctx.Formatter.StartProgress(fmt.Sprintf("ドキュメント %q を取得中", itemID))
			doc, err := rctx.Client.GetItem(cmd.Context(), database, container, itemID, partitionKey)
			rctx.Formatter.StopProgress()
			if err != nil {
				// 404 Not Found は専用メッセージを返す (要件 7.5)
				if cosErr, ok := err.(*client.CosmosError); ok && cosErr.StatusCode == 404 {
					return fmt.Errorf("ドキュメントが見つかりません（404）: id=%q", itemID)
				}
				return err
			}

			return rctx.Formatter.Print(doc)
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&container, "container", "", "コンテナ名（必須）")
	c.Flags().StringVar(&itemID, "id", "", "ドキュメント ID（必須）")
	c.Flags().StringVar(&partitionKey, "partition-key", "", "パーティションキー値（必須）")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("container")
	_ = c.MarkFlagRequired("id")
	_ = c.MarkFlagRequired("partition-key")
	return c
}

// newItemCreateCmd は item create サブコマンドを生成する。
// cosmos item create --database <db> --container <c> --body <json> でドキュメントを作成する。(要件 7.2)
// --body には JSON 文字列または "@file.json" 形式のファイルパスを指定できる。
// --partition-key を省略した場合は body 内の "id" フィールドを使用する（後方互換）。
func newItemCreateCmd() *cobra.Command {
	var database, container, body, partitionKey string

	c := &cobra.Command{
		Use:   "create",
		Short: "ドキュメントを作成する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			item, err := readBody(body)
			if err != nil {
				return err
			}

			rctx.Formatter.StartProgress("ドキュメントを作成中")
			err = rctx.Client.CreateItem(cmd.Context(), database, container, item, partitionKey)
			rctx.Formatter.StopProgress()
			if err != nil {
				return err
			}

			rctx.Formatter.PrintMessage("ドキュメントを作成しました。")
			return nil
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&container, "container", "", "コンテナ名（必須）")
	c.Flags().StringVar(&body, "body", "", "JSON ドキュメント、または '@file.json' 形式のファイルパス（必須）")
	c.Flags().StringVar(&partitionKey, "partition-key", "", "パーティションキー値（省略時は body 内の id フィールドを使用）")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("container")
	_ = c.MarkFlagRequired("body")
	return c
}

// newItemUpsertCmd は item upsert サブコマンドを生成する。
// cosmos item upsert --database <db> --container <c> --body <json> でドキュメントを upsert する。(要件 7.3)
// --body には JSON 文字列または "@file.json" 形式のファイルパスを指定できる。
// --partition-key を省略した場合は body 内の "id" フィールドを使用する（後方互換）。
func newItemUpsertCmd() *cobra.Command {
	var database, container, body, partitionKey string

	c := &cobra.Command{
		Use:   "upsert",
		Short: "ドキュメントを upsert する（存在すれば更新、なければ作成）",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			item, err := readBody(body)
			if err != nil {
				return err
			}

			rctx.Formatter.StartProgress("ドキュメントを upsert 中")
			err = rctx.Client.UpsertItem(cmd.Context(), database, container, item, partitionKey)
			rctx.Formatter.StopProgress()
			if err != nil {
				return err
			}

			rctx.Formatter.PrintMessage("ドキュメントを upsert しました。")
			return nil
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&container, "container", "", "コンテナ名（必須）")
	c.Flags().StringVar(&body, "body", "", "JSON ドキュメント、または '@file.json' 形式のファイルパス（必須）")
	c.Flags().StringVar(&partitionKey, "partition-key", "", "パーティションキー値（省略時は body 内の id フィールドを使用）")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("container")
	_ = c.MarkFlagRequired("body")
	return c
}

// newItemDeleteCmd は item delete サブコマンドを生成する。
// cosmos item delete --database <db> --container <c> --id <id> --partition-key <pk> でドキュメントを削除する。(要件 7.4)
func newItemDeleteCmd() *cobra.Command {
	var database, container, itemID, partitionKey string

	c := &cobra.Command{
		Use:   "delete",
		Short: "ドキュメントを削除する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			rctx.Formatter.StartProgress(fmt.Sprintf("ドキュメント %q を削除中", itemID))
			err := rctx.Client.DeleteItem(cmd.Context(), database, container, itemID, partitionKey)
			rctx.Formatter.StopProgress()
			if err != nil {
				// 404 Not Found は専用メッセージを返す (要件 7.5)
				if cosErr, ok := err.(*client.CosmosError); ok && cosErr.StatusCode == 404 {
					return fmt.Errorf("ドキュメントが見つかりません（404）: id=%q", itemID)
				}
				return err
			}

			rctx.Formatter.PrintMessage(fmt.Sprintf("ドキュメント %q を削除しました。", itemID))
			return nil
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&container, "container", "", "コンテナ名（必須）")
	c.Flags().StringVar(&itemID, "id", "", "ドキュメント ID（必須）")
	c.Flags().StringVar(&partitionKey, "partition-key", "", "パーティションキー値（必須）")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("container")
	_ = c.MarkFlagRequired("id")
	_ = c.MarkFlagRequired("partition-key")
	return c
}
