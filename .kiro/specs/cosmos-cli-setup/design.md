# 技術設計書

## 概要

**目的:** cosmos CLI は、開発者・運用担当者が Azure Cosmos DB NoSQL API のリソース（データベース・コンテナ・ドキュメント・クエリ）をターミナルから効率的に管理・操作するためのシングルバイナリ CLI ツールを提供する。

**ユーザー:** 開発者・DBA・運用担当者・CI/CD パイプラインが、日常的なデータ操作・スキーマ管理・デバッグ作業に使用する。

**影響:** 本設計は新規プロジェクトの全技術基盤を確立する。既存コードへの影響はない（グリーンフィールド）。

### ゴール

- クロスプラットフォーム（Linux / macOS / Windows）対応のシングルバイナリ配布
- 複数の認証方式（アカウントキー・環境変数・Azure AD）のサポート
- 複数接続先プロファイル（コンテキスト）の管理と切り替え
- 人間可読とスクリプト自動化の両方に対応した出力フォーマット
- mise + goreleaser + GitHub Actions による自動リリースパイプライン

### 非ゴール

- Azure Cosmos DB Gremlin API / Cassandra API / Table API のサポート
- GUI / Web インターフェースの提供
- Azure リソース（Cosmos DB アカウント自体）の作成・削除
- データ移行・バックアップ機能

---

## 要件トレーサビリティ

| 要件 | 概要 | コンポーネント | インターフェース | フロー |
|------|------|----------------|-----------------|--------|
| 1.1 | Go シングルバイナリ・クロスプラットフォーム | Build System | mise.toml / .goreleaser.yaml | — |
| 1.2 | cobra CLI フレームワーク | Root Command | cobra.Command | — |
| 1.3 | Go Modules | Build System | go.mod / go.sum | — |
| 1.4 | mise run build | Build System | mise.toml tasks.build | — |
| 1.5 | mise run build-all | Build System | mise.toml tasks.build-all / goreleaser | — |
| 1.6 | セマンティックバージョニング | Root Command | --version フラグ | — |
| 2.1 | ディレクトリ構造 | プロジェクト全体 | — | — |
| 2.2 | golangci-lint | Build System | mise.toml tasks.lint | — |
| 2.3 | mise run test | Build System | mise.toml tasks.test | — |
| 2.4 | テストカバレッジ 60% | テスト基盤 | go test -cover | — |
| 2.5 | mise.toml タスク定義 | Build System | mise.toml | — |
| 3.1 | azcosmos SDK 使用 | Cosmos Client Wrapper | CosmosClient | — |
| 3.2 | アカウントキー認証 | Cosmos Client Wrapper | CosmosClient | 認証選択フロー |
| 3.3 | 環境変数認証 | Root Command | 環境変数解決 | 認証選択フロー |
| 3.4 | DefaultAzureCredential | Cosmos Client Wrapper | CosmosClient | 認証選択フロー |
| 3.5 | 接続エラーハンドリング | Cosmos Client Wrapper | CosmosError | — |
| 3.6 | --insecure フラグ | Cosmos Client Wrapper | TLS Transport 差し替え | — |
| 4.1–4.6 | 設定ファイル管理 | Config Manager | ConfigStore | — |
| 5.1–5.6 | データベース操作 | Database Command / Cosmos Client Wrapper | CosmosClient.Database* | — |
| 6.1–6.5 | コンテナ操作 | Container Command / Cosmos Client Wrapper | CosmosClient.Container* | — |
| 7.1–7.5 | アイテム CRUD | Item Command / Cosmos Client Wrapper | CosmosClient.Item* | — |
| 8.1–8.5 | クエリ実行 | Query Command / Cosmos Client Wrapper | CosmosClient.Query | — |
| 9.1–9.7 | 出力フォーマット・UX | Output Formatter | OutputFormatter | — |
| 10.1–10.5 | CI/CD パイプライン | Build System | .github/workflows/ | — |

---

## アーキテクチャ

### アーキテクチャパターンと境界マップ

**選択パターン:** レイヤードアーキテクチャ（インターフェースによる依存逆転）

- **CLI レイヤー** (`cmd/cosmos/`, `internal/cmd/`): cobra によるコマンド定義・フラグ解析・UX
- **コアレイヤー** (`internal/client/`, `internal/config/`, `internal/output/`): ビジネスロジック・外部依存の抽象化
- **インターフェース境界**: `CosmosClient` と `ConfigStore` をインターフェースとして定義し、テスト時にモック化を可能にする
- ステアリング準拠: Go 標準のプロジェクトレイアウトに従い、外部公開しない実装は `internal/` に閉じる

```mermaid
graph TB
    User[ユーザー]

    subgraph CLILayer[CLI レイヤー]
        RootCmd[Root Command]
        SubCmds[サブコマンド群]
    end

    subgraph CoreLayer[コア レイヤー]
        ConfigMgr[Config Manager]
        CosmosWrapper[Cosmos Client Wrapper]
        Formatter[Output Formatter]
    end

    AzSDK[Azure SDK]
    CosmosDB[Azure Cosmos DB]
    ConfigFile[config.yaml]

    User --> RootCmd
    RootCmd --> SubCmds
    RootCmd --> ConfigMgr
    RootCmd --> CosmosWrapper
    SubCmds --> CosmosWrapper
    SubCmds --> ConfigMgr
    SubCmds --> Formatter
    ConfigMgr --> ConfigFile
    CosmosWrapper --> AzSDK
    AzSDK --> CosmosDB
```

### テクノロジースタック

| レイヤー | 選択 / バージョン | 役割 | 備考 |
|---------|----------------|------|------|
| CLI フレームワーク | cobra v1.10.2 | サブコマンド・フラグ・補完生成 | Go CLI の事実上の標準 |
| Azure Cosmos DB SDK | azcosmos v1.4.2 | Cosmos DB NoSQL API クライアント | 公式 Go SDK |
| Azure 認証 | azidentity (azure-sdk-for-go) | DefaultAzureCredential チェーン | Key / AAD 両対応 |
| ツール管理・タスクランナー | mise 2026.2.x | Go バージョン固定 + タスク定義 | `mise.toml` で一元管理 |
| リリース管理 | goreleaser v2.13.2 | クロスプラットフォームビルド・GitHub Releases | `.goreleaser.yaml` (v2 API) |
| リンター | golangci-lint v2.10.1 | 静的解析・コード品質 | `.golangci.yml` (v3 設定フォーマット) |
| 設定シリアライズ | gopkg.in/yaml.v3 | YAML 設定ファイル読み書き | config.yaml の解析・生成 |
| テーブル出力 | tablewriter または lipgloss | ASCII テーブルレンダリング | 要件 9.3 |
| ランタイム | Go 1.23.x | シングルバイナリビルド | mise.toml で固定 |

---

## システムフロー

### 認証選択フロー

```mermaid
sequenceDiagram
    participant U as ユーザー
    participant CLI as Root Command
    participant CFG as Config Manager
    participant CC as Cosmos Client Wrapper
    participant SDK as azcosmos SDK

    U->>CLI: cosmos database list
    CLI->>CFG: 設定ファイル読み込み
    CFG-->>CLI: Config 構造体

    alt --endpoint と --key フラグあり
        CLI->>CC: NewWithKey(endpoint, key)
    else 環境変数 COSMOS_ENDPOINT と COSMOS_KEY あり
        CLI->>CC: NewWithKey(endpoint, key)
    else アクティブコンテキストが key 認証
        CLI->>CC: NewWithKey(endpoint, key)
    else DefaultAzureCredential
        CLI->>CC: NewWithAAD(endpoint)
    end

    CC->>SDK: azcosmos.Client 生成
    SDK-->>CC: Client インスタンス
    CC-->>CLI: CosmosClient インターフェース
```

---

## コンポーネントとインターフェース

### サマリーテーブル

| コンポーネント | レイヤー | 役割 | 要件カバレッジ | 主要依存 (優先度) | コントラクト |
|--------------|---------|------|----------------|------------------|------------|
| Root Command | CLI | フラグ解析・認証初期化・バージョン表示 | 1.2, 1.6, 3.2–3.4, 3.6, 9.5, 9.6 | ConfigManager (P0), CosmosClientWrapper (P0) | Service |
| Config Manager | Infrastructure | コンテキスト管理・設定ファイル I/O | 4.1–4.6 | gopkg.in/yaml.v3 (P0) | Service, State |
| Cosmos Client Wrapper | Infrastructure | Azure SDK 抽象化・認証・Cosmos 操作 | 3.1–3.6, 5.1–5.6, 6.1–6.5, 7.1–7.5, 8.1–8.5 | azcosmos v1.4.2 (P0), azidentity (P1) | Service |
| Output Formatter | Cross-cutting | JSON/Table/YAML 出力・プログレス表示 | 9.1–9.4, 9.7 | tablewriter (P1), yaml.v3 (P1) | Service |
| Database Command | CLI | `cosmos database` サブコマンド実装 | 5.1–5.6 | CosmosClientWrapper (P0), OutputFormatter (P0) | — |
| Container Command | CLI | `cosmos container` サブコマンド実装 | 6.1–6.5 | CosmosClientWrapper (P0), OutputFormatter (P0) | — |
| Item Command | CLI | `cosmos item` サブコマンド実装 | 7.1–7.5 | CosmosClientWrapper (P0), OutputFormatter (P0) | — |
| Query Command | CLI | `cosmos query` サブコマンド実装 | 8.1–8.5 | CosmosClientWrapper (P0), OutputFormatter (P0) | — |
| Build System | Infrastructure | mise / goreleaser / golangci-lint 設定 | 1.1, 1.3–1.5, 2.2–2.5, 10.1–10.5 | mise (P0), goreleaser (P0) | Batch |

---

### CLI レイヤー

#### Root Command

| フィールド | 詳細 |
|-----------|------|
| Intent | cobra ルートコマンド。永続フラグの解析、認証優先順位の解決、CosmosClient の DI を担う |
| Requirements | 1.2, 1.6, 3.2, 3.3, 3.4, 3.6, 9.5, 9.6 |

**Responsibilities & Constraints**

- Persistent Flags: `--endpoint`, `--key`, `--output` (pretty/json/table/yaml)、`--context`、`--insecure`
- 認証優先順位: CLI フラグ > 環境変数 (`COSMOS_ENDPOINT` / `COSMOS_KEY`) > 設定ファイルコンテキスト > DefaultAzureCredential
- `PersistentPreRunE` フックで認証初期化を行い、サブコマンドへ `CosmosClient` を注入
- `--version` フラグでビルド時 ldflags 埋め込みのバージョン情報を表示

**Dependencies**

- Outbound: Config Manager — コンテキスト情報の読み込み (P0)
- Outbound: Cosmos Client Wrapper — クライアント生成 (P0)

**Contracts**: Service [x]

##### Service Interface

```go
// internal/cmd/root.go

// RootContext はサブコマンドへ DI される実行コンテキスト
type RootContext struct {
    Client    CosmosClient
    Formatter OutputFormatter
    Output    OutputFormat
}
```

- 事前条件: 接続情報（フラグ / 環境変数 / 設定ファイルのいずれか）が存在すること
- 事後条件: サブコマンド実行前に有効な `CosmosClient` が `RootContext` に格納されること

---

### コア レイヤー

#### Config Manager

| フィールド | 詳細 |
|-----------|------|
| Intent | `~/.config/cosmos/config.yaml` の読み書きと、複数接続コンテキストの管理 |
| Requirements | 4.1, 4.2, 4.3, 4.4, 4.5, 4.6 |

**Responsibilities & Constraints**

- 設定ファイルのパーミッションを `0600` に強制（キー等の機密情報保護）
- 設定ファイル不在時は空設定で起動し、`os.MkdirAll` で必要なディレクトリを自動作成
- アクティブコンテキストの追跡と切り替え

**Dependencies**

- Outbound: OS ファイルシステム — 設定ファイル I/O (P0)
- External: `gopkg.in/yaml.v3` — YAML シリアライズ (P0)

**Contracts**: Service [x] / State [x]

##### Service Interface

```go
// internal/config/config.go

type ConfigStore interface {
    GetActiveContext() (*Context, error)
    GetContext(name string) (*Context, error)
    SetContext(name string, ctx Context) error
    UseContext(name string) error
    ListContexts() ([]Context, error)
}

type Context struct {
    Name     string `yaml:"name"`
    Endpoint string `yaml:"endpoint"`
    Key      string `yaml:"key,omitempty"`
    AuthType string `yaml:"auth-type"` // "key" | "aad"
}

type Config struct {
    CurrentContext string    `yaml:"current-context"`
    Contexts       []Context `yaml:"contexts"`
}
```

- 事前条件: `~/.config/cosmos/` が書き込み可能であること
- 事後条件: 設定ファイルはパーミッション `0600` で保存されること
- 不変条件: `CurrentContext` は既存コンテキスト名を参照すること

**Implementation Notes**

- Integration: `os.WriteFile` 後に `os.Chmod(path, 0600)` を実行。原子性確保のため tempfile + rename パターンを使用
- Risks: ファイル書き込み中断時のデータ破損リスクあり → tempfile + rename で軽減

---

#### Cosmos Client Wrapper

| フィールド | 詳細 |
|-----------|------|
| Intent | azcosmos SDK を抽象化し、テスト可能なインターフェースと統一エラーハンドリングを提供する |
| Requirements | 3.1–3.6, 5.1–5.6, 6.1–6.5, 7.1–7.5, 8.1–8.5 |

**Responsibilities & Constraints**

- `CosmosClient` インターフェースを実装し、azcosmos への唯一のアクセスポイントとなる
- 認証方式（Key / DefaultAzureCredential）を選択し、`*azcosmos.Client` を生成
- `--insecure` フラグ時: カスタム HTTP Transport（`InsecureSkipVerify: true`）を azcore のクライアントオプションに注入し、stderr に警告を出力
- クロスパーティションクエリはデフォルト有効（`azcosmos.NullPartitionKey` を使用）
- SDK エラーを `CosmosError` 型に変換し、HTTP ステータスコードを露出

詳細な API シグネチャ・TLS 注入方法・Pager パターンの調査結果は `research.md` を参照。

**Dependencies**

- External: `github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos` v1.4.2 (P0)
- External: `github.com/Azure/azure-sdk-for-go/sdk/azidentity` — DefaultAzureCredential (P1)

**Contracts**: Service [x]

##### Service Interface

```go
// internal/client/client.go

type CosmosClient interface {
    // データベース操作 (要件 5.x)
    ListDatabases(ctx context.Context) ([]DatabaseInfo, error)
    CreateDatabase(ctx context.Context, id string, throughput *int32) error
    DeleteDatabase(ctx context.Context, id string) error

    // コンテナ操作 (要件 6.x)
    ListContainers(ctx context.Context, databaseID string) ([]ContainerInfo, error)
    CreateContainer(ctx context.Context, databaseID string, props ContainerProperties) error
    DescribeContainer(ctx context.Context, databaseID, containerID string) (*ContainerDetails, error)
    DeleteContainer(ctx context.Context, databaseID, containerID string) error

    // アイテム操作 (要件 7.x)
    GetItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error)
    CreateItem(ctx context.Context, databaseID, containerID string, item json.RawMessage) error
    UpsertItem(ctx context.Context, databaseID, containerID string, item json.RawMessage) error
    DeleteItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error

    // クエリ (要件 8.x)
    Query(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error)
}

// 型定義
type DatabaseInfo struct {
    ID        string
    Throughput *int32
}

type ContainerInfo struct {
    ID           string
    PartitionKey string
    Throughput   *int32
}

type ContainerProperties struct {
    ID           string
    PartitionKey string  // '/' で始まる必要がある
    Throughput   *int32
}

type ContainerDetails struct {
    ContainerProperties
    IndexingPolicy map[string]interface{}
}

type CosmosError struct {
    StatusCode int
    Message    string
}

func (e *CosmosError) Error() string { return e.Message }
```

- 事前条件: 有効なエンドポイント URL と認証情報が存在すること
- 事後条件: 全エラーは `CosmosError` にラップされ、HTTP ステータスコードを含むこと
- 不変条件: `ContainerProperties.PartitionKey` は `/` 始まりであること（CreateContainer 時にバリデーション）

**Implementation Notes**

- TLS スキップ: `http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}` を azcore クライアントオプション経由で注入する。`--insecure` 使用時は stderr に `[警告] TLS 検証が無効化されています。本番環境では使用しないでください。` を出力する（詳細は `research.md` 参照）
- Risks: `--insecure` フラグの本番環境での誤使用リスクあり → 警告メッセージで軽減

---

#### Output Formatter

| フィールド | 詳細 |
|-----------|------|
| Intent | 出力フォーマット（pretty JSON / compact JSON / table / YAML）の統一管理と、プログレスインジケーターの制御 |
| Requirements | 9.1, 9.2, 9.3, 9.4, 9.7 |

**Responsibilities & Constraints**

- `--output` フラグ値（`pretty` / `json` / `table` / `yaml`）に応じてレンダリングを切り替え
- `--output json`（compact）時はプログレスインジケーターを抑制
- テーブル形式では JSON オブジェクトのトップレベルキーをカラムとして自動抽出

**Dependencies**

- External: tablewriter または lipgloss — ASCII テーブルレンダリング (P1)
- External: `gopkg.in/yaml.v3` — YAML 出力 (P1)

**Contracts**: Service [x]

##### Service Interface

```go
// internal/output/formatter.go

type OutputFormat string

const (
    FormatPretty OutputFormat = "pretty" // デフォルト: pretty-printed JSON (要件 9.1)
    FormatJSON   OutputFormat = "json"   // compact JSON (要件 9.2)
    FormatTable  OutputFormat = "table"  // ASCII テーブル (要件 9.3)
    FormatYAML   OutputFormat = "yaml"   // YAML (要件 9.4)
)

type OutputFormatter interface {
    Print(v interface{}) error
    PrintList(items []interface{}) error
    PrintMessage(msg string)
    StartProgress(msg string)
    StopProgress()
}
```

---

### Build System

| フィールド | 詳細 |
|-----------|------|
| Intent | mise / goreleaser / golangci-lint によるビルド・テスト・リント・リリースの自動化 |
| Requirements | 1.1, 1.3–1.5, 2.2–2.5, 10.1–10.5 |

**Contracts**: Batch [x]

##### Batch / Job Contract

| タスク | トリガー | 出力 |
|--------|---------|------|
| `mise run build` | 開発者の手動実行 | `./bin/cosmos` |
| `mise run build-all` | 開発者の手動実行 / goreleaser | `./dist/` 配下の全プラットフォームバイナリ |
| `mise run test` | 開発者・CI | テスト結果・カバレッジレポート |
| `mise run lint` | 開発者・CI | リント結果 |
| `mise run clean` | 開発者の手動実行 | `./bin/` / `./dist/` 削除 |
| goreleaser release | `v*` タグ push | GitHub Releases + アーカイブ + チェックサム |

**mise.toml 構造:**

```toml
[tools]
go = "1.23.0"

[tasks.build]
description = "ローカル用シングルバイナリをビルド"
run = "go build -ldflags \"-X main.Version={{.Version}}\" -o bin/cosmos ./cmd/cosmos"

[tasks.build-all]
description = "全プラットフォーム向けバイナリをビルド (goreleaser)"
run = "goreleaser build --clean --snapshot"

[tasks.test]
description = "ユニットテスト実行"
run = "go test -cover ./..."

[tasks.lint]
description = "golangci-lint 実行"
run = "golangci-lint run ./..."

[tasks.clean]
description = "ビルド成果物を削除"
run = "rm -rf bin/ dist/"
```

**goreleaser ビルドマトリクス:**

| OS | アーキテクチャ | 備考 |
|----|--------------|------|
| linux | amd64 | — |
| linux | arm64 | — |
| darwin | amd64 | Intel Mac |
| darwin | arm64 | Apple Silicon |
| windows | amd64 | .exe 拡張子 |

---

## データモデル

### 設定ファイルスキーマ

```yaml
# ~/.config/cosmos/config.yaml
# ファイルパーミッション: 0600

current-context: production
contexts:
  - name: production
    endpoint: "https://my-account.documents.azure.com:443/"
    key: "<base64-encoded-master-key>"
    auth-type: key
  - name: dev-aad
    endpoint: "https://dev-account.documents.azure.com:443/"
    auth-type: aad
  - name: local-emulator
    endpoint: "https://localhost:8081/"
    key: "<emulator-key>"
    auth-type: key
```

**整合性制約:**

- `current-context` は `contexts[].name` のいずれかと一致する（空文字列は「コンテキスト未選択」）
- `auth-type: key` の場合、`key` フィールドが必須
- `endpoint` は `https://` または `http://` で始まること

---

## エラーハンドリング

### エラー戦略

- 全エラーは標準エラー出力（stderr）に出力し、終了コード 1 で終了する
- 標準出力（stdout）はデータ出力のみに使用する（スクリプトからのパース容易性確保）
- エラーメッセージは人間可読な平文テキスト形式

### エラーカテゴリと対応

| カテゴリ | HTTP / 状況 | メッセージ方針 |
|---------|------------|--------------|
| 接続エラー | ネットワーク / タイムアウト | エンドポイント URL とエラー詳細を含む |
| 認証エラー | 401 / 403 | 認証方式の確認を促すヒントを含む |
| Not Found | 404 | 「〇〇が見つかりません」 + 終了コード 1 |
| バリデーション | — | フィールドレベルの具体的な説明 |
| クエリエラー | 400 | Cosmos DB から返されるエラーメッセージをそのまま表示 |
| 設定エラー | — | パス・パーミッション情報を含む |

### モニタリング

- 将来実装: `--verbose` フラグ時に詳細ログ（リクエスト ID・レイテンシ）を stderr に出力

---

## テスト戦略

### ユニットテスト

- **Config Manager**: コンテキスト CRUD、ファイルパーミッション `0600` の検証、設定ファイル不在時の自動作成
- **Cosmos Client Wrapper**: `CosmosClient` インターフェースのモックを使用した認証切り替えロジック・エラーマッピング
- **Output Formatter**: 各フォーマット（pretty/json/table/yaml）の出力検証
- **バリデーション**: パーティションキーのパス形式（`/` 始まり）の検証

### 統合テスト

- Azure Cosmos DB Emulator（Docker: `mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator`）に対する E2E テスト
  - データベースの作成・一覧・削除
  - コンテナの作成・一覧・削除
  - アイテムの CRUD（`@file.json` 形式を含む）
  - クエリ実行（シングルパーティション・クロスパーティション）

---

## セキュリティ考慮事項

- **認証情報の保護**: 設定ファイルは `0600` パーミッションで保存。アカウントキーはメモリ上でのみ保持し、ログ・エラーメッセージに含めない
- **`--insecure` フラグ**: エミュレーター専用として設計。使用時に stderr へ警告を必ず出力する
- **DefaultAzureCredential**: 本番環境では AAD 認証を推奨。アカウントキーの平文保存リスクを低減する

---

## CI/CD とリリースパイプライン

### GitHub Actions ワークフロー

**ci.yml**（PR・main push トリガー）:

```
Checkout → mise セットアップ → Go インストール (mise) → mise run lint → mise run test → mise run build
```

**release.yml**（`v*` タグ push トリガー）:

```
Checkout → mise セットアップ → goreleaser release --clean → GitHub Releases 公開
```

### プロジェクト設定ファイル一覧

| ファイル | 目的 |
|---------|------|
| `mise.toml` | Go バージョン固定・タスク定義（build/test/lint/clean/build-all） |
| `.goreleaser.yaml` | クロスプラットフォームビルド・リリースアーティファクト設定（v2 API） |
| `.golangci.yml` | リンター設定（govet / staticcheck / errcheck / gosec / revive 等） |
| `.github/workflows/ci.yml` | PR 時 CI パイプライン |
| `.github/workflows/release.yml` | タグ push 時リリースパイプライン |
| `.github/ISSUE_TEMPLATE/` | バグ報告・機能要望テンプレート |
| `.github/pull_request_template.md` | PR テンプレート |

### バージョン情報の埋め込み

goreleaser の `ldflags` でビルド時にバージョン情報を埋め込む（要件 1.6）:

```
-X github.com/your-org/cosmos-cli/internal/version.Version={{.Version}}
-X github.com/your-org/cosmos-cli/internal/version.Commit={{.Commit}}
-X github.com/your-org/cosmos-cli/internal/version.BuildDate={{.Date}}
```

---

## 付録: プロジェクトディレクトリ構造

```
cosmos-cli/
├── cmd/
│   └── cosmos/
│       └── main.go               # エントリーポイント（最小限の main 関数）
├── internal/
│   ├── cmd/                      # cobra サブコマンド実装
│   │   ├── root.go               # Root Command・PersistentPreRunE
│   │   ├── config.go             # cosmos config サブコマンド
│   │   ├── database.go           # cosmos database サブコマンド
│   │   ├── container.go          # cosmos container サブコマンド
│   │   ├── item.go               # cosmos item サブコマンド
│   │   ├── query.go              # cosmos query サブコマンド
│   │   └── completion.go         # cosmos completion サブコマンド
│   ├── client/                   # Cosmos Client Wrapper
│   │   └── client.go
│   ├── config/                   # Config Manager
│   │   └── config.go
│   ├── output/                   # Output Formatter
│   │   └── formatter.go
│   └── version/                  # バージョン情報（ldflags 埋め込み）
│       └── version.go
├── bin/                          # ビルド成果物 (.gitignore 対象)
├── dist/                         # リリースバイナリ (.gitignore 対象)
├── .github/
│   ├── workflows/
│   │   ├── ci.yml
│   │   └── release.yml
│   ├── ISSUE_TEMPLATE/
│   └── pull_request_template.md
├── mise.toml
├── .goreleaser.yaml
├── .golangci.yml
├── go.mod
├── go.sum
└── README.md
```
