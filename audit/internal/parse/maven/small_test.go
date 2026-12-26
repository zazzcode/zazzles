package maven

import (
	"context"
	"strings"
)

// Small projects and registries that the tests write themselves.

type registryFunc func(ctx context.Context, path string) ([]byte, bool, error)

func (f registryFunc) Document(ctx context.Context, path string) ([]byte, bool, error) {
	return f(ctx, path)
}

// registryOf holds these documents and answers "not found" for every other one.
func registryOf(documents map[string]string) Registry {
	return registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
		text, ok := documents[path]
		return []byte(text), ok, nil
	})
}

// pomText is a POM with these group:artifact:version coordinates and this body.
func pomText(coordinates, body string) string {
	c := strings.SplitN(coordinates, ":", 3)
	return `<project><modelVersion>4.0.0</modelVersion><groupId>` + c[0] + `</groupId><artifactId>` + c[1] + `</artifactId><version>` + c[2] + `</version>` + body + `</project>`
}

func dependencies(list ...string) string {
	return `<dependencies>` + strings.Join(list, "") + `</dependencies>`
}

func needs(coordinates string) string { return scoped(coordinates, "compile") }

func scoped(coordinates, scope string) string {
	c := strings.SplitN(coordinates, ":", 3)
	return `<dependency><groupId>` + c[0] + `</groupId><artifactId>` + c[1] + `</artifactId><version>` + c[2] + `</version><scope>` + scope + `</scope></dependency>`
}

func excluding(coordinates, excluded string) string {
	group, artifact, _ := strings.Cut(excluded, ":")
	return strings.Replace(needs(coordinates), `</dependency>`,
		`<exclusions><exclusion><groupId>`+group+`</groupId><artifactId>`+artifact+`</artifactId></exclusion></exclusions></dependency>`, 1)
}

// one is a project of one file.
func one(text string) Options {
	return Options{Files: map[string][]byte{"pom.xml": []byte(text)}, Members: []string{"pom.xml"}}
}

// parentText is a POM that others inherit from: Maven refuses a parent whose packaging is not pom.
func parentText(coordinates, body string) string {
	return pomText(coordinates, `<packaging>pom</packaging>`+body)
}
