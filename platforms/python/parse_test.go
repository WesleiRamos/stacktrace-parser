package python

import (
	"testing"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

func TestParsePython(t *testing.T) {
	stack := `Traceback (most recent call last):
  File "/app/main.py", line 8, in handler
    get_user()
  File "/app/services/user.py", line 22, in get_user
    int("x")
ValueError: invalid literal for int() with base 10: 'x'`

	result := Parse(stack)

	if result.Type != "ValueError" || result.Message != "invalid literal for int() with base 10: 'x'" {
		t.Fatalf("unexpected header: %#v", result)
	}
	if len(result.Frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(result.Frames))
	}
	first := result.Frames[0]
	if first.Platform != core.PlatformPython || first.Function != "handler" || first.File != "main.py" || first.Line != 8 {
		t.Fatalf("unexpected first frame: %#v", first)
	}
}

func TestParsePythonChainedExceptionUsesLastError(t *testing.T) {
	stack := `Traceback (most recent call last):
  File "/usr/local/lib/python3.12/site-packages/sqlalchemy/engine/base.py", line 1, in execute
    raise TimeoutError("db 10.0.0.1")
TimeoutError: db 10.0.0.1

The above exception was the direct cause of the following exception:

Traceback (most recent call last):
  File "/app/src/jobs/sync.py", line 42, in run
    sync_orders()
RuntimeError: failed to sync tenant 123`

	result := Parse(stack)
	if result.Type != "RuntimeError" || result.Message != "failed to sync tenant 123" {
		t.Fatalf("unexpected header: %#v", result)
	}
	if len(result.Frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(result.Frames))
	}
}
