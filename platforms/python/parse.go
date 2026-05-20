package python

import (
	"regexp"
	"strings"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

var frameRegex = regexp.MustCompile(`^\s*File "(.+?)", line (\d+), in (.+)\s*$`)

type StacktraceParse = core.StacktraceParse
type Frame = core.Frame

func Parse(raw string) StacktraceParse {
	lines := core.SplitLines(raw)
	frames := []core.Frame{}

	for _, line := range lines {
		match := frameRegex.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		frames = append(frames, core.Frame{
			Platform: core.PlatformPython,
			Function: core.CleanFunction(match[3]),
			File:     core.NormalizePath(match[1]),
			AbsPath:  match[1],
			Line:     core.ToNumber(match[2]),
			Raw:      line,
		})
	}

	var errType, message string
	for i := len(lines) - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed != "" && !strings.HasPrefix(trimmed, "File ") && !strings.HasPrefix(trimmed, "^") {
			errType, message = core.ParseHeaderTypeMessage(lines[i])
			break
		}
	}

	return core.StacktraceParse{Type: errType, Message: message, Frames: frames}
}
