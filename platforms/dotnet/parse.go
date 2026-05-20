package dotnet

import (
	"regexp"
	"strings"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

var (
	exceptionRegex   = regexp.MustCompile(`(?:System\.)?[\w.]+Exception(?::|\s|$)`)
	withFileRegex    = regexp.MustCompile(`^\s*at\s+(.+?)\s+in\s+(.+?):line\s+(\d+)\s*$`)
	withoutFileRegex = regexp.MustCompile(`^\s*at\s+(.+?)\s*$`)
)

type StacktraceParse = core.StacktraceParse
type Frame = core.Frame

func Parse(raw string) StacktraceParse {
	lines := core.SplitLines(raw)
	frames := []core.Frame{}

	var errType, message string
	for _, line := range lines {
		if exceptionRegex.MatchString(strings.TrimSpace(line)) {
			errType, message = core.ParseHeaderTypeMessage(strings.TrimSpace(line))
			break
		}
	}

	for _, line := range lines {
		if match := withFileRegex.FindStringSubmatch(line); match != nil {
			frames = append(frames, core.Frame{
				Platform: core.PlatformDotnet,
				Function: core.CleanFunction(match[1]),
				Module:   core.InferDotnetModule(match[1]),
				File:     core.NormalizePath(match[2]),
				AbsPath:  match[2],
				Line:     core.ToNumber(match[3]),
				Raw:      line,
			})
			continue
		}

		if match := withoutFileRegex.FindStringSubmatch(line); match != nil {
			frames = append(frames, core.Frame{
				Platform: core.PlatformDotnet,
				Function: core.CleanFunction(match[1]),
				Module:   core.InferDotnetModule(match[1]),
				Raw:      line,
			})
		}
	}

	return core.StacktraceParse{Type: errType, Message: message, Frames: frames}
}
