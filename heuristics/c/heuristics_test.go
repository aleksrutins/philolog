package c

import "testing"

type testCase struct{ name, src, want string }

func run(t *testing.T, detect func(string) string, cases []testCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := detect(c.src); got != c.want {
				t.Errorf("got %q, want %q for:\n%s", got, c.want, c.src)
			}
		})
	}
}

func TestHeaderType(t *testing.T) {
	run(t, headerType, []testCase{
		{"empty", "", "C"},
		{"plain C", "#include <stdio.h>\nint f(void);\n", "C"},
		{"C++ words in comments", "/* a class of\n * template <T> std::x */\n// class Foo\nint f(void);\n", "C"},
		{"C++ words in strings", "#define S \"class Foo // std::x\"\n", "C"},
		{"ObjC words in comments", "/*\n@interface Foo\n*/\nint f(void);\n", "C"},
		{"class within identifier", "int subclass_count; int classify(int x);\n", "C"},
		{"class as C identifier", "struct class *class;\nextern struct class block_class;\n", "C"},
		{"extern C guard", "#ifdef __cplusplus\nextern \"C\" {\n#endif\nint f(void);\n", "C"},
		{"C attribute", "#if __has_cpp_attribute(clang::foo)\n#define X [[clang::foo]]\n#endif\n", "C"},
		{"inline assembly", "#define B() __asm__(\"\" ::: \"memory\")\n", "C"},
		{"C++ class", "class Foo {\npublic:\n  int x;\n};\n", "C++"},
		{"C++ after URL string", "#define U \"http://x\"\nclass Foo;\n", "C++"},
		{"C++ template", "template <typename T> T f(T x);\n", "C++"},
		{"C++ namespace", "namespace a {\nint f();\n}\n", "C++"},
		{"C++ scope", "std::string f();\n", "C++"},
		{"interface", "@interface Foo : NSObject\n@end\n", "Objective-C"},
		{"protocol only", "@protocol Foo <NSObject>\n- (void)bar;\n@end\n", "Objective-C"},
		{"import only", "#import <Foundation/Foundation.h>\nextern NSString *const Foo;\n", "Objective-C"},
		{"forward declaration", "@class Bar;\n@interface Foo\n@end\n", "Objective-C"},
		{"class property", "@interface Foo\n@property (class, readonly) Foo *shared;\n@end\n", "Objective-C"},
		{"class in ObjC comment", "// This class is nice\n@interface Foo\n@end\n", "Objective-C"},
		{"ObjC++", "#import <Foundation/Foundation.h>\nclass Bar;\n@interface Foo\n@end\n", "Objective-C++"},
	})
}

func TestMType(t *testing.T) {
	run(t, mType, []testCase{
		{"empty", "", "Objective-C"},
		{"implementation", "#import \"Foo.h\"\n@implementation Foo\n@end\n", "Objective-C"},
		{"plain C in .m", "#include <stdio.h>\nint main(void) { return 0; }\n", "Objective-C"},
		{"MATLAB-like comment", "/*\n% note\nfunction foo\n*/\nint main(void) { return 0; }\n", "Objective-C"},
		{"function", "function y = f(x)\n  y = x';\nend\n", "MATLAB"},
		{"multiple returns", "function [a, b] = f(x)\na = x; b = x;\n", "MATLAB"},
		{"class", "classdef Foo < handle\n  properties\n    x\n  end\nend\n", "MATLAB"},
		{"commented script", "% don't use @interface here\nplot(x)\n", "MATLAB"},
		{"bare script", "x = [1 2; 3 4];\ny = @(t) t + 1;\n", "MATLAB"},
		{"ObjC in MATLAB string", "x = 1;\nfprintf('#import <Foo.h>\\n');\n", "MATLAB"},
	})
}
