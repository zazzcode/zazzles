package facts

// Recommendation records a coordinated action under one declaration.
type Recommendation struct {
	ID                 string                      `json:"id"`
	Controller         Edge                        `json:"controller"`
	Scope              string                      `json:"scope"`
	Actions            []RecommendationAction      `json:"actions"`
	MinimumKnown       bool                        `json:"minimum_known"`
	RequiresResolution bool                        `json:"requires_resolution"`
	Status             string                      `json:"status"`
	Coverage           string                      `json:"coverage"`
	Eligibility        string                      `json:"eligibility"`
	AdvisoryScope      string                      `json:"advisory_scope"`
	Covered            []RecommendationCopy        `json:"covered"`
	Remaining          []RecommendationCopy        `json:"remaining"`
	GapIDs             []string                    `json:"gap_ids,omitempty"`
	Reason             string                      `json:"reason,omitempty"`
	ReleaseEvidence    []RecommendationRelease     `json:"release_evidence"`
	Alternatives       []RecommendationAlternative `json:"alternatives,omitempty"`
	AlternativesReason string                      `json:"alternatives_reason,omitempty"`
	ConditionalCopies  int                         `json:"conditional_copies"`
	Evaluated          []RecommendationTrial       `json:"evaluated,omitempty"`
	searchIncomplete   bool
}

type RecommendationAction struct {
	Action        string `json:"action"`
	Package       string `json:"package"`
	Location      string `json:"location"`
	Current       string `json:"current"`
	Target        string `json:"target,omitempty"`
	Declaration   string `json:"declaration,omitempty"`
	ManifestEdits []Edge `json:"manifest_edits,omitempty"`
	ManifestEdit  bool   `json:"manifest_edit"`
	Selectors     []Edge `json:"selectors,omitempty"`
}

type RecommendationCopy struct {
	Location    string     `json:"location"`
	Record      *RecordKey `json:"record,omitempty"`
	Name        string     `json:"name"`
	Version     string     `json:"version,omitempty"`
	AdvisoryIDs []string   `json:"advisory_ids"`
	Selectors   []Edge     `json:"selectors"`
	Target      string     `json:"target,omitempty"`
	Reason      string     `json:"reason"`
}

type RecommendationRelease struct {
	Package    string            `json:"package"`
	Version    string            `json:"version"`
	Source     string            `json:"source"`
	Artifact   string            `json:"artifact,omitempty"`
	Engines    map[string]string `json:"engines,omitempty"`
	Peers      map[string]string `json:"peers,omitempty"`
	Deprecated *bool             `json:"deprecated,omitempty"`
	Support    string            `json:"support"`
}

type RecommendationAlternative struct {
	Target     string `json:"target"`
	ChangeSize string `json:"change_size"`
	Coverage   string `json:"coverage"`
	Covered    int    `json:"covered"`
	Reason     string `json:"reason,omitempty"`
}

type RecommendationTrial struct {
	Target      string   `json:"target,omitempty"`
	Status      string   `json:"status"`
	Coverage    string   `json:"coverage"`
	Eligibility string   `json:"eligibility"`
	Covered     int      `json:"covered"`
	Held        []string `json:"held,omitempty"`
}
