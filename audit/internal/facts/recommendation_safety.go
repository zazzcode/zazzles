package facts

// retargetedMemberRisk checks a changed parent's dependency after the coordinated search
// failed to move its formerly selected copy. That edge can no longer reuse the copy if
// its new selector excludes it. An unchanged edge still belongs to the locked residual.
func (s *coordinatedSearch) retargetedMemberRisk(node Node, selectors []Edge, changed map[string]releaseChoice, reused string) (*Introduced, string) {
	for _, edge := range selectors {
		if _, moved := changed[edge.From]; !moved || edge.Kind == "peer" {
			continue
		}
		if status, reason := s.checkSelector(node, node.Version, edge, false); status != rejected || reason != "range_excludes" {
			continue
		}
		if reuse, ok := s.graph.nodes[reused]; ok {
			if status, _ := s.checkSelector(node, reuse.Version, edge, false); status == clears {
				continue
			}
		}
		var affected *Introduced
		if s.policy.NPM {
			affected = s.affectedResolution(edge)
		} else {
			version, reason := s.singleVersionReplacement(node, selectors)
			if reason != "" {
				// The normal coordinated search already carries incompatible selectors
				// and incomplete routes as residuals. Stop this trial when we can also
				// see that resolving the changed edge in isolation would be unsafe.
				if s.affectedResolution(edge) != nil {
					return nil, reason
				}
				continue
			}
			affected = s.affectedIntroduction(node.Name, version)
		}
		if affected != nil {
			return affected, introducesAffected
		}
	}
	return nil, ""
}

// Python and Composer resolve a shared dependency to one version, using all its selectors.
func (s *coordinatedSearch) singleVersionReplacement(node Node, selectors []Edge) (string, string) {
	wanted := make([]string, 0, len(selectors))
	for _, selected := range selectors {
		_, selector := s.constraint(selected.Name, selected.Range)
		wanted = append(wanted, selector)
	}
	snapshot := s.snapshot(node)
	if !snapshot.Complete {
		return "", projectionIncomplete
	}
	version, _, reason := s.projectionVersion(node, snapshot, wanted)
	return version, reason
}

func (s *coordinatedSearch) affectedIntroduction(name, version string) *Introduced {
	if status, _ := s.proposedAdvisories(Node{Name: name}, version); status == rejected {
		return &Introduced{Name: name, Version: version, AdvisoryIDs: s.affectingIDs(name, version)}
	}
	return nil
}
