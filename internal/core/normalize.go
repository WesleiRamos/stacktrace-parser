package core

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	uuidRegex           = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\b`)
	datetimeRegex       = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}[T ][\d:.+-]+Z?\b`)
	timestampRegex      = regexp.MustCompile(`\b\d{10,13}\b`)
	hexRegex            = regexp.MustCompile(`(?i)\b0x[0-9a-f]+\b`)
	unixPathRegex       = regexp.MustCompile(`/[A-Za-z0-9._~:/@-]+`)
	windowsPathRegex    = regexp.MustCompile(`[A-Z]:\\[A-Za-z0-9._~:\\/@ -]+`)
	numberRegex         = regexp.MustCompile(`\b\d+\b`)
	whitespaceRegex     = regexp.MustCompile(`\s+`)
	fileSchemeRegex     = regexp.MustCompile(`^file://`)
	webpackSchemeRegex  = regexp.MustCompile(`^webpack://`)
	usrSrcAppRegex      = regexp.MustCompile(`^/usr/src/app/`)
	appRootRegex        = regexp.MustCompile(`^/app/`)
	releasesPrefixRegex = regexp.MustCompile(`^.*/releases/[^/]+/`)
	nodeModulesRegex    = regexp.MustCompile(`^.*/node_modules/`)
	queryStringRegex    = regexp.MustCompile(`\?.*$`)
	dotSlashRegex       = regexp.MustCompile(`^\./`)
	functionSpaceRegex  = regexp.MustCompile(`\s+`)
	functionAliasRegex  = regexp.MustCompile(`\[as .+?\]`)
	typeUnhandledRegex  = regexp.MustCompile(`^UnhandledPromiseRejection:\s*`)
	typeErrorRegex      = regexp.MustCompile(`^Error:\s*`)
)

func NormalizeMessage(message string) string {
	replacements := []struct {
		re   *regexp.Regexp
		with string
	}{
		{uuidRegex, "<uuid>"},
		{datetimeRegex, "<datetime>"},
		{timestampRegex, "<timestamp>"},
		{hexRegex, "<hex>"},
		{unixPathRegex, "<path>"},
		{windowsPathRegex, "<path>"},
		{numberRegex, "<num>"},
		{whitespaceRegex, " "},
	}

	normalized := message
	for _, replacement := range replacements {
		normalized = replacement.re.ReplaceAllString(normalized, replacement.with)
	}

	return strings.TrimSpace(normalized)
}

func NormalizePath(path string) string {
	if path == "" {
		return ""
	}

	normalized := strings.ReplaceAll(path, `\`, "/")
	replacements := []struct {
		re   *regexp.Regexp
		with string
	}{
		{fileSchemeRegex, ""},
		{webpackSchemeRegex, ""},
		{usrSrcAppRegex, ""},
		{appRootRegex, ""},
		{releasesPrefixRegex, ""},
		{nodeModulesRegex, "node_modules/"},
		{queryStringRegex, ""},
		{dotSlashRegex, ""},
	}

	for _, replacement := range replacements {
		normalized = replacement.re.ReplaceAllString(normalized, replacement.with)
	}

	return normalized
}

func NormalizeFunction(fn string) string {
	if fn == "" {
		return ""
	}

	normalized := functionSpaceRegex.ReplaceAllString(fn, " ")
	normalized = functionAliasRegex.ReplaceAllString(normalized, "")
	normalized = strings.ReplaceAll(normalized, "<anonymous>", "anonymous")
	return strings.TrimSpace(normalized)
}

func NormalizeType(errType string) string {
	if errType == "" {
		return ""
	}

	normalized := typeUnhandledRegex.ReplaceAllString(errType, "")
	normalized = typeErrorRegex.ReplaceAllString(normalized, "Error")
	return strings.TrimSpace(normalized)
}

func FormatCulprit(frame *Frame) string {
	if frame == nil {
		return ""
	}

	fn := NormalizeFunction(frame.Function)
	file := NormalizePath(frame.File)

	if fn != "" && file != "" && frame.Line != 0 {
		return fn + " " + file + ":" + strconv.Itoa(frame.Line)
	}
	if fn != "" && file != "" {
		return fn + " " + file
	}
	if fn != "" {
		return fn
	}
	if file != "" && frame.Line != 0 {
		return file + ":" + strconv.Itoa(frame.Line)
	}
	if file != "" {
		return file
	}

	return frame.Raw
}
