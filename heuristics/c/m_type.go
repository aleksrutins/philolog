package c

// mType determines the language of a .m file, which may be Objective-C or
// MATLAB. Files with no evidence either way count as Objective-C.
func mType(src string) string {
	code := stripNonCode(src)
	if hasObjC(code) || cDirective.MatchString(code) {
		return "Objective-C"
	}
	if hasMatlab(code) {
		return "MATLAB"
	}
	return "Objective-C"
}
