package stacktraceparser

import (
	"strings"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
	"github.com/WesleiRamos/stacktrace-parser/platforms/dotnet"
	"github.com/WesleiRamos/stacktrace-parser/platforms/golang"
	"github.com/WesleiRamos/stacktrace-parser/platforms/javascript"
	"github.com/WesleiRamos/stacktrace-parser/platforms/jvm"
	"github.com/WesleiRamos/stacktrace-parser/platforms/python"
)

func ParseStacktrace(platform Platform, raw string) StacktraceParse {
	switch platform {
	case PlatformJavaScript:
		return javascript.Parse(raw)
	case PlatformPython:
		return python.Parse(raw)
	case PlatformJVM:
		return jvm.Parse(raw)
	case PlatformGo:
		return golang.Parse(raw)
	case PlatformDotnet:
		return dotnet.Parse(raw)
	default:
		return parseUnknown(raw)
	}
}

func parseUnknown(raw string) StacktraceParse {
	for _, line := range core.SplitLines(raw) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		errType, message := core.ParseHeaderTypeMessage(line)
		return StacktraceParse{Type: errType, Message: message, Frames: []Frame{}}
	}

	return StacktraceParse{Frames: []Frame{}}
}
