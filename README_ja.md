# cosmos-cli

[![CI](https://github.com/backpaper0/cosmos-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/backpaper0/cosmos-cli/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.23-blue)](https://go.dev)

Azure Cosmos DB NoSQL API のリソース（データベース、コンテナ、ドキュメント、クエリ）をターミナルから直接管理するシングルバイナリの CLI ツールです。

## 機能

- **データベース管理** — データベースの一覧表示、作成、削除
- **コンテナ管理** — パーティションキー設定を含むコンテナの一覧表示、作成、詳細表示、削除
- **ドキュメント操作** — アイテムの取得、作成、アップサート、削除。インライン JSON または `@file.json` 構文に対応
- **SQL クエリ** — 任意のコンテナに対して SQL クエリを実行。`--query-file` でファイルからクエリを読み込み可能
- **複数の認証方式** — アカウントキー、Azure AD（DefaultAzureCredential）、Cosmos DB エミュレーター
- **コンテキスト管理** — 複数の接続プロファイルの保存と切り替え（`kubectl config` と同様の操作感）
- **柔軟な出力フォーマット** — `pretty`、`json`、`table`、`yaml`

## インストール

### go install（推奨）

```bash
go install github.com/cosmos-cli/cosmos-cli/cmd/cosmos@latest
```

### バイナリのダウンロード（GitHub Releases）

[Releases ページ](https://github.com/cosmos-cli/cosmos-cli/releases)からお使いのプラットフォーム向けの最新バイナリをダウンロードしてください。

```bash
# Linux (amd64) の例
curl -L https://github.com/cosmos-cli/cosmos-cli/releases/latest/download/cosmos-linux-amd64 -o cosmos
chmod +x cosmos
sudo mv cosmos /usr/local/bin/
```

### ソースからビルド

```bash
git clone https://github.com/cosmos-cli/cosmos-cli.git
cd cosmos-cli
mise run build
# バイナリ: ./bin/cosmos
```

## クイックスタート

### 認証のセットアップ

接続プロファイル（コンテキスト）を保存して再利用する:

```bash
# アカウントキーを使用する場合
cosmos config set-context mydb \
  --endpoint https://myaccount.documents.azure.com:443 \
  --key YOUR_ACCOUNT_KEY

# Azure AD（DefaultAzureCredential）を使用する場合
cosmos config set-context mydb \
  --endpoint https://myaccount.documents.azure.com:443 \
  --auth-type aad

# アクティブなコンテキストを切り替える
cosmos config use-context mydb
```

### 基本コマンドの例

```bash
# データベースの一覧表示
cosmos database list

# データベースの作成
cosmos database create mydb

# コンテナの一覧表示
cosmos container list --database mydb

# コンテナの作成
cosmos container create \
  --database mydb \
  --name mycontainer \
  --partition-key /userId

# ドキュメントの取得
cosmos item get \
  --database mydb \
  --container mycontainer \
  --id doc1 \
  --partition-key user123

# SQL クエリの実行
cosmos query \
  --database mydb \
  --container mycontainer \
  --query "SELECT * FROM c WHERE c.active = true"
```

## コマンドリファレンス

### cosmos config

接続コンテキスト（保存済みの接続プロファイル）を管理します。

| サブコマンド | 説明 |
|---|---|
| `set-context <name>` | 接続プロファイルを保存する |
| `use-context <name>` | アクティブなコンテキストを切り替える |
| `get-contexts` | 保存済みのコンテキストを一覧表示する |

```bash
# キーを使用してコンテキストを保存する
cosmos config set-context prod \
  --endpoint https://myaccount.documents.azure.com:443 \
  --key YOUR_KEY

# Azure AD 認証を使用してコンテキストを保存する
cosmos config set-context staging \
  --endpoint https://staging.documents.azure.com:443 \
  --auth-type aad

# アクティブなコンテキストを切り替える
cosmos config use-context prod

# すべてのコンテキストを一覧表示する（* = アクティブ）
cosmos config get-contexts
```

### cosmos database

| サブコマンド | 説明 |
|---|---|
| `list` | すべてのデータベースを一覧表示する |
| `create <name>` | データベースを作成する |
| `delete <name>` | データベースを削除する（確認プロンプトあり） |

```bash
cosmos database list
cosmos database create mydb
cosmos database create mydb --throughput 400
cosmos database delete mydb
cosmos database delete mydb --yes   # 確認をスキップ
```

### cosmos container

| サブコマンド | 説明 |
|---|---|
| `list` | データベース内のコンテナを一覧表示する |
| `create` | コンテナを作成する |
| `describe` | コンテナの詳細を表示する（パーティションキー、インデックスポリシー、スループット） |
| `delete` | コンテナを削除する（確認プロンプトあり） |

```bash
cosmos container list --database mydb

cosmos container create \
  --database mydb \
  --name mycontainer \
  --partition-key /userId \
  --throughput 400

cosmos container describe \
  --database mydb \
  --name mycontainer

cosmos container delete \
  --database mydb \
  --name mycontainer
```

### cosmos item

| サブコマンド | 説明 |
|---|---|
| `get` | ID とパーティションキーで単一ドキュメントを取得する |
| `create` | 新しいドキュメントを作成する |
| `upsert` | ドキュメントを挿入または置換する |
| `delete` | ID とパーティションキーでドキュメントを削除する |

```bash
# ドキュメントの取得
cosmos item get \
  --database mydb --container mycontainer \
  --id doc1 --partition-key user123

# インライン JSON から作成（明示的なパーティションキーを指定）
cosmos item create \
  --database mydb --container mycontainer \
  --partition-key user123 \
  --body '{"id":"doc1","userId":"user123","name":"Alice"}'

# ファイルから作成
cosmos item create \
  --database mydb --container mycontainer \
  --partition-key user123 \
  --body @document.json

# アップサート（挿入または置換）
cosmos item upsert \
  --database mydb --container mycontainer \
  --partition-key user123 \
  --body @document.json

# ドキュメントの削除
cosmos item delete \
  --database mydb --container mycontainer \
  --id doc1 --partition-key user123
```

### cosmos query

コンテナに対して SQL クエリを実行します。

```bash
# インラインクエリ
cosmos query \
  --database mydb \
  --container mycontainer \
  --query "SELECT c.id, c.name FROM c WHERE c.active = true"

# ファイルからクエリを読み込む
cosmos query \
  --database mydb \
  --container mycontainer \
  --query-file ./queries/active-users.sql

# JSON 配列として出力
cosmos query \
  --database mydb \
  --container mycontainer \
  --query "SELECT * FROM c" \
  --output json
```

## グローバルフラグ

すべてのコマンドで使用できるフラグです:

| フラグ | デフォルト | 説明 |
|---|---|---|
| `--endpoint` | — | Azure Cosmos DB エンドポイント URL |
| `--key` | — | Azure Cosmos DB アカウントキー |
| `--output` | `pretty` | 出力フォーマット: `pretty`、`json`、`table`、`yaml` |
| `--context` | — | この実行で使用するコンテキスト名 |
| `--insecure` | `false` | TLS 検証をスキップする（自己署名証明書を使う Windows エミュレー向け） |

## 認証

認証は以下の優先順位で解決されます:

1. **CLI フラグ** — コマンドに直接渡す `--endpoint` と `--key`
2. **環境変数** — `COSMOS_ENDPOINT` と `COSMOS_KEY`
3. **アクティブなコンテキスト** — `cosmos config use-context` で設定したコンテキスト
4. **DefaultAzureCredential** — Azure AD 認証にフォールバック（Managed Identity、Azure CLI など）

### 環境変数の使用

```bash
export COSMOS_ENDPOINT=https://myaccount.documents.azure.com:443
export COSMOS_KEY=YOUR_ACCOUNT_KEY

cosmos database list
```

### Azure Cosmos DB エミュレーター

Linux エミュレーター（`mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator:vnext-preview`）はポート 8081 で HTTP を使用するため、TLS 関連のフラグは不要です:

```bash
cosmos database list \
  --endpoint http://localhost:8081 \
  --key C2y6yDjf5/R+ob0N8A7Cgv30VRDJIWEHLM+4QDU5DE2nQ9nDuVTqobD4b8mGGyPMbIZnqyMsEcaGQy67XIw/Jw==
```

## 出力フォーマット

`--output` フラグで出力フォーマットを制御します:

| フォーマット | 説明 |
|---|---|
| `pretty` | 人間が読みやすい整形出力（デフォルト） |
| `json` | 生の JSON — `jq` へのパイプに適している |
| `table` | テーブル形式 |
| `yaml` | YAML 形式 |

```bash
# Pretty（デフォルト）
cosmos database list

# JSON — jq にパイプ
cosmos database list --output json | jq '.[].id'

# テーブル
cosmos container list --database mydb --output table

# YAML
cosmos item get --database mydb --container mycontainer \
  --id doc1 --partition-key user123 --output yaml
```

## コンテキスト管理

コンテキストを使用すると、`kubectl config` と同様に複数の Cosmos DB 接続プロファイルを保存して切り替えることができます。

設定ファイルの保存場所:
- **Linux/macOS:** `~/.config/cosmos/config.yaml`
- **Windows:** `%APPDATA%\cosmos\config.yaml`

```bash
# 異なる環境のコンテキストを保存する
cosmos config set-context dev \
  --endpoint https://dev.documents.azure.com:443 --key DEV_KEY

cosmos config set-context prod \
  --endpoint https://prod.documents.azure.com:443 --auth-type aad

# アクティブなコンテキストを切り替える
cosmos config use-context prod

# すべてのコンテキストを一覧表示する（* がアクティブなコンテキストを示す）
cosmos config get-contexts
#   NAME                 ENDPOINT                                           AUTH-TYPE
# * prod                 https://prod.documents.azure.com:443               aad
#   dev                  https://dev.documents.azure.com:443                key

# 単一コマンドに特定のコンテキストを使用する
cosmos database list --context dev
```

## 開発

このプロジェクトは [Claude Code](https://claude.ai/code) と [cc-sdd](https://github.com/gotalab/cc-sdd) を活用して開発しています。

- **Claude Code** — Anthropic が提供する CLI ベースの AI コーディングアシスタント。実装・リファクタリング・コードレビューに活用
- **cc-sdd** — Kiro スタイルの仕様駆動開発（SDD）フレームワーク。要件定義 → 設計 → タスク → 実装 のフェーズを構造化し、AI 支援開発を推進

このプロジェクトはタスク管理に [mise](https://mise.jdx.dev/) を使用しています。

### ビルド・テスト・リント

```bash
# ビルド
mise run build

# テストの実行
mise run test

# リント
mise run lint
```

### 統合テスト

統合テストは公式エミュレーターを使用した実際の Cosmos DB エンドポイントに対して実行されます。
テストは `internal/client/integration_test.go` にあり、エミュレーターが起動していない場合は自動的にスキップされるため、CI が壊れることはありません。

#### 前提条件

エミュレーターを実行するには [Docker Desktop](https://www.docker.com/products/docker-desktop/) または Docker Engine が必要です。

#### Cosmos DB エミュレーターの起動

```bash
docker run \
  -p 8081:8081 \          # Cosmos DB エンドポイントのポート
  -p 1234:1234 \          # Data Explorer のポート
  --name cosmos-emulator \ # コンテナ名（任意）
  -d \                     # バックグラウンドで実行
  mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator:vnext-preview
```

エミュレーターの初期化が完了するまで約 30〜60 秒待ってください。

#### 統合テストの実行

```bash
# すべてのテストを実行する（ユニット + 統合）
mise run test

# 統合テストのみ実行する
go test ./internal/client/... -v
```

エミュレーターが起動していない場合、すべての統合テストは自動的にスキップされます（`SkipIfNoEmulator` による）。手動でのタグ付けやビルドフラグは不要です。

#### エミュレーターの接続情報

| 項目 | 値 |
|---|---|
| エンドポイント | `http://localhost:8081` |
| マスターキー | `C2y6yDjf5/R+ob0N8A7Cgv30VRDJIWEHLM+4QDU5DE2nQ9nDuVTqobD4b8mGGyPMbIZnqyMsEcaGQy67XIw/Jw==` |

これらは Cosmos DB エミュレーターの公式ドキュメントに記載されているデフォルトの認証情報です。

名前付きコンテキストとしてエミュレーターを登録して簡単に再利用する:

```bash
cosmos config set-context emulator \
  --endpoint http://localhost:8081 \
  --key C2y6yDjf5/R+ob0N8A7Cgv30VRDJIWEHLM+4QDU5DE2nQ9nDuVTqobD4b8mGGyPMbIZnqyMsEcaGQy67XIw/Jw==

cosmos config use-context emulator

# これ以降のすべてのコマンドはローカルエミュレーターを対象とする
cosmos database list
```

## ライセンス

MIT
