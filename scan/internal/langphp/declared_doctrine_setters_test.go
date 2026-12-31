package langphp

import (
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var doctrineSetterNames = []string{
	"disableresultcache", "distinct", "enableresultcache", "resetdqlpart", "resetdqlparts",
	"setcacheable", "setcachemode", "setcacheregion", "setfetchmode", "setfirstresult",
	"sethint", "sethydrationmode", "setlifetime", "setlockmode", "setmaxresults",
	"setquerycachelifetime", "setresultcacheid", "setresultcachelifetime", "usequerycache",
}

// TestDoctrineSetterNames checks the exact comparison independently of
// the caller's case handling. Singular and plural are separate keys.
func TestDoctrineSetterNames(t *testing.T) {
	for _, miss := range []string{"resetdqlpar", "resetdqlpartx", "resetdqlpartss", "setparameter", ""} {
		if doctrineFluent(miss) {
			t.Errorf("unexpected setter %q", miss)
		}
	}
	for _, name := range doctrineSetterNames {
		t.Run(name, func(t *testing.T) {
			for _, key := range []string{name, name, strings.ToUpper(name[:1]) + name[1:], name + "_", " " + name} {
				if doctrineFluent(key) != (key == name) {
					t.Errorf("unexpected membership for %q", key)
				}
			}
		})
	}
}

func setterReceiver(binding string, id int) phpValue {
	return phpValue{
		binding: binding, objectID: id, class: "Page",
		sqlText:         &phpValue{template: "prior"},
		sqlTextEvidence: []analysis.Evidence{{Text: "saved"}},
		sqlParams:       []phpValue{{template: "first"}, {template: "second"}},
	}
}

// TestDoctrineSetterReceivers checks both branches even if one fails.
// A miss may return the same receiver too. Check the flag separately.
func TestDoctrineSetterReceivers(t *testing.T) {
	for i, binding := range []string{"doctrine_builder", "doctrine_query"} {
		t.Run(binding, func(t *testing.T) {
			for _, name := range doctrineSetterNames {
				t.Run(name, func(t *testing.T) {
					f := phpFlow{symfony: &symfonyProject{}}
					for _, method := range []string{name, strings.ToUpper(name[:1]) + name[1:], name + "_"} {
						receiver, want := setterReceiver(binding, i+1), setterReceiver(binding, i+1)
						text := receiver.sqlText
						args := []phpValue{{template: "unused"}}
						if method == name {
							args = nil
						}
						got, ok := f.doctrineSQLCall(nil, receiver, method, nil, args)
						if ok != (method != name+"_") {
							t.Errorf("%s returned %t", method, ok)
						}
						if got.sqlText != text || receiver.sqlText != text || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(receiver, want) {
							t.Errorf("%s changed the receiver", method)
						}
					}
				})
			}
		})
	}
}

// TestDoctrineSetterScope keeps the receiver and project conditions
// separate from membership.
func TestDoctrineSetterScope(t *testing.T) {
	for _, tc := range []struct {
		name, binding string
		project       *symfonyProject
	}{
		{"disabled", "doctrine_query", nil},
		{"registry", "doctrine_registry", &symfonyProject{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := phpFlow{symfony: tc.project}
			receiver := setterReceiver(tc.binding, 1)
			got, ok := f.doctrineSQLCall(nil, receiver, "distinct", nil, nil)
			if ok || !reflect.DeepEqual(got, phpValue{}) || !reflect.DeepEqual(receiver, setterReceiver(tc.binding, 1)) {
				t.Fatal(got, ok)
			}
		})
	}
}

// TestDoctrineSetterDispatch distinguishes two receivers that have
// identical setter behavior. Only the outer reader folds case and
// only the builder can turn into a new query through getQuery.
func TestDoctrineSetterDispatch(t *testing.T) {
	for _, binding := range []string{"doctrine_builder", "doctrine_query"} {
		t.Run(binding, func(t *testing.T) {
			f := phpFlow{set: &phpSet{objects: 20}, symfony: &symfonyProject{}}
			initial := phpValue{binding: binding, objectID: 7}
			check := func(label string, got phpValue, ok bool, want phpValue, hit bool, count int) {
				t.Helper()
				if ok != hit || !reflect.DeepEqual(got, want) || f.set.objects != count {
					t.Errorf("%s got value %+v, flag %t, count %d", label, got, ok, f.set.objects)
				}
			}
			got, ok := f.doctrineORMCall(nil, initial, doctrineTarget{kind: binding}, "setMaxResults", nil, nil)
			check("direct mixed case", got, ok, initial, false, 20)
			got, ok = f.doctrineSQLCall(nil, initial, "setMaxResults", nil, nil)
			check("folded", got, ok, initial, true, 20)
			got, ok = f.doctrineSQLCall(nil, initial, "setParameter", nil, nil)
			check("earlier parameter", got, ok, initial, true, 20)
			got, ok = f.doctrineSQLCall(nil, initial, "getQuery", nil, nil)
			if binding == "doctrine_builder" {
				check("new query", got, ok, phpValue{binding: "doctrine_query", objectID: 21}, true, 21)
			} else {
				check("same query", got, ok, initial, false, 20)
			}
		})
	}
}
