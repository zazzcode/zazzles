package scanplanpage

import (
	"fmt"
	"slices"
	"strings"
)

type unitNoun struct {
	key      string
	singular string
	plural   string
}

var knownUnits = []unitNoun{
	{key: "http", singular: "HTTP route", plural: "HTTP routes"},
	{key: "graphql", singular: "GraphQL resolver", plural: "GraphQL resolvers"},
	{key: "grpc", singular: "gRPC method", plural: "gRPC methods"},
	{key: "browser component", singular: "browser component", plural: "browser components"},
	{key: "browser event", singular: "browser event", plural: "browser events"},
	{key: "browser script", singular: "browser script", plural: "browser scripts"},
}

func unitFor(kind string) (singular, plural string) {
	for _, u := range knownUnits {
		if u.key == kind {
			return u.singular, u.plural
		}
	}
	k := strings.TrimSpace(kind)
	if k == "" {
		return "entry point", "entry points"
	}
	return k + " entry point", k + " entry points"
}

func orderedKinds(kinds []string) []string {
	seen := map[string]bool{}
	for _, k := range kinds {
		if k != "" {
			seen[k] = true
		}
	}
	var out []string
	for _, u := range knownUnits {
		if seen[u.key] {
			out = append(out, u.key)
			delete(seen, u.key)
		}
	}
	var extra []string
	for k := range seen {
		extra = append(extra, k)
	}
	slices.Sort(extra)
	return append(out, extra...)
}

func joinWords(items []string, conj string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	default:
		return strings.Join(items[:len(items)-1], ", ") + " " + conj + " " + items[len(items)-1]
	}
}

// formatUnitNames formats distinct entry point kinds using singular (n==1) or plural (n!=1).
func formatUnitNames(kinds []string, n int, conj string) string {
	ordered := orderedKinds(kinds)
	if len(ordered) == 0 {
		if n == 1 {
			return "entry point"
		}
		return "entry points"
	}
	words := make([]string, len(ordered))
	for i, k := range ordered {
		s, p := unitFor(k)
		if n == 1 {
			words[i] = s
		} else {
			words[i] = p
		}
	}
	return joinWords(words, conj)
}

// formatCountedKinds formats counts per entry point kind, e.g. "10 browser components and 4 browser events".
func formatCountedKinds(kinds []string) string {
	counts := map[string]int{}
	for _, k := range kinds {
		if k != "" {
			counts[k]++
		}
	}
	ordered := orderedKinds(kinds)
	var parts []string
	for _, k := range ordered {
		n := counts[k]
		if n == 0 {
			continue
		}
		s, p := unitFor(k)
		if n == 1 {
			parts = append(parts, fmt.Sprintf("%d %s", n, s))
		} else {
			parts = append(parts, fmt.Sprintf("%d %s", n, p))
		}
	}
	if len(parts) == 0 {
		return "0 entry points"
	}
	return joinWords(parts, "and")
}

func formatMany(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}

func folderSentence(folder string) string {
	if folder == "" || folder == "." {
		return "the top folder"
	}
	return strings.TrimSuffix(folder, "/") + "/"
}

func reworkLabel(rework string) string {
	switch rework {
	case "none_expected":
		return "None expected"
	case "likely":
		return "Likely"
	default:
		return "Not known"
	}
}
