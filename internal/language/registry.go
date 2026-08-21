package language

// Name constants for the languages a user can pick as a preference. Go is
// the only one with a working Language implementation right now (see
// go.go); Java/C++ are real, selectable preferences — stored, and usable to
// steer Dojo Mode's language-specific teaching snippets — but Solve/Run
// falls back to Go with a clear "not implemented yet" note until their
// Harness/BuildCmd/RunCmd land. See stub.go.
const (
	Go   = "go"
	Java = "java"
	Cpp  = "cpp"
)

// Names is the fixed, ordered set of language preferences offered to the
// user, implemented or not.
var Names = []string{Go, Java, Cpp}

// Default returns the registry wired into internal/app: every name in
// Names resolves to *something*, so callers never need a special case for
// "not implemented yet" — they call Harness/BuildCmd/RunCmd and get back a
// clear error instead.
func Default() Registry {
	return Registry{
		Go:   GoLanguage{},
		Java: stub{name: Java, ext: ".java"},
		Cpp:  stub{name: Cpp, ext: ".cpp"},
	}
}

// Implemented reports whether name has a real (non-stub) Language behind
// it — i.e. whether picking it as a preference actually changes what
// Solve/Run do, versus just being recorded for later (Dojo snippets, and
// the day it does get implemented).
func Implemented(name string) bool {
	return name == Go
}
