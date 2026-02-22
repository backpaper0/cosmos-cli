# 要件定義書

## プロジェクト説明（入力）
Azure Cosmos DB を操作するシングルバイナリのCLIツールのアーキテクチャ決定とプロジェクトのセットアップ

## はじめに

本ドキュメントは、Azure Cosmos DB を操作するシングルバイナリ CLI ツール「cosmos」の要件を定義します。このツールは、開発者・運用担当者が Azure Cosmos DB のリソースをターミナルから効率的に管理・操作するための CLI を提供します。本仕様では、技術スタックのアーキテクチャ選定、プロジェクト初期セットアップ、および中核となる CLI 機能要件を扱います。

---

## 要件

### 要件 1: アーキテクチャとビルドシステム

**目的:** 開発者として、明確なアーキテクチャ決定とビルドシステムを持つプロジェクト基盤を構築することで、長期的なメンテナンス性と単一バイナリとしての配布を確実にしたい。

#### 受け入れ基準

1. The cosmos CLI shall be implemented in Go (1.22 以降) を使用し、クロスプラットフォーム（Linux / macOS / Windows）向けのシングルバイナリとしてビルドできる。Go のバージョンは `mise` で管理し、`mise.toml` に使用するバージョンを明示する。
2. The cosmos CLI shall use `cobra` ライブラリをCLIフレームワークとして採用し、サブコマンドベースのコマンド構造を提供する。
3. The cosmos CLI shall use Go Modules (`go.mod` / `go.sum`) を依存関係管理として使用する。
4. When `mise run build` が実行されたとき、the cosmos CLI shall `./bin/cosmos` にシングルバイナリを生成する。
5. When `mise run build-all` が実行されたとき、the cosmos CLI shall `linux/amd64`・`linux/arm64`・`darwin/amd64`・`darwin/arm64`・`windows/amd64` 向けのバイナリを `./dist/` に生成する。
6. The cosmos CLI shall セマンティックバージョニング（例: `v0.1.0`）を使用し、`--version` フラグでバージョンを表示する。

---

### 要件 2: プロジェクト構造とコード規約

**目的:** 開発者として、標準的な Go プロジェクトレイアウトに準拠したディレクトリ構造を持つことで、コードの発見性と一貫性を確保したい。

#### 受け入れ基準

1. The cosmos CLI shall 以下のディレクトリ構造を持つ:
   - `cmd/` — cobra コマンド定義
   - `internal/` — 内部ロジック（外部公開不可）
   - `pkg/` — 外部から利用可能なパッケージ
   - `bin/` — ビルド成果物（.gitignore 対象）
   - `dist/` — リリースバイナリ（.gitignore 対象）
2. The cosmos CLI shall `golangci-lint` を採用し、`mise run lint` でリント実行できる。
3. The cosmos CLI shall `mise run test` でユニットテストを実行できる。
4. The cosmos CLI shall 全パッケージにわたってテストカバレッジ60%以上を維持する。
5. The cosmos CLI shall `mise.toml` に `build`・`test`・`lint`・`clean`・`build-all` のタスクを定義する。

---

### 要件 3: Azure Cosmos DB 接続と認証

**目的:** 開発者・運用担当者として、複数の認証方式で Azure Cosmos DB に安全に接続することで、さまざまな環境（ローカル開発・CI/CD・本番）に対応したい。

#### 受け入れ基準

1. The cosmos CLI shall Azure Cosmos DB NoSQL API への接続に `github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos` を使用する。
2. When `--endpoint` と `--key` フラグが指定されたとき、the cosmos CLI shall アカウントキー認証で Cosmos DB に接続する。
3. When 環境変数 `COSMOS_ENDPOINT` および `COSMOS_KEY` が設定されているとき、the cosmos CLI shall それらをデフォルト接続情報として使用する。
4. Where Azure Active Directory 認証が設定されているとき、the cosmos CLI shall `DefaultAzureCredential` を使用してパスワードレス認証をサポートする。
5. If 接続に失敗したとき、the cosmos CLI shall 具体的なエラーメッセージ（エンドポイント・ステータスコードを含む）を標準エラー出力に表示し、終了コード 1 で終了する。
6. The cosmos CLI shall Azure Cosmos DB Emulator（`https://localhost:8081`）に対して TLS 検証をスキップするオプション（`--insecure`）を提供する。

---

### 要件 4: 設定ファイル管理

**目的:** 開発者として、接続先プロファイルを設定ファイルに保存・切り替えることで、毎回フラグを入力する手間を省きたい。

#### 受け入れ基準

1. The cosmos CLI shall 設定ファイルを `~/.config/cosmos/config.yaml` に保存する。
2. When `cosmos config set-context <name> --endpoint <url> --key <key>` が実行されたとき、the cosmos CLI shall 接続プロファイル（コンテキスト）を設定ファイルに保存する。
3. When `cosmos config use-context <name>` が実行されたとき、the cosmos CLI shall 指定したコンテキストをデフォルト接続先として設定する。
4. When `cosmos config get-contexts` が実行されたとき、the cosmos CLI shall 登録済みコンテキスト一覧と現在のデフォルトを表示する。
5. If 設定ファイルが存在しないとき、the cosmos CLI shall エラーではなく空の設定で起動し、必要なディレクトリを自動作成する。
6. The cosmos CLI shall 設定ファイルのキー等機密情報をファイルパーミッション `0600` で保護する。

---

### 要件 5: データベース操作

**目的:** 開発者・DBA として、Cosmos DB アカウント内のデータベースを一覧表示・作成・削除することで、データベースライフサイクルを管理したい。

#### 受け入れ基準

1. When `cosmos database list` が実行されたとき、the cosmos CLI shall アカウント内の全データベース一覧（ID・スループット設定）を表示する。
2. When `cosmos database create <name>` が実行されたとき、the cosmos CLI shall 指定した名前のデータベースを作成し、成功メッセージを表示する。
3. When `cosmos database create <name> --throughput <RU>` が指定されたとき、the cosmos CLI shall 指定したプロビジョニングスループット（RU/s）でデータベースを作成する。
4. When `cosmos database delete <name>` が実行されたとき、the cosmos CLI shall 削除確認プロンプトを表示し、確認後にデータベースを削除する。
5. When `cosmos database delete <name> --yes` が指定されたとき、the cosmos CLI shall 確認プロンプトをスキップして即座に削除する。
6. If 指定したデータベースが存在しないとき、the cosmos CLI shall 「データベースが見つかりません」エラーを表示し、終了コード 1 で終了する。

---

### 要件 6: コンテナ操作

**目的:** 開発者として、データベース内のコンテナ（コレクション）を管理することで、スキーマとパーティション設計を制御したい。

#### 受け入れ基準

1. When `cosmos container list --database <db>` が実行されたとき、the cosmos CLI shall 指定データベース内の全コンテナ一覧（ID・パーティションキー・スループット）を表示する。
2. When `cosmos container create --database <db> --name <name> --partition-key <path>` が実行されたとき、the cosmos CLI shall 指定したパーティションキーでコンテナを作成する。
3. When `cosmos container describe --database <db> --name <name>` が実行されたとき、the cosmos CLI shall コンテナの詳細（パーティションキー・インデックスポリシー・スループット）を表示する。
4. When `cosmos container delete --database <db> --name <name>` が実行されたとき、the cosmos CLI shall 削除確認プロンプトを表示し、確認後にコンテナを削除する。
5. If パーティションキーパスが `/` で始まっていないとき、the cosmos CLI shall バリデーションエラーを表示する。

---

### 要件 7: ドキュメント操作（CRUD）

**目的:** 開発者・テスターとして、コンテナ内のドキュメントを作成・読み取り・更新・削除することで、データの検証とデバッグを行いたい。

#### 受け入れ基準

1. When `cosmos item get --database <db> --container <c> --id <id> --partition-key <pk>` が実行されたとき、the cosmos CLI shall 指定ドキュメントを JSON 形式で標準出力に表示する。
2. When `cosmos item create --database <db> --container <c> --body <json>` が実行されたとき、the cosmos CLI shall JSON 文字列またはファイルパス（`@file.json`）からドキュメントを作成する。
3. When `cosmos item upsert --database <db> --container <c> --body <json>` が実行されたとき、the cosmos CLI shall ドキュメントを upsert（存在すれば更新、なければ作成）する。
4. When `cosmos item delete --database <db> --container <c> --id <id> --partition-key <pk>` が実行されたとき、the cosmos CLI shall 指定ドキュメントを削除する。
5. If 指定したドキュメントが存在しないとき、the cosmos CLI shall 「ドキュメントが見つかりません（404）」エラーを表示し、終了コード 1 で終了する。

---

### 要件 8: クエリ実行

**目的:** 開発者・アナリストとして、Cosmos DB SQL クエリをターミナルから実行することで、データを柔軟に検索・分析したい。

#### 受け入れ基準

1. When `cosmos query --database <db> --container <c> --query "SELECT * FROM c"` が実行されたとき、the cosmos CLI shall クエリ結果を JSON 配列で表示する。
2. When `--output table` オプションが指定されたとき、the cosmos CLI shall クエリ結果をテーブル形式で表示する。
3. When `--query-file <path>` が指定されたとき、the cosmos CLI shall ファイルから SQL クエリを読み込んで実行する。
4. The cosmos CLI shall クロスパーティションクエリをデフォルトで有効にする。
5. If クエリ構文が不正なとき、the cosmos CLI shall Cosmos DB から返されるエラーメッセージを表示する。

---

### 要件 9: 出力フォーマットとユーザビリティ

**目的:** 開発者・スクリプト作成者として、出力形式を切り替えることで、インタラクティブ利用とスクリプト自動化の両方に対応したい。

#### 受け入れ基準

1. The cosmos CLI shall デフォルト出力形式として整形済み JSON（pretty-printed）を使用する。
2. When `--output json` が指定されたとき、the cosmos CLI shall コンパクト JSON を出力する。
3. When `--output table` が指定されたとき、the cosmos CLI shall ASCII テーブル形式で出力する。
4. When `--output yaml` が指定されたとき、the cosmos CLI shall YAML 形式で出力する。
5. The cosmos CLI shall 全コマンドに `--help` フラグを提供し、使用例を含むヘルプテキストを表示する。
6. When `cosmos completion <shell>` が実行されたとき、the cosmos CLI shall bash / zsh / fish / powershell 向けのシェル補完スクリプトを出力する。
7. While 処理に1秒以上かかるとき、the cosmos CLI shall プログレスインジケーターを表示する（ただし `--output json` 時は除く）。

---

### 要件 10: CI/CD とリリースパイプライン

**目的:** 開発者として、自動化された CI/CD パイプラインを持つことで、品質を保ちながら継続的にリリースできるようにしたい。

#### 受け入れ基準

1. The cosmos CLI shall GitHub Actions ワークフローを持ち、Pull Request 時に自動でビルド・テスト・リントを実行する。
2. When Git タグ（`v*`）がプッシュされたとき、the cosmos CLI shall GitHub Actions が自動で全プラットフォーム向けバイナリをビルドし、GitHub Releases に公開する。
3. The cosmos CLI shall `goreleaser` を使用してリリースアーティファクトを生成・管理する。
4. The cosmos CLI shall Dependabot または `renovate` を用いて依存関係の自動更新 PR を生成する。
5. The cosmos CLI shall `.github/` ディレクトリ内に Issue テンプレートと Pull Request テンプレートを配置する。
