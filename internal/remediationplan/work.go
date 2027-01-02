package remediationplan

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// WorkSchema is the schema identifier of the record of the work.
const WorkSchema = "zazzles.remediation.plan-work/v3"

// workWithoutEarlier is the schema before it, which is the same without Earlier. It is read, and never written.
const workWithoutEarlier = "zazzles.remediation.plan-work/v2"

// WorkLimit bounds the bytes of the record of the work, and NoteLimit the characters of a note in it.
const (
	WorkLimit = 1 << 20
	NoteLimit = 500
)

// NumberLimit is the largest number of a pull request, so that Go and a script read it alike.
const NumberLimit = 999_999_999

// AddressForm is the one form of the address of a pull request: plain HTTPS in the characters of RFC 3986, without a user,
// a query or a fragment, which could hold a token. The script of the page and the schema have it from here.
const AddressForm = `^https://[A-Za-z0-9._-]+(:[0-9]{1,5})?(/([A-Za-z0-9._~!$&'()*+,;=:@/-]|%[0-9A-Fa-f]{2})*)?$`

// NoAddress stands in the place of the address while no pull request exists.
const NoAddress = "not created yet"

// What became of a planned pull request. Planned is one that nobody began.
const (
	WorkPlanned = "planned"
	WorkOpen    = "open"
	WorkReady   = "ready"
	WorkMerged  = "merged"
	WorkClosed  = "closed"
	WorkNotMade = "not_made"
)

// The result of the tests of a pull request.
const (
	TestsPassed = "passed"
	TestsFailed = "failed"
	TestsNotRun = "not_run"
)

// TimeForm is the form of read_at: RFC 3339 in UTC. That it is a real date is asked beside it.
const TimeForm = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}([.,][0-9]+)?(Z|[+-]00:00)$`

var (
	workStates  = []string{WorkPlanned, WorkOpen, WorkReady, WorkMerged, WorkClosed, WorkNotMade}
	testResults = []string{TestsPassed, TestsFailed, TestsNotRun}
	earlierWhy  = []string{EarlierDone, EarlierReplaced, EarlierDuplicate, EarlierNotNeeded, EarlierNoOrder}
	sha256Form  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	addressForm = regexp.MustCompile(AddressForm)
	timeForm    = regexp.MustCompile(TimeForm)
	numberForm  = regexp.MustCompile(`/([0-9]{1,9})/?$`)
)

// Why an entry of an earlier plan stands in Earlier: its work ended, the plan has other steps under its ID, another entry has the
// planned pull request that does the same, the plan does not have it, or the project has no order now, so nobody knows.
const (
	EarlierDone      = "done"
	EarlierReplaced  = "replaced"
	EarlierDuplicate = "duplicate"
	EarlierNotNeeded = "not_needed"
	EarlierNoOrder   = "no_order"
)

// Work says which planned pull request became which real one, and what became of it. The remediation writes its entries, and
// Audit carries them over to a new plan. It follows one plan, by the digest of that plan's file. The page of the plan begins with a copy
// of it that has every planned pull request.
type Work struct {
	About      string        `json:"about,omitempty"` // for who changes the copy in the page
	Schema     string        `json:"schema"`
	PlanSHA256 string        `json:"plan_sha256"`
	ReadAt     string        `json:"read_at"` // when the states were read, RFC 3339 in UTC. Empty only in the page of a plan
	Projects   []WorkProject `json:"projects"`
}

// WorkProject is the work on one project of the plan. One that the plan does not have has only Earlier.
type WorkProject struct {
	Dir       string    `json:"dir"`
	Ecosystem string    `json:"ecosystem"`
	Requests  []Request `json:"requests"`
	Earlier   []Earlier `json:"earlier,omitempty"`
}

// Request is what became of the planned pull request with the ID Unit. A unit without an entry was not begun. Name and
// Title are for who reads the file, and nothing is decided from them.
type Request struct {
	Unit   string `json:"unit"`
	Name   string `json:"name,omitempty"` // as the page names it, such as "Pull request 3 of 16"
	Title  string `json:"title,omitempty"`
	State  string `json:"state"`
	Number int    `json:"number,omitempty"` // left out when the address ends with it
	URL    string `json:"url"`
	Tests  string `json:"tests"`
	Note   string `json:"note"` // of one that was not made, it says why
}

// Earlier is what became of a pull request of an earlier plan that the plan does not have, the newest first. Unit is its ID in
// that plan, and Does names what it does, so that a later plan which has the same one again is found. StatedFile is the file whose
// runtime version it changes, where the plan said it.
type Earlier struct {
	Request
	Reason     string `json:"reason"`
	Does       string `json:"does"`
	StatedFile string `json:"stated_file,omitempty"`
}

// Untouched is the entry of a planned pull request that nobody began.
func Untouched(unit string) Request {
	return Request{Unit: unit, State: WorkPlanned, URL: NoAddress, Tests: TestsNotRun}
}

// Begun says whether somebody wrote what became of a pull request.
func (r Request) Begun() bool {
	return r.State != WorkPlanned || r.Number != 0 || r.URL != NoAddress || r.Tests != TestsNotRun || r.Note != ""
}

// Made says whether a real pull request exists or existed.
func (r Request) Made() bool { return r.State != WorkPlanned && r.State != WorkNotMade }

// PR is the number of the real pull request, 0 when neither the entry nor its address has one.
func (r Request) PR() int {
	if at := numberForm.FindStringSubmatch(r.URL); r.Number == 0 && at != nil {
		number, _ := strconv.Atoi(at[1])
		return number
	}
	return r.Number
}

// Gone says whether nothing of a pull request can be merged.
func (r Request) Gone() bool { return r.State == WorkClosed || r.State == WorkNotMade }

// DecodeWork reads a saved record of the work. Its keys are read as those of a plan. What they say is asked by Check. A
// message names a key by its place, such as projects/0/requests/3/note: with a slash before it, it would read as a path of
// the machine, which Audit does not print.
func DecodeWork(data []byte) (Work, error) {
	if len(data) > WorkLimit {
		return Work{}, fmt.Errorf("it exceeds its %d-byte limit", WorkLimit)
	}
	if !json.Valid(data) {
		return Work{}, errors.New("it is not one JSON document")
	}
	keys := keyReader{tokens: json.NewDecoder(bytes.NewReader(data))}
	keys.tokens.UseNumber()
	if err := keys.value(); err != nil {
		var twice *DoubledKeyError
		if errors.As(err, &twice) {
			return Work{}, fmt.Errorf("%q is given twice", strings.TrimPrefix(twice.Place, "/"))
		}
		return Work{}, err
	}
	var head map[string]json.RawMessage
	var schema string
	if json.Unmarshal(data, &head) != nil || json.Unmarshal(head["schema"], &schema) != nil || schema != WorkSchema && schema != workWithoutEarlier {
		return Work{}, errors.New("it has another schema than " + WorkSchema)
	}
	if keys.foreign != "" {
		return Work{}, fmt.Errorf("%q is no field of %s", strings.TrimPrefix(keys.foreign, "/"), schema)
	}
	var w Work
	if err := readWhole(data, &w); err != nil {
		return Work{}, fmt.Errorf("it is no record of %s: %w", schema, err)
	}
	if at := missingList(w); at != "" {
		return Work{}, fmt.Errorf("%s has no value", strings.TrimPrefix(at, "/"))
	}
	if i := slices.IndexFunc(w.Projects, func(p WorkProject) bool { return p.Earlier != nil }); i >= 0 && schema != WorkSchema {
		return Work{}, fmt.Errorf("\"projects/%d/earlier\" is no field of %s", i, schema)
	}
	w.Schema = WorkSchema
	return w, nil
}

// Follows refuses the work of another plan than the one with these bytes.
func (w Work) Follows(plan []byte) error { return follows(w.PlanSHA256, plan) }

func follows(digest string, plan []byte) error {
	if !sha256Form.MatchString(digest) {
		return errors.New("its plan_sha256 is no SHA-256 in small letters")
	}
	if found := SHA256(plan); found != digest {
		return fmt.Errorf("it is about plan %s, and remediation-plan.json is %s", digest[:12], found[:12])
	}
	return nil
}

// SHA256 names the bytes of a plan's file, as the record of the work and the list of pull requests do.
func SHA256(plan []byte) string {
	sum := sha256.Sum256(plan)
	return hex.EncodeToString(sum[:])
}

// Check refuses work that does not fit a plan, or that says of a pull request what its state cannot have.
func (w Work) Check(r Record) error {
	if w.Schema != WorkSchema {
		return errors.New("it has another schema than " + WorkSchema)
	}
	if _, err := time.Parse(time.RFC3339, w.ReadAt); err != nil || !timeForm.MatchString(w.ReadAt) {
		return errors.New("its read_at is no time of RFC 3339 in UTC")
	}
	if !w.HasEarlier() && !slices.ContainsFunc(r.Projects, func(p Project) bool { return len(p.Units) > 0 }) {
		return errors.New("the plan has no pull request")
	}
	var planned Work
	for _, p := range r.Projects {
		of := WorkProject{Dir: p.Dir, Ecosystem: p.Ecosystem}
		for _, u := range p.Units {
			of.Requests = append(of.Requests, Request{Unit: u.ID})
		}
		planned.Projects = append(planned.Projects, of)
	}
	for _, p := range w.Projects {
		for _, request := range p.Requests {
			if of := r.otherProject(p.name(), request.Unit); of != nil {
				return fmt.Errorf("project %q (%s), unit %q: the plan has it in project %q (%s), so its entry belongs there",
					p.Dir, p.Ecosystem, request.Unit, of.Dir, of.Ecosystem)
			}
		}
	}
	return w.fits(planned)
}

// fits refuses an entry that is wrong in itself, or for which the plan has no pull request.
func (w Work) fits(planned Work) error {
	type name struct{ dir, ecosystem string }
	seen := map[name]bool{}
	taken := map[string]Request{}
	for _, p := range w.Projects {
		i := slices.IndexFunc(planned.Projects, func(of WorkProject) bool { return of.Dir == p.Dir && of.Ecosystem == p.Ecosystem })
		where := fmt.Sprintf("project %q (%s)", p.Dir, p.Ecosystem)
		switch at := (name{p.Dir, p.Ecosystem}); {
		case i < 0 && (len(p.Requests) > 0 || len(p.Earlier) == 0):
			return fmt.Errorf("%s is not in the plan", where)
		case seen[at]:
			return fmt.Errorf("%s is given twice", where)
		default:
			seen[at] = true
		}
		units := map[string]bool{}
		for _, request := range p.Requests {
			problem := request.problem()
			switch {
			case !slices.ContainsFunc(planned.Projects[i].Requests, func(of Request) bool { return of.Unit == request.Unit }):
				problem = "it is not in the plan"
			case units[request.Unit]:
				problem = "it is given twice"
			}
			units[request.Unit] = true
			for _, name := range request.names() {
				other, found := taken[name]
				if problem == "" && found && !request.sameAs(other) {
					problem = fmt.Sprintf("another unit has its %s, and not the same url, state and tests: %q", name, other.Unit)
				}
				taken[name] = request
			}
			if problem != "" {
				return fmt.Errorf("%s, unit %q: %s", where, request.Unit, problem)
			}
		}
		for _, e := range p.Earlier {
			if problem := e.problem(); problem != "" {
				return fmt.Errorf("%s, earlier unit %q: %s", where, e.Unit, problem)
			}
		}
	}
	return nil
}

// names are what tells one real pull request from another one.
func (r Request) names() []string {
	if !r.Made() {
		return nil
	}
	out := []string{fmt.Sprintf("number %d", r.PR())}
	if r.URL != "" {
		out = append(out, "address "+r.address())
	}
	return out
}

func (r Request) address() string { return strings.ToLower(strings.TrimSuffix(r.URL, "/")) }

// real says whether two entries name one real pull request, whatever they say of it.
func (r Request) real(other Request) bool {
	return r.Made() && other.Made() && r.PR() == other.PR() && r.address() == other.address()
}

// sameAs says whether two entries are about one real pull request: one can stand for several planned ones.
func (r Request) sameAs(other Request) bool {
	return r.PR() == other.PR() && r.URL == other.URL && r.State == other.State && r.Tests == other.Tests
}

func (r Request) problem() string {
	if problem := outside(word{"state", r.State, workStates}, word{"tests", r.Tests, testResults}); problem != "" {
		return problem
	}
	switch {
	case utf8.RuneCountInString(r.Note) > NoteLimit:
		return fmt.Sprintf("its note has more than %d characters", NoteLimit)
	case strings.ContainsFunc(r.Note, unicode.IsControl):
		return "its note has a control character"
	case !r.Made() && (r.Number != 0 || r.URL != NoAddress || r.Tests != TestsNotRun):
		return "it has no pull request, so it has no number, its url is \"" + NoAddress + "\" and its tests are not_run"
	case r.State == WorkNotMade && !strings.ContainsFunc(r.Note, seen):
		return "it was not made, and its note does not say why"
	case !r.Made():
		return ""
	case r.URL != "" && !addressForm.MatchString(r.URL):
		return "its address is not plain HTTPS: only ASCII characters without a space (write %20), and no user, query or fragment"
	case r.PR() < 1:
		return "it has no number, and its address does not end with one"
	case r.Number > NumberLimit:
		return fmt.Sprintf("its number is over %d", NumberLimit)
	case r.State == WorkReady && r.Tests != TestsPassed:
		return "it is ready, and its tests did not pass"
	}
	return ""
}

func (e Earlier) problem() string {
	switch {
	case !strings.ContainsFunc(e.Title, seen):
		return "it has no title"
	case !sha256Form.MatchString(e.Does):
		return "its does is no SHA-256 in small letters"
	case e.StatedFile != "" && !InProject(e.StatedFile):
		return fmt.Sprintf("its stated_file is %q", e.StatedFile)
	}
	return cmp.Or(outside(word{"reason", e.Reason, earlierWhy}), e.Request.problem())
}

// seen says whether a reader sees a character. The page leaves out the ones that do not print.
func seen(r rune) bool {
	return r != ' ' && unicode.IsPrint(r) && !unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}
