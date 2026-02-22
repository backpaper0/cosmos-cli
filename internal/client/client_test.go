package client_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
)

// TestCosmosError_Error は CosmosError の Error() メソッドを検証する
func TestCosmosError_Error(t *testing.T) {
	tests := []struct {
		name       string
		err        *client.CosmosError
		wantMsg    string
		wantStatus int
	}{
		{
			name:       "メッセージとステータスコードが設定される",
			err:        &client.CosmosError{StatusCode: 404, Message: "データベースが見つかりません"},
			wantMsg:    "データベースが見つかりません",
			wantStatus: 404,
		},
		{
			name:       "接続エラー（ステータス 0）",
			err:        &client.CosmosError{StatusCode: 0, Message: "接続に失敗しました (エンドポイント: https://localhost:8081/)"},
			wantMsg:    "接続に失敗しました (エンドポイント: https://localhost:8081/)",
			wantStatus: 0,
		},
		{
			name:       "認証エラー（ステータス 401）",
			err:        &client.CosmosError{StatusCode: 401, Message: "認証に失敗しました"},
			wantMsg:    "認証に失敗しました",
			wantStatus: 401,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.wantMsg {
				t.Errorf("CosmosError.Error() = %q, want %q", got, tt.wantMsg)
			}
			if tt.err.StatusCode != tt.wantStatus {
				t.Errorf("CosmosError.StatusCode = %d, want %d", tt.err.StatusCode, tt.wantStatus)
			}
		})
	}
}

// TestCosmosError_IsCosmosError は errors.As で CosmosError を取り出せることを検証する
func TestCosmosError_IsCosmosError(t *testing.T) {
	original := &client.CosmosError{StatusCode: 404, Message: "not found"}

	var cosmosErr *client.CosmosError
	if !errors.As(original, &cosmosErr) {
		t.Fatal("errors.As で CosmosError を取り出せませんでした")
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// TestNewKeyClient_EmptyEndpoint は空のエンドポイントでエラーが返ることを検証する
func TestNewKeyClient_EmptyEndpoint(t *testing.T) {
	_, err := client.NewKeyClient("", "dummykey==")
	if err == nil {
		t.Fatal("空のエンドポイントでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestNewKeyClient_EmptyKey は空のキーでエラーが返ることを検証する
func TestNewKeyClient_EmptyKey(t *testing.T) {
	_, err := client.NewKeyClient("https://localhost:8081/", "")
	if err == nil {
		t.Fatal("空のキーでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestNewKeyClient_ValidParams は有効なパラメーターでクライアントが生成されることを検証する
func TestNewKeyClient_ValidParams(t *testing.T) {
	// azcosmos はクライアント生成時には接続を行わないため、有効なフォーマットのパラメーターで成功するはず
	c, err := client.NewKeyClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=", // base64-encoded dummy key
	)
	if err != nil {
		t.Fatalf("有効なパラメーターでクライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewKeyClient_ReturnsCosmosClientInterface は NewKeyClient が CosmosClient を返すことを検証する
// NewKeyClient の返り値型が CosmosClient であることはコンパイル時に保証される
func TestNewKeyClient_ReturnsCosmosClientInterface(t *testing.T) {
	c, err := client.NewKeyClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
	)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です（インターフェースを満たしていません）")
	}
}

// TestNewKeyClient_EndpointWithoutTrailingSlash は末尾スラッシュなしエンドポイントでも
// クライアントが生成できることを検証する（URL構築バグの回帰テスト）
func TestNewKeyClient_EndpointWithoutTrailingSlash(t *testing.T) {
	c, err := client.NewKeyClient(
		"https://myaccount.documents.azure.com:443", // 末尾スラッシュなし
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
	)
	if err != nil {
		t.Fatalf("末尾スラッシュなしエンドポイントでクライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewAADClient_EmptyEndpoint は空のエンドポイントでエラーが返ることを検証する
func TestNewAADClient_EmptyEndpoint(t *testing.T) {
	_, err := client.NewAADClient("")
	if err == nil {
		t.Fatal("空のエンドポイントでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestNewAADClient_ValidEndpoint は有効なエンドポイントでクライアントが生成されることを検証する
func TestNewAADClient_ValidEndpoint(t *testing.T) {
	c, err := client.NewAADClient("https://myaccount.documents.azure.com:443/")
	if err != nil {
		t.Fatalf("有効なエンドポイントでクライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewAADClient_ReturnsCosmosClientInterface は NewAADClient が CosmosClient を返すことを検証する
func TestNewAADClient_ReturnsCosmosClientInterface(t *testing.T) {
	c, err := client.NewAADClient("https://myaccount.documents.azure.com:443/")
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	// CosmosClient インターフェースを満たしていることはコンパイル時に保証される
	_ = c
}

// TestNewClient_WithKey は key が指定された場合にキー認証クライアントが返ることを検証する
func TestNewClient_WithKey(t *testing.T) {
	c, err := client.NewClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
	)
	if err != nil {
		t.Fatalf("キー認証クライアントの生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewClient_WithoutKey は key が空の場合に AAD 認証クライアントが返ることを検証する
func TestNewClient_WithoutKey(t *testing.T) {
	c, err := client.NewClient("https://myaccount.documents.azure.com:443/", "")
	if err != nil {
		t.Fatalf("AAD 認証クライアントの生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewClient_EmptyEndpoint はエンドポイントが空の場合にエラーが返ることを検証する
func TestNewClient_EmptyEndpoint(t *testing.T) {
	_, err := client.NewClient("", "somekey==")
	if err == nil {
		t.Fatal("空のエンドポイントでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// --- タスク 3.3: エミュレーター向け TLS スキップ ---

// TestNewInsecureKeyClient_WritesWarning は警告メッセージが w に書き込まれることを検証する
func TestNewInsecureKeyClient_WritesWarning(t *testing.T) {
	var buf bytes.Buffer
	_, err := client.NewInsecureKeyClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
		&buf,
	)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if !strings.Contains(buf.String(), "[警告] TLS 検証が無効化されています") {
		t.Errorf("警告メッセージが書き込まれていません: %q", buf.String())
	}
}

// TestNewInsecureKeyClient_WarningContainsProductionNote は警告に本番環境注意が含まれることを検証する
func TestNewInsecureKeyClient_WarningContainsProductionNote(t *testing.T) {
	var buf bytes.Buffer
	_, err := client.NewInsecureKeyClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
		&buf,
	)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if !strings.Contains(buf.String(), "本番環境では使用しないでください") {
		t.Errorf("警告メッセージに本番環境注意が含まれていません: %q", buf.String())
	}
}

// TestNewInsecureKeyClient_EmptyEndpoint は空のエンドポイントでエラーが返ることを検証する
func TestNewInsecureKeyClient_EmptyEndpoint(t *testing.T) {
	var buf bytes.Buffer
	_, err := client.NewInsecureKeyClient("", "dummykey==", &buf)
	if err == nil {
		t.Fatal("空のエンドポイントでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestNewInsecureKeyClient_EmptyKey は空のキーでエラーが返ることを検証する
func TestNewInsecureKeyClient_EmptyKey(t *testing.T) {
	var buf bytes.Buffer
	_, err := client.NewInsecureKeyClient("https://localhost:8081/", "", &buf)
	if err == nil {
		t.Fatal("空のキーでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestNewInsecureKeyClient_ValidParams は有効なパラメーターでクライアントが生成されることを検証する
func TestNewInsecureKeyClient_ValidParams(t *testing.T) {
	var buf bytes.Buffer
	c, err := client.NewInsecureKeyClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
		&buf,
	)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewInsecureKeyClient_ReturnsCosmosClientInterface は CosmosClient インターフェースを満たすことを検証する
func TestNewInsecureKeyClient_ReturnsCosmosClientInterface(t *testing.T) {
	var buf bytes.Buffer
	c, err := client.NewInsecureKeyClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
		&buf,
	)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	// CosmosClient インターフェースを満たしていることはコンパイル時に保証される
	_ = c
}

// TestNewInsecureAADClient_WritesWarning は警告メッセージが w に書き込まれることを検証する
func TestNewInsecureAADClient_WritesWarning(t *testing.T) {
	var buf bytes.Buffer
	_, err := client.NewInsecureAADClient("https://myaccount.documents.azure.com:443/", &buf)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if !strings.Contains(buf.String(), "[警告] TLS 検証が無効化されています") {
		t.Errorf("警告メッセージが書き込まれていません: %q", buf.String())
	}
}

// TestNewInsecureAADClient_EmptyEndpoint は空のエンドポイントでエラーが返ることを検証する
func TestNewInsecureAADClient_EmptyEndpoint(t *testing.T) {
	var buf bytes.Buffer
	_, err := client.NewInsecureAADClient("", &buf)
	if err == nil {
		t.Fatal("空のエンドポイントでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestNewInsecureAADClient_ValidEndpoint は有効なエンドポイントでクライアントが生成されることを検証する
func TestNewInsecureAADClient_ValidEndpoint(t *testing.T) {
	var buf bytes.Buffer
	c, err := client.NewInsecureAADClient("https://myaccount.documents.azure.com:443/", &buf)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewInsecureClient_WithKey は key が指定された場合にキー認証クライアントが返ることを検証する
func TestNewInsecureClient_WithKey(t *testing.T) {
	var buf bytes.Buffer
	c, err := client.NewInsecureClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
		&buf,
	)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
	if !strings.Contains(buf.String(), "[警告]") {
		t.Errorf("警告メッセージが書き込まれていません: %q", buf.String())
	}
}

// TestNewInsecureClient_WithoutKey は key が空の場合に AAD 認証クライアントが返ることを検証する
func TestNewInsecureClient_WithoutKey(t *testing.T) {
	var buf bytes.Buffer
	c, err := client.NewInsecureClient("https://myaccount.documents.azure.com:443/", "", &buf)
	if err != nil {
		t.Fatalf("クライアント生成に失敗しました: %v", err)
	}
	if c == nil {
		t.Fatal("クライアントが nil です")
	}
}

// TestNewInsecureClient_EmptyEndpoint はエンドポイントが空の場合にエラーが返ることを検証する
func TestNewInsecureClient_EmptyEndpoint(t *testing.T) {
	var buf bytes.Buffer
	_, err := client.NewInsecureClient("", "somekey==", &buf)
	if err == nil {
		t.Fatal("空のエンドポイントでエラーが返ることを期待しましたが、nil が返りました")
	}
}

// --- タスク 3.4: データベース・コンテナ・アイテム・クエリ操作メソッド ---

// newTestKeyClient はテスト用のキー認証クライアントを生成するヘルパー。
// azcosmos はクライアント生成時にネットワーク接続を行わないため、ダミー値で生成できる。
func newTestKeyClient(t *testing.T) client.CosmosClient {
	t.Helper()
	c, err := client.NewKeyClient(
		"https://myaccount.documents.azure.com:443/",
		"dGVzdGtleXRlc3RrZXl0ZXN0a2V5dGVzdGtleXRlc3Q=",
	)
	if err != nil {
		t.Fatalf("テスト用クライアントの生成に失敗しました: %v", err)
	}
	return c
}

// TestCreateContainer_PartitionKeyWithoutSlash はパーティションキーが '/' 始まりでない場合にエラーが返ることを検証する
func TestCreateContainer_PartitionKeyWithoutSlash(t *testing.T) {
	c := newTestKeyClient(t)
	err := c.CreateContainer(context.Background(), "testdb", client.ContainerProperties{
		ID:           "testcontainer",
		PartitionKey: "id", // '/' が欠けている
	})
	if err == nil {
		t.Fatal("不正なパーティションキーでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 0 {
		t.Errorf("バリデーションエラーのステータスコードは 0 である必要がありますが、%d でした", cosmosErr.StatusCode)
	}
	if !strings.Contains(cosmosErr.Message, "'/'") {
		t.Errorf("エラーメッセージに '/' が含まれる必要がありますが: %q", cosmosErr.Message)
	}
}

// TestCreateContainer_EmptyPartitionKey は空のパーティションキーでエラーが返ることを検証する
func TestCreateContainer_EmptyPartitionKey(t *testing.T) {
	c := newTestKeyClient(t)
	err := c.CreateContainer(context.Background(), "testdb", client.ContainerProperties{
		ID:           "testcontainer",
		PartitionKey: "", // 空文字列
	})
	if err == nil {
		t.Fatal("空のパーティションキーでエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestCreateItem_InvalidJSON は不正な JSON でエラーが返ることを検証する
func TestCreateItem_InvalidJSON(t *testing.T) {
	c := newTestKeyClient(t)
	err := c.CreateItem(context.Background(), "testdb", "testcontainer", json.RawMessage("invalid-json"), "")
	if err == nil {
		t.Fatal("不正な JSON でエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// TestCreateItem_InvalidJSON_ContainsParseMessage は JSON 解析エラーにメッセージが含まれることを検証する
func TestCreateItem_InvalidJSON_ContainsParseMessage(t *testing.T) {
	c := newTestKeyClient(t)
	err := c.CreateItem(context.Background(), "testdb", "testcontainer", json.RawMessage("{not valid json}"), "")
	if err == nil {
		t.Fatal("不正な JSON でエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 0 {
		t.Errorf("JSON 解析エラーのステータスコードは 0 である必要がありますが、%d でした", cosmosErr.StatusCode)
	}
}

// TestUpsertItem_InvalidJSON は不正な JSON でエラーが返ることを検証する
func TestUpsertItem_InvalidJSON(t *testing.T) {
	c := newTestKeyClient(t)
	err := c.UpsertItem(context.Background(), "testdb", "testcontainer", json.RawMessage("not-json-at-all"), "")
	if err == nil {
		t.Fatal("不正な JSON でエラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
}

// MockCosmosClient は CosmosClient インターフェースのモック実装。
// 上位レイヤーのテスト（コマンド層など）で使用する。
type MockCosmosClient struct {
	ListDatabasesFn     func(ctx context.Context) ([]client.DatabaseInfo, error)
	CreateDatabaseFn    func(ctx context.Context, id string, throughput *int32) error
	DeleteDatabaseFn    func(ctx context.Context, id string) error
	ListContainersFn    func(ctx context.Context, databaseID string) ([]client.ContainerInfo, error)
	CreateContainerFn   func(ctx context.Context, databaseID string, props client.ContainerProperties) error
	DescribeContainerFn func(ctx context.Context, databaseID, containerID string) (*client.ContainerDetails, error)
	DeleteContainerFn   func(ctx context.Context, databaseID, containerID string) error
	GetItemFn           func(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error)
	CreateItemFn        func(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error
	UpsertItemFn        func(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error
	DeleteItemFn        func(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error
	QueryFn             func(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error)
}

func (m *MockCosmosClient) ListDatabases(ctx context.Context) ([]client.DatabaseInfo, error) {
	if m.ListDatabasesFn != nil {
		return m.ListDatabasesFn(ctx)
	}
	return nil, nil
}

func (m *MockCosmosClient) CreateDatabase(ctx context.Context, id string, throughput *int32) error {
	if m.CreateDatabaseFn != nil {
		return m.CreateDatabaseFn(ctx, id, throughput)
	}
	return nil
}

func (m *MockCosmosClient) DeleteDatabase(ctx context.Context, id string) error {
	if m.DeleteDatabaseFn != nil {
		return m.DeleteDatabaseFn(ctx, id)
	}
	return nil
}

func (m *MockCosmosClient) ListContainers(ctx context.Context, databaseID string) ([]client.ContainerInfo, error) {
	if m.ListContainersFn != nil {
		return m.ListContainersFn(ctx, databaseID)
	}
	return nil, nil
}

func (m *MockCosmosClient) CreateContainer(ctx context.Context, databaseID string, props client.ContainerProperties) error {
	if m.CreateContainerFn != nil {
		return m.CreateContainerFn(ctx, databaseID, props)
	}
	return nil
}

func (m *MockCosmosClient) DescribeContainer(ctx context.Context, databaseID, containerID string) (*client.ContainerDetails, error) {
	if m.DescribeContainerFn != nil {
		return m.DescribeContainerFn(ctx, databaseID, containerID)
	}
	return nil, nil
}

func (m *MockCosmosClient) DeleteContainer(ctx context.Context, databaseID, containerID string) error {
	if m.DeleteContainerFn != nil {
		return m.DeleteContainerFn(ctx, databaseID, containerID)
	}
	return nil
}

func (m *MockCosmosClient) GetItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error) {
	if m.GetItemFn != nil {
		return m.GetItemFn(ctx, databaseID, containerID, itemID, partitionKey)
	}
	return nil, nil
}

func (m *MockCosmosClient) CreateItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error {
	if m.CreateItemFn != nil {
		return m.CreateItemFn(ctx, databaseID, containerID, item, partitionKeyValue)
	}
	return nil
}

func (m *MockCosmosClient) UpsertItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error {
	if m.UpsertItemFn != nil {
		return m.UpsertItemFn(ctx, databaseID, containerID, item, partitionKeyValue)
	}
	return nil
}

func (m *MockCosmosClient) DeleteItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error {
	if m.DeleteItemFn != nil {
		return m.DeleteItemFn(ctx, databaseID, containerID, itemID, partitionKey)
	}
	return nil
}

func (m *MockCosmosClient) Query(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error) {
	if m.QueryFn != nil {
		return m.QueryFn(ctx, databaseID, containerID, query)
	}
	return nil, nil
}

// コンパイル時に MockCosmosClient が CosmosClient インターフェースを満たすことを検証する
var _ client.CosmosClient = (*MockCosmosClient)(nil)

// TestMockCosmosClient_ListDatabases はモッククライアントの ListDatabases が機能することを検証する
func TestMockCosmosClient_ListDatabases(t *testing.T) {
	want := []client.DatabaseInfo{
		{ID: "db1"},
		{ID: "db2"},
	}
	mock := &MockCosmosClient{
		ListDatabasesFn: func(ctx context.Context) ([]client.DatabaseInfo, error) {
			return want, nil
		},
	}

	got, err := mock.ListDatabases(context.Background())
	if err != nil {
		t.Fatalf("ListDatabases が予期しないエラーを返しました: %v", err)
	}
	if len(got) != len(want) {
		t.Errorf("ListDatabases 結果数 = %d, want %d", len(got), len(want))
	}
	for i, db := range got {
		if db.ID != want[i].ID {
			t.Errorf("databases[%d].ID = %q, want %q", i, db.ID, want[i].ID)
		}
	}
}

// TestMockCosmosClient_CreateDatabase はモッククライアントの CreateDatabase が機能することを検証する
func TestMockCosmosClient_CreateDatabase(t *testing.T) {
	called := false
	mock := &MockCosmosClient{
		CreateDatabaseFn: func(ctx context.Context, id string, throughput *int32) error {
			called = true
			if id != "newdb" {
				t.Errorf("CreateDatabase id = %q, want %q", id, "newdb")
			}
			return nil
		},
	}

	if err := mock.CreateDatabase(context.Background(), "newdb", nil); err != nil {
		t.Fatalf("CreateDatabase が予期しないエラーを返しました: %v", err)
	}
	if !called {
		t.Error("CreateDatabaseFn が呼び出されませんでした")
	}
}

// TestMockCosmosClient_DeleteDatabase はモッククライアントの DeleteDatabase が機能することを検証する
func TestMockCosmosClient_DeleteDatabase(t *testing.T) {
	wantErr := &client.CosmosError{StatusCode: 404, Message: "データベースが見つかりません"}
	mock := &MockCosmosClient{
		DeleteDatabaseFn: func(ctx context.Context, id string) error {
			return wantErr
		},
	}

	err := mock.DeleteDatabase(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("エラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// TestMockCosmosClient_ListContainers はモッククライアントの ListContainers が機能することを検証する
func TestMockCosmosClient_ListContainers(t *testing.T) {
	want := []client.ContainerInfo{
		{ID: "container1", PartitionKey: "/id"},
		{ID: "container2", PartitionKey: "/pk"},
	}
	mock := &MockCosmosClient{
		ListContainersFn: func(ctx context.Context, databaseID string) ([]client.ContainerInfo, error) {
			if databaseID != "testdb" {
				t.Errorf("ListContainers databaseID = %q, want %q", databaseID, "testdb")
			}
			return want, nil
		},
	}

	got, err := mock.ListContainers(context.Background(), "testdb")
	if err != nil {
		t.Fatalf("ListContainers が予期しないエラーを返しました: %v", err)
	}
	if len(got) != len(want) {
		t.Errorf("ListContainers 結果数 = %d, want %d", len(got), len(want))
	}
}

// TestMockCosmosClient_GetItem はモッククライアントの GetItem が機能することを検証する
func TestMockCosmosClient_GetItem(t *testing.T) {
	wantItem := json.RawMessage(`{"id":"item1","name":"test"}`)
	mock := &MockCosmosClient{
		GetItemFn: func(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error) {
			return wantItem, nil
		},
	}

	got, err := mock.GetItem(context.Background(), "db", "container", "item1", "item1")
	if err != nil {
		t.Fatalf("GetItem が予期しないエラーを返しました: %v", err)
	}
	if string(got) != string(wantItem) {
		t.Errorf("GetItem = %s, want %s", string(got), string(wantItem))
	}
}

// TestMockCosmosClient_GetItem_NotFound は 404 エラーが正しく返ることを検証する
func TestMockCosmosClient_GetItem_NotFound(t *testing.T) {
	mock := &MockCosmosClient{
		GetItemFn: func(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error) {
			return nil, &client.CosmosError{StatusCode: 404, Message: "ドキュメントが見つかりません（404）"}
		},
	}

	_, err := mock.GetItem(context.Background(), "db", "container", "nonexistent", "nonexistent")
	if err == nil {
		t.Fatal("エラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// TestMockCosmosClient_DeleteItem_NotFound は削除対象が存在しない場合の 404 エラーを検証する
func TestMockCosmosClient_DeleteItem_NotFound(t *testing.T) {
	mock := &MockCosmosClient{
		DeleteItemFn: func(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error {
			return &client.CosmosError{StatusCode: 404, Message: "ドキュメントが見つかりません（404）"}
		},
	}

	err := mock.DeleteItem(context.Background(), "db", "container", "nonexistent", "nonexistent")
	if err == nil {
		t.Fatal("エラーが返ることを期待しましたが、nil が返りました")
	}
	var cosmosErr *client.CosmosError
	if !errors.As(err, &cosmosErr) {
		t.Fatalf("エラーは *client.CosmosError 型である必要がありますが、%T でした", err)
	}
	if cosmosErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", cosmosErr.StatusCode)
	}
}

// TestMockCosmosClient_Query はモッククライアントのクエリが機能することを検証する
func TestMockCosmosClient_Query(t *testing.T) {
	wantItems := []json.RawMessage{
		json.RawMessage(`{"id":"1"}`),
		json.RawMessage(`{"id":"2"}`),
	}
	mock := &MockCosmosClient{
		QueryFn: func(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error) {
			if query != "SELECT * FROM c" {
				t.Errorf("Query = %q, want %q", query, "SELECT * FROM c")
			}
			return wantItems, nil
		},
	}

	got, err := mock.Query(context.Background(), "db", "container", "SELECT * FROM c")
	if err != nil {
		t.Fatalf("Query が予期しないエラーを返しました: %v", err)
	}
	if len(got) != len(wantItems) {
		t.Errorf("Query 結果数 = %d, want %d", len(got), len(wantItems))
	}
}

// TestMockCosmosClient_CreateItem はモッククライアントの CreateItem が機能することを検証する
func TestMockCosmosClient_CreateItem(t *testing.T) {
	item := json.RawMessage(`{"id":"new-item","name":"test"}`)
	called := false
	mock := &MockCosmosClient{
		CreateItemFn: func(ctx context.Context, databaseID, containerID string, i json.RawMessage, partitionKeyValue string) error {
			called = true
			if string(i) != string(item) {
				t.Errorf("CreateItem body = %s, want %s", string(i), string(item))
			}
			return nil
		},
	}

	if err := mock.CreateItem(context.Background(), "db", "container", item, ""); err != nil {
		t.Fatalf("CreateItem が予期しないエラーを返しました: %v", err)
	}
	if !called {
		t.Error("CreateItemFn が呼び出されませんでした")
	}
}

// TestMockCosmosClient_UpsertItem はモッククライアントの UpsertItem が機能することを検証する
func TestMockCosmosClient_UpsertItem(t *testing.T) {
	item := json.RawMessage(`{"id":"existing-item","name":"updated"}`)
	called := false
	mock := &MockCosmosClient{
		UpsertItemFn: func(ctx context.Context, databaseID, containerID string, i json.RawMessage, partitionKeyValue string) error {
			called = true
			return nil
		},
	}

	if err := mock.UpsertItem(context.Background(), "db", "container", item, ""); err != nil {
		t.Fatalf("UpsertItem が予期しないエラーを返しました: %v", err)
	}
	if !called {
		t.Error("UpsertItemFn が呼び出されませんでした")
	}
}

// TestMockCosmosClient_DescribeContainer はモッククライアントの DescribeContainer が機能することを検証する
func TestMockCosmosClient_DescribeContainer(t *testing.T) {
	wantDetails := &client.ContainerDetails{
		ContainerProperties: client.ContainerProperties{
			ID:           "mycontainer",
			PartitionKey: "/id",
		},
		IndexingPolicy: map[string]interface{}{
			"indexingMode": "consistent",
		},
	}
	mock := &MockCosmosClient{
		DescribeContainerFn: func(ctx context.Context, databaseID, containerID string) (*client.ContainerDetails, error) {
			return wantDetails, nil
		},
	}

	got, err := mock.DescribeContainer(context.Background(), "db", "mycontainer")
	if err != nil {
		t.Fatalf("DescribeContainer が予期しないエラーを返しました: %v", err)
	}
	if got.ID != wantDetails.ID {
		t.Errorf("DescribeContainer ID = %q, want %q", got.ID, wantDetails.ID)
	}
	if got.PartitionKey != wantDetails.PartitionKey {
		t.Errorf("DescribeContainer PartitionKey = %q, want %q", got.PartitionKey, wantDetails.PartitionKey)
	}
}

// TestMockCosmosClient_CreateContainer_PartitionKeyValidation はモック経由でパーティションキーバリデーションを検証する
func TestMockCosmosClient_CreateContainer_PartitionKeyValidation(t *testing.T) {
	mock := &MockCosmosClient{
		CreateContainerFn: func(ctx context.Context, databaseID string, props client.ContainerProperties) error {
			if !strings.HasPrefix(props.PartitionKey, "/") {
				return &client.CosmosError{
					StatusCode: 0,
					Message:    "パーティションキーパスは '/' で始まる必要があります",
				}
			}
			return nil
		},
	}

	// 無効なパーティションキー
	err := mock.CreateContainer(context.Background(), "db", client.ContainerProperties{
		ID: "container", PartitionKey: "id",
	})
	if err == nil {
		t.Fatal("不正なパーティションキーでエラーが返ることを期待しましたが、nil が返りました")
	}

	// 有効なパーティションキー
	err = mock.CreateContainer(context.Background(), "db", client.ContainerProperties{
		ID: "container", PartitionKey: "/id",
	})
	if err != nil {
		t.Fatalf("有効なパーティションキーで予期しないエラーが返りました: %v", err)
	}
}

// TestDatabaseInfo_Fields は DatabaseInfo 型のフィールドが正しく設定されることを検証する
func TestDatabaseInfo_Fields(t *testing.T) {
	tp := int32(400)
	info := client.DatabaseInfo{
		ID:         "mydb",
		Throughput: &tp,
	}
	if info.ID != "mydb" {
		t.Errorf("DatabaseInfo.ID = %q, want %q", info.ID, "mydb")
	}
	if info.Throughput == nil || *info.Throughput != 400 {
		t.Error("DatabaseInfo.Throughput が正しく設定されていません")
	}
}

// TestContainerInfo_Fields は ContainerInfo 型のフィールドが正しく設定されることを検証する
func TestContainerInfo_Fields(t *testing.T) {
	info := client.ContainerInfo{
		ID:           "mycontainer",
		PartitionKey: "/id",
		Throughput:   nil,
	}
	if info.ID != "mycontainer" {
		t.Errorf("ContainerInfo.ID = %q, want %q", info.ID, "mycontainer")
	}
	if info.PartitionKey != "/id" {
		t.Errorf("ContainerInfo.PartitionKey = %q, want %q", info.PartitionKey, "/id")
	}
	if info.Throughput != nil {
		t.Error("ContainerInfo.Throughput は nil である必要があります")
	}
}

// TestContainerProperties_Fields は ContainerProperties 型のフィールドが正しく設定されることを検証する
func TestContainerProperties_Fields(t *testing.T) {
	tp := int32(1000)
	props := client.ContainerProperties{
		ID:           "mycontainer",
		PartitionKey: "/pk",
		Throughput:   &tp,
	}
	if props.ID != "mycontainer" {
		t.Errorf("ContainerProperties.ID = %q, want %q", props.ID, "mycontainer")
	}
	if props.PartitionKey != "/pk" {
		t.Errorf("ContainerProperties.PartitionKey = %q, want %q", props.PartitionKey, "/pk")
	}
	if *props.Throughput != 1000 {
		t.Errorf("ContainerProperties.Throughput = %d, want 1000", *props.Throughput)
	}
}
