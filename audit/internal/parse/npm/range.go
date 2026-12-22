package npm

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var rangeVersion = regexp.MustCompile(`^v?([0-9]+|[xX*])(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?([+-][0-9A-Za-z.+-]+)?$`)
var comparatorSpace = regexp.MustCompile(`([<>=~^]+)\s+`)

type bound struct {
	version string
	parts   int
	numbers [3]uint64
}

func readBound(raw string) (bound, bool) {
	parts := rangeVersion.FindStringSubmatch(raw)
	value := bound{}
	if parts == nil {
		return value, false
	}
	for i, field := range parts[1:4] {
		if field == "" || strings.ContainsAny(field, "xX*") {
			continue
		}
		if i != value.parts || len(field) > 1 && field[0] == '0' {
			return value, false
		}
		n, err := strconv.ParseUint(field, 10, 63)
		if err != nil {
			return value, false
		}
		value.numbers[i] = n
		value.parts++
	}
	if parts[4] != "" && value.parts != 3 {
		return value, false
	}
	value.version = formatBound(value.numbers) + parts[4]
	return value, true
}

func formatBound(numbers [3]uint64) string {
	return strconv.FormatUint(numbers[0], 10) + "." + strconv.FormatUint(numbers[1], 10) + "." + strconv.FormatUint(numbers[2], 10)
}

func after(value bound, part int) string {
	n := value.numbers
	n[part]++
	for i := part + 1; i < len(n); i++ {
		n[i] = 0
	}
	return formatBound(n)
}

// ValidRange reports whether the whole text is a range matchRange understands. matchRange stops at
// the first alternative that matches, which is right for a version and hides any text after it;
// here every alternative is read.
func ValidRange(text string) bool {
	for alternative := range strings.SplitSeq(text, "||") {
		if _, known := matchRange("0.0.0", alternative); !known {
			return false
		}
	}
	return true
}

// matchRange returns whether the installed version matches and whether that conclusion is certain.
func matchRange(version, affected string) (bool, bool) {
	current, ok := readBound(version)
	if !ok || current.parts != 3 {
		return false, false
	}
	uncertain := false
	for alternative := range strings.SplitSeq(affected, "||") {
		fields := strings.Fields(comparatorSpace.ReplaceAllString(strings.TrimSpace(alternative), "$1"))
		if len(fields) == 3 && fields[1] == "-" {
			left, leftOK := readBound(fields[0])
			right, rightOK := readBound(fields[2])
			if !leftOK || !rightOK || left.parts == 0 || right.parts == 0 {
				uncertain = true
				continue
			}
			fields = []string{">=" + left.version, "<=" + fields[2]}
		}
		matches, known := matchComparators(current, fields)
		if known && matches {
			return true, true
		}
		uncertain = uncertain || !known
	}
	return false, !uncertain
}

func matchComparators(current bound, fields []string) (bool, bool) {
	matches := true
	includePre := !strings.Contains(strings.SplitN(current.version, "+", 2)[0], "-")
	for _, field := range fields {
		raw := strings.TrimLeft(field, "<>=~^")
		operator := field[:len(field)-len(raw)]
		target, ok := readBound(raw)
		if !ok {
			return false, false
		}
		if target.numbers == current.numbers && strings.Contains(strings.SplitN(target.version, "+", 2)[0], "-") {
			includePre = true
		}
		matched, known := matchComparator(current, target, operator)
		if !known {
			return false, false
		}
		matches = matches && matched
	}
	return matches && includePre, true
}

func matchComparator(current, target bound, operator string) (bool, bool) {
	if target.parts == 0 {
		return operator != ">" && operator != "<", true
	}
	c := model.CompareVersions(current.version, target.version)
	// Build metadata does not affect the range's version precedence.
	if strings.SplitN(current.version, "+", 2)[0] == strings.SplitN(target.version, "+", 2)[0] {
		c = 0
	}
	upper := func(part int) bool { return model.CompareVersions(current.version, after(target, part)) < 0 }
	switch operator {
	case "", "=":
		if target.parts == 3 {
			return c == 0, true
		}
		return c >= 0 && upper(target.parts-1), true
	case "<":
		return c < 0, true
	case "<=":
		if target.parts < 3 {
			return upper(target.parts - 1), true
		}
		return c <= 0, true
	case ">":
		if target.parts < 3 {
			return !upper(target.parts - 1), true
		}
		return c > 0, true
	case ">=":
		return c >= 0, true
	case "~", "~>":
		return c >= 0 && upper(min(1, target.parts-1)), true
	case "^":
		part := 0
		for part < target.parts-1 && target.numbers[part] == 0 {
			part++
		}
		return c >= 0 && upper(part), true
	default:
		return false, false
	}
}
