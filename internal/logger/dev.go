//go:build !production

package logger

func init() {
	Enabled = true
	MinLevel = LevelDebug
}
