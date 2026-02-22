// Package version はビルド時に ldflags で埋め込まれるバージョン情報を提供する。
package version

import "fmt"

// ビルド時に goreleaser の ldflags で上書きされる変数群。
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

// String はバージョン情報を人間可読な文字列として返す。
func String() string {
	return fmt.Sprintf("%s (commit: %s, built: %s)", Version, Commit, BuildDate)
}
