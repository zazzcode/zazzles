package codescan

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"time"
)

type boundCapture struct {
	capture
	request Request
	pin     Pins
	carry   []CarryResult
	holds   []Hold
}

// Compare binds and compares captures without changing their saved evidence.
func Compare(req RequestPair) (Comparison, error) {
	return compare(req, new(budget))
}

func compare(req RequestPair, b *budget) (Comparison, error) {
	if err := validateComparisonRequest(req); err != nil {
		return Comparison{}, err
	}
	before, after, holds, err := loadBoundPair(req.Before, req.After, b)
	if err != nil {
		return Comparison{}, err
	}
	if len(holds) > 0 {
		return bindingDiagnostic(holds...), nil
	}
	return compareBound(req, before, after, b)
}

// loadBoundPair shares the capture budget and reports both binding failures.
func loadBoundPair(left, right Request, b *budget) (boundCapture, boundCapture, []Hold, error) {
	before, beforeHold, err := loadBoundCapture(left, b)
	if err != nil {
		return boundCapture{}, boundCapture{}, nil, err
	}
	after, afterHold, err := loadBoundCapture(right, b)
	if err != nil {
		return boundCapture{}, boundCapture{}, nil, err
	}
	var holds []Hold
	if beforeHold != "" {
		holds = append(holds, Hold{"before", beforeHold})
	}
	if afterHold != "" {
		holds = append(holds, Hold{"after", afterHold})
	}
	return before, after, holds, nil
}

// loadBoundCapture expects a validated comparison binding and uses the caller's invocation budget.
func loadBoundCapture(req Request, b *budget) (boundCapture, string, error) {
	c, err := loadCapture(req.BundleDir, b)
	if errors.Is(err, fs.ErrNotExist) {
		return boundCapture{}, "capture_unavailable", nil
	}
	if err != nil {
		return boundCapture{}, "", err
	}
	if reason := bind(req, c); reason != "" {
		return boundCapture{}, reason, nil
	}
	pin := c.pins()
	pin.RunID, pin.ObjectiveSHA256 = nonempty(req.RunID), nonempty(req.ObjectiveSHA256)
	result := boundCapture{capture: c, request: req, pin: pin}
	result.carry, err = carry(req, pin, &result.holds, b)
	return result, "", err
}

func compareBound(req RequestPair, before, after boundCapture, b *budget) (Comparison, error) {
	holds, err := lineageHolds(before, after, b)
	if err != nil {
		return Comparison{}, err
	}
	if len(holds) > 0 {
		return bindingDiagnostic(holds...), nil
	}
	return reconcile(req, before, after, b)
}

func lineageHolds(before, after boundCapture, b *budget) ([]Hold, error) {
	if sameRepository(before, after) {
		if err := checkCarryNamespaces(before, after); err != nil {
			return nil, err
		}
		passed, err := verifyLineage(before, after, b)
		if err != nil || passed {
			return nil, err
		}
	}
	return []Hold{{"lineage", "repository_lineage_unknown"}}, nil
}

func sameRepository(before, after boundCapture) bool {
	return str(before.pin.RepositoryID) == str(after.pin.RepositoryID) &&
		str(before.manifest.Target.ObjectFormat) == str(after.manifest.Target.ObjectFormat)
}

func checkCarryNamespaces(before, after boundCapture) error {
	namespaces := map[[2]string]Pins{}
	add := func(p Pins) bool {
		key := [2]string{str(p.RepositoryID), str(p.RunID)}
		prior, exists := namespaces[key]
		if exists && !sameRunPins(prior, p) {
			return false
		}
		namespaces[key] = p
		return true
	}
	if !add(before.pin) || !add(after.pin) {
		return referenceError("comparison run pins conflict in the same namespace")
	}
	for _, side := range []boundCapture{before, after} {
		for _, item := range side.request.CarryForward {
			if !add(item.Origin) {
				return referenceError("comparison carry origin conflicts in a run namespace")
			}
		}
	}
	return nil
}

func verifyLineage(before, after boundCapture, b *budget) (bool, error) {
	base, head := str(before.pin.Revision), str(after.pin.Revision)
	if base == head {
		return str(before.pin.Tree) == str(after.pin.Tree), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := after.request.Repository
	const maxHistory = 100_000
	raw, err := gitOutput(ctx, root, "rev-list", "--ancestry-path", "--max-count=100001", base+".."+head)
	if err != nil || len(raw) == 0 {
		return false, nil
	}
	ids := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(ids) > maxHistory {
		return false, errors.New("size_limit: repository ancestry exceeds limit")
	}
	for _, id := range ids {
		if !isHex(id, len(head)) {
			return false, nil
		}
	}
	if err := b.add(len(ids)); err != nil {
		return false, err
	}
	objects, err := gitCommand(ctx, root, bytes.NewReader(raw), "cat-file", "--batch")
	if err != nil {
		return false, nil
	}
	parents := make(map[string][]string, len(ids))
	for _, id := range ids {
		var data []byte
		data, objects = lineageObject(id, objects, str(after.manifest.Target.ObjectFormat))
		if data == nil {
			return false, nil
		}
		_, fields, ok := bytes.Cut(data, []byte("\n"))
		if !ok {
			return false, nil
		}
		for bytes.HasPrefix(fields, []byte("parent ")) {
			line, rest, ok := bytes.Cut(fields, []byte("\n"))
			parent := string(bytes.TrimPrefix(line, []byte("parent ")))
			if !ok || !isHex(parent, len(head)) {
				return false, nil
			}
			if err := b.add(1); err != nil {
				return false, err
			}
			parents[id] = append(parents[id], parent)
			fields = rest
		}
	}
	return len(objects) == 0 && reachesBase(base, head, parents), nil
}

func lineageObject(id string, raw []byte, format string) ([]byte, []byte) {
	header, body, ok := bytes.Cut(raw, []byte("\n"))
	fields := strings.Fields(string(header))
	if !ok || len(fields) != 3 || fields[0] != id || fields[1] != "commit" {
		return nil, nil
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil || size < len("tree ")+len(id)+1 || size >= len(body) || body[size] != '\n' {
		return nil, nil
	}
	data := body[:size]
	tree, _, _ := bytes.Cut(data, []byte("\n"))
	if !bytes.HasPrefix(tree, []byte("tree ")) || !isHex(string(tree[len("tree "):]), len(id)) {
		return nil, nil
	}
	var h hash.Hash = sha1.New()
	if format == "sha256" {
		h = sha256.New()
	}
	_, _ = io.WriteString(h, "commit "+strconv.Itoa(size)+"\x00")
	_, _ = h.Write(data)
	if fmt.Sprintf("%x", h.Sum(nil)) != id {
		return nil, nil
	}
	return data, body[size+1:]
}

func reachesBase(base, head string, parents map[string][]string) bool {
	queue := []string{head}
	visited := map[string]bool{head: true}
	for n := 0; n < len(queue); n++ {
		for _, parent := range parents[queue[n]] {
			if parent == base {
				return true
			}
			if !visited[parent] && len(parents[parent]) != 0 {
				visited[parent] = true
				queue = append(queue, parent)
			}
		}
	}
	return false
}

func comparisonValue(v any) string {
	raw, _ := canonical(v)
	return strings.TrimSuffix(string(raw), "\n")
}

func comparisonID(req RequestPair, before, after boundCapture, edges []Relationship, review *RelationshipReview) string {
	selection := req.WorkIDs
	if selection == nil {
		selection = []string{}
	}
	fields := []any{before.pin, after.pin, selection, edges, review}
	values := []string{ComparisonSchema, comparisonAlgorithm}
	for _, value := range fields {
		values = append(values, comparisonValue(value))
	}
	values = append(values, comparisonCarryDigest(before.carry), comparisonCarryDigest(after.carry))
	return "scmp-" + framedDigest(values...)
}

func comparisonCarryDigest(rows []CarryResult) string {
	fields := make([]string, 1, len(rows)+1)
	fields[0] = "scan-comparison-carry/v1"
	for _, row := range rows {
		ref := struct {
			Origin    Pins    `json:"origin"`
			WorkID    string  `json:"work_id"`
			FindingID string  `json:"finding_id"`
			TicketRef *string `json:"ticket_ref"`
			State     string  `json:"state"`
		}{row.Origin, row.WorkID, row.FindingID, row.TicketRef, row.State}
		fields = append(fields, framedDigest(comparisonValue(ref)))
	}
	return framedDigest(fields...)
}

func selectWork(ids []string, before []identity) (map[string]bool, error) {
	if ids == nil {
		return nil, nil
	}
	selected := make(map[string]bool, len(ids))
	for _, item := range before {
		if _, ok := slices.BinarySearch(ids, item.item.WorkID); ok {
			selected[item.item.WorkID] = true
		}
	}
	if len(selected) != len(ids) {
		return nil, referenceError("selected original work is absent")
	}
	return selected, nil
}
