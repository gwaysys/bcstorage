package server

import (
	"encoding/json/v2"
	"path/filepath"
	"testing"
	"time"
)

// TestFileTokenPersist 覆盖令牌落库再读回后仍能解析出原文件路径。
// 回归：NewFileToken 曾经漏写 _file，进程重启后 AuthedPath 退化为空间根目录。
func TestFileTokenPersist(t *testing.T) {
	root := t.TempDir()
	oldDataPath := _dataPath
	_dataPath = filepath.Join(root, "data")
	defer func() { _dataPath = oldDataPath }()

	ft, err := NewFileToken("admin", "sub/hello.txt", FILE_TOKEN_GRANT_ALL, time.Time{})
	if err != nil {
		t.Fatalf("NewFileToken: %v", err)
	}
	raw, err := json.Marshal(ft)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	loaded := &FileToken{}
	if err := json.Unmarshal(raw, loaded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got, want := loaded.AuthedPath(), ft.AuthedPath(); got != want {
		t.Fatalf("AuthedPath=%q want=%q json=%s", got, want, raw)
	}
}
