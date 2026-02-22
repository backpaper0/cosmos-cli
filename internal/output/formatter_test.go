// Package output_test は出力フォーマッターのテストを提供する。
package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/cosmos-cli/cosmos-cli/internal/output"
)

// --- Print (単一アイテム) のテスト ---

func TestFormatter_Pretty_PrintSingleItem(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatPretty, &buf, &bytes.Buffer{})

	item := map[string]interface{}{
		"id":   "item1",
		"name": "テスト",
	}

	if err := f.Print(item); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	if !json.Valid([]byte(got)) {
		t.Errorf("出力が有効な JSON でない: %s", got)
	}

	// pretty format はインデント（改行）を含む
	if !strings.Contains(got, "\n") {
		t.Errorf("pretty format に改行が含まれていない: %s", got)
	}

	// 内容の検証
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("アンマーシャル失敗: %v", err)
	}
	if decoded["id"] != "item1" {
		t.Errorf("id の値が不正: got %v, want item1", decoded["id"])
	}
}

func TestFormatter_JSON_PrintSingleItem(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatJSON, &buf, &bytes.Buffer{})

	item := map[string]interface{}{
		"id":   "item1",
		"name": "テスト",
	}

	if err := f.Print(item); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := strings.TrimSpace(buf.String())
	if !json.Valid([]byte(got)) {
		t.Errorf("出力が有効な JSON でない: %s", got)
	}

	// compact format はインデントを含まない（単一行）
	if strings.Contains(got, "\n") {
		t.Errorf("compact JSON に改行が含まれている: %s", got)
	}

	// 内容の検証
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("アンマーシャル失敗: %v", err)
	}
	if decoded["id"] != "item1" {
		t.Errorf("id の値が不正: got %v, want item1", decoded["id"])
	}
}

// --- PrintList (複数アイテム) のテスト ---

func TestFormatter_Pretty_PrintList(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatPretty, &buf, &bytes.Buffer{})

	items := []interface{}{
		map[string]interface{}{"id": "db1"},
		map[string]interface{}{"id": "db2"},
	}

	if err := f.PrintList(items); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	if !json.Valid([]byte(got)) {
		t.Errorf("出力が有効な JSON でない: %s", got)
	}

	// 配列として出力される
	var decoded []interface{}
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("アンマーシャル失敗 (配列): %v", err)
	}
	if len(decoded) != 2 {
		t.Errorf("要素数が不正: got %d, want 2", len(decoded))
	}

	// pretty format はインデントを含む
	if !strings.Contains(got, "\n") {
		t.Errorf("pretty format に改行が含まれていない: %s", got)
	}
}

func TestFormatter_JSON_PrintList(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatJSON, &buf, &bytes.Buffer{})

	items := []interface{}{
		map[string]interface{}{"id": "db1"},
		map[string]interface{}{"id": "db2"},
	}

	if err := f.PrintList(items); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := strings.TrimSpace(buf.String())
	if !json.Valid([]byte(got)) {
		t.Errorf("出力が有効な JSON でない: %s", got)
	}

	// compact format
	if strings.Contains(got, "\n") {
		t.Errorf("compact JSON に改行が含まれている: %s", got)
	}

	var decoded []interface{}
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("アンマーシャル失敗 (配列): %v", err)
	}
	if len(decoded) != 2 {
		t.Errorf("要素数が不正: got %d, want 2", len(decoded))
	}
}

func TestFormatter_PrintList_Empty(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatPretty, &buf, &bytes.Buffer{})

	if err := f.PrintList([]interface{}{}); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := strings.TrimSpace(buf.String())
	if got != "[]" {
		t.Errorf("空リストの出力が不正: got %q, want %q", got, "[]")
	}
}

// --- PrintMessage のテスト ---

func TestFormatter_Pretty_PrintMessage(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatPretty, &buf, &bytes.Buffer{})

	f.PrintMessage("データベースを作成しました")

	got := buf.String()
	if !strings.Contains(got, "データベースを作成しました") {
		t.Errorf("メッセージが出力に含まれていない: %s", got)
	}
}

func TestFormatter_JSON_PrintMessage(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatJSON, &buf, &bytes.Buffer{})

	f.PrintMessage("データベースを作成しました")

	// compact JSON モードでもメッセージは出力される
	got := buf.String()
	if !strings.Contains(got, "データベースを作成しました") {
		t.Errorf("メッセージが出力に含まれていない: %s", got)
	}
}

// --- json.RawMessage のテスト ---

func TestFormatter_Pretty_PrintRawJSON(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatPretty, &buf, &bytes.Buffer{})

	raw := json.RawMessage(`{"id":"raw1","value":42}`)
	if err := f.Print(raw); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	if !json.Valid([]byte(got)) {
		t.Errorf("出力が有効な JSON でない: %s", got)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("アンマーシャル失敗: %v", err)
	}
	if decoded["id"] != "raw1" {
		t.Errorf("id の値が不正: got %v, want raw1", decoded["id"])
	}
}

// --- テーブル出力のテスト (task 4.2) ---

func TestFormatter_Table_PrintList(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatTable, &buf, &bytes.Buffer{})

	items := []interface{}{
		map[string]interface{}{"id": "db1", "name": "Database1"},
		map[string]interface{}{"id": "db2", "name": "Database2"},
	}

	if err := f.PrintList(items); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	// データが含まれることを確認
	if !strings.Contains(got, "db1") || !strings.Contains(got, "db2") {
		t.Errorf("テーブルにデータが含まれていない: %s", got)
	}
	// ヘッダーが含まれることを確認（大文字小文字は問わない）
	gotLower := strings.ToLower(got)
	if !strings.Contains(gotLower, "id") || !strings.Contains(gotLower, "name") {
		t.Errorf("テーブルにヘッダーが含まれていない: %s", got)
	}
	// ASCII テーブルの罫線が含まれることを確認
	if !strings.Contains(got, "+") && !strings.Contains(got, "|") {
		t.Errorf("ASCII テーブルの罫線が含まれていない: %s", got)
	}
}

func TestFormatter_Table_PrintSingle(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatTable, &buf, &bytes.Buffer{})

	item := map[string]interface{}{
		"id":   "item1",
		"name": "テスト",
	}

	if err := f.Print(item); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, "item1") {
		t.Errorf("テーブルにデータが含まれていない: %s", got)
	}
	gotLower := strings.ToLower(got)
	if !strings.Contains(gotLower, "id") || !strings.Contains(gotLower, "name") {
		t.Errorf("テーブルにヘッダーが含まれていない: %s", got)
	}
}

func TestFormatter_Table_PrintList_Empty(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatTable, &buf, &bytes.Buffer{})

	// 空リストはエラーなく完了すること
	if err := f.PrintList([]interface{}{}); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}
}

func TestFormatter_Table_HeadersSorted(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatTable, &buf, &bytes.Buffer{})

	items := []interface{}{
		map[string]interface{}{"z_col": "z_val", "a_col": "a_val", "m_col": "m_val"},
	}

	if err := f.PrintList(items); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	gotLower := strings.ToLower(got)
	// tablewriter はアンダースコアをスペースに変換するため "a col" で検索する
	aPos := strings.Index(gotLower, "a col")
	mPos := strings.Index(gotLower, "m col")
	zPos := strings.Index(gotLower, "z col")
	if aPos == -1 || mPos == -1 || zPos == -1 {
		t.Fatalf("カラム名が見つからない: %s", got)
	}
	if aPos >= mPos || mPos >= zPos {
		t.Errorf("ヘッダーがアルファベット順でない (a=%d, m=%d, z=%d): %s", aPos, mPos, zPos, got)
	}
}

// --- YAML 出力のテスト (task 4.2) ---

func TestFormatter_YAML_PrintSingle(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatYAML, &buf, &bytes.Buffer{})

	item := map[string]interface{}{
		"id":   "item1",
		"name": "テスト",
	}

	if err := f.Print(item); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	// YAML は key: value 形式で出力されることを確認
	if !strings.Contains(got, "id:") {
		t.Errorf("YAML 出力に 'id:' キーが含まれていない: %s", got)
	}
	if !strings.Contains(got, "item1") {
		t.Errorf("YAML 出力に値が含まれていない: %s", got)
	}
}

func TestFormatter_YAML_PrintList(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatYAML, &buf, &bytes.Buffer{})

	items := []interface{}{
		map[string]interface{}{"id": "db1"},
		map[string]interface{}{"id": "db2"},
	}

	if err := f.PrintList(items); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := buf.String()
	// YAML リストは "- " で始まるアイテムを含む
	if !strings.Contains(got, "- ") {
		t.Errorf("YAML リスト形式でない: %s", got)
	}
	if !strings.Contains(got, "db1") || !strings.Contains(got, "db2") {
		t.Errorf("YAML にデータが含まれていない: %s", got)
	}
}

func TestFormatter_YAML_PrintList_Empty(t *testing.T) {
	var buf bytes.Buffer
	f := output.New(output.FormatYAML, &buf, &bytes.Buffer{})

	if err := f.PrintList([]interface{}{}); err != nil {
		t.Fatalf("想定外のエラー: %v", err)
	}

	got := strings.TrimSpace(buf.String())
	// 空リストは "[]" として出力される
	if got != "[]" {
		t.Errorf("空リストの YAML 出力が不正: got %q, want %q", got, "[]")
	}
}

// --- StartProgress / StopProgress のテスト (task 4.3) ---

func TestProgress_NotShownIfStoppedBeforeDelay(t *testing.T) {
	var errBuf bytes.Buffer
	// 遅延を長く設定し、すぐに StopProgress を呼ぶ
	f := output.NewWithDelay(output.FormatPretty, &bytes.Buffer{}, &errBuf, 500*time.Millisecond)

	f.StartProgress("処理中...")
	f.StopProgress() // 遅延前に停止

	// プログレスインジケーターは errOut に何も書かれていないはず
	if errBuf.Len() > 0 {
		t.Errorf("遅延前に停止したのに errOut に出力されている: %q", errBuf.String())
	}
}

func TestProgress_ShowsAfterDelay(t *testing.T) {
	var errBuf bytes.Buffer
	// 短い遅延を設定し、十分待ってから StopProgress を呼ぶ
	f := output.NewWithDelay(output.FormatPretty, &bytes.Buffer{}, &errBuf, 30*time.Millisecond)

	f.StartProgress("処理中...")
	time.Sleep(150 * time.Millisecond) // 遅延より十分長く待つ
	f.StopProgress()

	// プログレスインジケーターが errOut に出力されているはず
	if errBuf.Len() == 0 {
		t.Error("1秒後にプログレスインジケーターが errOut に出力されていない")
	}
}

func TestProgress_ShowsMessageContent(t *testing.T) {
	var errBuf bytes.Buffer
	f := output.NewWithDelay(output.FormatPretty, &bytes.Buffer{}, &errBuf, 30*time.Millisecond)

	f.StartProgress("テスト処理中")
	time.Sleep(150 * time.Millisecond)
	// StopProgress の前にバッファを確認（メッセージが含まれること）
	got := errBuf.String()
	f.StopProgress()

	if !strings.Contains(got, "テスト処理中") {
		t.Errorf("メッセージが errOut に含まれていない: %q", got)
	}
}

func TestProgress_SuppressedForJSONFormat(t *testing.T) {
	var errBuf bytes.Buffer
	// FormatJSON (compact) ではプログレスインジケーターを表示しない
	f := output.NewWithDelay(output.FormatJSON, &bytes.Buffer{}, &errBuf, 30*time.Millisecond)

	f.StartProgress("処理中...")
	time.Sleep(150 * time.Millisecond) // 遅延より十分長く待つ
	f.StopProgress()

	// JSON モードでは errOut には何も書かれないはず
	if errBuf.Len() > 0 {
		t.Errorf("JSON モードでプログレスインジケーターが出力されている: %q", errBuf.String())
	}
}

func TestProgress_StopWithoutStart_Safe(t *testing.T) {
	var errBuf bytes.Buffer
	f := output.NewWithDelay(output.FormatPretty, &bytes.Buffer{}, &errBuf, 30*time.Millisecond)

	// StartProgress を呼ばずに StopProgress を呼んでもパニックしないこと
	f.StopProgress()
}

func TestProgress_NonJSONFormats_ShowProgress(t *testing.T) {
	formats := []output.Format{output.FormatPretty, output.FormatTable, output.FormatYAML}
	for _, fmt := range formats {
		t.Run(string(fmt), func(t *testing.T) {
			var errBuf bytes.Buffer
			f := output.NewWithDelay(fmt, &bytes.Buffer{}, &errBuf, 30*time.Millisecond)

			f.StartProgress("処理中...")
			time.Sleep(150 * time.Millisecond)
			f.StopProgress()

			if errBuf.Len() == 0 {
				t.Errorf("フォーマット %q でプログレスインジケーターが出力されていない", fmt)
			}
		})
	}
}

// --- ParseFormat のテスト ---

func TestParseFormat(t *testing.T) {
	cases := []struct {
		input   string
		want    output.Format
		wantErr bool
	}{
		{"pretty", output.FormatPretty, false},
		{"json", output.FormatJSON, false},
		{"table", output.FormatTable, false},
		{"yaml", output.FormatYAML, false},
		{"PRETTY", output.FormatPretty, false},
		{"JSON", output.FormatJSON, false},
		{"invalid", "", true},
		{"", output.FormatPretty, false}, // 空文字はデフォルト (pretty)
	}

	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			got, err := output.ParseFormat(c.input)
			if c.wantErr {
				if err == nil {
					t.Errorf("エラーを期待したが nil だった (input: %q)", c.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("想定外のエラー: %v (input: %q)", err, c.input)
			}
			if got != c.want {
				t.Errorf("フォーマット不正: got %q, want %q (input: %q)", got, c.want, c.input)
			}
		})
	}
}
