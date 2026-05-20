package stacktraceparser

import (
	"regexp"
	"strings"
)

var (
	detectJSWithFunctionRegex = regexp.MustCompile(`(?m)\n\s*at\s+.+\(.+:\d+:\d+\)`)
	detectJSFrameRegex        = regexp.MustCompile(`(?m)\n\s*at\s+.+:\d+:\d+`)
	detectJSErrorRegex        = regexp.MustCompile(`^(\w*Error|DOMException|Exception):`)
	detectPythonFrameRegex    = regexp.MustCompile(`(?m)\n\s*File ".*?", line \d+, in .+`)
	detectDotnetFrameRegex    = regexp.MustCompile(`(?m)\n\s*at\s+.+?\s+in\s+.+?:line\s+\d+`)
	detectDotnetErrorRegex    = regexp.MustCompile(`^System\.[\w.]+Exception`)
	detectJVMFrameRegex       = regexp.MustCompile(`(?m)\n\s*at\s+[\w.$<>]+\(.+?\.java:\d+\)`)
	detectJVMCausedByRegex    = regexp.MustCompile(`(?m)\nCaused by:\s+[\w.$]+`)
	detectJVMErrorRegex       = regexp.MustCompile(`^[\w.$]+(?:Exception|Error)(?::|\n|$)`)
	detectGoPanicRegex        = regexp.MustCompile(`^panic:`)
	detectGoRoutineRegex      = regexp.MustCompile(`(?m)\ngoroutine \d+ \[`)
	detectGoFrameRegex        = regexp.MustCompile(`(?m)\n[\w./-]+\.\w+\(.*\)\n\s+.*\.go:\d+`)
)

func DetectPlatform(stacktrace string) Platform {
	s := strings.TrimSpace(stacktrace)
	if s == "" {
		return PlatformUnknown
	}

	if detectJSWithFunctionRegex.MatchString(s) ||
		detectJSFrameRegex.MatchString(s) ||
		detectJSErrorRegex.MatchString(s) {
		return PlatformJavaScript
	}

	if strings.Contains(s, "Traceback (most recent call last):") ||
		detectPythonFrameRegex.MatchString(s) {
		return PlatformPython
	}

	if detectDotnetFrameRegex.MatchString(s) ||
		detectDotnetErrorRegex.MatchString(s) {
		return PlatformDotnet
	}

	if detectJVMFrameRegex.MatchString(s) ||
		detectJVMCausedByRegex.MatchString(s) ||
		detectJVMErrorRegex.MatchString(s) {
		return PlatformJVM
	}

	if detectGoPanicRegex.MatchString(s) ||
		detectGoRoutineRegex.MatchString(s) ||
		detectGoFrameRegex.MatchString(s) {
		return PlatformGo
	}

	return PlatformUnknown
}
