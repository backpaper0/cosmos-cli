# リサーチ・設計判断記録

---

## サマリー

- **フィーチャー**: `cosmos-cli-setup`
- **ディスカバリースコープ**: 新規フィーチャー（グリーンフィールド）
- **主要発見事項**:
  - azcosmos v1.4.2 が最新安定版。Key 認証・AAD 両対応だが、エミュレーター向け TLS スキップはネイティブ未サポート（カスタム HTTP Transport が必要）
  - cobra v1.10.2 が Go CLI の事実上の標準ライブラリ。サブコマンド・永続フラグ・シェル補完をネイティブサポート
  - goreleaser v2.13.2 + mise により、クロスプラットフォームビルドとバージョン管理を完全自動化できる
  - golangci-lint v2.10.1 (v2 API) が最新。v2 では設定ファイル形式が変更されている点に注意

---

## リサーチログ

### Azure Cosmos DB Go SDK (azcosmos)

- **コンテキスト**: Cosmos DB NoSQL API へのアクセスライブラリの選定と API シグネチャの把握
- **参照ソース**: pkg.go.dev/azcosmos、GitHub azure-sdk-for-go、GitHub Issue #17885、Microsoft Learn Quickstart
- **発見事項**:
  - 最新安定版: `v1.4.2`（2025年リリース）。モジュールパス: `github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos`
  - Key 認証: `azcosmos.NewKeyCredential(key)` → `azcosmos.NewClientWithKey(endpoint, cred, nil)`
  - AAD 認証: `azidentity.NewDefaultAzureCredential(nil)` → `azcosmos.NewClient(endpoint, cred, nil)`
  - クロスパーティションクエリ: `azcosmos.NullPartitionKey` を partition key として渡すことで有効化
  - TLS スキップ: **ネイティブ未サポート**。GitHub Issue #17885 でオープン中。回避策はカスタム HTTP Transport
  - ListDatabases / ListContainers は Pager パターンを使用
  - アイテム操作: `ReadItem`, `CreateItem`, `UpsertItem`, `DeleteItem`（すべて partition key 必須）
  - クエリ: `container.NewQueryItemsPager(query, partitionKey, &options)` → ページングで取得
- **影響**: `--insecure` フラグは azcore の Transport 差し替えで実現する。実装時に `azcore/runtime.NewTransportPolicy` または `azcore/policy.TransportOptions` の API を確認する必要がある

### CLI フレームワーク

- **コンテキスト**: Go CLI のコマンド構造・フラグ管理・シェル補完の設計
- **参照ソース**: cobra.dev、github.com/spf13/cobra
- **発見事項**:
  - cobra v1.10.2（2025年12月）
  - `PersistentFlags()` でグローバルフラグ（全サブコマンドに継承）、`Flags()` でローカルフラグ
  - `PersistentPreRunE` フックでサブコマンド実行前の認証初期化を共通化できる
  - シェル補完: bash / zsh / fish / powershell を標準サポート（`GenBashCompletionV2` 等）
  - `MarkFlagRequired` / `MarkFlagsRequiredTogether` でフラグバリデーションを宣言的に定義
- **影響**: 要件 1.2、9.5、9.6 は cobra で完全に満たせる。認証初期化は `PersistentPreRunE` に集約する

### mise によるツール管理とタスクランナー

- **コンテキスト**: make の代替タスクランナーおよび Go バージョン管理
- **参照ソース**: mise.jdx.dev、github.com/jdx/mise
- **発見事項**:
  - mise 2026.2.x が最新
  - `mise.toml` の `[tools]` セクションで Go バージョン固定: `go = "1.23.0"`（または `"latest"`）
  - `[tasks.build]` / `[tasks.test]` 等でタスク定義。`mise run <task>` で実行
  - タスク間依存: `depends = ["test", "lint"]`
  - `sources` / `outputs` でキャッシュ化も可能
- **影響**: Makefile は不要。`mise.toml` 一つでツールバージョンとタスクを一元管理する

### goreleaser によるリリース自動化

- **コンテキスト**: シングルバイナリのクロスプラットフォームビルドと GitHub Releases への公開
- **参照ソース**: goreleaser.com、github.com/goreleaser/goreleaser
- **発見事項**:
  - goreleaser v2.13.2（v2 API。設定ファイルに `version: 2` が必要）
  - `CGO_ENABLED=0` で純粋 Go のクロスコンパイル
  - 対応プラットフォーム: `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`
  - `ldflags` でバージョン・コミット・日時を埋め込み
  - GitHub Releases へのアーカイブ自動アップロード、チェックサム生成
- **影響**: 要件 1.5、10.2、10.3 を goreleaser + GitHub Actions で実現する

### golangci-lint

- **コンテキスト**: コード品質管理のリンター設定
- **参照ソース**: golangci-lint.run
- **発見事項**:
  - v2.10.1（2026年2月）。v2 では設定ファイルの `version: "3"` フィールドが必要
  - 推奨リンター（CLI プロジェクト向け）: `govet`, `staticcheck`, `errcheck`, `gosec`, `revive`, `goimports`, `unused`, `gocritic`
  - `.golangci.yml` で設定
- **影響**: 要件 2.2 を `mise run lint` で実現する

---

## アーキテクチャパターン評価

| オプション | 説明 | 強み | リスク・制限 | 備考 |
|----------|------|------|------------|------|
| レイヤードアーキテクチャ | CLI / コア / インフラを層で分離、インターフェースで依存逆転 | シンプル・Go CLI の標準的なパターン・テスト容易 | 大規模化時の拡張に限界 | **採用** |
| ヘキサゴナル（Ports & Adapters） | ポートとアダプターでコアドメインを完全分離 | テスト性最高・依存逆転が明確 | アダプター実装コストが高い | CLI ツールとしてはオーバーエンジニアリング |
| フラット構造 | パッケージ分離なし | 実装速度が最速 | 規模拡大時にメンテナンス困難 | 小規模プロジェクト向け |

**採用決定:** レイヤードアーキテクチャ（インターフェースによる依存逆転）— Go CLI ツールとして最もバランスが取れており、テスト容易性とシンプルさを両立する。

---

## 設計判断

### 判断: TLS スキップの実装方法（エミュレーター対応）

- **コンテキスト**: azcosmos が TLS バイパスをネイティブサポートしない（GitHub Issue #17885 オープン中）
- **検討した代替案**:
  1. システム CA バンドルにエミュレーター証明書をインポート — ユーザーへのセットアップ負担が大きい
  2. カスタム HTTP Transport（`InsecureSkipVerify: true`）を azcore 経由で注入 — 実装コスト中程度
  3. `--insecure` フラグを未実装にする — エミュレーター開発の UX を著しく損なう
- **選択アプローチ**: カスタム Transport 注入。`azcore` の pipeline / transport オプションに `http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}` を注入する
- **根拠**: 開発者体験として `--insecure` フラグは必須。警告メッセージを表示することでリスクを明示する
- **トレードオフ**: セキュリティリスクがあるため、本番環境での誤使用を防ぐ警告を必須とする
- **フォローアップ**: 実装時に `azcore/runtime.NewTransportPolicy` の具体的な注入方法を確認する

### 判断: 設定ファイルフォーマット

- **コンテキスト**: 複数コンテキストの接続設定を永続化する方式の選定
- **検討した代替案**:
  1. YAML（`~/.config/cosmos/config.yaml`）— kubectl の `~/.kube/config` と類似
  2. TOML — mise 自体が使用する形式だが、設定管理ライブラリのエコシステムが YAML より小さい
  3. JSON — コメント不可で人間可読性が低い
- **選択アプローチ**: YAML
- **根拠**: kubectl の慣例に倣い、開発者の学習コストを最小化する
- **トレードオフ**: JSON より人間可読性が高いが、TOML より YAML パーサーの選択肢が多い（gopkg.in/yaml.v3 を採用）

---

## リスクと軽減策

- **TLS スキップの azcore 注入方法** — azcosmos の azcore Transport API が不明確なため、実装フェーズで調査が必要。最悪の場合 `net/http.DefaultTransport` のグローバル書き換えで回避する
- **azcosmos の ListDatabases / ListContainers API** — Pager パターンの具体的なシグネチャを実装時に確認。ドキュメントに記載がない箇所がある
- **クロスパーティションクエリのパフォーマンス** — 大量データ環境での挙動はエミュレーターと本番で差異が生じる可能性あり。実装後に本番環境での検証を推奨

---

## 参考資料

- [azcosmos - pkg.go.dev](https://pkg.go.dev/github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos)
- [GitHub: azure-sdk-for-go/azcosmos](https://github.com/Azure/azure-sdk-for-go/tree/main/sdk/data/azcosmos)
- [TLS skip issue #17885](https://github.com/Azure/azure-sdk-for-go/issues/17885)
- [Azure Cosmos DB Quickstart - Go](https://learn.microsoft.com/azure/cosmos-db/nosql/quickstart-go)
- [cobra - cobra.dev](https://cobra.dev/)
- [mise tasks - mise.jdx.dev](https://mise.jdx.dev/tasks/)
- [goreleaser v2](https://goreleaser.com/)
- [golangci-lint v2](https://golangci-lint.run/)
- [golang-standards/project-layout](https://github.com/golang-standards/project-layout)
