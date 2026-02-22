// Package client は Azure Cosmos DB クライアントの抽象レイヤーを提供する。
package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos"
)

// insecureWarning は TLS 検証無効化時に stderr に出力する警告メッセージ。
const insecureWarning = "[警告] TLS 検証が無効化されています。本番環境では使用しないでください。\n"

// CosmosClient は Cosmos DB NoSQL API 操作のインターフェース。
// azcosmos SDK を直接使わずにこのインターフェース経由で操作することで、
// テスト時のモック差し替えを可能にする。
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
	CreateItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error
	UpsertItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error
	DeleteItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error

	// クエリ (要件 8.x)
	Query(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error)
}

// DatabaseInfo はデータベースの要約情報を表す。
type DatabaseInfo struct {
	ID         string
	Throughput *int32
}

// ContainerInfo はコンテナの要約情報を表す。
type ContainerInfo struct {
	ID           string
	PartitionKey string
	Throughput   *int32
}

// ContainerProperties はコンテナ作成時のプロパティを表す。
type ContainerProperties struct {
	ID           string
	PartitionKey string // '/' で始まる必要がある
	Throughput   *int32
}

// ContainerDetails はコンテナの詳細情報を表す。
type ContainerDetails struct {
	ContainerProperties
	IndexingPolicy map[string]interface{}
}

// CosmosError は Cosmos DB 操作のエラーを表す。
// SDK エラーを HTTP ステータスコードと共にラップする。
type CosmosError struct {
	StatusCode int
	Message    string
}

// Error は error インターフェースを実装する。
func (e *CosmosError) Error() string {
	return e.Message
}

// keyClient は azcosmos SDK を使ったキー認証クライアント実装。
type keyClient struct {
	inner      *azcosmos.Client
	endpoint   string
	accountKey string       // HMAC-SHA256 署名用（キー認証のみ）
	httpClient *http.Client // REST API 直接呼び出し用
}

// NewKeyClient はアカウントキー認証で Cosmos DB クライアントを生成する。
// endpoint には "https://<account>.documents.azure.com:443/" 形式の URL を指定する。
// key には base64 エンコードされたアカウントキーを指定する。
func NewKeyClient(endpoint, key string) (CosmosClient, error) {
	if endpoint == "" {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    "エンドポイントが指定されていません",
		}
	}
	if key == "" {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    "アカウントキーが指定されていません",
		}
	}

	// エンドポイントの末尾スラッシュを正規化する
	if !strings.HasSuffix(endpoint, "/") {
		endpoint = endpoint + "/"
	}

	cred, err := azcosmos.NewKeyCredential(key)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("キー認証情報の作成に失敗しました: %v", err),
		}
	}

	c, err := azcosmos.NewClientWithKey(endpoint, cred, nil)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("Cosmos DB クライアントの作成に失敗しました (エンドポイント: %s): %v", endpoint, err),
		}
	}

	return &keyClient{inner: c, endpoint: endpoint, accountKey: key, httpClient: &http.Client{}}, nil
}

// convertError は azcosmos / azcore のエラーを CosmosError に変換する。
func (kc *keyClient) convertError(err error) error {
	if err == nil {
		return nil
	}

	var responseErr *azcore.ResponseError
	if errors.As(err, &responseErr) {
		return &CosmosError{
			StatusCode: responseErr.StatusCode,
			Message:    fmt.Sprintf("%s (エンドポイント: %s, ステータス: %d)", responseErr.Error(), kc.endpoint, responseErr.StatusCode),
		}
	}

	return &CosmosError{
		StatusCode: 0,
		Message:    fmt.Sprintf("%v (エンドポイント: %s)", err, kc.endpoint),
	}
}

// ListDatabases はアカウント内の全データベース一覧を返す。
func (kc *keyClient) ListDatabases(ctx context.Context) ([]DatabaseInfo, error) {
	pager := kc.inner.NewQueryDatabasesPager("SELECT * FROM c", nil)

	var result []DatabaseInfo
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, kc.convertError(err)
		}
		for _, db := range page.Databases {
			info := DatabaseInfo{ID: db.ID}
			result = append(result, info)
		}
	}
	return result, nil
}

// CreateDatabase は指定した名前のデータベースを作成する。
// throughput が nil の場合はスループット未設定で作成する。
func (kc *keyClient) CreateDatabase(ctx context.Context, id string, throughput *int32) error {
	props := azcosmos.DatabaseProperties{ID: id}
	var opts *azcosmos.CreateDatabaseOptions
	if throughput != nil {
		tp := azcosmos.NewManualThroughputProperties(*throughput)
		opts = &azcosmos.CreateDatabaseOptions{ThroughputProperties: &tp}
	}

	_, err := kc.inner.CreateDatabase(ctx, props, opts)
	return kc.convertError(err)
}

// DeleteDatabase は指定したデータベースを削除する。
func (kc *keyClient) DeleteDatabase(ctx context.Context, id string) error {
	db, err := kc.inner.NewDatabase(id)
	if err != nil {
		return kc.convertError(err)
	}
	_, err = db.Delete(ctx, nil)
	return kc.convertError(err)
}

// cosmosAuthHeader は Cosmos DB REST API 用の Authorization ヘッダー値を生成する。
// 参考: https://learn.microsoft.com/azure/cosmos-db/nosql/security/resource-tokens
func cosmosAuthHeader(method, resourceType, resourceLink, date, masterKey string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(masterKey)
	if err != nil {
		return "", err
	}
	payload := strings.ToLower(method) + "\n" +
		strings.ToLower(resourceType) + "\n" +
		resourceLink + "\n" +
		strings.ToLower(date) + "\n" +
		"" + "\n"
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return url.QueryEscape("type=master&ver=1.0&sig=" + sig), nil
}

// ListContainers は指定したデータベース内のコンテナ一覧を返す。
// キー認証の場合は REST GET /dbs/{db}/colls を使用する（ローカルエミュレーター互換性のため）。
func (kc *keyClient) ListContainers(ctx context.Context, databaseID string) ([]ContainerInfo, error) {
	if kc.accountKey != "" {
		return kc.listContainersByGet(ctx, databaseID)
	}

	// AAD 認証のフォールバック（既存実装）
	db, err := kc.inner.NewDatabase(databaseID)
	if err != nil {
		return nil, kc.convertError(err)
	}

	pager := db.NewQueryContainersPager("SELECT * FROM c", nil)

	var result []ContainerInfo
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, kc.convertError(err)
		}
		for _, c := range page.Containers {
			info := ContainerInfo{ID: c.ID}
			if len(c.PartitionKeyDefinition.Paths) > 0 {
				info.PartitionKey = c.PartitionKeyDefinition.Paths[0]
			}
			result = append(result, info)
		}
	}
	return result, nil
}

// listContainersByGet は REST GET /dbs/{db}/colls でコンテナ一覧を取得する。
// ローカルエミュレーターが NewQueryContainersPager の POST クエリをサポートしないため使用する。
func (kc *keyClient) listContainersByGet(ctx context.Context, databaseID string) ([]ContainerInfo, error) {
	date := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
	resourceType := "colls"
	resourceLink := "dbs/" + databaseID

	auth, err := cosmosAuthHeader("GET", resourceType, resourceLink, date, kc.accountKey)
	if err != nil {
		return nil, &CosmosError{StatusCode: 0, Message: fmt.Sprintf("認証ヘッダーの生成に失敗しました: %v", err)}
	}

	reqURL := kc.endpoint + "dbs/" + databaseID + "/colls"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, &CosmosError{StatusCode: 0, Message: fmt.Sprintf("リクエスト作成に失敗しました: %v", err)}
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("x-ms-date", date)
	req.Header.Set("x-ms-version", "2018-12-31")

	resp, err := kc.httpClient.Do(req) //nolint:gosec // CLIツールとして明示的なエンドポイントへのリクエスト
	if err != nil {
		return nil, &CosmosError{StatusCode: 0, Message: fmt.Sprintf("リクエスト送信に失敗しました: %v", err)}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &CosmosError{StatusCode: resp.StatusCode, Message: string(body)}
	}

	var result struct {
		DocumentCollections []struct {
			ID           string `json:"id"`
			PartitionKey struct {
				Paths []string `json:"paths"`
			} `json:"partitionKey"`
		} `json:"DocumentCollections"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, &CosmosError{StatusCode: 0, Message: fmt.Sprintf("レスポンスの解析に失敗しました: %v", err)}
	}

	var containers []ContainerInfo
	for _, c := range result.DocumentCollections {
		info := ContainerInfo{ID: c.ID}
		if len(c.PartitionKey.Paths) > 0 {
			info.PartitionKey = c.PartitionKey.Paths[0]
		}
		containers = append(containers, info)
	}
	return containers, nil
}

// CreateContainer は指定したパーティションキーでコンテナを作成する。
// ContainerProperties.PartitionKey は '/' で始まる必要がある。
func (kc *keyClient) CreateContainer(ctx context.Context, databaseID string, props ContainerProperties) error {
	if !strings.HasPrefix(props.PartitionKey, "/") {
		return &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("パーティションキーパスは '/' で始まる必要があります: %q", props.PartitionKey),
		}
	}

	db, err := kc.inner.NewDatabase(databaseID)
	if err != nil {
		return kc.convertError(err)
	}

	containerProps := azcosmos.ContainerProperties{
		ID: props.ID,
		PartitionKeyDefinition: azcosmos.PartitionKeyDefinition{
			Paths: []string{props.PartitionKey},
		},
	}

	var opts *azcosmos.CreateContainerOptions
	if props.Throughput != nil {
		tp := azcosmos.NewManualThroughputProperties(*props.Throughput)
		opts = &azcosmos.CreateContainerOptions{ThroughputProperties: &tp}
	}

	_, err = db.CreateContainer(ctx, containerProps, opts)
	return kc.convertError(err)
}

// DescribeContainer はコンテナの詳細情報を返す。
func (kc *keyClient) DescribeContainer(ctx context.Context, databaseID, containerID string) (*ContainerDetails, error) {
	container, err := kc.inner.NewContainer(databaseID, containerID)
	if err != nil {
		return nil, kc.convertError(err)
	}

	resp, err := container.Read(ctx, nil)
	if err != nil {
		return nil, kc.convertError(err)
	}

	props := resp.ContainerProperties
	details := &ContainerDetails{
		ContainerProperties: ContainerProperties{
			ID: props.ID,
		},
	}
	if len(props.PartitionKeyDefinition.Paths) > 0 {
		details.PartitionKey = props.PartitionKeyDefinition.Paths[0]
	}

	// インデックスポリシーを map に変換
	if props.IndexingPolicy != nil {
		b, marshalErr := json.Marshal(props.IndexingPolicy)
		if marshalErr == nil {
			var indexMap map[string]interface{}
			if unmarshalErr := json.Unmarshal(b, &indexMap); unmarshalErr == nil {
				details.IndexingPolicy = indexMap
			}
		}
	}

	return details, nil
}

// DeleteContainer は指定したコンテナを削除する。
func (kc *keyClient) DeleteContainer(ctx context.Context, databaseID, containerID string) error {
	container, err := kc.inner.NewContainer(databaseID, containerID)
	if err != nil {
		return kc.convertError(err)
	}
	_, err = container.Delete(ctx, nil)
	return kc.convertError(err)
}

// GetItem は指定したドキュメントを JSON として返す。
func (kc *keyClient) GetItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) (json.RawMessage, error) {
	container, err := kc.inner.NewContainer(databaseID, containerID)
	if err != nil {
		return nil, kc.convertError(err)
	}

	pk := azcosmos.NewPartitionKeyString(partitionKey)
	resp, err := container.ReadItem(ctx, pk, itemID, nil)
	if err != nil {
		return nil, kc.convertError(err)
	}

	return json.RawMessage(resp.Value), nil
}

// CreateItem は JSON ドキュメントをコンテナに作成する。
// partitionKeyValue が指定されている場合はその値をパーティションキーとして使用する。
// 空の場合はドキュメント内の "id" フィールドから抽出する。
func (kc *keyClient) CreateItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error {
	container, err := kc.inner.NewContainer(databaseID, containerID)
	if err != nil {
		return kc.convertError(err)
	}

	pk, pkErr := extractPartitionKey(item, partitionKeyValue)
	if pkErr != nil {
		return pkErr
	}

	_, err = container.CreateItem(ctx, pk, item, nil)
	return kc.convertError(err)
}

// UpsertItem は JSON ドキュメントを upsert する（存在すれば更新、なければ作成）。
// partitionKeyValue が指定されている場合はその値をパーティションキーとして使用する。
// 空の場合はドキュメント内の "id" フィールドから抽出する。
func (kc *keyClient) UpsertItem(ctx context.Context, databaseID, containerID string, item json.RawMessage, partitionKeyValue string) error {
	container, err := kc.inner.NewContainer(databaseID, containerID)
	if err != nil {
		return kc.convertError(err)
	}

	pk, pkErr := extractPartitionKey(item, partitionKeyValue)
	if pkErr != nil {
		return pkErr
	}

	_, err = container.UpsertItem(ctx, pk, item, nil)
	return kc.convertError(err)
}

// DeleteItem は指定したドキュメントを削除する。
func (kc *keyClient) DeleteItem(ctx context.Context, databaseID, containerID, itemID, partitionKey string) error {
	container, err := kc.inner.NewContainer(databaseID, containerID)
	if err != nil {
		return kc.convertError(err)
	}

	pk := azcosmos.NewPartitionKeyString(partitionKey)
	_, err = container.DeleteItem(ctx, pk, itemID, nil)
	return kc.convertError(err)
}

// Query はクロスパーティションクエリを実行し、全結果を返す。
func (kc *keyClient) Query(ctx context.Context, databaseID, containerID, query string) ([]json.RawMessage, error) {
	container, err := kc.inner.NewContainer(databaseID, containerID)
	if err != nil {
		return nil, kc.convertError(err)
	}

	// クロスパーティションクエリを有効化するため NullPartitionKey を使用
	pager := container.NewQueryItemsPager(query, azcosmos.NullPartitionKey, nil)

	var result []json.RawMessage
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, kc.convertError(err)
		}
		for _, item := range page.Items {
			result = append(result, json.RawMessage(item))
		}
	}
	return result, nil
}

// NewAADClient は DefaultAzureCredential を使ったパスワードレス認証で Cosmos DB クライアントを生成する。
// endpoint には "https://<account>.documents.azure.com:443/" 形式の URL を指定する。
// 認証情報の解決は実際のリクエスト時に行われる（環境変数・Managed Identity・Azure CLI 等のチェーン順）。
func NewAADClient(endpoint string) (CosmosClient, error) {
	if endpoint == "" {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    "エンドポイントが指定されていません",
		}
	}

	// エンドポイントの末尾スラッシュを正規化する
	if !strings.HasSuffix(endpoint, "/") {
		endpoint = endpoint + "/"
	}

	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("Azure AD 認証情報の取得に失敗しました: %v", err),
		}
	}

	c, err := azcosmos.NewClient(endpoint, cred, nil)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("Cosmos DB クライアントの作成に失敗しました (エンドポイント: %s): %v", endpoint, err),
		}
	}

	return &keyClient{inner: c, endpoint: endpoint, accountKey: "", httpClient: &http.Client{}}, nil
}

// NewClient は endpoint と key から適切な認証方式の CosmosClient を生成するファクトリ関数。
// key が空でない場合はキー認証（NewKeyClient）を使用し、
// key が空の場合は DefaultAzureCredential による AAD 認証（NewAADClient）を使用する。
func NewClient(endpoint, key string) (CosmosClient, error) {
	if key != "" {
		return NewKeyClient(endpoint, key)
	}
	return NewAADClient(endpoint)
}

// newInsecureTransport は InsecureSkipVerify: true を設定した *http.Transport を返す。
func newInsecureTransport() *http.Transport {
	return &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
	}
}

// newInsecureClientOptions は InsecureSkipVerify: true を設定した azcosmos.ClientOptions を返す。
// w に警告メッセージを出力する。
func newInsecureClientOptions(w io.Writer) *azcosmos.ClientOptions {
	_, _ = fmt.Fprint(w, insecureWarning)
	transport := newInsecureTransport()
	return &azcosmos.ClientOptions{
		ClientOptions: azcore.ClientOptions{
			Transport: &http.Client{Transport: transport},
		},
	}
}

// NewInsecureKeyClient は TLS 検証をスキップしたキー認証クライアントを生成する。
// w には警告メッセージの出力先（通常は os.Stderr）を指定する。
func NewInsecureKeyClient(endpoint, key string, w io.Writer) (CosmosClient, error) {
	if endpoint == "" {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    "エンドポイントが指定されていません",
		}
	}
	if key == "" {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    "アカウントキーが指定されていません",
		}
	}

	// エンドポイントの末尾スラッシュを正規化する
	if !strings.HasSuffix(endpoint, "/") {
		endpoint = endpoint + "/"
	}

	cred, err := azcosmos.NewKeyCredential(key)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("キー認証情報の作成に失敗しました: %v", err),
		}
	}

	opts := newInsecureClientOptions(w)
	c, err := azcosmos.NewClientWithKey(endpoint, cred, opts)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("Cosmos DB クライアントの作成に失敗しました (エンドポイント: %s): %v", endpoint, err),
		}
	}

	return &keyClient{
		inner:      c,
		endpoint:   endpoint,
		accountKey: key,
		httpClient: &http.Client{Transport: newInsecureTransport()},
	}, nil
}

// NewInsecureAADClient は TLS 検証をスキップした AAD 認証クライアントを生成する。
// w には警告メッセージの出力先（通常は os.Stderr）を指定する。
func NewInsecureAADClient(endpoint string, w io.Writer) (CosmosClient, error) {
	if endpoint == "" {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    "エンドポイントが指定されていません",
		}
	}

	// エンドポイントの末尾スラッシュを正規化する
	if !strings.HasSuffix(endpoint, "/") {
		endpoint = endpoint + "/"
	}

	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("Azure AD 認証情報の取得に失敗しました: %v", err),
		}
	}

	opts := newInsecureClientOptions(w)
	c, err := azcosmos.NewClient(endpoint, cred, opts)
	if err != nil {
		return nil, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("Cosmos DB クライアントの作成に失敗しました (エンドポイント: %s): %v", endpoint, err),
		}
	}

	return &keyClient{
		inner:      c,
		endpoint:   endpoint,
		accountKey: "",
		httpClient: &http.Client{Transport: newInsecureTransport()},
	}, nil
}

// NewInsecureClient は TLS 検証をスキップした CosmosClient を生成するファクトリ関数。
// key が空でない場合はキー認証（NewInsecureKeyClient）を使用し、
// key が空の場合は DefaultAzureCredential による AAD 認証（NewInsecureAADClient）を使用する。
func NewInsecureClient(endpoint, key string, w io.Writer) (CosmosClient, error) {
	if key != "" {
		return NewInsecureKeyClient(endpoint, key, w)
	}
	return NewInsecureAADClient(endpoint, w)
}

// extractPartitionKey はパーティションキーを解決する。
// partitionKeyValue が空でない場合はその値を使用する。
// 空の場合はドキュメント JSON の "id" フィールドから抽出する（後方互換）。
func extractPartitionKey(item json.RawMessage, partitionKeyValue string) (azcosmos.PartitionKey, error) {
	if partitionKeyValue != "" {
		return azcosmos.NewPartitionKeyString(partitionKeyValue), nil
	}

	var doc map[string]interface{}
	if err := json.Unmarshal(item, &doc); err != nil {
		return azcosmos.PartitionKey{}, &CosmosError{
			StatusCode: 0,
			Message:    fmt.Sprintf("ドキュメントの解析に失敗しました: %v", err),
		}
	}

	// "id" フィールドをパーティションキーとして使用（後方互換）
	if id, ok := doc["id"]; ok {
		if idStr, ok := id.(string); ok {
			return azcosmos.NewPartitionKeyString(idStr), nil
		}
	}

	// id が見つからない場合は NullPartitionKey を使用
	return azcosmos.NullPartitionKey, nil
}
