package golang

import (
	"regexp"
	"strings"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

var (
	panicPrefixRegex = regexp.MustCompile(`^panic:\s*`)
	fileLineStart    = regexp.MustCompile(`^\s+.+\.go:\d+`)
	fileRegex        = regexp.MustCompile(`^\s+(.*?\.go):(\d+)(?:\s+\+.*)?$`)
	argSuffixRegex   = regexp.MustCompile(`\([^()]*\)$`)
)

type StacktraceParse = core.StacktraceParse
type Frame = core.Frame

func Parse(raw string) StacktraceParse {
	lines := core.SplitLines(raw)
	frames := []core.Frame{}
	errType := "panic"
	message := ""

	for _, line := range lines {
		if strings.HasPrefix(line, "panic:") {
			message = strings.TrimSpace(panicPrefixRegex.ReplaceAllString(line, ""))
			break
		}
	}

	for i := 0; i < len(lines)-1; i++ {
		fnLine := strings.TrimSpace(lines[i])
		fileLine := lines[i+1]

		if fnLine == "" || strings.HasPrefix(fnLine, "goroutine ") || strings.HasPrefix(fnLine, "panic:") {
			continue
		}
		if !fileLineStart.MatchString(fileLine) {
			continue
		}

		match := fileRegex.FindStringSubmatch(fileLine)
		if match == nil {
			continue
		}

		fn := argSuffixRegex.ReplaceAllString(fnLine, "")
		frames = append(frames, core.Frame{
			Platform: core.PlatformGo,
			Function: core.CleanFunction(fn),
			Module:   core.InferGoModule(fnLine),
			File:     core.NormalizePath(match[1]),
			AbsPath:  match[1],
			Line:     core.ToNumber(match[2]),
			Raw:      lines[i] + "\n" + lines[i+1],
		})
	}

	return core.StacktraceParse{Type: errType, Message: message, Frames: frames}
}
