package remediationplan

// IfSetAccepted is the condition of a set of versions of which the package manager can refuse a part.
const IfSetAccepted = "if the package manager accepts the set"

// WhenMerged says when a plan fixes what it says that it fixes. whole is for a plan that is done as a whole, and
// options for one of which you choose an option. The page of the plan and the report of Audit use these same words.
func WhenMerged(whole, options bool) string {
	switch {
	case whole && options:
		return "when every planned pull request, or every one of the option that you choose, is merged and holds"
	case options:
		return "when every pull request of the option that you choose is merged and holds"
	}
	return "when every planned pull request is merged and holds"
}

// CanBeRefused says that the plan of a project is a set of versions with a part because of which the package manager
// can refuse the whole set.
func (p Project) CanBeRefused() bool {
	return p.NoPlan == nil && p.Beside != nil && p.Beside.Set != nil && len(p.Beside.Set.NotChecked) > 0
}
