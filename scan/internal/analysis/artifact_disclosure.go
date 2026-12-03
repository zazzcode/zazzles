package analysis

const (
	DirectoryInventoryEvidence   = "listed_artifact_inventory"
	DirectorySensitiveEvidence   = "listed_sensitive_artifact"
	DirectoryPublicationEvidence = "listed_publication_artifact"
)

func DirectoryListingDisclosure(use CandidateUse) bool {
	return use.Configuration != nil && use.Configuration.Check == CheckDirectoryListing &&
		use.Completeness != nil && len(use.Completeness.Evidence[DirectoryInventoryEvidence]) > 0
}
