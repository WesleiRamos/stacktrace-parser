package javascript

import (
	"regexp"
	"strings"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

var (
	withFunctionRegex    = regexp.MustCompile(`^\s*at\s+(.*?)\s+\((.*):(\d+):(\d+)\)\s*$`)
	withoutFunctionRegex = regexp.MustCompile(`^\s*at\s+(.*):(\d+):(\d+)\s*$`)
)

type StacktraceParse = core.StacktraceParse
type Frame = core.Frame

func Parse(raw string) StacktraceParse {
	lines := core.SplitLines(raw)
	frames := []core.Frame{}

	firstFrameIndex := -1
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "at ") {
			firstFrameIndex = i
			break
		}
	}

	headerEnd := len(lines)
	if firstFrameIndex != -1 {
		headerEnd = firstFrameIndex
	}

	headerLines := []string{}
	for i, line := range lines[:headerEnd] {
		if i > 0 || strings.TrimSpace(line) != "" {
			headerLines = append(headerLines, line)
		}
	}

	var errType, message string
	if len(headerLines) > 0 {
		errType, message = core.ParseHeaderTypeMessage(strings.Join(headerLines, "\n"))
	}

	for _, line := range lines {
		if match := withFunctionRegex.FindStringSubmatch(line); match != nil {
			frames = append(frames, core.Frame{
				Platform: core.PlatformJavaScript,
				Function: core.CleanFunction(match[1]),
				File:     core.NormalizePath(match[2]),
				AbsPath:  match[2],
				Line:     core.ToNumber(match[3]),
				Column:   core.ToNumber(match[4]),
				Raw:      line,
			})
			continue
		}

		if match := withoutFunctionRegex.FindStringSubmatch(line); match != nil {
			frames = append(frames, core.Frame{
				Platform: core.PlatformJavaScript,
				File:     core.NormalizePath(match[1]),
				AbsPath:  match[1],
				Line:     core.ToNumber(match[2]),
				Column:   core.ToNumber(match[3]),
				Raw:      line,
			})
		}
	}

	return core.StacktraceParse{Type: errType, Message: message, Frames: frames}
}
