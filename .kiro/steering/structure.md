# Project Structure

## Organization Philosophy

レイヤード（階層）構成。エントリーポイントは `cmd/` に置き、すべての実装は `internal/` に閉じる。
`internal/` 内はドメイン別のサブパッケージで責務を分離する。

## Directory Patterns

### エントリーポイント
**Location**: `cmd/cosmos/`
**Purpose**: `main.go` のみ。コマンドツリーの組み立てをせず、`internal/cmd` に委譲する
**Example**: `main.go` は `cmd.NewRootCmd().Execute()` を呼ぶだけ

### CLI コマンド定義
**Location**: `internal/cmd/`
**Purpose**: Cobra コマンド定義・フラグ・実行ロジック。`root.go` で認証と DI を処理し、各ファイルがサブコマンドを担当
**Example**: `database.go`（`db list/create/delete`）、`container.go`、`item.go`、`query.go`

### Cosmos DB クライアント
**Location**: `internal/client/`
**Purpose**: `CosmosClient` インターフェースと実装。Azure SDK をラップしてテスト可能な API を提供
**Example**: `client.go`（キー認証・AAD 認証・TLS スキップ実装を含む）

### 設定管理
**Location**: `internal/config/`
**Purpose**: `ConfigStore` インターフェースと YAML ファイル実装。接続コンテキストの CRUD
**Example**: `~/.config/cosmos/config.yaml` を atomic write で管理

### 出力フォーマット
**Location**: `internal/output/`
**Purpose**: `Formatter` インターフェース。pretty/json/table/yaml の 4 形式をサポート
**Example**: `formatter.go` が全フォーマットと progress インジケーターを実装

### バージョン情報
**Location**: `internal/version/`
**Purpose**: goreleaser の ldflags で埋め込むバージョン変数を管理

### テストヘルパー
**Location**: `internal/testhelper/`
**Purpose**: 統合テスト用の Cosmos DB エミュレーター接続ヘルパー

## Naming Conventions

- **Packages**: 小文字の単語（`cmd`, `client`, `config`, `output`）
- **Files**: スネークケース（`client.go`, `client_test.go`）
- **Interfaces**: 役割を表す名詞（`CosmosClient`, `ConfigStore`, `Formatter`）
- **Constructors**: `New*` or `New*WithOptions`（DI パターンでは `WithFactory` / `WithOptions` サフィックス）

## Import Organization

```go
// 1. 標準ライブラリ
import (
    "context"
    "fmt"
)

// 2. 外部ライブラリ
import (
    "github.com/spf13/cobra"
)

// 3. 内部パッケージ（モジュールパス起点）
import (
    "github.com/cosmos-cli/cosmos-cli/internal/client"
    "github.com/cosmos-cli/cosmos-cli/internal/config"
)
```

## Code Organization Principles

- **テストファイルは同一パッケージ内**: `client_test.go` は `package client`（ブラックボックステストは `_test` サフィックスパッケージ）
- **統合テストは `integration_test.go`**: エミュレーター依存テストを分離し、`-run Integration` で選択実行
- **インターフェースは実装側ではなく利用側パッケージで定義しない**: `client.CosmosClient` は `internal/client` に定義し、`internal/cmd` が利用する

---
_Document patterns, not file trees. New files following patterns shouldn't require updates_
