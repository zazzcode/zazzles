package lang

import "testing"

// One list for every language: what a reader took for a test file by its name is one here.
func TestTestFile(t *testing.T) {
	for _, file := range []string{
		"test/a.js", "tests/a.py", "Tests/A.php", "src/__tests__/a.ts", "src/__mocks__/a.js", "spec/a.php", "specs/a.ts", "e2e/a.py", "pkg/tests/deep/a.sql",
		"tests/Dockerfile", "src/test/java/A.java",
		"cart.test.ts", "cart.spec.js", "cart_test.py", "cart-test.js", "cart_tests.py", "cart.test.php",
		"test_cart.py", "app/test_cart.js", "conftest.py",
		"tests.py", "shop/tests.py",
		"CartTest.php", "app/CartCest.php", "Test.php",
	} {
		if !TestFile(file) {
			t.Errorf("%s is no test file", file)
		}
	}
	for _, file := range []string{
		"", "Dockerfile", "app.js", "jobs/latest.js", "contest.py", "contests.py", "Latest.php", "latest.php", "app/contest.php", "attest/a.py", "src/latest/a.js",
		"fixtures/load.py", "cypress/a.js", "testing/a.py", "admin/test.php", "test.js", "test-cart.js", "test.py", "mytests.py", "scripts/check_results.py",
		"CartTest.js", "tests.js", "protests.py",
	} {
		if TestFile(file) {
			t.Errorf("%s is a test file", file)
		}
	}
}
