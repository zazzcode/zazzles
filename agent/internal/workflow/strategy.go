package workflow

// RouteKind records the pattern the Lead selected. The workflow uses it to
// open prerequisites. A later trial may establish that an ordinary route
// needs migration even though the first proposal anticipated no source edits.
type RouteKind string

const (
	DependencyOnly       RouteKind = "dependency-only"
	CallerMigration      RouteKind = "caller-migration"
	ComponentReplacement RouteKind = "component-replacement"
)

func routeKind(route string) RouteKind {
	switch route {
	case "refresh", "upgrade", "parent-upgrade", "override", "remove-unused":
		return DependencyOnly
	case "migrate", "runtime-migration":
		return CallerMigration
	case "replace", "remove-component":
		return ComponentReplacement
	default:
		return ""
	}
}
