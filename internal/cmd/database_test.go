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

// databaseMockClient はデータベーステスト用の CosmosClient モック。
// 各メソッドの挙動を関数フィールドで差し替えられる。
type databaseMockClient struct {
	listDatabasesFn  func(ctx context.Context) ([]client.DatabaseInfo, error)
	createDatabaseFn func(ctx context.Context, id string, throughput *int32) error
	deleteDatabaseFn func(ctx context.Context, id string) error
}

func (m *databaseMockClient) ListDatabases(ctx context.Context) ([]client.DatabaseInfo, error) {
	if m.listDatabasesFn != nil {
		return m.listDatabasesFn(ctx)
	}
	return nil, nil
}

func (m *databaseMockClient) CreateDatabase(ctx context.Context, id string, throughput *int32) error {
	if m.createDatabaseFn != nil {
		return m.createDatabaseFn(ctx, id, throughput)
	}
	return nil
}

func (m *databaseMockClient) DeleteDatabase(ctx context.Context, id string) error {
	if m.deleteDatabaseFn != nil {
		return m.deleteDatabaseFn(ctx, id)
	}
	return nil
}

func (m *databaseMockClient) ListContainers(_ context.Context, _ string) ([]client.ContainerInfo, error) {
	return nil, nil
}
func (m *databaseMockClient) CreateContainer(_ context.Context, _ string, _ client.ContainerProperties) error {
	return nil
}
func (m *databaseMockClient) DescribeContainer(_ context.Context, _, _ string) (*client.ContainerDetails, error) {
	return nil, nil
}
func (m *databaseMockClient) DeleteContainer(_ context.Context, _, _ string) error { return nil }
func (m *databaseMockClient) GetItem(_ context.Context, _, _, _, _ string) (json.RawMessage, error) {
	return nil, nil
}
func (m *databaseMockClient) CreateItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *databaseMockClient) UpsertItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *databaseMockClient) DeleteItem(_ context.Context, _, _, _, _ string) error { return nil }
func (m *databaseMockClient) Query(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
	return nil, nil
}

// runDatabaseCmd はデータベースサブコマンドを実行し、stdout・stderr の内容とエラーを返すヘルパー。
// stdinInput が空文字でない場合、stdin として注入する。
func runDatabaseCmd(mockClient client.CosmosClient, stdinInput string, args ...string) (stdout, stderr string, err error) {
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
		"database",
	}, args...)
	root.SetArgs(fullArgs)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

// runDatabaseCmdNoAuth は接続情報なしでコマンドを実行する（Client が nil になる）。
func runDatabaseCmdNoAuth(args ...string) (stdout string, err error) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return &databaseMockClient{}, nil
	}

	root := cmd.NewRootCmdWithOptions(factory, nil)
	outBuf := &bytes.Buffer{}
	root.SetOut(outBuf)
	root.SetErr(&bytes.Buffer{})
	root.SilenceErrors = true

	// --endpoint を指定しないため Client が nil になる
	root.SetArgs(append([]string{"database"}, args...))

	err = root.Execute()
	return outBuf.String(), err
}

// --- database list テスト ---

// TestDatabaseList_Success はデータベース一覧が正常に出力されることを確認する (要件 5.1)
func TestDatabaseList_Success(t *testing.T) {
	mockClient := &databaseMockClient{
		listDatabasesFn: func(_ context.Context) ([]client.DatabaseInfo, error) {
			tp := int32(400)
			return []client.DatabaseInfo{
				{ID: "db1", Throughput: &tp},
				{ID: "db2"},
			}, nil
		},
	}

	out, _, err := runDatabaseCmd(mockClient, "", "list")
	if err != nil {
		t.Fatalf("database list エラー: %v", err)
	}
	if !strings.Contains(out, "db1") {
		t.Errorf("出力に db1 が含まれていない: %q", out)
	}
	if !strings.Contains(out, "db2") {
		t.Errorf("出力に db2 が含まれていない: %q", out)
	}
}

// TestDatabaseList_Empty はデータベースが空の場合に正常終了することを確認する
func TestDatabaseList_Empty(t *testing.T) {
	mockClient := &databaseMockClient{
		listDatabasesFn: func(_ context.Context) ([]client.DatabaseInfo, error) {
			return []client.DatabaseInfo{}, nil
		},
	}

	_, _, err := runDatabaseCmd(mockClient, "", "list")
	if err != nil {
		t.Fatalf("空リストで database list がエラー: %v", err)
	}
}

// TestDatabaseList_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestDatabaseList_NoAuth(t *testing.T) {
	_, err := runDatabaseCmdNoAuth("list")
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestDatabaseList_ClientError はクライアントエラーが伝播することを確認する
func TestDatabaseList_ClientError(t *testing.T) {
	mockClient := &databaseMockClient{
		listDatabasesFn: func(_ context.Context) ([]client.DatabaseInfo, error) {
			return nil, &client.CosmosError{StatusCode: 401, Message: "認証エラー"}
		},
	}

	_, _, err := runDatabaseCmd(mockClient, "", "list")
	if err == nil {
		t.Error("クライアントエラー時は Execute() がエラーを返すはず")
	}
}

// --- database create テスト ---

// TestDatabaseCreate_Success はデータベースを正常に作成できることを確認する (要件 5.2)
func TestDatabaseCreate_Success(t *testing.T) {
	var gotID string
	var gotThroughput *int32

	mockClient := &databaseMockClient{
		createDatabaseFn: func(_ context.Context, id string, throughput *int32) error {
			gotID = id
			gotThroughput = throughput
			return nil
		},
	}

	out, _, err := runDatabaseCmd(mockClient, "", "create", "mydb")
	if err != nil {
		t.Fatalf("database create エラー: %v", err)
	}
	if gotID != "mydb" {
		t.Errorf("ID = %q, want %q", gotID, "mydb")
	}
	if gotThroughput != nil {
		t.Errorf("--throughput 未指定の場合 throughput は nil のはず")
	}
	if !strings.Contains(out, "mydb") {
		t.Errorf("成功メッセージに DB 名が含まれていない: %q", out)
	}
}

// TestDatabaseCreate_WithThroughput は --throughput フラグが正しく渡されることを確認する (要件 5.2)
func TestDatabaseCreate_WithThroughput(t *testing.T) {
	var gotThroughput *int32

	mockClient := &databaseMockClient{
		createDatabaseFn: func(_ context.Context, id string, throughput *int32) error {
			gotThroughput = throughput
			return nil
		},
	}

	_, _, err := runDatabaseCmd(mockClient, "", "create", "mydb", "--throughput", "1000")
	if err != nil {
		t.Fatalf("database create --throughput エラー: %v", err)
	}
	if gotThroughput == nil {
		t.Fatal("throughput が nil (--throughput が伝達されていない)")
	}
	if *gotThroughput != 1000 {
		t.Errorf("throughput = %d, want 1000", *gotThroughput)
	}
}

// TestDatabaseCreate_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestDatabaseCreate_NoAuth(t *testing.T) {
	_, err := runDatabaseCmdNoAuth("create", "mydb")
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestDatabaseCreate_ClientError はクライアントエラーが伝播することを確認する
func TestDatabaseCreate_ClientError(t *testing.T) {
	mockClient := &databaseMockClient{
		createDatabaseFn: func(_ context.Context, id string, throughput *int32) error {
			return &client.CosmosError{StatusCode: 409, Message: "データベースが既に存在します"}
		},
	}

	_, _, err := runDatabaseCmd(mockClient, "", "create", "mydb")
	if err == nil {
		t.Error("クライアントエラー時は Execute() がエラーを返すはず")
	}
}

// --- database delete テスト ---

// TestDatabaseDelete_WithYesFlag は --yes フラグで確認なしに削除できることを確認する (要件 5.3)
func TestDatabaseDelete_WithYesFlag(t *testing.T) {
	var gotID string

	mockClient := &databaseMockClient{
		deleteDatabaseFn: func(_ context.Context, id string) error {
			gotID = id
			return nil
		},
	}

	out, _, err := runDatabaseCmd(mockClient, "", "delete", "mydb", "--yes")
	if err != nil {
		t.Fatalf("database delete --yes エラー: %v", err)
	}
	if gotID != "mydb" {
		t.Errorf("削除対象 ID = %q, want %q", gotID, "mydb")
	}
	if !strings.Contains(out, "mydb") {
		t.Errorf("成功メッセージに DB 名が含まれていない: %q", out)
	}
}

// TestDatabaseDelete_ConfirmYes はユーザーが "yes" と入力した場合に削除が実行されることを確認する (要件 5.3)
func TestDatabaseDelete_ConfirmYes(t *testing.T) {
	deleted := false

	mockClient := &databaseMockClient{
		deleteDatabaseFn: func(_ context.Context, id string) error {
			deleted = true
			return nil
		},
	}

	_, _, err := runDatabaseCmd(mockClient, "yes\n", "delete", "mydb")
	if err != nil {
		t.Fatalf("確認 yes 時の database delete エラー: %v", err)
	}
	if !deleted {
		t.Error("yes と入力したのに削除が実行されていない")
	}
}

// TestDatabaseDelete_ConfirmNo はユーザーが "no" と入力した場合に削除が中止されることを確認する (要件 5.3)
func TestDatabaseDelete_ConfirmNo(t *testing.T) {
	deleted := false

	mockClient := &databaseMockClient{
		deleteDatabaseFn: func(_ context.Context, id string) error {
			deleted = true
			return nil
		},
	}

	_, _, err := runDatabaseCmd(mockClient, "no\n", "delete", "mydb")
	if err != nil {
		t.Fatalf("確認 no 時の database delete エラー: %v", err)
	}
	if deleted {
		t.Error("no と入力したのに削除が実行された")
	}
}

// TestDatabaseDelete_NotFound はデータベースが存在しない場合に適切なエラーを返すことを確認する (要件 5.5)
func TestDatabaseDelete_NotFound(t *testing.T) {
	mockClient := &databaseMockClient{
		deleteDatabaseFn: func(_ context.Context, id string) error {
			return &client.CosmosError{StatusCode: 404, Message: "Not Found"}
		},
	}

	_, _, err := runDatabaseCmd(mockClient, "", "delete", "mydb", "--yes")
	if err == nil {
		t.Error("存在しない DB の削除はエラーが返るはず")
	}
	if !strings.Contains(err.Error(), "見つかりません") {
		t.Errorf("エラーメッセージに '見つかりません' が含まれていない: %v", err)
	}
}

// TestDatabaseDelete_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestDatabaseDelete_NoAuth(t *testing.T) {
	_, err := runDatabaseCmdNoAuth("delete", "mydb", "--yes")
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestDatabaseSubCmdRegistered は database サブコマンドが root に登録されていることを確認する
func TestDatabaseSubCmdRegistered(t *testing.T) {
	root := cmd.NewRootCmd()
	var found bool
	for _, c := range root.Commands() {
		if c.Name() == "database" {
			found = true
			break
		}
	}
	if !found {
		t.Error("database サブコマンドが root に登録されていない")
	}
}

// TestDatabaseCmdHasSubCommands は database の list/create/delete サブコマンドが存在することを確認する
func TestDatabaseCmdHasSubCommands(t *testing.T) {
	dbCmd := cmd.NewDatabaseCmd()
	subCmds := map[string]bool{}
	for _, c := range dbCmd.Commands() {
		subCmds[c.Name()] = true
	}
	for _, name := range []string{"list", "create", "delete"} {
		if !subCmds[name] {
			t.Errorf("database %s サブコマンドが存在しない", name)
		}
	}
}
