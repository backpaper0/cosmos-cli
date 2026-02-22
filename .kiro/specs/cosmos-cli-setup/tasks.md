# 実装計画

## タスク一覧

- [ ] 1. プロジェクト基盤のセットアップ
- [x] 1.1 Go プロジェクトの初期化とディレクトリ構造の構築
  - `go mod init` で Go Modules を初期化する
  - `cmd/cosmos/`・`internal/cmd/`・`internal/client/`・`internal/config/`・`internal/output/`・`internal/version/` のディレクトリを作成する
  - 最小限の `cmd/cosmos/main.go` エントリーポイント（cobra root 呼び出しのみ）を作成する
  - `bin/` と `dist/` を `.gitignore` に追加する
  - _Requirements: 1.1, 1.3, 2.1_

- [x] 1.2 mise によるGoバージョン管理とタスクランナーの設定
  - `mise.toml` の `[tools]` セクションに `go = "1.23.0"` を定義してGoバージョンを固定する
  - `[tasks.build]`・`[tasks.build-all]`・`[tasks.test]`・`[tasks.lint]`・`[tasks.clean]` を定義する
  - `mise run build` が `./bin/cosmos` を生成することを確認する
  - `mise run test` が `go test -cover ./...` を実行することを確認する
  - _Requirements: 1.4, 2.3, 2.5_

- [x] 1.3 goreleaser によるクロスプラットフォームビルドの設定
  - `.goreleaser.yaml`（v2 API: `version: 2`）を作成する
  - `linux/amd64`・`linux/arm64`・`darwin/amd64`・`darwin/arm64`・`windows/amd64` をビルド対象として定義する
  - `CGO_ENABLED=0` でクロスコンパイルを有効化し、`ldflags` にバージョン情報埋め込みを設定する
  - `mise run build-all` でスナップショットビルドが実行されることを確認する
  - _Requirements: 1.5_

- [x] 1.4 golangci-lint によるコード品質管理の設定
  - `.golangci.yml`（v3 設定フォーマット: `version: "3"`）を作成する
  - `govet`・`staticcheck`・`errcheck`・`gosec`・`revive`・`goimports`・`unused` を有効化する
  - `mise run lint` で lint が実行されることを確認する
  - _Requirements: 2.2_

- [x] 1.5 セマンティックバージョニングの埋め込み機能の実装
  - `internal/version/version.go` に Version・Commit・BuildDate 変数を定義する
  - goreleaser の `ldflags` でビルド時に各変数に値を埋め込む設定を追加する
  - _Requirements: 1.6_

- [ ] 2. (P) 設定ファイル管理機能の実装
- [x] 2.1 設定ファイルの読み書きとコンテキスト管理ロジックの実装
  - `ConfigStore` インターフェースを定義する（GetActiveContext・GetContext・SetContext・UseContext・ListContexts）
  - `~/.config/cosmos/config.yaml` の読み書きロジックを実装する
  - 設定ファイル不在時は空の設定と必要なディレクトリを自動作成（`os.MkdirAll`）する
  - ファイル書き込みに tempfile + rename パターンを使用し、書き込み後に `os.Chmod` でパーミッション `0600` を設定する
  - _Requirements: 4.1, 4.5, 4.6_

- [x] 2.2 config サブコマンドの実装
  - `cosmos config set-context <name> --endpoint <url> --key <key>` で接続プロファイルを設定ファイルに保存できるようにする
  - `cosmos config use-context <name>` でアクティブコンテキストを切り替えられるようにする
  - `cosmos config get-contexts` で登録済みコンテキスト一覧と現在のデフォルトを一覧表示できるようにする
  - _Requirements: 4.2, 4.3, 4.4_

- [ ] 3. (P) Cosmos DB クライアントラッパーの実装
- [x] 3.1 CosmosClient インターフェースとキー認証クライアントの実装
  - `CosmosClient` インターフェースを定義する（ListDatabases・CreateDatabase・DeleteDatabase・ListContainers・CreateContainer・DescribeContainer・DeleteContainer・GetItem・CreateItem・UpsertItem・DeleteItem・Query）
  - `azcosmos.NewKeyCredential` と `azcosmos.NewClientWithKey` を使ったキー認証実装を作成する
  - `CosmosError{StatusCode, Message}` 型を定義し、SDK エラーを変換するラッパーを実装する
  - 接続失敗時にエンドポイントと HTTP ステータスコードを含むエラーを返す
  - _Requirements: 3.1, 3.2, 3.5_

- [x] 3.2 (P) Azure AD 認証クライアントの実装
  - `azidentity.NewDefaultAzureCredential` と `azcosmos.NewClient` を使ったパスワードレス認証実装を作成する
  - `CosmosClient` ファクトリ関数で Key / AAD 認証方式を切り替えられるようにする
  - _Requirements: 3.4_

- [x] 3.3 (P) エミュレーター向け TLS スキップの実装
  - `--insecure` フラグが指定された場合に `InsecureSkipVerify: true` を設定したカスタム HTTP Transport を azcore クライアントオプションに注入する
  - TLS 検証無効化時に `[警告] TLS 検証が無効化されています。本番環境では使用しないでください。` を stderr に出力する
  - _Requirements: 3.6_

- [x] 3.4 (P) データベース・コンテナ・アイテム・クエリ操作メソッドの実装
  - `ListDatabases`・`CreateDatabase`・`DeleteDatabase` を azcosmos API を使って実装する
  - `ListContainers`・`CreateContainer`（パーティションキー `/` 始まりバリデーション付き）・`DescribeContainer`・`DeleteContainer` を実装する
  - `GetItem`・`CreateItem`・`UpsertItem`・`DeleteItem` を実装する（Not Found 時は `CosmosError{404}` を返す）
  - `Query` をクロスパーティション有効（`NullPartitionKey`）で実装し、Pager で全ページを収集して返す
  - _Requirements: 5.1, 5.2, 5.3, 5.6, 6.1, 6.2, 6.3, 6.4, 6.5, 7.1, 7.2, 7.3, 7.4, 7.5, 8.1, 8.4, 8.5_

- [ ] 4. (P) 出力フォーマッターの実装
- [x] 4.1 JSON 出力（pretty / compact）の実装
  - `OutputFormatter` インターフェースを定義する（Print・PrintList・PrintMessage・StartProgress・StopProgress）
  - `--output pretty`（デフォルト）で整形済み JSON を stdout に出力する
  - `--output json` でコンパクト JSON を stdout に出力する
  - _Requirements: 9.1, 9.2_

- [x] 4.2 (P) テーブル出力と YAML 出力の実装
  - `--output table` で JSON オブジェクトのトップレベルキーを自動的にカラムとして ASCII テーブルを出力する
  - `--output yaml` で YAML 形式に変換して出力する
  - _Requirements: 9.3, 9.4_

- [x] 4.3 (P) プログレスインジケーターの実装
  - 処理開始から 1 秒以上経過した場合にプログレスインジケーターを表示する
  - `--output json`（compact）時はプログレスインジケーターを表示しない
  - _Requirements: 9.7_

- [ ] 5. Root Command と CLI フレームワークの実装
- [x] 5.1 cobra root コマンドとグローバルフラグの実装
  - cobra の root コマンドを作成し、`--endpoint`・`--key`・`--output`・`--context`・`--insecure` を Persistent Flags として定義する
  - `--help` フラグが全サブコマンドに継承されることを確認する
  - _Requirements: 1.2, 9.5_

- [x] 5.2 認証優先順位の解決と CosmosClient の依存注入
  - `PersistentPreRunE` フックで CLI フラグ → 環境変数（`COSMOS_ENDPOINT` / `COSMOS_KEY`）→ 設定ファイルコンテキスト → DefaultAzureCredential の順で認証情報を解決する
  - 解決した認証情報で `CosmosClient` を生成し、`RootContext` 経由でサブコマンドに注入する
  - 接続失敗時に具体的なエラーメッセージを stderr に出力し、終了コード 1 で終了する
  - _Requirements: 3.2, 3.3, 3.4, 3.5, 3.6_

- [x] 5.3 バージョン表示とシェル補完コマンドの実装
  - `--version` フラグで ldflags 埋め込みのバージョン・コミット・ビルド日時を表示する
  - `cosmos completion <shell>` で bash / zsh / fish / powershell 向けの補完スクリプトを stdout に出力する
  - _Requirements: 1.6, 9.6_

- [ ] 6. データベース操作コマンドの実装
- [x] 6.1 database list / create / delete サブコマンドの実装
  - `cosmos database list` でデータベース一覧（ID・スループット設定）を出力する
  - `cosmos database create <name> [--throughput <RU>]` でデータベースを作成し、成功メッセージを出力する
  - `cosmos database delete <name>` で削除確認プロンプトを表示し、確認後に削除する（`--yes` で確認をスキップ）
  - 指定したデータベースが存在しない場合に「データベースが見つかりません」エラーを出力して終了コード 1 で終了する
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6_

- [ ] 7. (P) コンテナ操作コマンドの実装
- [x] 7.1 container list / create / describe / delete サブコマンドの実装
  - `cosmos container list --database <db>` でコンテナ一覧（ID・パーティションキー・スループット）を出力する
  - `cosmos container create --database <db> --name <name> --partition-key <path>` でコンテナを作成する（パーティションキーが `/` 未始まりの場合はバリデーションエラーを出力）
  - `cosmos container describe --database <db> --name <name>` でコンテナ詳細（パーティションキー・インデックスポリシー・スループット）を出力する
  - `cosmos container delete --database <db> --name <name>` で確認プロンプト付き削除を実装する
  - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_

- [ ] 8. (P) アイテム操作コマンドの実装
- [x] 8.1 item get / create / upsert / delete サブコマンドの実装
  - `cosmos item get --database <db> --container <c> --id <id> --partition-key <pk>` でドキュメントを JSON 形式で stdout に出力する
  - `cosmos item create --database <db> --container <c> --body <json>` で JSON 文字列またはファイルパス（`@file.json`）からドキュメントを作成する
  - `cosmos item upsert --database <db> --container <c> --body <json>` でドキュメントを upsert する
  - `cosmos item delete --database <db> --container <c> --id <id> --partition-key <pk>` でドキュメントを削除する
  - 存在しないドキュメントに対する get / delete 時に「ドキュメントが見つかりません（404）」エラーを出力して終了コード 1 で終了する
  - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5_

- [ ] 9. (P) クエリ実行コマンドの実装
- [x] 9.1 query サブコマンドの実装
  - `cosmos query --database <db> --container <c> --query "SELECT * FROM c"` でクエリ結果を JSON 配列で出力する
  - `--output table` 指定時にクエリ結果をテーブル形式で出力する
  - `--query-file <path>` でファイルから SQL クエリを読み込んで実行する
  - 不正なクエリ構文の場合は Cosmos DB から返されるエラーメッセージをそのまま出力する
  - _Requirements: 8.1, 8.2, 8.3, 8.5_

- [ ] 10. 統合テストの実装
- [x] 10.1 エミュレーターを使ったテスト基盤の構築
  - Azure Cosmos DB Emulator（Docker: `mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator`）に接続するテストヘルパー関数を実装する
  - テスト用のクライアント生成・テストデータの作成・クリーンアップのユーティリティを整備する
  - `mise run test` でユニットテストと統合テストがまとめて実行できることを確認する
  - _Requirements: 2.3, 2.4_

- [x] 10.2 (P) データベース・コンテナ操作の統合テストの実装
  - エミュレーターに対するデータベースの作成・一覧表示・削除のシナリオをテストする
  - コンテナの作成・一覧表示・describe・削除のシナリオをテストする
  - パーティションキーバリデーションエラー（`/` 未始まり）のシナリオをテストする
  - _Requirements: 2.4, 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 6.1, 6.2, 6.3, 6.4, 6.5_

- [x] 10.3 (P) アイテム・クエリ操作の統合テストの実装
  - エミュレーターに対するアイテムの get・create・upsert・delete シナリオをテストする
  - シングルパーティション・クロスパーティションクエリのシナリオをテストする
  - Not Found（404）エラーシナリオをテストする
  - _Requirements: 2.4, 7.1, 7.2, 7.3, 7.4, 7.5, 8.1, 8.2, 8.3, 8.4, 8.5_

- [ ] 11. (P) CI/CD パイプラインの設定
- [x] 11.1 (P) PR・push トリガーの CI ワークフローの実装
  - `.github/workflows/ci.yml` を作成し、PR と main ブランチへの push をトリガーにする
  - `mise run lint`・`mise run test`・`mise run build` を順に実行するジョブを定義する
  - _Requirements: 10.1_

- [x] 11.2 (P) タグトリガーのリリースワークフローの実装
  - `.github/workflows/release.yml` を作成し、`v*` タグ push をトリガーにする
  - goreleaser を使って全プラットフォームバイナリをビルドし GitHub Releases に自動公開するジョブを定義する
  - _Requirements: 10.2, 10.3_

- [x] 11.3 (P) GitHub テンプレートと依存関係自動更新の設定
  - `.github/ISSUE_TEMPLATE/` にバグ報告・機能要望テンプレートを作成する
  - `.github/pull_request_template.md` を作成する
  - Dependabot または Renovate の設定ファイルを追加して Go 依存関係の自動更新 PR を有効化する
  - _Requirements: 10.4, 10.5_
