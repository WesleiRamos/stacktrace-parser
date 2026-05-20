package dotnet

import (
	"testing"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

func TestParseDotnet(t *testing.T) {
	stack := `System.NullReferenceException: Object reference not set to an instance of an object.
   at MyCompany.App.UserService.GetUser() in /app/UserService.cs:line 42
   at MyCompany.App.UserController.Show() in /app/UserController.cs:line 20
   at Microsoft.AspNetCore.Mvc.Infrastructure.ActionMethodExecutor.Execute()`

	result := Parse(stack)

	if result.Type != "System.NullReferenceException" || result.Message != "Object reference not set to an instance of an object." {
		t.Fatalf("unexpected header: %#v", result)
	}
	if len(result.Frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(result.Frames))
	}
	first := result.Frames[0]
	if first.Platform != core.PlatformDotnet || first.Function != "MyCompany.App.UserService.GetUser" || first.Module != "MyCompany.App" || first.File != "UserService.cs" || first.Line != 42 {
		t.Fatalf("unexpected first frame: %#v", first)
	}
}

func TestParseDotnetWindowsPath(t *testing.T) {
	stack := `System.AggregateException: One or more errors occurred.
   at MyCompany.App.Billing.InvoiceService.GenerateAsync(Guid tenantId) in C:\agent\_work\1\s\src\Billing\InvoiceService.cs:line 231`

	result := Parse(stack)
	if len(result.Frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(result.Frames))
	}
	if result.Frames[0].File != "C:/agent/_work/1/s/src/Billing/InvoiceService.cs" || result.Frames[0].Line != 231 {
		t.Fatalf("unexpected frame: %#v", result.Frames[0])
	}
}
