package maven

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Files that are small and cost much, or that are not what they claim to be. Each must end soon,
// with little memory, and without a panic.

func hostileProject(properties, body string) string {
	return pomText("t:t:1", "<properties>"+properties+"</properties>"+body)
}

func numbered(count int, version string) string {
	var list strings.Builder
	for i := range count {
		list.WriteString(needs(fmt.Sprintf("g:d%d:%s", i, version)))
	}
	return dependencies(list.String())
}

// doubling returns properties of which each names the one before twice: q9 is 512 times q0.
func doubling() string {
	var properties strings.Builder
	properties.WriteString("<q0>" + strings.Repeat("x", 1000) + "</q0>")
	for i := 1; i <= 9; i++ {
		fmt.Fprintf(&properties, "<q%d>${q%d}${q%d}</q%d>", i, i-1, i-1, i)
	}
	return properties.String()
}

// everyOther returns properties of which each names all the others.
func everyOther(count int) string {
	var properties strings.Builder
	for i := range count {
		fmt.Fprintf(&properties, "<p%d>", i)
		for j := range count {
			if j != i {
				fmt.Fprintf(&properties, "${p%d}", j)
			}
		}
		fmt.Fprintf(&properties, "</p%d>", i)
	}
	return properties.String()
}

func TestHostileFilesEndSoon(t *testing.T) {
	nothing := registryOf(nil)
	var unreadable *Unreadable
	var unresolvable *Unresolvable
	for _, c := range []struct {
		name, text string
		check      func(Graph, error) bool
	}{
		// Each one holds all the later ones, so the text doubles forty times. Maven refuses the circle.
		{"properties that all name each other", hostileProject(everyOther(40), numbered(1, "${p0}")),
			func(_ Graph, err error) bool { return errors.As(err, &unreadable) && errors.Is(err, errTextTooLong) }},
		{"a large property in two thousand versions", hostileProject(doubling(), numbered(2000, "${q9}")),
			func(_ Graph, err error) bool {
				return errors.As(err, &unreadable) && unreadable.Bound == errReplacedText.Error()
			}},
		{"a large property three thousand times in one version", hostileProject(doubling(), dependencies(needs("g:d:"+strings.Repeat("${q9}", 3000)))),
			func(_ Graph, err error) bool { return errors.As(err, &unreadable) && errors.Is(err, errTextTooLong) }},
		{"four thousand declarations", hostileProject("", numbered(4000, "1")),
			func(g Graph, err error) bool { return err == nil && len(g.Nodes) == 4000 }},
		{"two hundred thousand open elements", strings.Repeat("<a>", 200000),
			func(_ Graph, err error) bool { return errors.As(err, &unresolvable) }},
		{"five thousand repositories and sixty thousand properties",
			hostileProject(strings.Repeat("<k>v</k>", 60000), "<repositories>"+strings.Repeat("<repository><url>http://x/${k}</url></repository>", 5000)+"</repositories>"),
			func(_ Graph, err error) bool { return err == nil }},
	} {
		t.Run(c.name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			graph, _, err := Resolve(context.Background(), nothing, "pom.xml", one(c.text))
			runtime.ReadMemStats(&after)
			if !c.check(graph, err) {
				t.Errorf("%d nodes, %v", len(graph.Nodes), err)
			}
			if spent, allocated := time.Since(start), (after.TotalAlloc-before.TotalAlloc)>>20; spent > 5*time.Second || allocated > 300 {
				t.Errorf("%v and %d MiB for a file of %d KiB", spent, allocated, len(c.text)>>10)
			}
		})
	}
}

// A document of a package that grows too long marks the package, as any other bad document does.
func TestHostileDocumentMarksItsPackage(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/big/1/big-1.pom": pomText("g:big:1", "<properties>"+doubling()+"</properties>"+dependencies(needs("g:b:"+strings.Repeat("${q9}", 3)))),
		"g/b/1/b-1.pom":     pomText("g:b:1", ""),
	})
	graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", dependencies(needs("g:big:1"), needs("g:b:1")))))
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := findNode(graph, "g:big"); !ok || !strings.Contains(n.Invalid, errTextTooLong.Error()) || len(graph.Nodes) != 2 {
		t.Errorf("%+v of %d", n, len(graph.Nodes))
	}
	if got := subjects(limits, LimitRegistryDocumentsNotRead); len(got) != 1 {
		t.Errorf("registry_documents_not_read %q", got)
	}
}

// The context ends a resolution between two documents, and while the versions are settled.
func TestContextEndsAResolution(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	asked := 0
	registry := registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
		if asked++; asked == 3 {
			cancel()
		}
		name := strings.Split(path, "/")[1]
		return []byte(pomText("g:"+name+":1", dependencies(needs("g:"+name+"x:1")))), true, nil
	})
	_, _, err := Resolve(ctx, registry, "pom.xml", one(pomText("t:t:1", dependencies(needs("g:a:1")))))
	var unreadable *Unreadable
	if !errors.As(err, &unreadable) || !errors.Is(err, context.Canceled) || asked > 4 {
		t.Errorf("%v after %d documents", err, asked)
	}

	done, stop := context.WithCancel(context.Background())
	stop()
	if _, err := settle(done, &node{children: &[]*node{{children: &[]*node{}}}}); !errors.Is(err, context.Canceled) {
		t.Errorf("settle: %v", err)
	}
}

func TestRepositoryAddressLosesItsCredential(t *testing.T) {
	for address, want := range map[string]string{
		"https://user:p?ss@host/x":  "https://host/x",
		"https://user:pa/ss@host/x": "https://host/x",
		"https://user:pa#ss@host/x": "https://host/x",
		"https://host/x?token=1#a":  "https://host/x",
		"//u:pw@host/x":             "host/x",
		"https://host/x":            "https://host/x",
	} {
		if got := publicAddress(address); got != want {
			t.Errorf("%s: %s, want %s", address, got, want)
		}
	}
}
