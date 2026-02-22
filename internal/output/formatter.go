// Package output は CLI の出力フォーマット機能を提供する。
package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/olekukonko/tablewriter"
	"gopkg.in/yaml.v3"
)

// Format は出力フォーマットの種別を表す。
type Format string

const (
	// FormatPretty は整形済み JSON（インデントあり）出力を表す（デフォルト）。(要件 9.1)
	FormatPretty Format = "pretty"
	// FormatJSON はコンパクト JSON 出力を表す。(要件 9.2)
	FormatJSON Format = "json"
	// FormatTable は ASCII テーブル出力を表す。(要件 9.3)
	FormatTable Format = "table"
	// FormatYAML は YAML 出力を表す。(要件 9.4)
	FormatYAML Format = "yaml"
)

// Formatter は出力フォーマッターのインターフェースを定義する。(要件 9.1–9.4, 9.7)
type Formatter interface {
	// Print は単一の値を出力する。
	Print(v interface{}) error
	// PrintList は値のスライスをリスト形式で出力する。
	PrintList(items []interface{}) error
	// PrintMessage はプレーンテキストのメッセージを出力する。
	PrintMessage(msg string)
	// StartProgress はプログレスインジケーターを開始する。(要件 9.7 / task 4.3 で実装)
	StartProgress(msg string)
	// StopProgress はプログレスインジケーターを停止する。(要件 9.7 / task 4.3 で実装)
	StopProgress()
}

// ParseFormat は文字列を Format に変換する。
// 空文字列の場合は FormatPretty を返す。
// 不正な値の場合はエラーを返す。
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(s) {
	case "", "pretty":
		return FormatPretty, nil
	case "json":
		return FormatJSON, nil
	case "table":
		return FormatTable, nil
	case "yaml":
		return FormatYAML, nil
	default:
		return "", fmt.Errorf("不正な出力フォーマット %q: pretty|json|table|yaml のいずれかを指定してください", s)
	}
}

// jsonFormatter は Formatter の具体的な実装。
type jsonFormatter struct {
	format        Format
	out           io.Writer
	errOut        io.Writer
	progressDelay time.Duration
	progressStop  chan struct{}
	progressDone  chan struct{}
	progressShown atomic.Bool
}

// New は Formatter の新しいインスタンスを生成して返す。
// out には標準出力、errOut には標準エラー出力を渡す。
// プログレスインジケーターのデフォルト遅延は 1 秒。(要件 9.7)
func New(format Format, out io.Writer, errOut io.Writer) Formatter {
	return NewWithDelay(format, out, errOut, time.Second)
}

// NewWithDelay は遅延時間を指定して Formatter を生成する。
// delay 経過後にプログレスインジケーターを表示する（テスト用に短い遅延を注入可能）。
func NewWithDelay(format Format, out io.Writer, errOut io.Writer, delay time.Duration) Formatter {
	return &jsonFormatter{
		format:        format,
		out:           out,
		errOut:        errOut,
		progressDelay: delay,
	}
}

// Print は単一の値を指定フォーマットで出力する。
func (f *jsonFormatter) Print(v interface{}) error {
	switch f.format {
	case FormatJSON:
		return f.printCompactJSON(v)
	case FormatPretty:
		return f.printPrettyJSON(v)
	case FormatTable:
		return f.printTable(v)
	case FormatYAML:
		return f.printYAML(v)
	default:
		return f.printPrettyJSON(v)
	}
}

// PrintList は値のスライスをリスト形式で出力する。
func (f *jsonFormatter) PrintList(items []interface{}) error {
	switch f.format {
	case FormatJSON:
		return f.printCompactJSON(items)
	case FormatPretty:
		return f.printPrettyJSON(items)
	case FormatTable:
		return f.printTable(items)
	case FormatYAML:
		return f.printYAML(items)
	default:
		return f.printPrettyJSON(items)
	}
}

// PrintMessage はプレーンテキストのメッセージを出力する。
func (f *jsonFormatter) PrintMessage(msg string) {
	_, _ = fmt.Fprintln(f.out, msg)
}

// StartProgress はプログレスインジケーターを開始する。(要件 9.7)
// progressDelay 経過後にメッセージを errOut に出力する。
// FormatJSON (compact) モードでは何もしない。
func (f *jsonFormatter) StartProgress(msg string) {
	if f.format == FormatJSON {
		return
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	f.progressStop = stop
	f.progressDone = done
	f.progressShown.Store(false)

	go func() {
		defer close(done)

		timer := time.NewTimer(f.progressDelay)
		defer timer.Stop()

		select {
		case <-stop:
			return
		case <-timer.C:
		}

		_, _ = fmt.Fprintf(f.errOut, "\r%s...", msg)
		f.progressShown.Store(true)
	}()
}

// StopProgress はプログレスインジケーターを停止する。(要件 9.7)
// インジケーターが表示済みの場合は行をクリアする。
func (f *jsonFormatter) StopProgress() {
	if f.progressStop == nil {
		return
	}

	select {
	case <-f.progressStop:
		// すでに停止済み
	default:
		close(f.progressStop)
	}

	<-f.progressDone

	if f.progressShown.Swap(false) {
		// プログレスインジケーターが表示されていた場合は行をクリアする
		_, _ = fmt.Fprint(f.errOut, "\r\033[K")
	}

	f.progressStop = nil
	f.progressDone = nil
}

// printPrettyJSON はインデントありの整形済み JSON を出力する。
func (f *jsonFormatter) printPrettyJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("JSON マーシャル失敗: %w", err)
	}

	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return fmt.Errorf("JSON インデント失敗: %w", err)
	}

	_, err = fmt.Fprintln(f.out, buf.String())
	return err
}

// printTable は JSON オブジェクトのトップレベルキーをカラムとして ASCII テーブルを出力する。(要件 9.3)
func (f *jsonFormatter) printTable(v interface{}) error {
	rows, err := toMapSlice(v)
	if err != nil {
		return fmt.Errorf("テーブル変換失敗: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}

	headers := sortedKeys(rows[0])

	table := tablewriter.NewWriter(f.out)
	table.SetHeader(headers)
	table.SetBorder(true)
	table.SetAutoWrapText(false)

	for _, row := range rows {
		rowData := make([]string, len(headers))
		for i, h := range headers {
			if val, ok := row[h]; ok && val != nil {
				rowData[i] = fmt.Sprintf("%v", val)
			} else {
				rowData[i] = ""
			}
		}
		table.Append(rowData)
	}

	table.Render()
	return nil
}

// printYAML は値を YAML 形式で出力する。(要件 9.4)
func (f *jsonFormatter) printYAML(v interface{}) error {
	// JSON ラウンドトリップで正規化（map のキー順を安定させる）
	normalized, err := normalizeViaJSON(v)
	if err != nil {
		return fmt.Errorf("YAML 変換前の正規化失敗: %w", err)
	}

	data, err := yaml.Marshal(normalized)
	if err != nil {
		return fmt.Errorf("YAML マーシャル失敗: %w", err)
	}

	_, err = fmt.Fprint(f.out, string(data))
	return err
}

// normalizeViaJSON は JSON マーシャル → アンマーシャルで任意の値を interface{} に正規化する。
func normalizeViaJSON(v interface{}) (interface{}, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// toMapSlice は任意の値を []map[string]interface{} に変換する。
// 単一のマップは要素数 1 のスライスとして返す。
func toMapSlice(v interface{}) ([]map[string]interface{}, error) {
	normalized, err := normalizeViaJSON(v)
	if err != nil {
		return nil, err
	}

	switch val := normalized.(type) {
	case []interface{}:
		rows := make([]map[string]interface{}, 0, len(val))
		for _, item := range val {
			m, ok := item.(map[string]interface{})
			if !ok {
				m = map[string]interface{}{"value": item}
			}
			rows = append(rows, m)
		}
		return rows, nil
	case map[string]interface{}:
		return []map[string]interface{}{val}, nil
	default:
		return []map[string]interface{}{{"value": normalized}}, nil
	}
}

// sortedKeys は map のキーをアルファベット順に返す。
func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// printCompactJSON はコンパクト（改行なし）の JSON を出力する。
func (f *jsonFormatter) printCompactJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("JSON マーシャル失敗: %w", err)
	}

	var buf bytes.Buffer
	if err := json.Compact(&buf, data); err != nil {
		return fmt.Errorf("JSON コンパクト化失敗: %w", err)
	}

	_, err = fmt.Fprintln(f.out, buf.String())
	return err
}
