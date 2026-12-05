package server

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// TestHashAccess 覆盖 /ref/<sha256> 直链：授权可读、无授权/过期/目录/错误前缀均拒绝。
func TestHashAccess(t *testing.T) {
	root := t.TempDir()
	dataPath := filepath.Join(root, "data")
	cfgPath := filepath.Join(root, "cfg")
	if err := InitAll(dataPath, cfgPath); err != nil {
		t.Fatalf("InitAll: %v", err)
	}
	spaceDir := filepath.Join(dataPath, "admin")
	if err := os.MkdirAll(spaceDir, 0755); err != nil {
		t.Fatalf("mkdir space: %v", err)
	}
	content := []byte("hello hash")
	if err := os.WriteFile(filepath.Join(spaceDir, "hello.txt"), content, 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	fileToken := sha256Hex("file-1")
	if err := _fileHandler.AddToken("admin", "hello.txt", fileToken, FILE_TOKEN_GRANT_ALL, time.Time{}); err != nil {
		t.Fatalf("AddToken file: %v", err)
	}
	expiredToken := sha256Hex("expired")
	if err := _fileHandler.AddToken("admin", "hello.txt", expiredToken, "", time.Now().Add(-time.Minute)); err != nil {
		t.Fatalf("AddToken expired: %v", err)
	}
	dirToken := sha256Hex("dir")
	if err := _fileHandler.AddToken("admin", "", dirToken, FILE_TOKEN_GRANT_ALL, time.Time{}); err != nil {
		t.Fatalf("AddToken dir: %v", err)
	}

	cases := []struct {
		name   string
		path   string
		status int
		body   string
	}{
		{"authorized", "/ref/" + fileToken, 200, string(content)},
		{"authorized-upper", "/ref/" + stringsUpper(fileToken), 200, string(content)},
		{"unknown", "/ref/" + sha256Hex("nope"), 401, "unauth"},
		{"expired", "/ref/" + expiredToken, 401, "unauth"},
		{"dir", "/ref/" + dirToken, 404, "Not found"},
		{"bad-prefix", "/" + fileToken, 404, "Not found"},
		{"bad-format", "/ref/" + fileToken + "x", 404, "Not found"},
		{"non-hex", "/ref/" + repeatChar('z', 64), 404, "Not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			_fileHandler.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%q", rec.Code, tc.status, rec.Body.String())
			}
			if tc.body != "" && rec.Body.String() != tc.body {
				t.Fatalf("body=%q want=%q", rec.Body.String(), tc.body)
			}
			if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
				t.Fatalf("missing CORS header")
			}
		})
	}

	// OPTIONS 预检不进入 hash 分支。
	req := httptest.NewRequest(http.MethodOptions, "/ref/"+fileToken, nil)
	rec := httptest.NewRecorder()
	_fileHandler.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.String() != "OK" {
		t.Fatalf("options status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func stringsUpper(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'a' && b[i] <= 'z' {
			b[i] -= 'a' - 'A'
		}
	}
	return string(b)
}

func repeatChar(c byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}
