package cmd

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
)

// NewContainerCmd は container サブコマンドグループを生成して返す。(要件 6.1–6.5)
func NewContainerCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "container",
		Short: "コンテナ操作を行う",
		Long:  "Azure Cosmos DB のコンテナの一覧表示・作成・詳細表示・削除を行う。",
	}
	c.AddCommand(newContainerListCmd())
	c.AddCommand(newContainerCreateCmd())
	c.AddCommand(newContainerDescribeCmd())
	c.AddCommand(newContainerDeleteCmd())
	return c
}

// newContainerListCmd は container list サブコマンドを生成する。
// cosmos container list --database <db> でコンテナ一覧（ID・パーティションキー・スループット）を出力する。(要件 6.1)
func newContainerListCmd() *cobra.Command {
	var database string

	c := &cobra.Command{
		Use:   "list",
		Short: "コンテナ一覧を表示する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			rctx.Formatter.StartProgress("コンテナ一覧を取得中")
			containers, err := rctx.Client.ListContainers(cmd.Context(), database)
			rctx.Formatter.StopProgress()
			if err != nil {
				return err
			}

			items := make([]interface{}, len(containers))
			for i, c := range containers {
				items[i] = c
			}
			return rctx.Formatter.PrintList(items)
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	_ = c.MarkFlagRequired("database")
	return c
}

// newContainerCreateCmd は container create サブコマンドを生成する。
// cosmos container create --database <db> --name <name> --partition-key <path> でコンテナを作成する。(要件 6.2, 6.5)
func newContainerCreateCmd() *cobra.Command {
	var database, name, partitionKey string
	var throughput int32

	c := &cobra.Command{
		Use:   "create",
		Short: "コンテナを作成する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			// パーティションキーのバリデーション (要件 6.5)
			if !strings.HasPrefix(partitionKey, "/") {
				return fmt.Errorf("パーティションキーパスは '/' で始まる必要があります: %q", partitionKey)
			}

			props := client.ContainerProperties{
				ID:           name,
				PartitionKey: partitionKey,
			}
			if cmd.Flags().Changed("throughput") {
				props.Throughput = &throughput
			}

			rctx.Formatter.StartProgress(fmt.Sprintf("コンテナ %q を作成中", name))
			err := rctx.Client.CreateContainer(cmd.Context(), database, props)
			rctx.Formatter.StopProgress()
			if err != nil {
				return err
			}

			rctx.Formatter.PrintMessage(fmt.Sprintf("コンテナ %q を作成しました。", name))
			return nil
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&name, "name", "", "コンテナ名（必須）")
	c.Flags().StringVar(&partitionKey, "partition-key", "", "パーティションキーパス（必須、'/' で始まること）")
	c.Flags().Int32Var(&throughput, "throughput", 0, "スループット (RU/s)")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("name")
	_ = c.MarkFlagRequired("partition-key")
	return c
}

// newContainerDescribeCmd は container describe サブコマンドを生成する。
// cosmos container describe --database <db> --name <name> でコンテナ詳細（パーティションキー・インデックスポリシー・スループット）を出力する。(要件 6.3)
func newContainerDescribeCmd() *cobra.Command {
	var database, name string

	c := &cobra.Command{
		Use:   "describe",
		Short: "コンテナの詳細を表示する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			rctx.Formatter.StartProgress(fmt.Sprintf("コンテナ %q の詳細を取得中", name))
			details, err := rctx.Client.DescribeContainer(cmd.Context(), database, name)
			rctx.Formatter.StopProgress()
			if err != nil {
				// 404 Not Found は専用メッセージを返す
				if cosErr, ok := err.(*client.CosmosError); ok && cosErr.StatusCode == 404 {
					return fmt.Errorf("コンテナが見つかりません: %q", name)
				}
				return err
			}

			return rctx.Formatter.Print(details)
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&name, "name", "", "コンテナ名（必須）")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("name")
	return c
}

// newContainerDeleteCmd は container delete サブコマンドを生成する。
// cosmos container delete --database <db> --name <name> で確認プロンプト付き削除を実装する。
// --yes で確認をスキップできる。(要件 6.4)
func newContainerDeleteCmd() *cobra.Command {
	var database, name string
	var yes bool

	c := &cobra.Command{
		Use:   "delete",
		Short: "コンテナを削除する",
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx := GetRootContext(cmd)
			if rctx == nil || rctx.Client == nil {
				return fmt.Errorf("接続情報が設定されていません。--endpoint または config コマンドで設定してください")
			}

			if !yes {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "コンテナ %q を削除しますか？ (yes/no): ", name)
				scanner := bufio.NewScanner(cmd.InOrStdin())
				if scanner.Scan() {
					answer := strings.TrimSpace(scanner.Text())
					if answer != "yes" && answer != "y" {
						rctx.Formatter.PrintMessage("削除を中止しました。")
						return nil
					}
				}
			}

			rctx.Formatter.StartProgress(fmt.Sprintf("コンテナ %q を削除中", name))
			err := rctx.Client.DeleteContainer(cmd.Context(), database, name)
			rctx.Formatter.StopProgress()
			if err != nil {
				// 404 Not Found は専用メッセージを返す
				if cosErr, ok := err.(*client.CosmosError); ok && cosErr.StatusCode == 404 {
					return fmt.Errorf("コンテナが見つかりません: %q", name)
				}
				return err
			}

			rctx.Formatter.PrintMessage(fmt.Sprintf("コンテナ %q を削除しました。", name))
			return nil
		},
	}
	c.Flags().StringVar(&database, "database", "", "データベース名（必須）")
	c.Flags().StringVar(&name, "name", "", "コンテナ名（必須）")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "確認プロンプトをスキップする")
	_ = c.MarkFlagRequired("database")
	_ = c.MarkFlagRequired("name")
	return c
}
