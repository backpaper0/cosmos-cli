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

// queryMockClient はクエリテスト用の CosmosClient モック。
type queryMockClient struct {
	queryFn func(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error)
}

func (m *queryMockClient) ListDatabases(_ context.Context) ([]client.DatabaseInfo, error) {
	return nil, nil
}
func (m *queryMockClient) CreateDatabase(_ context.Context, _ string, _ *int32) error { return nil }
func (m *queryMockClient) DeleteDatabase(_ context.Context, _ string) error           { return nil }

func (m *queryMockClient) ListContainers(_ context.Context, _ string) ([]client.ContainerInfo, error) {
	return nil, nil
}
func (m *queryMockClient) CreateContainer(_ context.Context, _ string, _ client.ContainerProperties) error {
	return nil
}
func (m *queryMockClient) DescribeContainer(_ context.Context, _, _ string) (*client.ContainerDetails, error) {
	return nil, nil
}
func (m *queryMockClient) DeleteContainer(_ context.Context, _, _ string) error { return nil }

func (m *queryMockClient) GetItem(_ context.Context, _, _, _, _ string) (json.RawMessage, error) {
	return nil, nil
}
func (m *queryMockClient) CreateItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *queryMockClient) UpsertItem(_ context.Context, _, _ string, _ json.RawMessage, _ string) error {
	return nil
}
func (m *queryMockClient) DeleteItem(_ context.Context, _, _, _, _ string) error { return nil }

func (m *queryMockClient) Query(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error) {
	if m.queryFn != nil {
		return m.queryFn(ctx, databaseID, containerID, query)
	}
	return nil, nil
}

// runQueryCmd はクエリサブコマンドを実行し、stdout・stderr の内容とエラーを返すヘルパー。
func runQueryCmd(mockClient client.CosmosClient, args ...string) (stdout, stderr string, err error) {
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
		"query",
	}, args...)
	root.SetArgs(fullArgs)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

// runQueryCmdWithOutput は出力フォーマットを指定してクエリサブコマンドを実行するヘルパー。
func runQueryCmdWithOutput(mockClient client.CosmosClient, outputFormat string, args ...string) (stdout, stderr string, err error) {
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
		"--output", outputFormat,
		"query",
	}, args...)
	root.SetArgs(fullArgs)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

// runQueryCmdNoAuth は接続情報なしでコマンドを実行する（Client が nil になる）。
func runQueryCmdNoAuth(args ...string) (stdout string, err error) {
	factory := func(endpoint, key string, insecure bool, _ io.Writer) (client.CosmosClient, error) {
		return &queryMockClient{}, nil
	}

	root := cmd.NewRootCmdWithOptions(factory, nil)
	outBuf := &bytes.Buffer{}
	root.SetOut(outBuf)
	root.SetErr(&bytes.Buffer{})
	root.SilenceErrors = true

	root.SetArgs(append([]string{"query"}, args...))

	err = root.Execute()
	return outBuf.String(), err
}

// --- query テスト ---

// TestQueryCmd_Success はクエリ結果を JSON 配列で出力することを確認する (要件 8.1)
func TestQueryCmd_Success(t *testing.T) {
	results := []json.RawMessage{
		json.RawMessage(`{"id":"1","name":"アリス"}`),
		json.RawMessage(`{"id":"2","name":"ボブ"}`),
	}

	mockClient := &queryMockClient{
		queryFn: func(_ context.Context, databaseID, containerID, query string) ([]json.RawMessage, error) {
			if databaseID != "mydb" {
				t.Errorf("databaseID = %q, want %q", databaseID, "mydb")
			}
			if containerID != "mycontainer" {
				t.Errorf("containerID = %q, want %q", containerID, "mycontainer")
			}
			if query != "SELECT * FROM c" {
				t.Errorf("query = %q, want %q", query, "SELECT * FROM c")
			}
			return results, nil
		},
	}

	out, _, err := runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
		"--query", "SELECT * FROM c",
	)
	if err != nil {
		t.Fatalf("query エラー: %v", err)
	}
	if !strings.Contains(out, "アリス") {
		t.Errorf("出力に 'アリス' が含まれていない: %q", out)
	}
	if !strings.Contains(out, "ボブ") {
		t.Errorf("出力に 'ボブ' が含まれていない: %q", out)
	}
}

// TestQueryCmd_EmptyResult は結果が空の場合に空の JSON 配列を出力することを確認する (要件 8.1)
func TestQueryCmd_EmptyResult(t *testing.T) {
	mockClient := &queryMockClient{
		queryFn: func(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
			return []json.RawMessage{}, nil
		},
	}

	out, _, err := runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
		"--query", "SELECT * FROM c WHERE 1=0",
	)
	if err != nil {
		t.Fatalf("query エラー: %v", err)
	}
	// 空配列が出力されること
	if !strings.Contains(out, "[]") {
		t.Errorf("空結果の出力に '[]' が含まれていない: %q", out)
	}
}

// TestQueryCmd_TableOutput は --output table でテーブル形式で出力することを確認する (要件 8.2)
func TestQueryCmd_TableOutput(t *testing.T) {
	results := []json.RawMessage{
		json.RawMessage(`{"id":"1","name":"アリス"}`),
		json.RawMessage(`{"id":"2","name":"ボブ"}`),
	}

	mockClient := &queryMockClient{
		queryFn: func(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
			return results, nil
		},
	}

	out, _, err := runQueryCmdWithOutput(mockClient, "table",
		"--database", "mydb",
		"--container", "mycontainer",
		"--query", "SELECT * FROM c",
	)
	if err != nil {
		t.Fatalf("query --output table エラー: %v", err)
	}
	// テーブルヘッダーと行が含まれること
	if !strings.Contains(out, "ID") || !strings.Contains(out, "NAME") {
		t.Errorf("テーブル出力にカラムヘッダーが含まれていない: %q", out)
	}
	if !strings.Contains(out, "アリス") {
		t.Errorf("テーブル出力に 'アリス' が含まれていない: %q", out)
	}
}

// TestQueryCmd_QueryFile は --query-file でファイルからクエリを読み込むことを確認する (要件 8.3)
func TestQueryCmd_QueryFile(t *testing.T) {
	// 一時ファイルにクエリを書き込む
	tmpFile, err := os.CreateTemp(t.TempDir(), "query-*.sql")
	if err != nil {
		t.Fatalf("一時ファイル作成エラー: %v", err)
	}
	queryStr := "SELECT c.id, c.name FROM c ORDER BY c.id"
	if _, err := tmpFile.WriteString(queryStr); err != nil {
		t.Fatalf("一時ファイル書き込みエラー: %v", err)
	}
	tmpFile.Close()

	var gotQuery string
	mockClient := &queryMockClient{
		queryFn: func(_ context.Context, _, _, query string) ([]json.RawMessage, error) {
			gotQuery = query
			return []json.RawMessage{json.RawMessage(`{"id":"1"}`)}, nil
		},
	}

	_, _, err = runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
		"--query-file", tmpFile.Name(),
	)
	if err != nil {
		t.Fatalf("query --query-file エラー: %v", err)
	}
	if gotQuery != queryStr {
		t.Errorf("query = %q, want %q", gotQuery, queryStr)
	}
}

// TestQueryCmd_ClientError はクライアントエラーが伝播することを確認する (要件 8.5)
func TestQueryCmd_ClientError(t *testing.T) {
	mockClient := &queryMockClient{
		queryFn: func(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
			return nil, &client.CosmosError{StatusCode: 400, Message: "クエリ構文エラー: 無効なトークン"}
		},
	}

	_, _, err := runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
		"--query", "INVALID QUERY",
	)
	if err == nil {
		t.Error("クライアントエラー時はエラーが返るはず")
	}
	if !strings.Contains(err.Error(), "クエリ構文エラー") {
		t.Errorf("エラーメッセージに 'クエリ構文エラー' が含まれていない: %v", err)
	}
}

// TestQueryCmd_MissingDatabase は --database フラグ未指定の場合にエラーを返すことを確認する
func TestQueryCmd_MissingDatabase(t *testing.T) {
	mockClient := &queryMockClient{}

	_, _, err := runQueryCmd(mockClient,
		"--container", "mycontainer",
		"--query", "SELECT * FROM c",
	)
	if err == nil {
		t.Error("--database 未指定の場合はエラーが返るはず")
	}
}

// TestQueryCmd_MissingContainer は --container フラグ未指定の場合にエラーを返すことを確認する
func TestQueryCmd_MissingContainer(t *testing.T) {
	mockClient := &queryMockClient{}

	_, _, err := runQueryCmd(mockClient,
		"--database", "mydb",
		"--query", "SELECT * FROM c",
	)
	if err == nil {
		t.Error("--container 未指定の場合はエラーが返るはず")
	}
}

// TestQueryCmd_MissingQuery は --query も --query-file も未指定の場合にエラーを返すことを確認する
func TestQueryCmd_MissingQuery(t *testing.T) {
	mockClient := &queryMockClient{}

	_, _, err := runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
	)
	if err == nil {
		t.Error("--query も --query-file も未指定の場合はエラーが返るはず")
	}
}

// TestQueryCmd_QueryFileNotFound は存在しないファイルパスの場合にエラーを返すことを確認する
func TestQueryCmd_QueryFileNotFound(t *testing.T) {
	mockClient := &queryMockClient{}

	_, _, err := runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
		"--query-file", "/nonexistent/path/to/query.sql",
	)
	if err == nil {
		t.Error("存在しないファイルの場合はエラーが返るはず")
	}
}

// TestQueryCmd_BothQueryAndFile は --query と --query-file を同時指定した場合にエラーを返すことを確認する
func TestQueryCmd_BothQueryAndFile(t *testing.T) {
	tmpFile, err := os.CreateTemp(t.TempDir(), "query-*.sql")
	if err != nil {
		t.Fatalf("一時ファイル作成エラー: %v", err)
	}
	_, _ = tmpFile.WriteString("SELECT * FROM c")
	tmpFile.Close()

	mockClient := &queryMockClient{}

	_, _, err = runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
		"--query", "SELECT * FROM c",
		"--query-file", tmpFile.Name(),
	)
	if err == nil {
		t.Error("--query と --query-file 同時指定の場合はエラーが返るはず")
	}
}

// TestQueryCmd_NoAuth は接続情報なしの場合にエラーを返すことを確認する
func TestQueryCmd_NoAuth(t *testing.T) {
	_, err := runQueryCmdNoAuth(
		"--database", "mydb",
		"--container", "mycontainer",
		"--query", "SELECT * FROM c",
	)
	if err == nil {
		t.Error("接続情報なしの場合はエラーが返るはず")
	}
}

// TestQuerySubCmdRegistered は query サブコマンドが root に登録されていることを確認する
func TestQuerySubCmdRegistered(t *testing.T) {
	root := cmd.NewRootCmd()
	var found bool
	for _, c := range root.Commands() {
		if c.Name() == "query" {
			found = true
			break
		}
	}
	if !found {
		t.Error("query サブコマンドが root に登録されていない")
	}
}

// TestQueryCmd_SingleResult は単一結果でも JSON 配列として出力することを確認する (要件 8.1)
func TestQueryCmd_SingleResult(t *testing.T) {
	results := []json.RawMessage{
		json.RawMessage(`{"id":"1","value":42}`),
	}

	mockClient := &queryMockClient{
		queryFn: func(_ context.Context, _, _, _ string) ([]json.RawMessage, error) {
			return results, nil
		},
	}

	out, _, err := runQueryCmd(mockClient,
		"--database", "mydb",
		"--container", "mycontainer",
		"--query", "SELECT TOP 1 * FROM c",
	)
	if err != nil {
		t.Fatalf("query エラー: %v", err)
	}
	if !strings.Contains(out, "42") {
		t.Errorf("出力に '42' が含まれていない: %q", out)
	}
}
