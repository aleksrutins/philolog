package c

import "regexp"

var (
	// Comments, plus string and character literals. Literals are matched so
	// that comment markers inside them (e.g. "http://") aren't misread.
	commentOrLiteral = regexp.MustCompile(`//[^\n]*|/\*(?s:.*?)\*/|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'`)

	// "struct class" is valid C, where "class" is an ordinary identifier.
	structClass = regexp.MustCompile(`\bstruct\s+class\b`)

	// Attributes such as [[clang::fallthrough]] are valid C, despite the "::".
	attribute = regexp.MustCompile(`\[\[[^\[\]]*\]\]|\b__has_c(?:pp)?_attribute\s*\([^)]*\)`)

	// The class pattern excludes @class (a forward declaration) and
	// @property (class), both of which are Objective-C. The scope pattern needs
	// a name on both sides, since inline assembly in C can contain "::".
	cppSyntax = regexp.MustCompile(`(?m)(?:^|[^@\w])class\s+[A-Za-z_]` +
		`|\btemplate\s*<` +
		`|\bnamespace\b[\s\w:]*\{` +
		`|^\s*(?:public|private|protected)\s*:` +
		`|\w::~?\w`)

	objcSyntax = regexp.MustCompile(`(?m)^\s*(?:` +
		`@(?:interface|implementation|protocol|class|import|end|property|compatibility_alias)\b` +
		`|#\s*import\b)`)

	cDirective = regexp.MustCompile(`(?m)^\s*#\s*(?:include\s*[<"]|(?:define|ifdef|ifndef|pragma)\s+\w)`)

	// Assignments and commands only count at the start of a line: at the top
	// level, C and Objective-C allow neither.
	matlabSyntax = regexp.MustCompile(`(?m)^\s*%` +
		`|^\s*(?:function|classdef)\s+[\[\w(]` +
		`|^\s*end\s*[;,]?\s*$` +
		`|^[A-Za-z]\w*\s*=[^=]` +
		`|^(?:clc|clear|close all|hold on|figure|disp|plot|fprintf)\b`)
)

// stripNonCode removes comments and empties literals, so that prose isn't
// mistaken for syntax.
func stripNonCode(src string) string {
	return commentOrLiteral.ReplaceAllStringFunc(src, func(m string) string {
		if m[0] == '/' {
			return " "
		}
		return m[:1] + m[:1]
	})
}

func hasCpp(code string) bool {
	code = structClass.ReplaceAllString(code, "struct")
	code = attribute.ReplaceAllString(code, "")
	return cppSyntax.MatchString(code)
}

func hasObjC(code string) bool {
	return objcSyntax.MatchString(code)
}

func hasMatlab(code string) bool {
	return matlabSyntax.MatchString(code)
}
