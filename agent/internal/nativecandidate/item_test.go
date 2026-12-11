package nativecandidate

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func fixtureItem() Item {
	r := fixtureRequest()
	h := strings.Repeat("a", 64)
	post := digest([]byte("updated"))
	return Item{Schema: "zazzles.native.item/v1", Run: "fixture", ID: "one", RequestID: "q-" + h, CandidateID: "n-" + h,
		Parent: r.Parent, PolicyID: r.PolicyID, Plan: Receipt{"reviewed/plan.md", h}, Spec: Receipt{"reviewed/spec.md", h}, Approval: Receipt{"reviewed/approval.json", h},
		Objective: Receipt{"objective.json", h}, BeforeID: r.BeforeID, AfterID: "s-" + post, ComparisonID: "x-" + h,
		Inputs: r.Inputs, Changes: []Change{{"package-lock.json", "lock", h, post}},
		Prerequisites: []Receipt{}, Checks: []string{"build"}, Rollback: Receipt{"reviewed/rollback.md", h}}
}

func TestCandidateItemCodec(t *testing.T) {
	item := fixtureItem()
	h, post := item.Changes[0].Before, item.Changes[0].After
	encode := func(i Item) []byte {
		b, e := json.Marshal(i)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	if _, e := DecodeItem(bytes.NewReader(encode(item))); e != nil {
		t.Fatal(e)
	}
	for _, mut := range []func(*Item){
		func(i *Item) { i.Plan.Path = "../plan" }, func(i *Item) { i.Changes[0].Path = ".env" }, func(i *Item) { i.Changes[0].After = h },
		func(i *Item) { i.Changes[0].Before = post }, func(i *Item) { i.Changes = append(i.Changes, i.Changes[0]) }, func(i *Item) { i.Approval.SHA256 = "" },
		func(i *Item) { i.Prerequisites = []Receipt{{"p", h}, {"p", h}} }, func(i *Item) { i.Checks = nil },
	} {
		var i Item
		_ = json.Unmarshal(encode(item), &i)
		mut(&i)
		if _, e := DecodeItem(bytes.NewReader(encode(i))); e == nil {
			t.Fatal("accepted invalid item binding")
		}
	}
}
