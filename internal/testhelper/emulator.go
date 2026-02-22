// Package testhelper は Azure Cosmos DB Emulator を使った統合テストのユーティリティを提供する。
// エミュレーターが起動していない場合、テストは自動的にスキップされる。
package testhelper

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
)

// EmulatorEndpoint は Azure Cosmos DB Emulator のデフォルトエンドポイント。
const EmulatorEndpoint = "http://localhost:8081/"

// EmulatorKey は Azure Cosmos DB Emulator の既知のマスターキー。
// セキュリティリスクはなく、公式ドキュメントで公開されている既定値。
const EmulatorKey = "C2y6yDjf5/R+ob0N8A7Cgv30VRDJIWEHLM+4QDU5DE2nQ9nDuVTqobD4b8mGGyPMbIZnqyMsEcaGQy67XIw/Jw=="

// isEmulatorRunning はエミュレーターが実行中かどうかを HTTP リクエストで確認する。
func isEmulatorRunning() bool {
	httpClient := &http.Client{
		Timeout: 3 * time.Second,
	}
	resp, err := httpClient.Get(EmulatorEndpoint)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 500
}

// SkipIfNoEmulator はエミュレーターが実行されていない場合にテストをスキップする。
// 統合テストの冒頭で呼び出すことで、エミュレーター不在時のテスト失敗を防ぐ。
func SkipIfNoEmulator(t *testing.T) {
	t.Helper()
	if !isEmulatorRunning() {
		t.Skip("Azure Cosmos DB Emulator が実行されていないため、統合テストをスキップします " +
			"(Docker で mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator を起動してください)")
	}
}

// NewEmulatorClient はエミュレーターに接続するテスト用 CosmosClient を返す。
// エミュレーターが実行されていない場合はテストをスキップする。
func NewEmulatorClient(t *testing.T) client.CosmosClient {
	t.Helper()
	SkipIfNoEmulator(t)

	c, err := client.NewKeyClient(EmulatorEndpoint, EmulatorKey)
	if err != nil {
		t.Fatalf("エミュレータークライアントの作成に失敗しました: %v", err)
	}
	return c
}

// UniqueID はテスト用のユニークな識別子をプレフィックス付きで生成する。
// 同一テスト実行内での衝突を避けるためにナノ秒タイムスタンプを使用する。
func UniqueID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

// CreateTestDatabase はテスト用データベースを作成し、テスト終了時に自動削除する。
// 作成したデータベースの ID を返す。
// データベース作成に失敗した場合はテストを即座に失敗させる。
func CreateTestDatabase(t *testing.T, c client.CosmosClient, name string) string {
	t.Helper()
	ctx := context.Background()
	if err := c.CreateDatabase(ctx, name, nil); err != nil {
		t.Fatalf("テスト用データベース %q の作成に失敗しました: %v", name, err)
	}
	t.Cleanup(func() {
		if err := c.DeleteDatabase(context.Background(), name); err != nil {
			t.Logf("テスト用データベース %q のクリーンアップに失敗しました: %v", name, err)
		}
	})
	return name
}

// CreateTestContainer はテスト用コンテナを作成し、テスト終了時に自動削除する。
// パーティションキーは "/id" 固定。作成したコンテナの ID を返す。
// コンテナ作成に失敗した場合はテストを即座に失敗させる。
func CreateTestContainer(t *testing.T, c client.CosmosClient, databaseID, containerID string) string {
	t.Helper()
	ctx := context.Background()
	props := client.ContainerProperties{
		ID:           containerID,
		PartitionKey: "/id",
	}
	if err := c.CreateContainer(ctx, databaseID, props); err != nil {
		t.Fatalf("テスト用コンテナ %q の作成に失敗しました: %v", containerID, err)
	}
	t.Cleanup(func() {
		if err := c.DeleteContainer(context.Background(), databaseID, containerID); err != nil {
			t.Logf("テスト用コンテナ %q のクリーンアップに失敗しました: %v", containerID, err)
		}
	})
	return containerID
}
