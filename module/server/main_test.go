package server

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain 初始化一次 leveldb/数据目录，供本包所有用例共用。
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "bcstorage-test")
	if err != nil {
		panic(err)
	}
	if err := InitAll(filepath.Join(dir, "data"), filepath.Join(dir, "cfg")); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
