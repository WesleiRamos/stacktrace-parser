package stacktraceparser

import "github.com/WesleiRamos/stacktrace-parser/internal/core"

type Platform = core.Platform

const (
	PlatformJavaScript = core.PlatformJavaScript
	PlatformPython     = core.PlatformPython
	PlatformJVM        = core.PlatformJVM
	PlatformGo         = core.PlatformGo
	PlatformDotnet     = core.PlatformDotnet
	PlatformUnknown    = core.PlatformUnknown
)

type ErrorEvent = core.ErrorEvent
type Frame = core.Frame
type ParsedError = core.ParsedError
type StacktraceParse = core.StacktraceParse

var NormalizeMessage = core.NormalizeMessage
var NormalizePath = core.NormalizePath
var NormalizeFunction = core.NormalizeFunction
var NormalizeType = core.NormalizeType
var FormatCulprit = core.FormatCulprit
