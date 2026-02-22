package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ConfigStore は設定ファイルの読み書きとコンテキスト管理のインターフェース
//
//nolint:revive
type ConfigStore interface {
	GetActiveContext() (*Context, error)
	GetContext(name string) (*Context, error)
	SetContext(name string, ctx Context) error
	UseContext(name string) error
	ListContexts() ([]Context, error)
}

// Context は Cosmos DB 接続プロファイルを表す
type Context struct {
	Name     string `yaml:"name"`
	Endpoint string `yaml:"endpoint"`
	Key      string `yaml:"key,omitempty"`
	AuthType string `yaml:"auth-type"` // "key" | "aad"
}

// Config は設定ファイルのルート構造体
type Config struct {
	CurrentContext string    `yaml:"current-context"`
	Contexts       []Context `yaml:"contexts"`
}

// FileStore は設定ファイルを使った ConfigStore 実装
type FileStore struct {
	path string
	cfg  Config
}

// NewFileStore は指定されたパスに対する FileStore を生成する。
// ファイルが存在しない場合は空の設定で起動し、ディレクトリを自動作成する。
func NewFileStore(path string) (*FileStore, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("設定ディレクトリの作成に失敗しました (%s): %w", dir, err)
	}

	store := &FileStore{path: path}

	data, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		if os.IsNotExist(err) {
			// ファイルが存在しない場合は空の設定で起動する
			return store, nil
		}
		return nil, fmt.Errorf("設定ファイルの読み込みに失敗しました (%s): %w", path, err)
	}

	if err := yaml.Unmarshal(data, &store.cfg); err != nil {
		return nil, fmt.Errorf("設定ファイルの解析に失敗しました (%s): %w", path, err)
	}

	return store, nil
}

// GetActiveContext はアクティブなコンテキストを返す
func (s *FileStore) GetActiveContext() (*Context, error) {
	if s.cfg.CurrentContext == "" {
		return nil, fmt.Errorf("アクティブなコンテキストが設定されていません。`cosmos config use-context <name>` で設定してください")
	}
	return s.GetContext(s.cfg.CurrentContext)
}

// GetContext は指定した名前のコンテキストを返す
func (s *FileStore) GetContext(name string) (*Context, error) {
	for i := range s.cfg.Contexts {
		if s.cfg.Contexts[i].Name == name {
			ctx := s.cfg.Contexts[i]
			return &ctx, nil
		}
	}
	return nil, fmt.Errorf("コンテキストが見つかりません: %q", name)
}

// SetContext はコンテキストを設定ファイルに保存する。既存の場合は上書きする。
func (s *FileStore) SetContext(name string, ctx Context) error {
	ctx.Name = name
	for i := range s.cfg.Contexts {
		if s.cfg.Contexts[i].Name == name {
			s.cfg.Contexts[i] = ctx
			return s.save()
		}
	}
	s.cfg.Contexts = append(s.cfg.Contexts, ctx)
	return s.save()
}

// UseContext はアクティブコンテキストを切り替える
func (s *FileStore) UseContext(name string) error {
	if _, err := s.GetContext(name); err != nil {
		return err
	}
	s.cfg.CurrentContext = name
	return s.save()
}

// ListContexts は登録済みのコンテキスト一覧を返す
func (s *FileStore) ListContexts() ([]Context, error) {
	result := make([]Context, len(s.cfg.Contexts))
	copy(result, s.cfg.Contexts)
	return result, nil
}

// save は設定を tempfile + rename パターンでディスクに書き込む
func (s *FileStore) save() error {
	data, err := yaml.Marshal(&s.cfg)
	if err != nil {
		return fmt.Errorf("設定のシリアライズに失敗しました: %w", err)
	}

	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".cosmos-config-*.tmp")
	if err != nil {
		return fmt.Errorf("一時ファイルの作成に失敗しました: %w", err)
	}
	tmpName := tmp.Name()

	// エラー時は一時ファイルを削除する
	defer func() {
		if _, statErr := os.Stat(tmpName); statErr == nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("設定ファイルへの書き込みに失敗しました: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("一時ファイルのクローズに失敗しました: %w", err)
	}

	// パーミッションを 0600 に設定（機密情報の保護）
	if err := os.Chmod(tmpName, 0o600); err != nil { //nolint:gosec
		return fmt.Errorf("ファイルパーミッションの設定に失敗しました: %w", err)
	}

	// アトミックなリネームで書き込み完了
	if err := os.Rename(tmpName, s.path); err != nil { //nolint:gosec
		return fmt.Errorf("設定ファイルの保存に失敗しました: %w", err)
	}

	return nil
}
