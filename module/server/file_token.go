package server

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"github.com/gwaylib/errors"
)

const (
	FILE_TOKEN_GRANT_ALL = "a"
)

type FileToken struct {
	_space    string // origin user space
	_file     string // origin file
	grant     string
	expiredAt time.Time

	absSpace string
	absFile  string
}

func NewFileToken(userSpace, filePath, grant string, exp time.Time) (*FileToken, error) {
	absSpacePath, err := filepath.Abs(filepath.Join(_dataPath, userSpace))
	if err != nil {
		return nil, errors.As(err)
	}
	absFilePath, err := filepath.Abs(filepath.Join(_dataPath, userSpace, filePath))
	if err != nil {
		return nil, errors.As(err)
	}
	if !strings.HasPrefix(absFilePath, absSpacePath) {
		return nil, errors.New("file is out of space")
	}
	return &FileToken{
		_space:    userSpace,
		_file:     filePath,
		absSpace:  absSpacePath,
		absFile:   absFilePath,
		grant:     grant,
		expiredAt: exp,
	}, nil
}

func (f *FileToken) ReadOnly() bool {
	switch f.grant {
	case FILE_TOKEN_GRANT_ALL:
		return true
	}
	return false
}

// return the authed abs path or empty for error
func (f *FileToken) AuthedPath() string {
	return f.absFile
}

// return the abs path of the file
func (f *FileToken) InAuthPath(file string) (string, bool) {
	absPath, err := filepath.Abs(filepath.Join(f.absSpace, file))
	if err != nil {
		return "", false
	}

	if !strings.HasPrefix(absPath, f.AuthedPath()) {
		return "", false
	}
	return absPath, true
}

// tokenJSON 是 FileToken 的落库表示；字段名保持与旧版本一致。
type tokenJSON struct {
	Space string `json:"_space,omitempty"`
	File  string `json:"_file,omitempty"`
	Grant string `json:"grant,omitempty"`
	Exp   int64  `json:"exp,omitempty"`
}

func (f *FileToken) UnmarshalJSON(input []byte) error {
	var v tokenJSON
	if err := json.Unmarshal(input, &v); err != nil {
		return errors.As(err)
	}
	var expire time.Time
	if v.Exp != 0 {
		expire = time.Unix(v.Exp, 0)
	}
	// fix abs when abs path changed
	nf, err := NewFileToken(v.Space, v.File, v.Grant, expire)
	if err != nil {
		return errors.As(err)
	}
	*f = *nf
	return nil
}

// json serial
func (f *FileToken) MarshalJSON() ([]byte, error) {
	v := tokenJSON{Space: f._space, File: f._file, Grant: f.grant}
	if !f.expiredAt.IsZero() {
		v.Exp = f.expiredAt.Unix()
	}
	return json.Marshal(v)
}
