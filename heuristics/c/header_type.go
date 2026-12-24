package c

// headerType determines the language of a .h file.
func headerType(src string) string {
	code := stripNonCode(src)
	cpp, objc := hasCpp(code), hasObjC(code)

	switch {
	case cpp && objc:
		return "Objective-C++"
	case cpp:
		return "C++"
	case objc:
		return "Objective-C"
	default:
		return "C"
	}
}
