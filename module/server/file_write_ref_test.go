package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sha256Sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func multipartBody(t *testing.T, name string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	buf := &bytes.Buffer{}
	mw := multipart.NewWriter(buf)
	fw, err := mw.CreateFormFile("file", name)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	return buf, mw.FormDataContentType()
}

// TestWriteRef 覆盖 /file/write?ref=1：响应头返回 sha256/ref，并自动建立只读授权。
func TestWriteRef(t *testing.T) {
	if err := os.MkdirAll(filepath.Join(_dataPath, "admin"), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	content := []byte("<svg>ref-write</svg>")
	sum := sha256Sum(content)

	token := "write-token-ref-1"
	if err := _fileHandler.AddToken("admin", "res/x.svg", token, "", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("AddToken: %v", err)
	}
	body, ctype := multipartBody(t, "x.svg", content)
	q := url.Values{}
	q.Set("ta", "res/x.svg")
	q.Set("tk", token)
	q.Set("ref", "1")
	req := httptest.NewRequest(http.MethodPost, "/file/write?"+q.Encode(), body)
	req.Header.Set("Content-Type", ctype)
	rec := httptest.NewRecorder()
	_fileHandler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("write status=%d body=%q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Bcs-Sha256"); got != sum {
		t.Fatalf("X-Bcs-Sha256=%q want=%q", got, sum)
	}
	if got, want := rec.Header().Get("X-Bcs-Ref"), "/ref/"+sum; got != want {
		t.Fatalf("X-Bcs-Ref=%q want=%q", got, want)
	}
	ft, err := _fileHandler.GetToken(sum)
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if ft._space != "admin" || ft._file != "res/x.svg" {
		t.Fatalf("token space/file=%q/%q", ft._space, ft._file)
	}

	// /ref/<sha256> 可直接读取，且内容一致。
	rec2 := httptest.NewRecorder()
	_fileHandler.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/ref/"+sum, nil))
	if rec2.Code != 200 {
		t.Fatalf("ref status=%d body=%q", rec2.Code, rec2.Body.String())
	}
	if !bytes.Equal(rec2.Body.Bytes(), content) {
		t.Fatalf("ref body mismatch: %q", rec2.Body.String())
	}

	// 不带 ref 参数：默认也会返回 X-Bcs-Ref 并建立授权。
	content2 := []byte("<svg>plain-write</svg>")
	token2 := "write-token-ref-2"
	if err := _fileHandler.AddToken("admin", "res/y.svg", token2, "", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("AddToken2: %v", err)
	}
	body2, ctype2 := multipartBody(t, "y.svg", content2)
	q2 := url.Values{}
	q2.Set("ta", "res/y.svg")
	q2.Set("tk", token2)
	req2 := httptest.NewRequest(http.MethodPost, "/file/write?"+q2.Encode(), body2)
	req2.Header.Set("Content-Type", ctype2)
	rec3 := httptest.NewRecorder()
	_fileHandler.ServeHTTP(rec3, req2)
	if rec3.Code != 200 {
		t.Fatalf("write2 status=%d body=%q", rec3.Code, rec3.Body.String())
	}
	sum2 := sha256Sum(content2)
	if got, want := rec3.Header().Get("X-Bcs-Ref"), "/ref/"+sum2; got != want {
		t.Fatalf("X-Bcs-Ref=%q want=%q", got, want)
	}
	if _, err := _fileHandler.GetToken(sum2); err != nil {
		t.Fatalf("token should be created by default: %v", err)
	}
}
