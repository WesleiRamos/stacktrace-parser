package core

type Platform string

const (
	PlatformJavaScript Platform = "javascript"
	PlatformPython     Platform = "python"
	PlatformJVM        Platform = "jvm"
	PlatformGo         Platform = "go"
	PlatformDotnet     Platform = "dotnet"
	PlatformUnknown    Platform = "unknown"
)

type ErrorEvent struct {
	Platform    Platform
	Type        string
	Message     string
	Stacktrace  string
	AppIncludes []string
	AppExcludes []string
}

type Frame struct {
	Platform Platform
	Function string
	Module   string
	File     string
	AbsPath  string
	Line     int
	Column   int
	InApp    bool
	Raw      string
}

type ParsedError struct {
	Platform         Platform
	Type             string
	Message          string
	Frames           []Frame
	Culprit          *Frame
	CulpritLabel     string
	Fingerprint      string
	FingerprintParts []string
	Raw              string
}

type StacktraceParse struct {
	Type    string
	Message string
	Frames  []Frame
}

var DefaultAppExcludes = map[Platform][]string{
	PlatformJavaScript: {"node_modules/", "node:internal", "internal/", "webpack/bootstrap", "<anonymous>"},
	PlatformPython:     {"site-packages/", "dist-packages/", "/lib/python", `\lib\python`},
	PlatformJVM: {
		"java.", "javax.", "jdk.", "sun.", "kotlin.", "scala.",
		"org.springframework.", "com.fasterxml.", "org.apache.", "org.junit.",
	},
	PlatformGo:      {"runtime.", "net/http.", "testing.", "reflect.", "sync.", "internal/"},
	PlatformDotnet:  {"System.", "Microsoft.", "mscorlib", "netstandard"},
	PlatformUnknown: {},
}

var DefaultAppIncludes = map[Platform][]string{
	PlatformJavaScript: {"src/", "app/", "packages/"},
	PlatformPython:     {"/app/", "app/", "src/"},
	PlatformJVM:        {},
	PlatformGo:         {},
	PlatformDotnet:     {},
	PlatformUnknown:    {},
}

var MessageImportantTypes = map[string]struct{}{
	"ValidationError":               {},
	"AssertionError":                {},
	"HTTPError":                     {},
	"DatabaseError":                 {},
	"OperationalError":              {},
	"SqlException":                  {},
	"SQLException":                  {},
	"PrismaClientKnownRequestError": {},
}
