package core

import "testing"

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
		{"windows", `C:\agent\_work\1\s\src\Billing\InvoiceService.cs`, "C:/agent/_work/1/s/src/Billing/InvoiceService.cs"},
		{"query string", "webpack://src/app.ts?abc=123", "src/app.ts"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizePath(tt.path); got != tt.want {
				t.Fatalf("NormalizePath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeFunction(t *testing.T) {
	tests := []struct {
		fn   string
		want string
	}{
		{"Layer.handle [as handle_request]", "Layer.handle"},
		{"async   Promise.all", "async Promise.all"},
		{"<anonymous>", "anonymous"},
	}

	for _, tt := range tests {
		if got := NormalizeFunction(tt.fn); got != tt.want {
			t.Fatalf("NormalizeFunction(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}
}

func TestNormalizeType(t *testing.T) {
	tests := []struct {
		errType string
		want    string
	}{
		{"UnhandledPromiseRejection: TypeError", "TypeError"},
		{"Error: boom", "Errorboom"},
		{"ValidationError", "ValidationError"},
	}

	for _, tt := range tests {
		if got := NormalizeType(tt.errType); got != tt.want {
			t.Fatalf("NormalizeType(%q) = %q, want %q", tt.errType, got, tt.want)
		}
	}
}

func TestFormatCulprit(t *testing.T) {
	frame := &Frame{
		Function: "getUser",
		File:     "/app/src/user.ts",
		Line:     42,
		Raw:      "raw frame",
	}

	if got := FormatCulprit(frame); got != "getUser src/user.ts:42" {
		t.Fatalf("FormatCulprit() = %q", got)
	}

	if got := FormatCulprit(nil); got != "" {
		t.Fatalf("FormatCulprit(nil) = %q", got)
	}
}
