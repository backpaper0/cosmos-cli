package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/cosmos-cli/cosmos-cli/internal/client"
	"github.com/cosmos-cli/cosmos-cli/internal/cmd"
)

// containerMockClient はコンテナテスト用の CosmosClient モック。
// 各メソッドの挙動を関数フィールドで差し替えられる。
type containerMockClient struct {
	listContainersFn    func(ctx context.Context, databaseID string) ([]client.ContainerInfo, error)
	createContainerFn   func(ctx context.Context, databaseID string, props client.ContainerProperties) error
	describeContainerFn func(ctx context.Context, databaseID, containerID string) (*client.ContainerDetails, error)
	deleteContainerFn   func(ctx context.Context, databaseID, containerID string) error
}

func (m *containerMockClient) ListDatabases(_ context.Context) ([]client.DatabaseInfo, error) {
	return nil, nil
}
func (m *containerMockClient) CreateDatabase(_ context.Context, _ string, _ *int32) error {
	return nil
}
func (m *containerMockClient) DeleteDatabase(_ context.Context, _ string) error { return nil }

func (m *containerMockClient) ListContainers(ctx context.Context, databaseID string) ([]client.ContainerInfo, error) {
	if m.listContainersFn != nil {
		return m.listContainersFn(ctx, databaseID)
	}
	return nil, nil
}
func (m *containerMockClient) CreateContainer(ctx context.Context, databaseID string, props client.ContainerProperties) error {
	if m.createContainerFn != nil {
		return m.createContainerFn(ctx, databaseID, props)
	}
	return nil
}
func (m *containerMockClient) DescribeContainer(ctx context.Context, databaseID, containerID string) (*client.ContainerDetails, error) {
	if m.describeContainerFn != nil {
		return m.describeContainerFn(ctx, databaseID, containerID)
	}
	return nil, nil
}
func (m *containerMockClient) DeleteContainer(ctx context.Context, databaseID, containerID string) error {
	if m.deleteContainerFn != nil {
		return m.deleteContainerFn(ctx, databaseID, containerID)
	}
	return nil
}
func (m *containerMockClient) GetItem(_ context.Context, _, _, _, _ string) (json.RawMessage, error) {
	return nil, nil
}
func (m *containerMockClient) CreateItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *containerMockClient) UpsertItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *containerMockClient) DeleteItem(_ context.Context, _, _, _, _ string) error { return nil }
func (m *containerMockClient) Query(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
	return nil, nil
}

// runContainerCmd はコンテナサブコマンドを実行し、stdout・stderr の内容とエラーを返すヘルパー。
// stdinInput が空文字でない場合、stdin として注入する。
func runContainerCmd(mockClient client.CosmosClient, stdinInput string, args ...string) (stdout, stderr string, err error) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return mockClient, nil
	}

	root := cmd.NewRootCmdWithOptions(factory, nil)
	outBuf := &bytes.Buffer{}
	errBuf := &bytes.Buffer{}
	root.SetOut(outBuf)
	root.SetErr(errBuf)
	root.SilenceErrors = true

	if stdinInput != "" {
		root.SetIn(strings.NewReader(stdinInput))
	}

	fullArgs := append([]string{
		"--endpoint", "https://test.documents.azure.com:443/",
		"--key", "testkey",
		"container",
	}, args...)
	root.SetArgs(fullArgs)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

// runContainerCmdNoAuth は接続情報なしでコマンドを実行する（Client が nil になる）。
func runContainerCmdNoAuth(args ...string) (stdout string, err error) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return &containerMockClient{}, nil
	}

	root := cmd.NewRootCmdWithOptions(factory, nil)
	outBuf := &bytes.Buffer{}
	root.SetOut(outBuf)
	root.SetErr(&bytes.Buffer{})
	root.SilenceErrors = true

	// --endpoint を指定しないため Client が nil になる
	root.SetArgs(append([]string{"container"}, args...))

	err = root.Execute()
	return outBuf.String(), err
}

// --- container list テスト ---

// TestContainerList_Success はコンテナ一覧が正常に出力されることを確認する (要件 6.1)
func TestContainerList_Success(t *testing.T) {
	mockClient := &containerMockClient{
		listContainersFn: func(_ context.Context, databaseID string) ([]client.ContainerInfo, error) {
			if databaseID != "mydb" {
				t.Errorf("databaseID = %q, want %q", databaseID, "mydb")
			}
			tp := int32(400)
			return []client.ContainerInfo{
				{ID: "container1", PartitionKey: "/id", Throughput: &tp},
				{ID: "container2", PartitionKey: "/userId"},
			}, nil
		},
	}

	out, _, err := runContainerCmd(mockClient, "", "list", "--database", "mydb")
	if err != nil {
		t.Fatalf("container list エラー: %v", err)
	}
	if !strings.Contains(out, "container1") {
		t.Errorf("出力に container1 が含まれていない: %q", out)
	}
	if !strings.Contains(out, "container2") {
		t.Errorf("出力に container2 が含まれていない: %q", out)
	}
}

// TestContainerList_Empty はコンテナが空の場合に正常終了することを確認する
func TestContainerList_Empty(t *testing.T) {
	mockClient := &containerMockClient{
		listContainersFn: func(_ context.Context, _ string) ([]client.ContainerInfo, error) {
			return []client.ContainerInfo{}, nil
		},
	}

	_, _, err := runContainerCmd(mockClient, "", "list", "--database", "mydb")
	if err != nil {
		t.Fatalf("空リストで container list がエラー: %v", err)
	}
}

// TestContainerList_MissingDatabase は --database フラグ未指定の場合にエラーを返すことを確認する
func TestContainerList_MissingDatabase(t *testing.T) {
	mockClient := &containerMockClient{}

	_, _, err := runContainerCmd(mockClient, "", "list")
	if err == nil {
		t.Error("--database 未指定の場合はエラーが返るはず")
	}
}

// TestContainerList_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestContainerList_NoAuth(t *testing.T) {
	_, err := runContainerCmdNoAuth("list", "--database", "mydb")
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestContainerList_ClientError はクライアントエラーが伝播することを確認する
func TestContainerList_ClientError(t *testing.T) {
	mockClient := &containerMockClient{
		listContainersFn: func(_ context.Context, _ string) ([]client.ContainerInfo, error) {
			return nil, &client.CosmosError{StatusCode: 401, Message: "認証エラー"}
		},
	}

	_, _, err := runContainerCmd(mockClient, "", "list", "--database", "mydb")
	if err == nil {
		t.Error("クライアントエラー時は Execute() がエラーを返すはず")
	}
}

// --- container create テスト ---

// TestContainerCreate_Success はコンテナを正常に作成できることを確認する (要件 6.2)
func TestContainerCreate_Success(t *testing.T) {
	var gotDatabaseID string
	var gotProps client.ContainerProperties

	mockClient := &containerMockClient{
		createContainerFn: func(_ context.Context, databaseID string, props client.ContainerProperties) error {
			gotDatabaseID = databaseID
			gotProps = props
			return nil
		},
	}

	out, _, err := runContainerCmd(mockClient, "", "create",
		"--database", "mydb",
		"--name", "mycontainer",
		"--partition-key", "/id",
	)
	if err != nil {
		t.Fatalf("container create エラー: %v", err)
	}
	if gotDatabaseID != "mydb" {
		t.Errorf("databaseID = %q, want %q", gotDatabaseID, "mydb")
	}
	if gotProps.ID != "mycontainer" {
		t.Errorf("ContainerID = %q, want %q", gotProps.ID, "mycontainer")
	}
	if gotProps.PartitionKey != "/id" {
		t.Errorf("PartitionKey = %q, want %q", gotProps.PartitionKey, "/id")
	}
	if !strings.Contains(out, "mycontainer") {
		t.Errorf("成功メッセージにコンテナ名が含まれていない: %q", out)
	}
}

// TestContainerCreate_WithThroughput は --throughput フラグが正しく渡されることを確認する
func TestContainerCreate_WithThroughput(t *testing.T) {
	var gotProps client.ContainerProperties

	mockClient := &containerMockClient{
		createContainerFn: func(_ context.Context, _ string, props client.ContainerProperties) error {
			gotProps = props
			return nil
		},
	}

	_, _, err := runContainerCmd(mockClient, "", "create",
		"--database", "mydb",
		"--name", "mycontainer",
		"--partition-key", "/id",
		"--throughput", "1000",
	)
	if err != nil {
		t.Fatalf("container create --throughput エラー: %v", err)
	}
	if gotProps.Throughput == nil {
		t.Fatal("throughput が nil (--throughput が伝達されていない)")
	}
	if *gotProps.Throughput != 1000 {
		t.Errorf("throughput = %d, want 1000", *gotProps.Throughput)
	}
}

// TestContainerCreate_InvalidPartitionKey はパーティションキーが '/' 未始まりの場合にバリデーションエラーを返すことを確認する (要件 6.5)
func TestContainerCreate_InvalidPartitionKey(t *testing.T) {
	mockClient := &containerMockClient{}

	_, _, err := runContainerCmd(mockClient, "", "create",
		"--database", "mydb",
		"--name", "mycontainer",
		"--partition-key", "id", // '/' で始まっていない
	)
	if err == nil {
		t.Error("無効なパーティションキーの場合はエラーが返るはず")
	}
}

// TestContainerCreate_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestContainerCreate_NoAuth(t *testing.T) {
	_, err := runContainerCmdNoAuth("create", "--database", "mydb", "--name", "c", "--partition-key", "/id")
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestContainerCreate_ClientError はクライアントエラーが伝播することを確認する
func TestContainerCreate_ClientError(t *testing.T) {
	mockClient := &containerMockClient{
		createContainerFn: func(_ context.Context, _ string, _ client.ContainerProperties) error {
			return &client.CosmosError{StatusCode: 409, Message: "コンテナが既に存在します"}
		},
	}

	_, _, err := runContainerCmd(mockClient, "", "create",
		"--database", "mydb",
		"--name", "mycontainer",
		"--partition-key", "/id",
	)
	if err == nil {
		t.Error("クライアントエラー時は Execute() がエラーを返すはず")
	}
}

// --- container describe テスト ---

// TestContainerDescribe_Success はコンテナ詳細が正常に出力されることを確認する (要件 6.3)
func TestContainerDescribe_Success(t *testing.T) {
	mockClient := &containerMockClient{
		describeContainerFn: func(_ context.Context, databaseID, containerID string) (*client.ContainerDetails, error) {
			return &client.ContainerDetails{
				ContainerProperties: client.ContainerProperties{
					ID:           "mycontainer",
					PartitionKey: "/id",
				},
				IndexingPolicy: map[string]interface{}{
					"indexingMode": "consistent",
				},
			}, nil
		},
	}

	out, _, err := runContainerCmd(mockClient, "", "describe",
		"--database", "mydb",
		"--name", "mycontainer",
	)
	if err != nil {
		t.Fatalf("container describe エラー: %v", err)
	}
	if !strings.Contains(out, "mycontainer") {
		t.Errorf("出力にコンテナ名が含まれていない: %q", out)
	}
}

// TestContainerDescribe_NotFound はコンテナが存在しない場合にエラーを返すことを確認する
func TestContainerDescribe_NotFound(t *testing.T) {
	mockClient := &containerMockClient{
		describeContainerFn: func(_ context.Context, _, _ string) (*client.ContainerDetails, error) {
			return nil, &client.CosmosError{StatusCode: 404, Message: "Not Found"}
		},
	}

	_, _, err := runContainerCmd(mockClient, "", "describe",
		"--database", "mydb",
		"--name", "mycontainer",
	)
	if err == nil {
		t.Error("存在しないコンテナの describe はエラーが返るはず")
	}
	if !strings.Contains(err.Error(), "見つかりません") {
		t.Errorf("エラーメッセージに '見つかりません' が含まれていない: %v", err)
	}
}

// TestContainerDescribe_MissingDatabase は --database フラグ未指定の場合にエラーを返すことを確認する
func TestContainerDescribe_MissingDatabase(t *testing.T) {
	mockClient := &containerMockClient{}

	_, _, err := runContainerCmd(mockClient, "", "describe", "--name", "mycontainer")
	if err == nil {
		t.Error("--database 未指定の場合はエラーが返るはず")
	}
}

// TestContainerDescribe_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestContainerDescribe_NoAuth(t *testing.T) {
	_, err := runContainerCmdNoAuth("describe", "--database", "mydb", "--name", "mycontainer")
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// --- container delete テスト ---

// TestContainerDelete_WithYesFlag は --yes フラグで確認なしに削除できることを確認する (要件 6.4)
func TestContainerDelete_WithYesFlag(t *testing.T) {
	var gotDatabaseID, gotContainerID string

	mockClient := &containerMockClient{
		deleteContainerFn: func(_ context.Context, databaseID, containerID string) error {
			gotDatabaseID = databaseID
			gotContainerID = containerID
			return nil
		},
	}

	out, _, err := runContainerCmd(mockClient, "", "delete",
		"--database", "mydb",
		"--name", "mycontainer",
		"--yes",
	)
	if err != nil {
		t.Fatalf("container delete --yes エラー: %v", err)
	}
	if gotDatabaseID != "mydb" {
		t.Errorf("databaseID = %q, want %q", gotDatabaseID, "mydb")
	}
	if gotContainerID != "mycontainer" {
		t.Errorf("containerID = %q, want %q", gotContainerID, "mycontainer")
	}
	if !strings.Contains(out, "mycontainer") {
		t.Errorf("成功メッセージにコンテナ名が含まれていない: %q", out)
	}
}

// TestContainerDelete_ConfirmYes はユーザーが "yes" と入力した場合に削除が実行されることを確認する (要件 6.4)
func TestContainerDelete_ConfirmYes(t *testing.T) {
	deleted := false

	mockClient := &containerMockClient{
		deleteContainerFn: func(_ context.Context, _, _ string) error {
			deleted = true
			return nil
		},
	}

	_, _, err := runContainerCmd(mockClient, "yes\n", "delete",
		"--database", "mydb",
		"--name", "mycontainer",
	)
	if err != nil {
		t.Fatalf("確認 yes 時の container delete エラー: %v", err)
	}
	if !deleted {
		t.Error("yes と入力したのに削除が実行されていない")
	}
}

// TestContainerDelete_ConfirmNo はユーザーが "no" と入力した場合に削除が中止されることを確認する (要件 6.4)
func TestContainerDelete_ConfirmNo(t *testing.T) {
	deleted := false

	mockClient := &containerMockClient{
		deleteContainerFn: func(_ context.Context, _, _ string) error {
			deleted = true
			return nil
		},
	}

	_, _, err := runContainerCmd(mockClient, "no\n", "delete",
		"--database", "mydb",
		"--name", "mycontainer",
	)
	if err != nil {
		t.Fatalf("確認 no 時の container delete エラー: %v", err)
	}
	if deleted {
		t.Error("no と入力したのに削除が実行された")
	}
}

// TestContainerDelete_NotFound はコンテナが存在しない場合に適切なエラーを返すことを確認する
func TestContainerDelete_NotFound(t *testing.T) {
	mockClient := &containerMockClient{
		deleteContainerFn: func(_ context.Context, _, _ string) error {
			return &client.CosmosError{StatusCode: 404, Message: "Not Found"}
		},
	}

	_, _, err := runContainerCmd(mockClient, "", "delete",
		"--database", "mydb",
		"--name", "mycontainer",
		"--yes",
	)
	if err == nil {
		t.Error("存在しないコンテナの削除はエラーが返るはず")
	}
	if !strings.Contains(err.Error(), "見つかりません") {
		t.Errorf("エラーメッセージに '見つかりません' が含まれていない: %v", err)
	}
}

// TestContainerDelete_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestContainerDelete_NoAuth(t *testing.T) {
	_, err := runContainerCmdNoAuth("delete", "--database", "mydb", "--name", "mycontainer", "--yes")
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestContainerSubCmdRegistered は container サブコマンドが root に登録されていることを確認する
func TestContainerSubCmdRegistered(t *testing.T) {
	root := cmd.NewRootCmd()
	var found bool
	for _, c := range root.Commands() {
		if c.Name() == "container" {
			found = true
			break
		}
	}
	if !found {
		t.Error("container サブコマンドが root に登録されていない")
	}
}

// TestContainerCmdHasSubCommands は container の list/create/describe/delete サブコマンドが存在することを確認する
func TestContainerCmdHasSubCommands(t *testing.T) {
	containerCmd := cmd.NewContainerCmd()
	subCmds := map[string]bool{}
	for _, c := range containerCmd.Commands() {
		subCmds[c.Name()] = true
	}
	for _, name := range []string{"list", "create", "describe", "delete"} {
		if !subCmds[name] {
			t.Errorf("container %s サブコマンドが存在しない", name)
		}
	}
}
