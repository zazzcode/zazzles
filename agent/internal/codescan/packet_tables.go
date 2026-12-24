package codescan

// This file holds the rows of the tables that the items of a packet v2
// response share. Every list that can be cut stands beside its total and the
// number left out.

type contextTables struct {
	CardsRecorded     bool
	FunctionsRecorded bool
	ContextComplete   bool
	Members           []packetMemberV2
	Entries           []packetEntryV2
	Locations         []location
	Places            []packetPlaceV2
	Sites             []packetSiteV2
	Groups            []packetRosterV2
	Functions         []packetFunctionV2
	Cards             []packetCardV2
	Applications      []packetApplicationV2
	SettingGroups     []packetSettingGroupV2
	RepairOrder       []packetRepairV2
	Protections       []packetProtection
	// HoldTriggers holds each distinct trigger of the items' holds once, in
	// order of first use; a hold names its triggers by position.
	HoldTriggers []HoldTrigger
	// The registered functions (packet_registrations.go), null for a report without any.
	Registrations        []packetRegistration
	Objects              []packetObject
	RegistrationContext  []packetRegistered
	RegistrationsOmitted *int
}

// packetHoldV2 is a hold of a packet v2 item: packet v1's hold, with each
// trigger as its position in hold_triggers, in the same order.
type packetHoldV2 struct {
	Subject  string `json:"subject"`
	Reason   string `json:"reason"`
	Triggers []int  `json:"triggers"`
}

type packetMemberV2 struct {
	WorkID           string `json:"work_id"`
	FindingID        string `json:"finding_id"`
	UseID            string `json:"use_id"`
	EntryID          string `json:"entry_id"`
	Status           string `json:"status"`
	Kind             string `json:"kind"`
	Type             string `json:"type"`
	CallerDefinition *int   `json:"caller_definition"`
	Operation        *int   `json:"operation"`
	Selected         bool   `json:"selected"`
	packetCheckAnswer
	StatusFromAssessment bool `json:"status_from_assessment"`
}

type packetEntryV2 struct {
	descriptorEntry
	Registration *int          `json:"registration"`
	Access       *packetAccess `json:"access"`
	// RegistrationIDs is null for an entry that is only context, and for a report
	// without registered functions.
	RegistrationIDs []string `json:"registration_ids"`
	// PrefixUnread says that the path can lack a prefix, at the call that hands the
	// route's router to code that was not read. Left out when the report has no such fact.
	PrefixUnread *packetPrefixUnread `json:"prefix_unread,omitempty"`
}

type packetPrefixUnread struct {
	Text     string `json:"text"`
	Location *int   `json:"location"`
}

type packetPlaceV2 struct {
	ID               string             `json:"id"`
	Role             string             `json:"role"`
	EvidenceKind     string             `json:"evidence_kind"`
	Title            string             `json:"title"`
	Location         *int               `json:"location"`
	Entries          []packetPlaceEntry `json:"entries"`
	EntriesTotal     int                `json:"entries_total"`
	EntriesOmitted   int                `json:"entries_omitted"`
	Outcomes         map[string]int     `json:"outcomes"`
	RecordsByOutcome map[string]int     `json:"records_by_outcome"`
	Members          []int              `json:"members"`
	MembersTotal     int                `json:"members_total"`
	MembersOmitted   int                `json:"members_omitted"`
	SiblingsWithout  []string           `json:"siblings_without"`
}

type packetPlaceEntry struct {
	EntryID         string  `json:"entry_id"`
	InputSourceHere *string `json:"input_source_here"`
}

type packetSiteV2 struct {
	Location       *int  `json:"location"`
	Members        []int `json:"members"`
	MembersTotal   int   `json:"members_total"`
	MembersOmitted int   `json:"members_omitted"`
}

type packetRosterV2 struct {
	Representative *int  `json:"representative"`
	Members        []int `json:"members"`
	MembersTotal   int   `json:"members_total"`
	MembersOmitted int   `json:"members_omitted"`
}

type packetFunctionV2 struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Location     *int    `json:"location"`
	CardID       *string `json:"card_id"`
	OtherMembers []int   `json:"other_members"`
	OtherTotal   int     `json:"other_total"`
	OtherOmitted int     `json:"other_omitted"`
}

// packetReach is who stands behind a card, an application or a setting
// group. The totals and outcomes cover the whole report, whatever the list
// left out.
type packetReach struct {
	EntryIDs       []string       `json:"entry_ids"`
	EntriesTotal   *int           `json:"entries_total"`
	EntriesOmitted int            `json:"entries_omitted"`
	Kinds          map[string]int `json:"kinds"`
	Outcomes       map[string]int `json:"outcomes"`
}

type packetCardV2 struct {
	ID           string       `json:"id"`
	FunctionID   *string      `json:"function_id"`
	RegisteredIn registeredIn `json:"registered_in,omitempty"`
	PlaceIDs     []string     `json:"place_ids"`
	packetReach
	EntrySources    map[string][]string `json:"entry_sources"`
	CountSources    []string            `json:"count_sources"`
	EntriesBySource map[string]int      `json:"entries_by_source"`
	Problems        []packetCardProblem `json:"problems"`
}

type packetCardProblem struct {
	Key       string         `json:"key"`
	PlaceID   string         `json:"place_id"`
	Type      string         `json:"type"`
	StartLine int            `json:"start_line"`
	Worst     string         `json:"worst"`
	Outcomes  map[string]int `json:"outcomes"`
	// Records counts every record of the problem; WorkIDs lists those that
	// this response holds a row for.
	Records int      `json:"records"`
	WorkIDs []string `json:"work_ids"`
}

type packetApplicationV2 struct {
	ID   string `json:"id"`
	Root string `json:"root"`
	packetReach
}

type packetSettingGroupV2 struct {
	ID            string   `json:"id"`
	Kind          string   `json:"kind"`
	ApplicationID *string  `json:"application_id"`
	Qualifiers    []string `json:"qualifiers"`
	Worst         string   `json:"worst"`
	Records       int      `json:"records"`
	packetReach
}

type packetRepairV2 struct {
	Kind            string         `json:"kind"`
	ID              string         `json:"id"`
	Rank            int            `json:"repair_rank"`
	PlaceKind       *string        `json:"place_kind"`
	Worst           string         `json:"worst"`
	EntriesActive   *int           `json:"entries_active"`
	EntriesTotal    *int           `json:"entries_total"`
	ImpactEntries   *int           `json:"impact_entries"`
	CountSources    []string       `json:"count_sources"`
	EntriesBySource map[string]int `json:"entries_by_source"`
	EntryID         *string        `json:"entry_id"`
	FunctionID      *string        `json:"function_id"`
	WorkIDs         []string       `json:"work_ids"`
}
