# Technology Stack

## Architecture

シングルバイナリ CLI。エントリーポイント（`cmd/cosmos/`）は薄く、実装はすべて `internal/` パッケージに分離する。
Cobra フレームワークで CLI ルーティングを行い、Azure SDK を通じて Cosmos DB と通信する。

## Core Technologies

- **Language**: Go 1.23.0
- **CLI Framework**: [cobra v1.8.1](https://github.com/spf13/cobra)
- **Runtime**: Go standard library + goreleaser によるクロスプラットフォームビルド
- **Azure SDK**: `azure-sdk-for-go/sdk/data/azcosmos`, `azidentity`（DefaultAzureCredential）

## Key Libraries

| ライブラリ | 用途 |
|---|---|
| `spf13/cobra` | CLI コマンドルーティング・フラグ管理 |
| `azcosmos` | Cosmos DB NoSQL API クライアント |
| `azidentity` | Azure AD パスワードレス認証 |
| `olekukonko/tablewriter` | テーブル形式出力 |
| `gopkg.in/yaml.v3` | YAML シリアライズ |

## Development Standards

### Interface-based Design
- `client.CosmosClient` インターフェース経由で全 DB 操作を抽象化
- `config.ConfigStore` インターフェースで設定ファイル操作を抽象化
- `output.Formatter` インターフェースで出力形式を抽象化
- テスト時はモック実装を DI することでユニットテストを実現

### Dependency Injection Pattern
- `NewRootCmdWithOptions(factory, store)` で `ClientFactory` と `ConfigStore` を注入
- `PersistentPreRunE` フックで認証解決し、`context.Context` 経由でサブコマンドへ `RootContext` を伝達

### Error Handling
- Azure SDK エラーは `*CosmosError{StatusCode, Message}` に変換して統一
- エラーメッセージは日本語で、エンドポイント・ステータスコードを含める

### Testing
- ユニットテスト: モック `CosmosClient` / `ConfigStore` を DI
- 統合テスト: `testhelper/emulator.go` で Cosmos DB エミュレーターを使用（`-run Integration` タグ）
- カバレッジ: `go test -cover ./...`

## Development Environment

### Required Tools
- Go 1.23.0（`mise install` で自動セットアップ）
- goreleaser 2.13.2（クロスプラットフォームビルド）
- golangci-lint 2.10.1（静的解析）

### Common Commands
```bash
# Dev Build
mise run build        # bin/cosmos を生成（Version=dev）

# Test
mise run test         # go test -cover ./...

# Lint
mise run lint         # golangci-lint run ./...

# Release Build (all platforms)
mise run build-all    # goreleaser build --clean --snapshot
```

## Key Technical Decisions

- **インターフェース優先**: SDK への直接依存を避けてテスタビリティを確保
- **`internal/` パッケージ**: 外部公開 API を持たないクローズドな設計
- **設定ファイルの atomic write**: tempfile + rename パターンで設定の整合性を保証
- **バージョン埋め込み**: `ldflags` で `version.Version / Commit / BuildDate` を注入

---
_Document standards and patterns, not every dependency_
