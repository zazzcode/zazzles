package lang

import "regexp"

// TestFile reports a file of the tests of a project by its path, with "/" between the
// folders. It is the one list of such names, and it is the same for a file of any language:
//
//   - a file below a folder test, tests, __tests__, spec, specs, __mocks__ or e2e;
//   - a file named test_*, conftest.*, or with test, tests or spec as the last word before
//     its ending, after a ".", "_" or "-": cart.test.ts, cart_test.py, cart-spec.js;
//   - a file named tests.py;
//   - a file with a name that ends in Test.php or Cest.php, with the capital, because
//     latest.php is no test.
//
// The list is closed: it holds what the scanner already took for a test somewhere. A name
// proves nothing about a file, and applications use names such as fixtures/, testing/ and
// test.php too, so another name is a decision of the owner (issue 906).
func TestFile(path string) bool { return testFile.MatchString(path) }

var testFile = regexp.MustCompile(`(?i:(?:^|/)(?:tests?|__tests__|specs?|__mocks__|e2e)/|(?:^|/)(?:test_|conftest\.)[^/]*$|[._-](?:test|tests|spec)\.\w+$)|(?:^|/)tests\.py$|(?:Test|Cest)\.php$`)
