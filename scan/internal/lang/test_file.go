package lang

import "regexp"

// TestFile reports a file of the tests of a project by its path, with "/" between the
// folders. It is the one list of such names, and it is the same for a file of any language:
//
//   - every name of CommonTestFile;
//   - a file named tests.py;
//   - a file with a name that ends in Test.php or Cest.php, with the capital, because
//     latest.php is no test.
//
// The list is closed: it holds what the scanner already took for a test somewhere. A name
// proves nothing about a file, and applications use names such as fixtures/, testing/ and
// test.php too, so another name is a decision of the owner.
func TestFile(path string) bool { return CommonTestFile(path) || otherTestFile.MatchString(path) }

// CommonTestFile is the part of the list that also holds where a file is left out of the
// pages of an application and of their settings (parse.TestFile):
//
//   - a file below a folder test, tests, __tests__, spec, specs, __mocks__ or e2e;
//   - a file named test_*, conftest.*, or with test, tests or spec as the last word before
//     its ending, after a ".", "_" or "-": cart.test.ts, cart_test.py, cart-spec.js.
//
// The other names of TestFile do not count there. A wrong answer costs a mention only a
// hint, but a page its record: an application can have a page SpeedTest.php.
func CommonTestFile(path string) bool { return commonTestFile.MatchString(path) }

var (
	commonTestFile = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|__tests__|specs?|__mocks__|e2e)/|(?:^|/)(?:test_|conftest\.)[^/]*$|[._-](?:test|tests|spec)\.\w+$`)
	otherTestFile  = regexp.MustCompile(`(?:^|/)tests\.py$|(?:Test|Cest)\.php$`)
)
