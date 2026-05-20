package jvm

import (
	"testing"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

func TestParseJVM(t *testing.T) {
	stack := `java.lang.NullPointerException: Cannot invoke "User.getName()"
    at com.acme.users.UserService.getUser(UserService.java:42)
    at com.acme.api.UserController.show(UserController.java:20)
    at org.springframework.web.servlet.DispatcherServlet.doDispatch(DispatcherServlet.java:100)`

	result := Parse(stack)

	if result.Type != "java.lang.NullPointerException" || result.Message != `Cannot invoke "User.getName()"` {
		t.Fatalf("unexpected header: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	first := result.Frames[0]
	if first.Platform != core.PlatformJVM || first.Function != "com.acme.users.UserService.getUser" || first.Module != "com.acme.users" || first.File != "UserService.java" || first.Line != 42 {
		t.Fatalf("unexpected first frame: %#v", first)
	}
}

func TestParseJVMRuntimeModuleAndUnknownSource(t *testing.T) {
	stack := `com.acme.ApplicationException: request failed
    at java.base/jdk.internal.reflect.NativeMethodAccessorImpl.invoke0(Native Method)
    at com.acme.orders.OrderRepository.insert(Unknown Source)`

	result := Parse(stack)
	if len(result.Frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(result.Frames))
	}
	if result.Frames[0].Module != "java.base" {
		t.Fatalf("runtime module = %q", result.Frames[0].Module)
	}
	if result.Frames[1].File != "" {
		t.Fatalf("unknown source file = %q, want empty", result.Frames[1].File)
	}
}
