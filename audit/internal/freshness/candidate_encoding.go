package freshness

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

// EncodeCandidateSnapshot encodes normalized inputs within the run evidence limit. Only
// unknown values are left out: a member whose value is null is not written, while a
// known-empty map or list is written as {} or []. A release field that a full release manifest
// omitted is written as known-empty, so omitted_fields is not written.
func EncodeCandidateSnapshot(snapshot CandidateSnapshot) ([]byte, error) {
	data, err := json.Marshal(knownEmptySnapshot(snapshot))
	if err != nil {
		return nil, err
	}
	data = dropNullMembers(data)
	if len(data) > CandidateEvidenceBytes {
		return nil, errors.New("candidate evidence exceeds size limit")
	}
	return data, nil
}

// encodeLegacyCandidateSnapshot is the encoding builds before Audit 13.02 wrote: explicit
// nulls and omitted_fields lists. Old files are checked against it.
func encodeLegacyCandidateSnapshot(snapshot CandidateSnapshot) ([]byte, error) {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	if len(data) > CandidateEvidenceBytes {
		return nil, errors.New("candidate evidence exceeds size limit")
	}
	return data, nil
}

// knownEmptySnapshot returns the snapshot with every omitted release field made known-empty,
// which is how the evaluator reads an omitted field. Shared maps are copied, not changed.
func knownEmptySnapshot(snapshot CandidateSnapshot) CandidateSnapshot {
	out := snapshot
	out.Packages = make(map[string]CandidatePackage, len(snapshot.Packages))
	for name, pkg := range snapshot.Packages {
		if pkg.Releases != nil {
			releases := make(map[string]CandidateRelease, len(pkg.Releases))
			for version, release := range pkg.Releases {
				releases[version] = knownEmptyRelease(release)
			}
			pkg.Releases = releases
		}
		out.Packages[name] = pkg
	}
	// An inspected archive names the digest of its release record; it follows the record.
	out.Artifacts = make(map[string]CandidateArchive, len(snapshot.Artifacts))
	for key, archive := range snapshot.Artifacts {
		if at := strings.LastIndex(key, "@"); at > 0 {
			before, known := snapshot.Packages[key[:at]].Releases[key[at+1:]]
			if known && len(before.OmittedFields) != 0 && archive.ReleaseSHA256 == candidateReleaseDigest(before) {
				archive.ReleaseSHA256 = candidateReleaseDigest(out.Packages[key[:at]].Releases[key[at+1:]])
			}
		}
		out.Artifacts[key] = archive
	}
	return out
}

func knownEmptyRelease(release CandidateRelease) CandidateRelease {
	for _, field := range release.OmittedFields {
		switch field {
		case "bundled":
			release.Bundled = []string{}
		case "dependencies":
			release.Dependencies = map[string]string{}
		case "deprecated":
			no := false
			release.Deprecated = &no
		case "engines":
			release.Engines = map[string]string{}
		case "optional_dependencies":
			release.OptionalDependencies = map[string]string{}
		case "overrides":
			release.Overrides = map[string]string{}
		case "peer_dependencies":
			release.PeerDependencies = map[string]string{}
		}
	}
	release.OmittedFields = nil
	return release
}

// dropNullMembers removes every object member whose value is null from compact JSON, as
// encoding/json writes it. Array elements are kept.
func dropNullMembers(data []byte) []byte {
	out := make([]byte, 0, len(data))
	// memberStart is where the current object member (with its leading comma) begins in out.
	memberStart := -1
	inString, escaped := false, false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			out = append(out, c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{':
			out = append(out, c)
			memberStart = len(out)
			continue
		case ',':
			memberStart = len(out)
		case 'n':
			if memberStart >= 0 && len(out) > 0 && out[len(out)-1] == ':' && bytes.HasPrefix(data[i:], []byte("null")) {
				out = out[:memberStart]
				i += len("null") - 1
				// A dropped first member leaves the next member's comma to remove.
				if len(out) > 0 && out[len(out)-1] == '{' && i+1 < len(data) && data[i+1] == ',' {
					i++
				}
				continue
			}
		case '[':
			memberStart = -1
		}
		out = append(out, c)
	}
	return out
}
