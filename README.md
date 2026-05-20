# stacktrace-parser

Go package for parsing stack traces from common platforms and generating stable error fingerprints.

The package is designed for error grouping: it extracts structured frames, identifies application frames, normalizes unstable values, and hashes the relevant fingerprint parts.

## Install

```sh
go get github.com/WesleiRamos/stacktrace-parser
```

## Supported Platforms

- JavaScript / Node.js / browser stack traces
- Python tracebacks
- JVM stack traces
- Go panics
- .NET exceptions
- Unknown fallback for unrecognized input

## Usage

```go
package main

import (
	"fmt"

	parser "github.com/WesleiRamos/stacktrace-parser"
)

func main() {
	stack := `TypeError: Cannot read properties of undefined
    at getUserName (/app/src/user.ts:42:10)
    at handler (/app/src/routes.ts:15:5)`

	result := parser.ParseAndFingerprint(parser.ErrorEvent{
		Stacktrace:  stack,
		AppIncludes: []string{"src/"},
	})

	fmt.Println(result.Platform)
	fmt.Println(result.CulpritLabel)
	fmt.Println(result.Fingerprint)
}
```

## ErrorEvent

```go
type ErrorEvent struct {
	Platform    Platform
	Type        string
	Message     string
	Stacktrace  string
	AppIncludes []string
	AppExcludes []string
}
```

`Platform` is optional. When it is empty, the package detects the platform from the stack trace.

Use `AppIncludes` and `AppExcludes` to tune which frames are considered application code. The culprit and fingerprint prefer application frames.

Examples:

- JavaScript: `[]string{"src/", "app/", "packages/api/"}`
- Python: `[]string{"/app/", "my_project/"}`
- JVM: `[]string{"com.mycompany.", "br.com.mycompany."}`
- Go: `[]string{"github.com/myorg/myrepo/"}`
- .NET: `[]string{"MyCompany.", "MyApp."}`

## Fingerprints

Fingerprints are SHA-256 hashes of normalized `FingerprintParts` joined with `|`.

The fingerprint currently includes:

- platform
- error type
- normalized message, only for message-significant error types
- up to the first 5 relevant frames

Relevant frames are the top `inApp` frames. If no `inApp` frame is found, the package falls back to the first stack frames.

For each selected frame, the fingerprint includes the normalized function and normalized file path when available.

## Platform Parsers

The root package is the recommended entry point for grouping errors. If you only need a platform-specific parser, import one of these packages directly:

- `github.com/WesleiRamos/stacktrace-parser/platforms/javascript`
- `github.com/WesleiRamos/stacktrace-parser/platforms/python`
- `github.com/WesleiRamos/stacktrace-parser/platforms/jvm`
- `github.com/WesleiRamos/stacktrace-parser/platforms/golang`
- `github.com/WesleiRamos/stacktrace-parser/platforms/dotnet`

Example:

```go
import "github.com/WesleiRamos/stacktrace-parser/platforms/golang"

parsed := golang.Parse(stack)
```

## Development

Run the full test suite:

```sh
go test ./...
```
