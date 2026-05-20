package jvm

import (
	"regexp"
	"strings"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

var (
	exceptionRegex = regexp.MustCompile(`^[\w.$]+(?:Exception|Error)(?::|\s|$)`)
	causedByRegex  = regexp.MustCompile(`^\s*Caused by:\s+[\w.$]+`)
	causedByPrefix = regexp.MustCompile(`^\s*Caused by:\s+`)
	frameRegex     = regexp.MustCompile(`^\s*at\s+(?:([\w.]+)/)?([\w.$<>$]+)\((.*?)(?::(\d+))?\)\s*$`)
)

type StacktraceParse = core.StacktraceParse
type Frame = core.Frame

func Parse(raw string) StacktraceParse {
	lines := core.SplitLines(raw)
	frames := []core.Frame{}

	var firstExceptionLine string
	for _, line := range lines {
		if exceptionRegex.MatchString(strings.TrimSpace(line)) {
			firstExceptionLine = line
			break
		}
	}
	if firstExceptionLine == "" {
		for _, line := range lines {
			if causedByRegex.MatchString(line) {
				firstExceptionLine = line
				break
			}
		}
	}

	var errType, message string
	if firstExceptionLine != "" {
		cleaned := causedByPrefix.ReplaceAllString(firstExceptionLine, "")
		errType, message = core.ParseHeaderTypeMessage(strings.TrimSpace(cleaned))
	}

	for _, line := range lines {
		match := frameRegex.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		fn := match[2]
		module := match[1]
		if module == "" {
			module = core.InferJVMModule(fn)
		}

		file := ""
		if match[3] != "" && match[3] != "Unknown Source" {
			file = core.NormalizePath(match[3])
		}

		frames = append(frames, core.Frame{
			Platform: core.PlatformJVM,
			Function: core.CleanFunction(fn),
			Module:   module,
			File:     file,
			Line:     core.ToNumber(match[4]),
			Raw:      line,
		})
	}

	return core.StacktraceParse{Type: errType, Message: message, Frames: frames}
}
