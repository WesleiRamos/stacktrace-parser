package core

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
)

var (
	cleanAliasRegex     = regexp.MustCompile(`\s+\[as .+?\]`)
	cleanArgSuffixRegex = regexp.MustCompile(`\([^()]*\)$`)
	errorTypeRegex      = regexp.MustCompile(`^[\w.$]+(?:Error|Exception):?$`)
)

func CleanFunction(fn string) string {
	if fn == "" {
		return ""
	}

	cleaned := strings.TrimSpace(fn)
	cleaned = cleanAliasRegex.ReplaceAllString(cleaned, "")
	cleaned = cleanArgSuffixRegex.ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

func SplitLines(raw string) []string {
	return strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
}

func ToNumber(value string) int {
	if value == "" {
		return 0
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return n
}

func SHA256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func FirstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func CompactStrings(values ...string) []string {
	result := []string{}
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func ParseHeaderTypeMessage(line string) (string, string) {
	trimmed := strings.TrimSpace(line)
	if colonIndex := strings.Index(trimmed, ":"); colonIndex > 0 {
		errType := strings.TrimSpace(trimmed[:colonIndex])
		message := strings.TrimSpace(trimmed[colonIndex+1:])
		if LooksLikeErrorType(errType) {
			return errType, message
		}
	}

	if LooksLikeErrorType(trimmed) {
		return trimmed, ""
	}

	return "", trimmed
}

func LooksLikeErrorType(value string) bool {
	return errorTypeRegex.MatchString(value) || value == "panic"
}

func InferJVMModule(fn string) string {
	parts := strings.Split(fn, ".")
	if len(parts) <= 2 {
		return ""
	}
	return strings.Join(parts[:len(parts)-2], ".")
}

func InferGoModule(fn string) string {
	slash := strings.LastIndex(fn, "/")
	if slash == -1 {
		return ""
	}

	afterSlash := fn[slash+1:]
	dot := strings.Index(afterSlash, ".")
	if dot == -1 {
		return fn[:slash+1+len(afterSlash)]
	}

	return fn[:slash+1+dot]
}

func InferDotnetModule(fn string) string {
	parts := strings.Split(fn, ".")
	if len(parts) <= 2 {
		return ""
	}
	return strings.Join(parts[:len(parts)-2], ".")
}
