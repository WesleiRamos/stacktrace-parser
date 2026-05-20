package core

import "testing"

func TestParseHeaderTypeMessage(t *testing.T) {
	tests := []struct {
		line        string
		wantType    string
		wantMessage string
	}{
		{"TypeError: Cannot read properties", "TypeError", "Cannot read properties"},
		{"java.lang.RuntimeException: wrapper", "java.lang.RuntimeException", "wrapper"},
		{"Something exploded badly", "", "Something exploded badly"},
	}

	for _, tt := range tests {
		gotType, gotMessage := ParseHeaderTypeMessage(tt.line)
		if gotType != tt.wantType || gotMessage != tt.wantMessage {
			t.Fatalf("ParseHeaderTypeMessage(%q) = (%q, %q), want (%q, %q)", tt.line, gotType, gotMessage, tt.wantType, tt.wantMessage)
		}
	}
}

func TestCleanFunction(t *testing.T) {
	tests := []struct {
		fn   string
		want string
	}{
		{"Layer.handle [as handle_request]", "Layer.handle"},
		{"github.com/acme/app/service.GetUser()", "github.com/acme/app/service.GetUser"},
		{"github.com/acme/app/service.(*Processor).Charge(0xc00010a000, {0x123, 0x456})", "github.com/acme/app/service.(*Processor).Charge"},
	}

	for _, tt := range tests {
		if got := CleanFunction(tt.fn); got != tt.want {
			t.Fatalf("CleanFunction(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}
}

func TestInferModules(t *testing.T) {
	if got := InferJVMModule("com.acme.users.UserService.getUser"); got != "com.acme.users" {
		t.Fatalf("InferJVMModule() = %q", got)
	}
	if got := InferGoModule("github.com/acme/app/service.GetUser()"); got != "github.com/acme/app/service" {
		t.Fatalf("InferGoModule() = %q", got)
	}
	if got := InferDotnetModule("MyCompany.App.UserService.GetUser"); got != "MyCompany.App" {
		t.Fatalf("InferDotnetModule() = %q", got)
	}
}
