// Package client_test はエミュレーターを使った統合テストを提供する。
// エミュレーターが起動していない場合、テストは自動的にスキップされる。
package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
	"github.com/cosmos-cli/cosmos-cli/internal/testhelper"
)

// --- データベース操作の統合テスト ---

// TestIntegration_Database_CreateListDelete はデータベースの作成・一覧・削除を検証する
func TestIntegration_Database_CreateListDelete(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	// 一意のデータベース名を生成
	dbName := testhelper.UniqueID("integ-db")

	// --- CREATE ---
	t.Run("Create", func(t *testing.T) {
		err := c.CreateDatabase(ctx, dbName, nil)
		if err != nil {
			t.Fatalf("データベース %q の作成に失敗しました: %v", dbName, err)
		}
	})

	// テスト終了時にクリーンアップ
	t.Cleanup(func() {
		_ = c.DeleteDatabase(context.Background(), dbName)
	})

	// --- LIST ---
	t.Run("List", func(t *testing.T) {
		dbs, err := c.ListDatabases(ctx)
		if err != nil {
			t.Fatalf("データベース一覧の取得に失敗しました: %v", err)
		}

		found := false
		for _, db := range dbs {
			if db.ID == dbName {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("作成したデータベース %q が一覧に見つかりません (一覧: %v)", dbName, dbs)
		}
	})

	// --- DELETE ---
	t.Run("Delete", func(t *testing.T) {
		err := c.DeleteDatabase(ctx, dbName)
		if err != nil {
			t.Fatalf("データベース %q の削除に失敗しました: %v", dbName, err)
		}

		// 削除後に一覧から消えていることを確認
		dbs, err := c.ListDatabases(ctx)
		if err != nil {
			t.Fatalf("削除後のデータベース一覧の取得に失敗しました: %v", err)
		}
		for _, db := range dbs {
			if db.ID == dbName {
				t.Errorf("削除したデータベース %q が一覧にまだ存在しています", dbName)
			}
		}
	})
}

// TestIntegration_Database_CreateWithThroughput はスループット付きデータベースの作成を検証する
func TestIntegration_Database_CreateWithThroughput(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db-tp")
	throughput := int32(400)

	err := c.CreateDatabase(ctx, dbName, &throughput)
	if err != nil {
		t.Fatalf("スループット付きデータベース %q の作成に失敗しました: %v", dbName, err)
	}
	t.Cleanup(func() {
		_ = c.DeleteDatabase(context.Background(), dbName)
	})

	// 作成したデータベースが一覧に含まれることを確認
	dbs, err := c.ListDatabases(ctx)
	if err != nil {
		t.Fatalf("データベース一覧の取得に失敗しました: %v", err)
	}
	found := false
	for _, db := range dbs {
		if db.ID == dbName {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("スループット付きデータベース %q が一覧に見つかりません", dbName)
	}
}

// TestIntegration_Database_Delete_NotFound は存在しないデータベースの削除で 404 エラーが返ることを検証する
func TestIntegration_Database_Delete_NotFound(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	err := c.DeleteDatabase(ctx, "nonexistent-database-xyz-12345")
	if err == nil {
		t.Fatal("存在しないデータベースの削除でエラーが返ることを期待しましたが、nil が返りました")
	}

	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// TestIntegration_Database_Create_Duplicate は既存データベースと同名で作成すると 409 エラーが返ることを検証する
func TestIntegration_Database_Create_Duplicate(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db-dup")
	testhelper.CreateTestDatabase(t, c, dbName)

	// 同名で再度作成
	err := c.CreateDatabase(ctx, dbName, nil)
	if err == nil {
		t.Fatal("重複するデータベースの作成でエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 409 {
		t.Errorf("StatusCode = %d, want 409 (Conflict)", cosmosErr.StatusCode)
	}
}

// --- コンテナ操作の統合テスト ---

// TestIntegration_Container_CreateListDescribeDelete はコンテナの作成・一覧・describe・削除を検証する
func TestIntegration_Container_CreateListDescribeDelete(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	containerName := testhelper.UniqueID("integ-ctr")
	partitionKey := "/id"

	// --- CREATE ---
	t.Run("Create", func(t *testing.T) {
		props := client.ContainerProperties{
			ID:           containerName,
			PartitionKey: partitionKey,
		}
		err := c.CreateContainer(ctx, dbName, props)
		if err != nil {
			t.Fatalf("コンテナ %q の作成に失敗しました: %v", containerName, err)
		}
	})

	t.Cleanup(func() {
		_ = c.DeleteContainer(context.Background(), dbName, containerName)
	})

	// --- LIST ---
	t.Run("List", func(t *testing.T) {
		containers, err := c.ListContainers(ctx, dbName)
		if err != nil {
			t.Fatalf("コンテナ一覧の取得に失敗しました: %v", err)
		}

		found := false
		for _, ctr := range containers {
			if ctr.ID == containerName {
				found = true
				if ctr.PartitionKey != partitionKey {
					t.Errorf("PartitionKey = %q, want %q", ctr.PartitionKey, partitionKey)
				}
				break
			}
		}
		if !found {
			t.Errorf("作成したコンテナ %q が一覧に見つかりません", containerName)
		}
	})

	// --- DESCRIBE ---
	t.Run("Describe", func(t *testing.T) {
		details, err := c.DescribeContainer(ctx, dbName, containerName)
		if err != nil {
			t.Fatalf("コンテナ %q の詳細取得に失敗しました: %v", containerName, err)
		}
		if details == nil {
			t.Fatal("DescribeContainer が nil を返しました")
		}
		if details.ID != containerName {
			t.Errorf("details.ID = %q, want %q", details.ID, containerName)
		}
		if details.PartitionKey != partitionKey {
			t.Errorf("details.PartitionKey = %q, want %q", details.PartitionKey, partitionKey)
		}
	})

	// --- DELETE ---
	t.Run("Delete", func(t *testing.T) {
		err := c.DeleteContainer(ctx, dbName, containerName)
		if err != nil {
			t.Fatalf("コンテナ %q の削除に失敗しました: %v", containerName, err)
		}

		// 削除後に一覧から消えていることを確認
		containers, err := c.ListContainers(ctx, dbName)
		if err != nil {
			t.Fatalf("削除後のコンテナ一覧の取得に失敗しました: %v", err)
		}
		for _, ctr := range containers {
			if ctr.ID == containerName {
				t.Errorf("削除したコンテナ %q が一覧にまだ存在しています", containerName)
			}
		}
	})
}

// TestIntegration_Container_CreateWithThroughput はスループット付きコンテナの作成を検証する
func TestIntegration_Container_CreateWithThroughput(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	containerName := testhelper.UniqueID("integ-ctr-tp")
	throughput := int32(400)
	props := client.ContainerProperties{
		ID:           containerName,
		PartitionKey: "/id",
		Throughput:   &throughput,
	}

	err := c.CreateContainer(ctx, dbName, props)
	if err != nil {
		t.Fatalf("スループット付きコンテナ %q の作成に失敗しました: %v", containerName, err)
	}
	t.Cleanup(func() {
		_ = c.DeleteContainer(context.Background(), dbName, containerName)
	})

	// 作成したコンテナが一覧に含まれることを確認
	containers, err := c.ListContainers(ctx, dbName)
	if err != nil {
		t.Fatalf("コンテナ一覧の取得に失敗しました: %v", err)
	}
	found := false
	for _, ctr := range containers {
		if ctr.ID == containerName {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("スループット付きコンテナ %q が一覧に見つかりません", containerName)
	}
}

// TestIntegration_Container_Describe_HasIndexingPolicy は DescribeContainer がインデックスポリシーを返すことを検証する
func TestIntegration_Container_Describe_HasIndexingPolicy(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	details, err := c.DescribeContainer(ctx, dbName, containerName)
	if err != nil {
		t.Fatalf("DescribeContainer に失敗しました: %v", err)
	}
	if details == nil {
		t.Fatal("DescribeContainer が nil を返しました")
	}
	// Cosmos DB はデフォルトでインデックスポリシーを返す
	if details.IndexingPolicy == nil {
		t.Error("IndexingPolicy が nil です（デフォルトポリシーが返ることを期待します）")
	}
}

// TestIntegration_Container_Delete_NotFound は存在しないコンテナの削除で 404 エラーが返ることを検証する
func TestIntegration_Container_Delete_NotFound(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	err := c.DeleteContainer(ctx, dbName, "nonexistent-container-xyz-12345")
	if err == nil {
		t.Fatal("存在しないコンテナの削除でエラーが返ることを期待しましたが、nil が返りました")
	}

	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// TestIntegration_Container_Describe_NotFound は存在しないコンテナの describe で 404 エラーが返ることを検証する
func TestIntegration_Container_Describe_NotFound(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	_, err := c.DescribeContainer(ctx, dbName, "nonexistent-container-xyz-12345")
	if err == nil {
		t.Fatal("存在しないコンテナの describe でエラーが返ることを期待しましたが、nil が返りました")
	}

	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// --- パーティションキーバリデーションの統合テスト ---

// TestIntegration_Container_PartitionKey_WithoutSlash はパーティションキーが '/' 始まりでない場合に
// バリデーションエラーが返ることを検証する（エミュレーター不要）
func TestIntegration_Container_PartitionKey_WithoutSlash(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	// '/' なしのパーティションキー
	err := c.CreateContainer(ctx, dbName, client.ContainerProperties{
		ID:           testhelper.UniqueID("integ-ctr"),
		PartitionKey: "id", // '/' が欠けている
	})
	if err == nil {
		t.Fatal("'/' なしのパーティションキーでエラーが返ることを期待しましたが、nil が返りました")
	}

	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	// バリデーションエラーはネットワークエラー前に検出される（StatusCode: 0）
	if cosmosErr.StatusCode != 0 {
		t.Errorf("バリデーションエラーの StatusCode = %d, want 0", cosmosErr.StatusCode)
	}
	if cosmosErr.Message == "" {
		t.Error("エラーメッセージが空です")
	}
}

// TestIntegration_Container_PartitionKey_Empty は空のパーティションキーでバリデーションエラーが返ることを検証する
func TestIntegration_Container_PartitionKey_Empty(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	err := c.CreateContainer(ctx, dbName, client.ContainerProperties{
		ID:           testhelper.UniqueID("integ-ctr"),
		PartitionKey: "", // 空文字列
	})
	if err == nil {
		t.Fatal("空のパーティションキーでエラーが返ることを期待しましたが、nil が返りました")
	}

	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 0 {
		t.Errorf("バリデーションエラーの StatusCode = %d, want 0", cosmosErr.StatusCode)
	}
}

// TestIntegration_Container_PartitionKey_Valid は有効なパーティションキーでコンテナが作成できることを検証する
func TestIntegration_Container_PartitionKey_Valid(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	// 有効なパーティションキーパターンを検証
	validKeys := []string{"/id", "/pk", "/category", "/nested/key"}
	for _, pk := range validKeys {
		pk := pk // ループ変数のキャプチャ
		t.Run("PartitionKey="+pk, func(t *testing.T) {
			containerName := testhelper.UniqueID("integ-ctr")
			err := c.CreateContainer(ctx, dbName, client.ContainerProperties{
				ID:           containerName,
				PartitionKey: pk,
			})
			if err != nil {
				t.Errorf("有効なパーティションキー %q でコンテナ作成に失敗しました: %v", pk, err)
				return
			}
			t.Cleanup(func() {
				_ = c.DeleteContainer(context.Background(), dbName, containerName)
			})
		})
	}
}

// TestIntegration_Container_List_Empty は空のデータベースのコンテナ一覧が空スライスまたは nil を返すことを検証する
func TestIntegration_Container_List_Empty(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)

	containers, err := c.ListContainers(ctx, dbName)
	if err != nil {
		t.Fatalf("空データベースのコンテナ一覧の取得に失敗しました: %v", err)
	}
	if len(containers) != 0 {
		t.Errorf("空データベースのコンテナ数 = %d, want 0", len(containers))
	}
}

// --- アイテム操作の統合テスト ---

// TestIntegration_Item_CreateGetDelete はアイテムの作成・取得・削除シナリオを検証する
func TestIntegration_Item_CreateGetDelete(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	itemID := testhelper.UniqueID("item")
	itemJSON := []byte(`{"id":"` + itemID + `","category":"test","value":42}`)

	// --- CREATE ---
	t.Run("Create", func(t *testing.T) {
		err := c.CreateItem(ctx, dbName, containerName, itemJSON, "")
		if err != nil {
			t.Fatalf("アイテム %q の作成に失敗しました: %v", itemID, err)
		}
	})

	// --- GET ---
	t.Run("Get", func(t *testing.T) {
		got, err := c.GetItem(ctx, dbName, containerName, itemID, itemID)
		if err != nil {
			t.Fatalf("アイテム %q の取得に失敗しました: %v", itemID, err)
		}
		if got == nil {
			t.Fatal("GetItem が nil を返しました")
		}

		// id フィールドが含まれることを確認
		var doc map[string]interface{}
		if err := jsonUnmarshal(got, &doc); err != nil {
			t.Fatalf("レスポンス JSON の解析に失敗しました: %v", err)
		}
		if doc["id"] != itemID {
			t.Errorf("doc[\"id\"] = %v, want %q", doc["id"], itemID)
		}
	})

	// --- DELETE ---
	t.Run("Delete", func(t *testing.T) {
		err := c.DeleteItem(ctx, dbName, containerName, itemID, itemID)
		if err != nil {
			t.Fatalf("アイテム %q の削除に失敗しました: %v", itemID, err)
		}

		// 削除後に 404 が返ることを確認
		_, err = c.GetItem(ctx, dbName, containerName, itemID, itemID)
		if err == nil {
			t.Fatal("削除後の GetItem でエラーが返ることを期待しましたが、nil が返りました")
		}
		var cosmosErr *client.CosmosError
		if !errors.As(err, &cosmosErr) {
			t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
		}
		if cosmosErr.StatusCode != 404 {
			t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
		}
	})
}

// TestIntegration_Item_Upsert はアイテムの upsert シナリオを検証する
// upsert は存在しない場合は作成し、存在する場合は更新する
func TestIntegration_Item_Upsert(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	itemID := testhelper.UniqueID("item")

	// --- UPSERT（作成） ---
	t.Run("UpsertCreate", func(t *testing.T) {
		item := []byte(`{"id":"` + itemID + `","status":"initial"}`)
		err := c.UpsertItem(ctx, dbName, containerName, item, "")
		if err != nil {
			t.Fatalf("UpsertItem（作成）に失敗しました: %v", err)
		}

		// 作成されたことを確認
		got, err := c.GetItem(ctx, dbName, containerName, itemID, itemID)
		if err != nil {
			t.Fatalf("upsert 後の GetItem に失敗しました: %v", err)
		}
		var doc map[string]interface{}
		if err := jsonUnmarshal(got, &doc); err != nil {
			t.Fatalf("レスポンス JSON の解析に失敗しました: %v", err)
		}
		if doc["status"] != "initial" {
			t.Errorf("doc[\"status\"] = %v, want %q", doc["status"], "initial")
		}
	})

	// --- UPSERT（更新） ---
	t.Run("UpsertUpdate", func(t *testing.T) {
		updated := []byte(`{"id":"` + itemID + `","status":"updated"}`)
		err := c.UpsertItem(ctx, dbName, containerName, updated, "")
		if err != nil {
			t.Fatalf("UpsertItem（更新）に失敗しました: %v", err)
		}

		// 更新されたことを確認
		got, err := c.GetItem(ctx, dbName, containerName, itemID, itemID)
		if err != nil {
			t.Fatalf("upsert 更新後の GetItem に失敗しました: %v", err)
		}
		var doc map[string]interface{}
		if err := jsonUnmarshal(got, &doc); err != nil {
			t.Fatalf("レスポンス JSON の解析に失敗しました: %v", err)
		}
		if doc["status"] != "updated" {
			t.Errorf("doc[\"status\"] = %v, want %q", doc["status"], "updated")
		}
	})
}

// TestIntegration_Item_Get_NotFound は存在しないアイテムの取得で 404 エラーが返ることを検証する
func TestIntegration_Item_Get_NotFound(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	_, err := c.GetItem(ctx, dbName, containerName, "nonexistent-item-xyz", "nonexistent-item-xyz")
	if err == nil {
		t.Fatal("存在しないアイテムの取得でエラーが返ることを期待しましたが、nil が返りました")
	}

	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// TestIntegration_Item_Delete_NotFound は存在しないアイテムの削除で 404 エラーが返ることを検証する
func TestIntegration_Item_Delete_NotFound(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	err := c.DeleteItem(ctx, dbName, containerName, "nonexistent-item-xyz", "nonexistent-item-xyz")
	if err == nil {
		t.Fatal("存在しないアイテムの削除でエラーが返ることを期待しましたが、nil が返りました")
	}

	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// --- クエリ操作の統合テスト ---

// TestIntegration_Query_SinglePartition はシングルパーティションクエリのシナリオを検証する
func TestIntegration_Query_SinglePartition(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	// テスト用アイテムを作成
	itemID := testhelper.UniqueID("item")
	item := []byte(`{"id":"` + itemID + `","category":"fruit","name":"apple"}`)
	if err := c.UpsertItem(ctx, dbName, containerName, item, ""); err != nil {
		t.Fatalf("テスト用アイテムの作成に失敗しました: %v", err)
	}

	// id を指定したシングルパーティションクエリ
	query := `SELECT * FROM c WHERE c.id = "` + itemID + `"`
	results, err := c.Query(ctx, dbName, containerName, query)
	if err != nil {
		t.Fatalf("クエリの実行に失敗しました: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("クエリ結果数 = %d, want 1", len(results))
		return
	}

	var doc map[string]interface{}
	if err := jsonUnmarshal(results[0], &doc); err != nil {
		t.Fatalf("クエリ結果の解析に失敗しました: %v", err)
	}
	if doc["id"] != itemID {
		t.Errorf("doc[\"id\"] = %v, want %q", doc["id"], itemID)
	}
	if doc["name"] != "apple" {
		t.Errorf("doc[\"name\"] = %v, want %q", doc["name"], "apple")
	}
}

// TestIntegration_Query_CrossPartition はクロスパーティションクエリのシナリオを検証する
// 複数のパーティションキーを持つアイテムを作成してクエリする
func TestIntegration_Query_CrossPartition(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	// 複数のアイテムを異なる id（= パーティションキー）で作成
	tag := testhelper.UniqueID("tag")
	items := []string{
		`{"id":"` + testhelper.UniqueID("item-a") + `","tag":"` + tag + `","val":1}`,
		`{"id":"` + testhelper.UniqueID("item-b") + `","tag":"` + tag + `","val":2}`,
		`{"id":"` + testhelper.UniqueID("item-c") + `","tag":"` + tag + `","val":3}`,
	}
	for _, item := range items {
		if err := c.UpsertItem(ctx, dbName, containerName, []byte(item), ""); err != nil {
			t.Fatalf("テスト用アイテムの作成に失敗しました: %v", err)
		}
	}

	// tag でフィルタするクロスパーティションクエリ
	query := `SELECT * FROM c WHERE c.tag = "` + tag + `"`
	results, err := c.Query(ctx, dbName, containerName, query)
	if err != nil {
		t.Fatalf("クロスパーティションクエリの実行に失敗しました: %v", err)
	}

	if len(results) != 3 {
		t.Errorf("クロスパーティションクエリ結果数 = %d, want 3", len(results))
	}
}

// TestIntegration_Query_EmptyResult は結果が空のクエリで空スライスが返ることを検証する
func TestIntegration_Query_EmptyResult(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	// 存在しないデータを検索するクエリ
	results, err := c.Query(ctx, dbName, containerName, `SELECT * FROM c WHERE c.nonexistent = "xyz"`)
	if err != nil {
		t.Fatalf("空結果クエリの実行に失敗しました: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("空クエリ結果数 = %d, want 0", len(results))
	}
}

// TestIntegration_Query_SelectFields はフィールド選択クエリを検証する
func TestIntegration_Query_SelectFields(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	dbName := testhelper.UniqueID("integ-db")
	testhelper.CreateTestDatabase(t, c, dbName)
	containerName := testhelper.UniqueID("integ-ctr")
	testhelper.CreateTestContainer(t, c, dbName, containerName)

	itemID := testhelper.UniqueID("item")
	item := []byte(`{"id":"` + itemID + `","name":"test","secret":"hidden"}`)
	if err := c.UpsertItem(ctx, dbName, containerName, []byte(item), ""); err != nil {
		t.Fatalf("テスト用アイテムの作成に失敗しました: %v", err)
	}

	// name フィールドのみを選択するクエリ
	query := `SELECT c.id, c.name FROM c WHERE c.id = "` + itemID + `"`
	results, err := c.Query(ctx, dbName, containerName, query)
	if err != nil {
		t.Fatalf("フィールド選択クエリの実行に失敗しました: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("クエリ結果数 = %d, want 1", len(results))
	}

	var doc map[string]interface{}
	if err := jsonUnmarshal(results[0], &doc); err != nil {
		t.Fatalf("クエリ結果の解析に失敗しました: %v", err)
	}
	if doc["name"] != "test" {
		t.Errorf("doc[\"name\"] = %v, want %q", doc["name"], "test")
	}
}

// jsonUnmarshal は json.Unmarshal のヘルパー関数
func jsonUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// TestIntegration_Database_List_ContainsCreated は ListDatabases が作成したデータベースを返すことを検証する
func TestIntegration_Database_List_ContainsCreated(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	ctx := context.Background()

	// 複数のデータベースを作成して一覧を確認する
	dbName1 := testhelper.UniqueID("integ-db-a")
	dbName2 := testhelper.UniqueID("integ-db-b")

	testhelper.CreateTestDatabase(t, c, dbName1)
	testhelper.CreateTestDatabase(t, c, dbName2)

	dbs, err := c.ListDatabases(ctx)
	if err != nil {
		t.Fatalf("データベース一覧の取得に失敗しました: %v", err)
	}

	found1, found2 := false, false
	for _, db := range dbs {
		if db.ID == dbName1 {
			found1 = true
		}
		if db.ID == dbName2 {
			found2 = true
		}
	}
	if !found1 {
		t.Errorf("データベース %q が一覧に見つかりません", dbName1)
	}
	if !found2 {
		t.Errorf("データベース %q が一覧に見つかりません", dbName2)
	}
}
