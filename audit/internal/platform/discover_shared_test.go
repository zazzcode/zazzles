package platform

import "testing"

// TestSharedComposeSettings: the image and the platform of a service count wherever Compose takes them from. The nearest
// setting wins, and each service has its own row.
func TestSharedComposeSettings(t *testing.T) {
	target := t.TempDir()
	writePlatformFixture(t, target, "compose.yaml", "x-image: &image shop/web:2.1\nservices:\n"+
		"  kafka1: &kafka\n    image: example.com/kafka:7.6.0\n    platform: linux/amd64\n"+
		"  kafka2:\n    <<: *kafka\n  kafka3:\n    <<: *kafka\n    image: example.com/kafka:7.7.0\n  kafka4: *kafka\n  web:\n    image: *image\n")
	images, _, limits := Discover(target)
	got, ids := map[string]string{}, map[string]bool{}
	for _, image := range images {
		got[image.Name], ids[image.ID] = image.Reference+" "+image.Platform, true
	}
	for name, want := range map[string]string{"kafka1": "example.com/kafka:7.6.0 linux/amd64", "kafka2": "example.com/kafka:7.6.0 linux/amd64",
		"kafka3": "example.com/kafka:7.7.0 linux/amd64", "kafka4": "example.com/kafka:7.6.0 linux/amd64", "web": "docker.io/shop/web:2.1 "} {
		if got[name] != want {
			t.Errorf("%s: %q, want %q", name, got[name], want)
		}
	}
	if len(images) != 5 || len(ids) != 5 || len(limits) != 0 {
		t.Errorf("%d images, %d IDs, limits %q", len(images), len(ids), limits)
	}
}

// A shell can have "<<" inside a word, and only a word that starts with it is a heredoc.
func TestOnlyAWordThatStartsWithTheMarkIsAHeredoc(t *testing.T) {
	for _, tc := range []struct {
		run  string
		read bool
	}{
		{"RUN sed -i 's/<<VERSION>>/1.0/' /x", true}, {"RUN echo $((1<<2))", true}, {"RUN cat <<<text", true}, {"RUN cat 0<<<text", true},
		{"RUN <<TEXT\nFROM malformed:tag\nTEXT", true}, {"RUN cat 0<<-'TEXT' >/x\nFROM malformed:tag\n\tTEXT", true},
		{"RUN cat <<$NAME\nFROM malformed:tag\n$NAME", false}, {"RUN cat <<", false},
	} {
		target := t.TempDir()
		writePlatformFixture(t, target, "Dockerfile", "FROM zz/first:1\n"+tc.run+"\nFROM zz/last:2\n")
		images, _, limits := Discover(target)
		if (len(limits) == 0) != tc.read || tc.read && (len(images) != 2 || images[1].Role != "final") {
			t.Errorf("%q: %+v, %v", tc.run, images, limits)
		}
	}
}
