# Description
File system implement go io.File with http, auth read/write for userspace

# CMD

Install binary
```
go get github.com/gwaysys/bcstorage
```

Run daemon
```
bcstorage daemon # listen with default value
```

Generate read_write token for space directory
```
bctorage grant public # example user+"/"+public
```

Generate a long time read token for space 'public'
```
bctorage grant --kind=a --exp=0 public # example user+"/"+public
```

Upload to bcstorage
```
bctorage upload --token=$write_token [local path] [remote path] # using the default --user --passwd
```

Download from bcstorage 
```
bctorage download --token=$write_token [local path] [remote path] # using the default --user --passwd
```

# Content-addressed read URL

Files with a valid read token can also be served by content hash:

```
GET /ref/<sha256>     # sha256 of the file content, 64 lowercase hex chars
```

- The hash is looked up in the token store (`_token.<sha256>`); create it with
  `POST /sys/file/token?path=<remote path>&grant=a&exp=0&token=<sha256>`.
- No record / expired record -> `401 unauth`; directories -> `404 Not found`.
- The response is served by `http.ServeFile`, so CORS/Range/Content-Type/Last-Modified behave as `/file/read`.
- A successful `/file/write` automatically computes the content sha256 and creates the
  read-only token, returning `X-Bcs-Sha256` and `X-Bcs-Ref: /ref/<sha256>` headers
  (`Access-Control-Expose-Headers` is set, so browser clients can read them).
  Partial writes (`pos>0`) skip this step.

# Go client SDK


Generate file token
```
package main

import (
    "fmt"

	"github.com/gwaysys/bcstorage/module/client"
)

func main() {
	ctx := cctx.Context
    authAdrr := "https://127.0.0.1:1330"
    user := "admin" // system username
    passwd := ""    // password for username
	authFile := remotePath
	ac := client.NewAuthClient(
        authAddr,
		cctx.String("user"),
		cctx.String("passwd"),
	)
	newToken, err := ac.NewFileToken(ctx, authFile, cctx.String("kind"), cctx.String("token"), cctx.Int("exp"))
	if err != nil {
		panic(err)
	}
	fmt.Printf("grant:%s, token:%s\n", cctx.String("kind"), newToken)
}
```
