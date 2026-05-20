package stacktraceparser

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestDetectPlatform(t *testing.T) {
	tests := []struct {
		name  string
		stack string
		want  Platform
	}{
		{
			name: "JavaScript / Node",
			stack: `TypeError: Cannot read properties of undefined
    at getUser (/app/src/user.ts:10:5)
    at handler (/app/src/routes.ts:20:3)`,
			want: PlatformJavaScript,
		},
		{
			name: "Python",
			stack: `Traceback (most recent call last):
  File "/app/main.py", line 12, in handler
    run()
ValueError: invalid literal for int()`,
			want: PlatformPython,
		},
		{
			name: "JVM",
			stack: `java.lang.NullPointerException: Cannot invoke "User.getName()"
    at com.acme.UserService.getUser(UserService.java:42)
    at com.acme.Main.main(Main.java:10)`,
			want: PlatformJVM,
		},
		{
			name: "Go",
			stack: `panic: something bad

goroutine 1 [running]:
github.com/acme/app/service.GetUser()
    /app/service/user.go:42 +0x123`,
			want: PlatformGo,
		},
		{
			name: "Dotnet",
			stack: `System.NullReferenceException: Object reference not set to an instance of an object.
   at MyApp.UserService.GetUser() in /app/UserService.cs:line 42`,
			want: PlatformDotnet,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectPlatform(tt.stack); got != tt.want {
				t.Fatalf("DetectPlatform() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeMessage(t *testing.T) {
	msg := "User 981273 failed order 550e8400-e29b-41d4-a716-446655440000 at 2026-05-20T13:45:00Z from /app/tmp/file-123.json ptr 0xabc123"
	want := "User <num> failed order <uuid> at <datetime> from <path> ptr <hex>"

	if got := NormalizeMessage(msg); got != want {
		t.Fatalf("NormalizeMessage() = %q, want %q", got, want)
	}
}

func TestNormalizePath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{"deploy prefix", "/home/runner/work/api/releases/20260520/src/user.ts", "src/user.ts"},
		{"node_modules", "/app/node_modules/express/lib/router/layer.js", "node_modules/express/lib/router/layer.js"},
		{"/app", "/app/src/user.ts", "src/user.ts"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizePath(tt.path); got != tt.want {
				t.Fatalf("NormalizePath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseAndFingerprintJavaScript(t *testing.T) {
	stack := `TypeError: Cannot read properties of undefined
    at getUserName (/app/src/user.ts:42:10)
    at handler (/app/src/routes.ts:15:5)
    at Layer.handle [as handle_request] (/app/node_modules/express/lib/router/layer.js:95:5)`

	result := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  stack,
		AppIncludes: []string{"src/"},
	})

	if result.Platform != PlatformJavaScript || result.Type != "TypeError" || result.Message != "Cannot read properties of undefined" {
		t.Fatalf("unexpected parsed header: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "getUserName" || result.Culprit.File != "src/user.ts" || result.Culprit.Line != 42 {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
	if result.CulpritLabel != "getUserName src/user.ts:42" {
		t.Fatalf("culprit label = %q", result.CulpritLabel)
	}

	wantParts := []string{"javascript", "TypeError", "getUserName", "src/user.ts", "handler", "src/routes.ts"}
	if !reflect.DeepEqual(result.FingerprintParts, wantParts) {
		t.Fatalf("fingerprint parts = %#v, want %#v", result.FingerprintParts, wantParts)
	}
	assertFingerprint(t, result.Fingerprint)
}

func TestParseAndFingerprintTypeErrorIgnoresMessage(t *testing.T) {
	a := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  "TypeError: Cannot read properties of undefined\n    at getUserName (/app/src/user.ts:42:10)",
		AppIncludes: []string{"src/"},
	})
	b := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  "TypeError: Cannot read property \"email\" of null\n    at getUserName (/app/src/user.ts:42:10)",
		AppIncludes: []string{"src/"},
	})

	if a.Fingerprint != b.Fingerprint {
		t.Fatalf("fingerprints differ: %s != %s", a.Fingerprint, b.Fingerprint)
	}
}

func TestParseAndFingerprintChoosesInAppJavaScriptFrame(t *testing.T) {
	stack := `Error: boom
    at Router.handle (/app/node_modules/express/index.js:10:1)
    at createOrder (/app/src/orders.ts:99:2)`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"src/"}})
	if result.Culprit == nil || result.Culprit.Function != "createOrder" || result.Culprit.File != "src/orders.ts" {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
}

func TestParseAndFingerprintBrowserSyntaxError(t *testing.T) {
	stack := "SyntaxError: Unexpected token '<', \"\n\t\t<!DOCTYPE \"... is not valid JSON\n    at Router.initialize (http://cdn.librouter.com/router.esm.js:3110:55)\n    at async Promise.all (index 1)\n    at async Router.preInitialize (http://cdn.librouter.com/router.esm.js:3056:30)"

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"/build/"}})
	if result.Platform != PlatformJavaScript || result.Type != "SyntaxError" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if result.Message != "Unexpected token '<', \"\n\t\t<!DOCTYPE \"... is not valid JSON" {
		t.Fatalf("message = %q", result.Message)
	}
	if len(result.Frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "Router.initialize" || result.Culprit.File != "http://cdn.librouter.com/router.esm.js" || result.Culprit.Line != 3110 || result.Culprit.Column != 55 {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
}

func TestParseAndFingerprintPython(t *testing.T) {
	stack := `Traceback (most recent call last):
  File "/app/main.py", line 8, in handler
    get_user()
  File "/app/services/user.py", line 22, in get_user
    int("x")
ValueError: invalid literal for int() with base 10: 'x'`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"/app/", "services/"}})
	if result.Platform != PlatformPython || result.Type != "ValueError" || result.Message != "invalid literal for int() with base 10: 'x'" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "handler" || result.Culprit.File != "main.py" {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
	assertFingerprint(t, result.Fingerprint)
}

func TestParseAndFingerprintPythonIgnoresSitePackages(t *testing.T) {
	stack := `Traceback (most recent call last):
  File "/usr/local/lib/python3.11/site-packages/flask/app.py", line 10, in dispatch
    return handler()
  File "/app/src/api.py", line 77, in handler
    fail()
RuntimeError: bad request 123`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"/app/", "src/"}})
	if result.Culprit == nil || result.Culprit.Function != "handler" || result.Culprit.File != "src/api.py" {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
}

func TestParseAndFingerprintJVM(t *testing.T) {
	stack := `java.lang.NullPointerException: Cannot invoke "User.getName()"
    at com.acme.users.UserService.getUser(UserService.java:42)
    at com.acme.api.UserController.show(UserController.java:20)
    at org.springframework.web.servlet.DispatcherServlet.doDispatch(DispatcherServlet.java:100)`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"com.acme."}})
	if result.Platform != PlatformJVM || result.Type != "java.lang.NullPointerException" || result.Message != `Cannot invoke "User.getName()"` {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "com.acme.users.UserService.getUser" || result.Culprit.File != "UserService.java" || result.Culprit.Line != 42 {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}

	wantParts := []string{"jvm", "java.lang.NullPointerException", "com.acme.users.UserService.getUser", "UserService.java", "com.acme.api.UserController.show", "UserController.java"}
	if !reflect.DeepEqual(result.FingerprintParts, wantParts) {
		t.Fatalf("fingerprint parts = %#v, want %#v", result.FingerprintParts, wantParts)
	}
}

func TestParseAndFingerprintJVMCausedBy(t *testing.T) {
	stack := `java.lang.RuntimeException: wrapper
    at com.acme.Main.main(Main.java:10)
Caused by: com.acme.DomainException: order 123 failed
    at com.acme.OrderService.create(OrderService.java:55)`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"com.acme."}})
	if result.Platform != PlatformJVM || result.Type != "java.lang.RuntimeException" || len(result.Frames) != 2 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestParseAndFingerprintGo(t *testing.T) {
	stack := `panic: user 123 not found

goroutine 1 [running]:
github.com/acme/app/service.GetUser()
    /app/service/user.go:42 +0x123
github.com/acme/app/api.Handler()
    /app/api/handler.go:10 +0x456
net/http.HandlerFunc.ServeHTTP()
    /usr/local/go/src/net/http/server.go:2136 +0x29`

	result := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  stack,
		AppIncludes: []string{"github.com/acme/app/", "/app/"},
	})
	if result.Platform != PlatformGo || result.Type != "panic" || result.Message != "user 123 not found" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "github.com/acme/app/service.GetUser" || result.Culprit.File != "service/user.go" || result.Culprit.Line != 42 {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}

	wantParts := []string{"go", "panic", "user <num> not found", "github.com/acme/app/service.GetUser", "service/user.go", "github.com/acme/app/api.Handler", "api/handler.go"}
	if !reflect.DeepEqual(result.FingerprintParts, wantParts) {
		t.Fatalf("fingerprint parts = %#v, want %#v", result.FingerprintParts, wantParts)
	}
}

func TestParseAndFingerprintDotnet(t *testing.T) {
	stack := `System.NullReferenceException: Object reference not set to an instance of an object.
   at MyCompany.App.UserService.GetUser() in /app/UserService.cs:line 42
   at MyCompany.App.UserController.Show() in /app/UserController.cs:line 20
   at Microsoft.AspNetCore.Mvc.Infrastructure.ActionMethodExecutor.Execute()`

	result := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  stack,
		AppIncludes: []string{"MyCompany.App", "/app/"},
	})
	if result.Platform != PlatformDotnet || result.Type != "System.NullReferenceException" || result.Message != "Object reference not set to an instance of an object." {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "MyCompany.App.UserService.GetUser" || result.Culprit.File != "UserService.cs" || result.Culprit.Line != 42 {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
}

func TestParseAndFingerprintExaggeratedJavaScript(t *testing.T) {
	stack := `AggregateError: Batch failed for tenant 550e8400-e29b-41d4-a716-446655440000
Details:
  - status=500
  - url=/api/v1/orders/987
    at async Promise.all (index 3)
    at O.flushQueue (https://cdn.example.com/assets/app.min.js:1:92837)
    at C:\deploy\releases\20260520\src\worker.ts:88:9
    at Timeout._onTimeout (node:internal/timers:573:17)`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"src/", "assets/"}})
	if result.Platform != PlatformJavaScript || result.Type != "AggregateError" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if result.Message != "Batch failed for tenant 550e8400-e29b-41d4-a716-446655440000\nDetails:\n  - status=500\n  - url=/api/v1/orders/987" {
		t.Fatalf("message = %q", result.Message)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "O.flushQueue" || result.Culprit.File != "https://cdn.example.com/assets/app.min.js" {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
	if result.Frames[1].File != "src/worker.ts" {
		t.Fatalf("second frame file = %q", result.Frames[1].File)
	}
}

func TestParseAndFingerprintExaggeratedPython(t *testing.T) {
	stack := `Traceback (most recent call last):
  File "/usr/local/lib/python3.12/site-packages/sqlalchemy/engine/base.py", line 1, in execute
    raise TimeoutError("db 10.0.0.1")
TimeoutError: db 10.0.0.1

The above exception was the direct cause of the following exception:

Traceback (most recent call last):
  File "/app/src/jobs/sync.py", line 42, in run
    sync_orders()
  File "/app/src/jobs/sync.py", line 77, in sync_orders
    repository.save()
RuntimeError: failed to sync tenant 123`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"/app/", "src/"}})
	if result.Platform != PlatformPython || result.Type != "RuntimeError" || result.Message != "failed to sync tenant 123" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "run" || result.Culprit.File != "src/jobs/sync.py" {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
}

func TestParseAndFingerprintExaggeratedJVM(t *testing.T) {
	stack := `com.acme.ApplicationException: request 123 failed
    at com.acme.api.OrderController.create(OrderController.java:88)
    at java.base/jdk.internal.reflect.NativeMethodAccessorImpl.invoke0(Native Method)
Caused by: org.postgresql.util.PSQLException: ERROR: duplicate key
    at org.postgresql.core.v3.QueryExecutorImpl.receiveErrorResponse(QueryExecutorImpl.java:2713)
    at com.acme.orders.OrderRepository.insert(Unknown Source)
    ... 42 more`

	result := ParseAndFingerprint(ErrorEvent{Stacktrace: stack, AppIncludes: []string{"com.acme."}})
	if result.Platform != PlatformJVM || result.Type != "com.acme.ApplicationException" || result.Message != "request 123 failed" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 4 {
		t.Fatalf("frames = %d, want 4", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "com.acme.api.OrderController.create" {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
	if result.Frames[len(result.Frames)-1].File != "" {
		t.Fatalf("last frame file = %q, want empty", result.Frames[len(result.Frames)-1].File)
	}
	if result.Frames[1].Module != "java.base" {
		t.Fatalf("second frame module = %q", result.Frames[1].Module)
	}
}

func TestParseAndFingerprintExaggeratedGo(t *testing.T) {
	stack := `panic: runtime error: invalid memory address or nil pointer dereference

goroutine 82 [running]:
github.com/acme/payments/internal/service.(*Processor).Charge(0xc00010a000, {0x123, 0x456})
    /app/internal/service/processor.go:144 +0x25f
github.com/acme/payments/internal/http.(*Handler).Post(0xc000100100)
    /app/internal/http/handler.go:58 +0x91
runtime.goexit()
    /usr/local/go/src/runtime/asm_amd64.s:1695 +0x1

goroutine 1 [select]:
net/http.(*Server).Serve(0xc000140000)
    /usr/local/go/src/net/http/server.go:3330 +0x30c`

	result := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  stack,
		AppIncludes: []string{"github.com/acme/payments/", "/app/"},
	})
	if result.Platform != PlatformGo || result.Type != "panic" || result.Message != "runtime error: invalid memory address or nil pointer dereference" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "github.com/acme/payments/internal/service.(*Processor).Charge" || result.Culprit.File != "internal/service/processor.go" {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
}

func TestParseAndFingerprintExaggeratedDotnet(t *testing.T) {
	stack := `System.AggregateException: One or more errors occurred. (Tenant 123 failed)
 ---> MyCompany.App.DomainException: Tenant 123 failed
   at MyCompany.App.Billing.InvoiceService.GenerateAsync(Guid tenantId) in C:\agent\_work\1\s\src\Billing\InvoiceService.cs:line 231
   at MyCompany.App.Jobs.InvoiceJob.RunAsync() in C:\agent\_work\1\s\src\Jobs\InvoiceJob.cs:line 47
   --- End of inner exception stack trace ---
   at System.Threading.Tasks.Task.ThrowIfExceptional(Boolean includeTaskCanceledExceptions)
   at MyCompany.App.Program.Main(String[] args)`

	result := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  stack,
		AppIncludes: []string{"MyCompany.App", "src/"},
	})
	if result.Platform != PlatformDotnet || result.Type != "System.AggregateException" || result.Message != "One or more errors occurred. (Tenant 123 failed)" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Frames) != 4 {
		t.Fatalf("frames = %d, want 4", len(result.Frames))
	}
	if result.Culprit == nil || result.Culprit.Function != "MyCompany.App.Billing.InvoiceService.GenerateAsync" || result.Culprit.File != "C:/agent/_work/1/s/src/Billing/InvoiceService.cs" || result.Culprit.Line != 231 {
		t.Fatalf("unexpected culprit: %#v", result.Culprit)
	}
}

func TestFingerprintBehavior(t *testing.T) {
	a := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  "TypeError: Cannot read properties of undefined\n    at getUserName (/app/src/user.ts:42:10)",
		AppIncludes: []string{"src/"},
	})
	b := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  "TypeError: Cannot read properties of undefined\n    at getOrderName (/app/src/order.ts:42:10)",
		AppIncludes: []string{"src/"},
	})
	if a.Fingerprint == b.Fingerprint {
		t.Fatalf("fingerprints should differ: %s", a.Fingerprint)
	}

	validationA := ParseAndFingerprint(ErrorEvent{
		Platform:    PlatformJavaScript,
		Type:        "ValidationError",
		Message:     "Invalid user id 123",
		Stacktrace:  "ValidationError: Invalid user id 123\n    at validateUser (/app/src/validate.ts:1:1)",
		AppIncludes: []string{"src/"},
	})
	validationB := ParseAndFingerprint(ErrorEvent{
		Platform:    PlatformJavaScript,
		Type:        "ValidationError",
		Message:     "Invalid user id 999",
		Stacktrace:  "ValidationError: Invalid user id 999\n    at validateUser (/app/src/validate.ts:1:1)",
		AppIncludes: []string{"src/"},
	})
	if validationA.Fingerprint != validationB.Fingerprint {
		t.Fatalf("validation fingerprints differ: %s != %s", validationA.Fingerprint, validationB.Fingerprint)
	}
	if !slices.Contains(validationA.FingerprintParts, "Invalid user id <num>") {
		t.Fatalf("fingerprint parts missing normalized message: %#v", validationA.FingerprintParts)
	}

	unknown := ParseAndFingerprint(ErrorEvent{Stacktrace: "Something exploded badly"})
	if unknown.Platform != PlatformUnknown || unknown.Message != "Something exploded badly" || len(unknown.Frames) != 0 {
		t.Fatalf("unexpected unknown result: %#v", unknown)
	}
	assertFingerprint(t, unknown.Fingerprint)
}

func TestFingerprintUsesTopFiveInAppFrames(t *testing.T) {
	stack := `ValidationError: boom
    at first (/app/src/first.ts:1:1)
    at second (/app/src/second.ts:2:1)
    at third (/app/src/third.ts:3:1)
    at fourth (/app/src/fourth.ts:4:1)
    at fifth (/app/src/fifth.ts:5:1)
    at sixth (/app/src/sixth.ts:6:1)`

	result := ParseAndFingerprint(ErrorEvent{
		Stacktrace:  stack,
		AppIncludes: []string{"src/"},
	})

	wantParts := []string{
		"javascript",
		"ValidationError",
		"boom",
		"first",
		"src/first.ts",
		"second",
		"src/second.ts",
		"third",
		"src/third.ts",
		"fourth",
		"src/fourth.ts",
		"fifth",
		"src/fifth.ts",
	}
	if !reflect.DeepEqual(result.FingerprintParts, wantParts) {
		t.Fatalf("fingerprint parts = %#v, want %#v", result.FingerprintParts, wantParts)
	}
	if slices.Contains(result.FingerprintParts, "sixth") || slices.Contains(result.FingerprintParts, "src/sixth.ts") {
		t.Fatalf("fingerprint parts should not include sixth frame: %#v", result.FingerprintParts)
	}
	if result.Fingerprint != "27efb8e52558deacfe4287a2be5874957cedbdf4880ce97c715123394eb762ce" {
		t.Fatalf("fingerprint = %q", result.Fingerprint)
	}
	assertFingerprintMatchesParts(t, result)
}

func assertFingerprint(t *testing.T, fingerprint string) {
	t.Helper()
	if !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(fingerprint) {
		t.Fatalf("invalid fingerprint: %q", fingerprint)
	}
}

func assertFingerprintMatchesParts(t *testing.T, result ParsedError) {
	t.Helper()

	sum := sha256.Sum256([]byte(strings.Join(result.FingerprintParts, "|")))
	want := hex.EncodeToString(sum[:])
	if result.Fingerprint != want {
		t.Fatalf("fingerprint = %q, want %q from parts %#v", result.Fingerprint, want, result.FingerprintParts)
	}
}
