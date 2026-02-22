package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
	"github.com/cosmos-cli/cosmos-cli/internal/cmd"
)

// itemMockClient はアイテムテスト用の CosmosClient モック。
// 各メソッドの挙動を関数フィールドで差し替えられる。
type itemMockClient struct {
	getItemFn    func(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error)
	createItemFn func(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error
	upsertItemFn func(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error
	deleteItemFn func(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error
}

func (m *itemMockClient) ListDatabases(_ context.Context) ([]client.DatabaseInfo, error) {
	return nil, nil
}
func (m *itemMockClient) CreateDatabase(_ context.Context, _ string, _ *int32) error { return nil }
func (m *itemMockClient) DeleteDatabase(_ context.Context, _ string) error           { return nil }

func (m *itemMockClient) ListContainers(_ context.Context, _ string) ([]client.ContainerInfo, error) {
	return nil, nil
}
func (m *itemMockClient) CreateContainer(_ context.Context, _ string, _ client.ContainerProperties) error {
	return nil
}
func (m *itemMockClient) DescribeContainer(_ context.Context, _, _ string) (*client.ContainerDetails, error) {
	return nil, nil
}
func (m *itemMockClient) DeleteContainer(_ context.Context, _, _ string) error { return nil }

func (m *itemMockClient) GetItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error) {
	if m.getItemFn != nil {
		return m.getItemFn(ctx, databaseID, containerID, itemID, partitionKey)
	}
	return nil, nil
}
func (m *itemMockClient) CreateItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error {
	if m.createItemFn != nil {
		return m.createItemFn(ctx, databaseID, containerID, item, partitionKeyValue)
	}
	return nil
}
func (m *itemMockClient) UpsertItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error {
	if m.upsertItemFn != nil {
		return m.upsertItemFn(ctx, databaseID, containerID, item, partitionKeyValue)
	}
	return nil
}
func (m *itemMockClient) DeleteItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error {
	if m.deleteItemFn != nil {
		return m.deleteItemFn(ctx, databaseID, containerID, itemID, partitionKey)
	}
	return nil
}
func (m *itemMockClient) Query(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
	return nil, nil
}

// runItemCmd はアイテムサブコマンドを実行し、stdout・stderr の内容とエラーを返すヘルパー。
func runItemCmd(mockClient client.CosmosClient, args ...string) (stdout, stderr string, err error) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return mockClient, nil
	}

	root := cmd.NewRootCmdWithOptions(factory, nil)
	outBuf := &bytes.Buffer{}
	errBuf := &bytes.Buffer{}
	root.SetOut(outBuf)
	root.SetErr(errBuf)
	root.SilenceErrors = true

	fullArgs := append([]string{
		"--endpoint", "https://test.documents.azure.com:443/",
		"--key", "testkey",
		"item",
	}, args...)
	root.SetArgs(fullArgs)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

// runItemCmdNoAuth は接続情報なしでコマンドを実行する（Client が nil になる）。
func runItemCmdNoAuth(args ...string) (stdout string, err error) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return &itemMockClient{}, nil
	}

	root := cmd.NewRootCmdWithOptions(factory, nil)
	outBuf := &bytes.Buffer{}
	root.SetOut(outBuf)
	root.SetErr(&bytes.Buffer{})
	root.SilenceErrors = true

	// --endpoint を指定しないため Client が nil になる
	root.SetArgs(append([]string{"item"}, args...))

	err = root.Execute()
	return outBuf.String(), err
}

// --- item get テスト ---

// TestItemGet_Success は item get が JSON ドキュメントを stdout に出力することを確認する (要件 7.1)
func TestItemGet_Success(t *testing.T) {
	doc := json.RawMessage(`{"id":"item1","name":"テストアイテム"}`)

	mockClient := &itemMockClient{
		getItemFn: func(_ context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error) {
			if databaseID != "mydb" {
				t.Errorf("databaseID = %q, want %q", databaseID, "mydb")
			}
			if containerID != "mycontainer" {
				t.Errorf("containerID = %q, want %q", containerID, "mycontainer")
			}
			if itemID != "item1" {
				t.Errorf("itemID = %q, want %q", itemID, "item1")
			}
			if partitionKey != "item1" {
				t.Errorf("partitionKey = %q, want %q", partitionKey, "item1")
			}
			return doc, nil
		},
	}

	out, _, err := runItemCmd(mockClient,
		"get",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err != nil {
		t.Fatalf("item get エラー: %v", err)
	}
	if !strings.Contains(out, "item1") {
		t.Errorf("出力に item1 が含まれていない: %q", out)
	}
}

// TestItemGet_NotFound は存在しないドキュメントの get が適切なエラーを返すことを確認する (要件 7.5)
func TestItemGet_NotFound(t *testing.T) {
	mockClient := &itemMockClient{
		getItemFn: func(_ context.Context, _, _, _, _ string) (json.RawMessage, error) {
			return nil, &client.CosmosError{StatusCode: 404, Message: "Not Found"}
		},
	}

	_, _, err := runItemCmd(mockClient,
		"get",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "nonexistent",
		"--partition-key", "nonexistent",
	)
	if err == nil {
		t.Error("存在しないドキュメントの get はエラーが返るはず")
	}
	if !strings.Contains(err.Error(), "404") || !strings.Contains(err.Error(), "見つかりません") {
		t.Errorf("エラーメッセージに '404' と '見つかりません' が含まれていない: %v", err)
	}
}

// TestItemGet_MissingDatabase は --database フラグ未指定の場合にエラーを返すことを確認する
func TestItemGet_MissingDatabase(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"get",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("--database 未指定の場合はエラーが返るはず")
	}
}

// TestItemGet_MissingContainer は --container フラグ未指定の場合にエラーを返すことを確認する
func TestItemGet_MissingContainer(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"get",
		"--database", "mydb",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("--container 未指定の場合はエラーが返るはず")
	}
}

// TestItemGet_MissingID は --id フラグ未指定の場合にエラーを返すことを確認する
func TestItemGet_MissingID(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"get",
		"--database", "mydb",
		"--container", "mycontainer",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("--id 未指定の場合はエラーが返るはず")
	}
}

// TestItemGet_MissingPartitionKey は --partition-key フラグ未指定の場合にエラーを返すことを確認する
func TestItemGet_MissingPartitionKey(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"get",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
	)
	if err == nil {
		t.Error("--partition-key 未指定の場合はエラーが返るはず")
	}
}

// TestItemGet_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestItemGet_NoAuth(t *testing.T) {
	_, err := runItemCmdNoAuth("get",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestItemGet_ClientError はクライアントエラーが伝播することを確認する
func TestItemGet_ClientError(t *testing.T) {
	mockClient := &itemMockClient{
		getItemFn: func(_ context.Context, _, _, _, _ string) (json.RawMessage, error) {
			return nil, &client.CosmosError{StatusCode: 401, Message: "認証エラー"}
		},
	}

	_, _, err := runItemCmd(mockClient,
		"get",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("クライアントエラー時はエラーが返るはず")
	}
}

// --- item create テスト ---

// TestItemCreate_Success は JSON 文字列からドキュメントを作成できることを確認する (要件 7.2)
func TestItemCreate_Success(t *testing.T) {
	var gotDatabaseID, gotContainerID string
	var gotItem json.RawMessage

	mockClient := &itemMockClient{
		createItemFn: func(_ context.Context, databaseID, containerID string, item json.RawMessage, _ string) error {
			gotDatabaseID = databaseID
			gotContainerID = containerID
			gotItem = item
			return nil
		},
	}

	bodyJSON := `{"id":"item1","name":"テスト"}`
	out, _, err := runItemCmd(mockClient,
		"create",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", bodyJSON,
	)
	if err != nil {
		t.Fatalf("item create エラー: %v", err)
	}
	if gotDatabaseID != "mydb" {
		t.Errorf("databaseID = %q, want %q", gotDatabaseID, "mydb")
	}
	if gotContainerID != "mycontainer" {
		t.Errorf("containerID = %q, want %q", gotContainerID, "mycontainer")
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(gotItem, &parsed); err != nil {
		t.Errorf("渡された item が不正な JSON: %v", err)
	}
	if parsed["id"] != "item1" {
		t.Errorf("item.id = %v, want item1", parsed["id"])
	}
	if !strings.Contains(out, "作成") {
		t.Errorf("成功メッセージに '作成' が含まれていない: %q", out)
	}
}

// TestItemCreate_WithFile は @file.json 形式でファイルからドキュメントを作成できることを確認する (要件 7.2)
func TestItemCreate_WithFile(t *testing.T) {
	// 一時ファイルに JSON を書き込む
	tmpFile, err := os.CreateTemp(t.TempDir(), "item-*.json")
	if err != nil {
		t.Fatalf("一時ファイル作成エラー: %v", err)
	}
	bodyJSON := `{"id":"file-item","value":42}`
	if _, err := tmpFile.WriteString(bodyJSON); err != nil {
		t.Fatalf("一時ファイル書き込みエラー: %v", err)
	}
	tmpFile.Close()

	var gotItem json.RawMessage
	mockClient := &itemMockClient{
		createItemFn: func(_ context.Context, _, _ string, item json.RawMessage, _ string) error {
			gotItem = item
			return nil
		},
	}

	_, _, err = runItemCmd(mockClient,
		"create",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", "@"+tmpFile.Name(),
	)
	if err != nil {
		t.Fatalf("item create @file エラー: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(gotItem, &parsed); err != nil {
		t.Errorf("ファイルから読み込んだ item が不正な JSON: %v", err)
	}
	if parsed["id"] != "file-item" {
		t.Errorf("item.id = %v, want file-item", parsed["id"])
	}
}

// TestItemCreate_InvalidJSON は不正な JSON 文字列の場合にエラーを返すことを確認する
func TestItemCreate_InvalidJSON(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"create",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", "not-valid-json",
	)
	if err == nil {
		t.Error("不正な JSON の場合はエラーが返るはず")
	}
}

// TestItemCreate_NonexistentFile は存在しないファイルパスの場合にエラーを返すことを確認する
func TestItemCreate_NonexistentFile(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"create",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", "@/nonexistent/path/to/file.json",
	)
	if err == nil {
		t.Error("存在しないファイルの場合はエラーが返るはず")
	}
}

// TestItemCreate_MissingBody は --body フラグ未指定の場合にエラーを返すことを確認する
func TestItemCreate_MissingBody(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"create",
		"--database", "mydb",
		"--container", "mycontainer",
	)
	if err == nil {
		t.Error("--body 未指定の場合はエラーが返るはず")
	}
}

// TestItemCreate_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestItemCreate_NoAuth(t *testing.T) {
	_, err := runItemCmdNoAuth("create",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", `{"id":"1"}`,
	)
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestItemCreate_ClientError はクライアントエラーが伝播することを確認する
func TestItemCreate_ClientError(t *testing.T) {
	mockClient := &itemMockClient{
		createItemFn: func(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
			return &client.CosmosError{StatusCode: 409, Message: "ドキュメントが既に存在します"}
		},
	}

	_, _, err := runItemCmd(mockClient,
		"create",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", `{"id":"1"}`,
	)
	if err == nil {
		t.Error("クライアントエラー時はエラーが返るはず")
	}
}

// --- item upsert テスト ---

// TestItemUpsert_Success は JSON 文字列からドキュメントを upsert できることを確認する (要件 7.3)
func TestItemUpsert_Success(t *testing.T) {
	var gotDatabaseID, gotContainerID string
	var gotItem json.RawMessage

	mockClient := &itemMockClient{
		upsertItemFn: func(_ context.Context, databaseID, containerID string, item json.RawMessage, _ string) error {
			gotDatabaseID = databaseID
			gotContainerID = containerID
			gotItem = item
			return nil
		},
	}

	bodyJSON := `{"id":"item1","name":"更新済み"}`
	out, _, err := runItemCmd(mockClient,
		"upsert",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", bodyJSON,
	)
	if err != nil {
		t.Fatalf("item upsert エラー: %v", err)
	}
	if gotDatabaseID != "mydb" {
		t.Errorf("databaseID = %q, want %q", gotDatabaseID, "mydb")
	}
	if gotContainerID != "mycontainer" {
		t.Errorf("containerID = %q, want %q", gotContainerID, "mycontainer")
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(gotItem, &parsed); err != nil {
		t.Errorf("渡された item が不正な JSON: %v", err)
	}
	if !strings.Contains(out, "upsert") {
		t.Errorf("成功メッセージに 'upsert' が含まれていない: %q", out)
	}
}

// TestItemUpsert_WithFile は @file.json 形式で upsert できることを確認する (要件 7.3)
func TestItemUpsert_WithFile(t *testing.T) {
	tmpFile, err := os.CreateTemp(t.TempDir(), "upsert-*.json")
	if err != nil {
		t.Fatalf("一時ファイル作成エラー: %v", err)
	}
	bodyJSON := `{"id":"upsert-item","value":99}`
	if _, err := tmpFile.WriteString(bodyJSON); err != nil {
		t.Fatalf("一時ファイル書き込みエラー: %v", err)
	}
	tmpFile.Close()

	var gotItem json.RawMessage
	mockClient := &itemMockClient{
		upsertItemFn: func(_ context.Context, _, _ string, item json.RawMessage, _ string) error {
			gotItem = item
			return nil
		},
	}

	_, _, err = runItemCmd(mockClient,
		"upsert",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", "@"+tmpFile.Name(),
	)
	if err != nil {
		t.Fatalf("item upsert @file エラー: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(gotItem, &parsed); err != nil {
		t.Errorf("ファイルから読み込んだ item が不正な JSON: %v", err)
	}
	if parsed["id"] != "upsert-item" {
		t.Errorf("item.id = %v, want upsert-item", parsed["id"])
	}
}

// TestItemUpsert_InvalidJSON は不正な JSON の場合にエラーを返すことを確認する
func TestItemUpsert_InvalidJSON(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"upsert",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", "{invalid}",
	)
	if err == nil {
		t.Error("不正な JSON の場合はエラーが返るはず")
	}
}

// TestItemUpsert_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestItemUpsert_NoAuth(t *testing.T) {
	_, err := runItemCmdNoAuth("upsert",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", `{"id":"1"}`,
	)
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestItemUpsert_ClientError はクライアントエラーが伝播することを確認する
func TestItemUpsert_ClientError(t *testing.T) {
	mockClient := &itemMockClient{
		upsertItemFn: func(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
			return &client.CosmosError{StatusCode: 500, Message: "内部エラー"}
		},
	}

	_, _, err := runItemCmd(mockClient,
		"upsert",
		"--database", "mydb",
		"--container", "mycontainer",
		"--body", `{"id":"1"}`,
	)
	if err == nil {
		t.Error("クライアントエラー時はエラーが返るはず")
	}
}

// --- item delete テスト ---

// TestItemDelete_Success はドキュメントを正常に削除できることを確認する (要件 7.4)
func TestItemDelete_Success(t *testing.T) {
	var gotDatabaseID, gotContainerID, gotItemID, gotPartitionKey string

	mockClient := &itemMockClient{
		deleteItemFn: func(_ context.Context, databaseID, containerID, itemID, partitionKey string) error {
			gotDatabaseID = databaseID
			gotContainerID = containerID
			gotItemID = itemID
			gotPartitionKey = partitionKey
			return nil
		},
	}

	out, _, err := runItemCmd(mockClient,
		"delete",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err != nil {
		t.Fatalf("item delete エラー: %v", err)
	}
	if gotDatabaseID != "mydb" {
		t.Errorf("databaseID = %q, want %q", gotDatabaseID, "mydb")
	}
	if gotContainerID != "mycontainer" {
		t.Errorf("containerID = %q, want %q", gotContainerID, "mycontainer")
	}
	if gotItemID != "item1" {
		t.Errorf("itemID = %q, want %q", gotItemID, "item1")
	}
	if gotPartitionKey != "item1" {
		t.Errorf("partitionKey = %q, want %q", gotPartitionKey, "item1")
	}
	if !strings.Contains(out, "削除") {
		t.Errorf("成功メッセージに '削除' が含まれていない: %q", out)
	}
}

// TestItemDelete_NotFound は存在しないドキュメントの delete が適切なエラーを返すことを確認する (要件 7.5)
func TestItemDelete_NotFound(t *testing.T) {
	mockClient := &itemMockClient{
		deleteItemFn: func(_ context.Context, _, _, _, _ string) error {
			return &client.CosmosError{StatusCode: 404, Message: "Not Found"}
		},
	}

	_, _, err := runItemCmd(mockClient,
		"delete",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "nonexistent",
		"--partition-key", "nonexistent",
	)
	if err == nil {
		t.Error("存在しないドキュメントの delete はエラーが返るはず")
	}
	if !strings.Contains(err.Error(), "404") || !strings.Contains(err.Error(), "見つかりません") {
		t.Errorf("エラーメッセージに '404' と '見つかりません' が含まれていない: %v", err)
	}
}

// TestItemDelete_MissingDatabase は --database フラグ未指定の場合にエラーを返すことを確認する
func TestItemDelete_MissingDatabase(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"delete",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("--database 未指定の場合はエラーが返るはず")
	}
}

// TestItemDelete_MissingID は --id フラグ未指定の場合にエラーを返すことを確認する
func TestItemDelete_MissingID(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"delete",
		"--database", "mydb",
		"--container", "mycontainer",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("--id 未指定の場合はエラーが返るはず")
	}
}

// TestItemDelete_MissingPartitionKey は --partition-key フラグ未指定の場合にエラーを返すことを確認する
func TestItemDelete_MissingPartitionKey(t *testing.T) {
	mockClient := &itemMockClient{}

	_, _, err := runItemCmd(mockClient,
		"delete",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
	)
	if err == nil {
		t.Error("--partition-key 未指定の場合はエラーが返るはず")
	}
}

// TestItemDelete_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestItemDelete_NoAuth(t *testing.T) {
	_, err := runItemCmdNoAuth("delete",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestItemDelete_ClientError はクライアントエラーが伝播することを確認する
func TestItemDelete_ClientError(t *testing.T) {
	mockClient := &itemMockClient{
		deleteItemFn: func(_ context.Context, _, _, _, _ string) error {
			return &client.CosmosError{StatusCode: 403, Message: "権限がありません"}
		},
	}

	_, _, err := runItemCmd(mockClient,
		"delete",
		"--database", "mydb",
		"--container", "mycontainer",
		"--id", "item1",
		"--partition-key", "item1",
	)
	if err == nil {
		t.Error("クライアントエラー時はエラーが返るはず")
	}
}

// --- サブコマンド登録テスト ---

// TestItemSubCmdRegistered は item サブコマンドが root に登録されていることを確認する
func TestItemSubCmdRegistered(t *testing.T) {
	root := cmd.NewRootCmd()
	var found bool
	for _, c := range root.Commands() {
		if c.Name() == "item" {
			found = true
			break
		}
	}
	if !found {
		t.Error("item サブコマンドが root に登録されていない")
	}
}

// TestItemCmdHasSubCommands は item の get/create/upsert/delete サブコマンドが存在することを確認する
func TestItemCmdHasSubCommands(t *testing.T) {
	itemCmd := cmd.NewItemCmd()
	subCmds := map[string]bool{}
	for _, c := range itemCmd.Commands() {
		subCmds[c.Name()] = true
	}
	for _, name := range []string{"get", "create", "upsert", "delete"} {
		if !subCmds[name] {
			t.Errorf("item %s サブコマンドが存在しない", name)
		}
	}
}
