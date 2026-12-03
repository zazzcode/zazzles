package analysis

const (
	ConfigurationSource       = "configuration_source"
	ConfiguredLoggingEvidence = "configured_logging_evidence"
	ConfiguredDestination     = "configured_destination"
	ConfiguredAuthorization   = "configured_authorization"
	ConfiguredSigningKey      = "configured_signing_key"
	ConfiguredDriverPassword  = "configured_driver_password"
	ConfiguredContent         = "log_content"
	ConfiguredNonContent      = "log_non_content"
	ConfiguredURLMetadata     = "log_url_metadata"
	ConfiguredUnknownContent  = "log_unknown_content"
)

// ConfiguredLog identifies the configured-value form of sensitive-data logging.
func ConfiguredLog(u CandidateUse) bool {
	if u.Kind != "log_sink_candidate" {
		return false
	}
	for _, d := range u.Dependencies {
		if d.Source.Kind == ConfigurationSource {
			return true
		}
	}
	return false
}

func ConfiguredCredentialRole(slot string) bool {
	switch slot {
	case ConfiguredDestination, ConfiguredAuthorization, ConfiguredSigningKey, ConfiguredDriverPassword:
		return true
	}
	return false
}
