package golang

import (
	"testing"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

func TestParseGo(t *testing.T) {
	stack := `panic: user 123 not found

goroutine 1 [running]:
github.com/acme/app/service.GetUser()
    /app/service/user.go:42 +0x123
github.com/acme/app/api.Handler()
    /app/api/handler.go:10 +0x456
net/http.HandlerFunc.ServeHTTP()
    /usr/local/go/src/net/http/server.go:2136 +0x29`

	result := Parse(stack)

	if result.Type != "panic" || result.Message != "user 123 not found" {
		t.Fatalf("unexpected header: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	first := result.Frames[0]
	if first.Platform != core.PlatformGo || first.Function != "github.com/acme/app/service.GetUser" || first.Module != "github.com/acme/app/service" || first.File != "service/user.go" || first.Line != 42 {
		t.Fatalf("unexpected first frame: %#v", first)
	}
}

func TestParseGoMethodWithArguments(t *testing.T) {
	stack := `panic: runtime error: invalid memory address or nil pointer dereference

goroutine 82 [running]:
github.com/acme/payments/internal/service.(*Processor).Charge(0xc00010a000, {0x123, 0x456})
    /app/internal/service/processor.go:144 +0x25f`

	result := Parse(stack)
	if len(result.Frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(result.Frames))
	}
	if result.Frames[0].Function != "github.com/acme/payments/internal/service.(*Processor).Charge" {
		t.Fatalf("function = %q", result.Frames[0].Function)
	}
}
