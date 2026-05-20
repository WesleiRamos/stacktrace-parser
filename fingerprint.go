package stacktraceparser

import (
	"strings"

	"github.com/WesleiRamos/stacktrace-parser/internal/core"
)

func ParseAndFingerprint(event ErrorEvent) ParsedError {
	raw := event.Stacktrace
	platform := event.Platform
	if platform == "" {
		platform = DetectPlatform(raw)
	}

	parsed := ParseStacktrace(platform, raw)
	errType := NormalizeType(core.FirstNonEmpty(event.Type, parsed.Type))
	message := core.FirstNonEmpty(event.Message, parsed.Message)

	frames := make([]Frame, len(parsed.Frames))
	for i, frame := range parsed.Frames {
		frame.InApp = IsInApp(frame, platform, event.AppIncludes, event.AppExcludes)
		frames[i] = frame
	}

	var appFrames []*Frame
	for i := range frames {
		if frames[i].InApp {
			appFrames = append(appFrames, &frames[i])
		}
	}

	var culprit *Frame
	if len(appFrames) > 0 {
		culprit = appFrames[0]
	} else if len(frames) > 0 {
		culprit = &frames[0]
	}

	normalizedMessage := ""
	if ShouldUseMessage(errType) {
		normalizedMessage = NormalizeMessage(message)
	}

	parts := core.CompactStrings(
		string(platform),
		errType,
		normalizedMessage,
	)
	parts = append(parts, topFrameFingerprintParts(frames, appFrames, 5)...)

	return ParsedError{
		Platform:         platform,
		Type:             errType,
		Message:          message,
		Frames:           frames,
		Culprit:          culprit,
		CulpritLabel:     FormatCulprit(culprit),
		Fingerprint:      core.SHA256Hex(strings.Join(parts, "|")),
		FingerprintParts: parts,
		Raw:              raw,
	}
}

func IsInApp(frame Frame, platform Platform, appIncludes, appExcludes []string) bool {
	haystack := strings.Join(core.CompactStrings(frame.Function, frame.Module, frame.File, frame.AbsPath, frame.Raw), " ")

	excludes := append([]string{}, core.DefaultAppExcludes[platform]...)
	excludes = append(excludes, appExcludes...)
	for _, exclude := range excludes {
		if strings.Contains(haystack, exclude) {
			return false
		}
	}

	includes := append([]string{}, core.DefaultAppIncludes[platform]...)
	includes = append(includes, appIncludes...)
	if len(includes) == 0 {
		return true
	}

	for _, include := range includes {
		if strings.Contains(haystack, include) {
			return true
		}
	}

	return false
}

func ShouldUseMessage(errType string) bool {
	if errType == "" {
		return true
	}

	shortType := errType
	if dot := strings.LastIndex(shortType, "."); dot != -1 {
		shortType = shortType[dot+1:]
	}

	if _, ok := core.MessageImportantTypes[errType]; ok {
		return true
	}
	if _, ok := core.MessageImportantTypes[shortType]; ok {
		return true
	}

	switch shortType {
	case "TypeError", "ReferenceError", "NullPointerException", "AttributeError", "KeyError", "IndexError":
		return false
	default:
		return true
	}
}

func normalizeFunctionFromFrame(frame *Frame) string {
	if frame == nil {
		return ""
	}
	return NormalizeFunction(frame.Function)
}

func normalizePathFromFrame(frame *Frame) string {
	if frame == nil {
		return ""
	}
	return NormalizePath(frame.File)
}

func topFrameFingerprintParts(frames []Frame, appFrames []*Frame, limit int) []string {
	selected := appFrames
	if len(selected) == 0 {
		for i := range frames {
			selected = append(selected, &frames[i])
		}
	}

	parts := []string{}
	for i, frame := range selected {
		if i >= limit {
			break
		}

		parts = append(parts, core.CompactStrings(
			normalizeFunctionFromFrame(frame),
			normalizePathFromFrame(frame),
		)...)
	}

	return parts
}
