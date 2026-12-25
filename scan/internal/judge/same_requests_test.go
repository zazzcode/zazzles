package judge

import "testing"

func TestSameModuleRequests(t *testing.T) {
	a, b := []byte("A"), []byte("B")
	sent := [][]byte{a, b}
	if sameModuleRequests(map[string][]byte{"first": a, "second": a}, sent) {
		t.Error("one sent body matched two traces")
	}
	if !sameModuleRequests(map[string][]byte{"first": b, "second": a}, sent) {
		t.Error("reordered bodies should match")
	}
}

// sameModuleRequests reports whether the traces hold exactly the bodies that were sent, each as often as it was sent.
func sameModuleRequests(traces map[string][]byte, sent [][]byte) bool {
	if len(traces) != len(sent) {
		return false
	}
	remaining := make(map[string]int, len(sent))
	for _, body := range sent {
		remaining[string(body)]++
	}
	for _, body := range traces {
		key := string(body)
		if remaining[key] == 0 {
			return false
		}
		remaining[key]--
	}
	return true
}
