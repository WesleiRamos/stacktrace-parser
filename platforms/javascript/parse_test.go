package javascript

import (
	"testing"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

func TestParseJavaScript(t *testing.T) {
	stack := `TypeError: Cannot read properties of undefined
    at getUserName (/app/src/user.ts:42:10)
    at handler (/app/src/routes.ts:15:5)
    at Layer.handle [as handle_request] (/app/node_modules/express/lib/router/layer.js:95:5)`

	result := Parse(stack)

	if result.Type != "TypeError" || result.Message != "Cannot read properties of undefined" {
		t.Fatalf("unexpected header: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	first := result.Frames[0]
	if first.Platform != core.PlatformJavaScript || first.Function != "getUserName" || first.File != "src/user.ts" || first.Line != 42 || first.Column != 10 {
		t.Fatalf("unexpected first frame: %#v", first)
	}
	if result.Frames[2].Function != "Layer.handle" || result.Frames[2].File != "node_modules/express/lib/router/layer.js" {
		t.Fatalf("unexpected third frame: %#v", result.Frames[2])
	}
}

func TestParseJavaScriptFrameWithoutFunction(t *testing.T) {
	stack := `AggregateError: Batch failed
    at C:\deploy\releases\20260520\src\worker.ts:88:9`

	result := Parse(stack)
	if len(result.Frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(result.Frames))
	}
	if result.Frames[0].Function != "" || result.Frames[0].File != "src/worker.ts" || result.Frames[0].Line != 88 || result.Frames[0].Column != 9 {
		t.Fatalf("unexpected frame: %#v", result.Frames[0])
	}
}
