# Product Overview

Azure Cosmos DB NoSQL API をターミナルから操作するシングルバイナリ CLI ツール。
データベース・コンテナ・ドキュメント・クエリの管理をコマンドラインで効率的に行えるようにする。

## Core Capabilities

- **リソース管理**: データベース・コンテナの CRUD 操作
- **ドキュメント操作**: アイテムの取得・作成・Upsert・削除
- **クエリ実行**: SQL クエリによるクロスパーティション検索
- **接続コンテキスト管理**: 複数の Cosmos DB 接続先をプロファイルで切り替え
- **マルチ認証対応**: アカウントキー・Azure AD (DefaultAzureCredential) の両方をサポート

## Target Use Cases

- 開発・デバッグ中に Cosmos DB のデータを手軽に確認・操作したい
- CI/CD パイプライン内でデータベースを操作したい
- Cosmos DB エミュレーター（TLS スキップ対応）を使った開発・テスト
- 複数の Cosmos DB アカウントを切り替えながら作業したい

## Value Proposition

Azure ポータルや SDK を使わずに CLI 一本で Cosmos DB の全操作が完結する。
複数の出力フォーマット（pretty/json/table/yaml）に対応し、シェルスクリプトとの統合も容易。

---
_Focus on patterns and purpose, not exhaustive feature lists_
