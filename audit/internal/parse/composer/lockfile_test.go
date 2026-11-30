package composer

import (
	"os"
	"testing"
)

const fixtures = "../../../testdata/composer/"

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(fixtures + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestComposerLockfile(t *testing.T) {
	versions, dev, err := ReadLockfile(fixture(t, "vuln-symfony/composer.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 131 || len(dev) != 35 || versions["sensio/framework-extra-bundle"] != "v6.2.10" ||
		!dev["phpunit/phpunit"] || dev["symfony/http-kernel"] {
		t.Fatalf("unexpected locked versions/scope: packages=%d dev=%d", len(versions), len(dev))
	}
	for _, input := range []string{
		`null`, `{}`, `{"packages":null,"packages-dev":[]}`,
		`{"packages":[{"name":"foo/bar","version":"1.0.0"}],"packages-dev":[{"name":"FOO/bar","version":"2.0.0"}]}`,
	} {
		if _, _, err := ReadLockfile([]byte(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
