package testhelper_test

import (
	"strings"
	"testing"
	"time"

	"github.com/cosmos-cli/cosmos-cli/internal/testhelper"
)

// TestUniqueID_HasPrefix はプレフィックスが含まれることを検証する
func TestUniqueID_HasPrefix(t *testing.T) {
	id := testhelper.UniqueID("test")
	if !strings.HasPrefix(id, "test-") {
		t.Errorf("UniqueID(%q) = %q, want prefix %q", "test", id, "test-")
	}
}

// TestUniqueID_IsUnique は同じプレフィックスで 2 回呼ぶと異なる ID が返ることを検証する
func TestUniqueID_IsUnique(t *testing.T) {
	id1 := testhelper.UniqueID("db")
	time.Sleep(1 * time.Millisecond) // 同一ナノ秒を避けるため
	id2 := testhelper.UniqueID("db")
	if id1 == id2 {
		t.Errorf("UniqueID が同じ値を返しました: %q", id1)
	}
}

// TestUniqueID_EmptyPrefix は空プレフィックスでも動作することを検証する
func TestUniqueID_EmptyPrefix(t *testing.T) {
	id := testhelper.UniqueID("")
	if id == "" {
		t.Error("UniqueID(\"\") が空文字を返しました")
	}
}

// TestEmulatorEndpoint_IsHTTP はエミュレーターエンドポイントが http:// 始まりであることを検証する
func TestEmulatorEndpoint_IsHTTP(t *testing.T) {
	if !strings.HasPrefix(testhelper.EmulatorEndpoint, "http://") {
		t.Errorf("EmulatorEndpoint = %q, want http:// prefix", testhelper.EmulatorEndpoint)
	}
}

// TestEmulatorKey_NotEmpty はエミュレーターキーが空でないことを検証する
func TestEmulatorKey_NotEmpty(t *testing.T) {
	if testhelper.EmulatorKey == "" {
		t.Error("EmulatorKey が空文字です")
	}
}

// TestEmulatorEndpoint_HasPort はエミュレーターエンドポイントにポートが含まれることを検証する
func TestEmulatorEndpoint_HasPort(t *testing.T) {
	if !strings.Contains(testhelper.EmulatorEndpoint, ":8081") {
		t.Errorf("EmulatorEndpoint = %q, want port :8081", testhelper.EmulatorEndpoint)
	}
}

// TestNewEmulatorClient_WhenAvailable はエミュレーターが起動中の場合にクライアントが返ることを検証する
// エミュレーターが起動していない場合は自動でスキップする
func TestNewEmulatorClient_WhenAvailable(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	if c == nil {
		t.Fatal("NewEmulatorClient が nil を返しました")
	}
}

// TestCreateTestDatabase_WhenAvailable はエミュレーターが起動中の場合にデータベースが作成できることを検証する
func TestCreateTestDatabase_WhenAvailable(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	dbName := testhelper.UniqueID("testdb")
	got := testhelper.CreateTestDatabase(t, c, dbName)
	if got != dbName {
		t.Errorf("CreateTestDatabase = %q, want %q", got, dbName)
	}
}

// TestCreateTestContainer_WhenAvailable はエミュレーターが起動中の場合にコンテナが作成できることを検証する
func TestCreateTestContainer_WhenAvailable(t *testing.T) {
	c := testhelper.NewEmulatorClient(t)
	dbName := testhelper.UniqueID("testdb")
	testhelper.CreateTestDatabase(t, c, dbName)

	containerName := testhelper.UniqueID("testcontainer")
	got := testhelper.CreateTestContainer(t, c, dbName, containerName)
	if got != containerName {
		t.Errorf("CreateTestContainer = %q, want %q", got, containerName)
	}
}
