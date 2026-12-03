package analysis

const (
	DirectoryInventoryEvidence   = "listed_artifact_inventory"
	DirectorySensitiveEvidence   = "listed_sensitive_artifact"
	DirectoryPublicationEvidence = "listed_publication_artifact"
	DocumentContentEvidence      = "rendered_document_content"
	DocumentSensitiveEvidence    = "rendered_sensitive_content"
)

func DirectoryListingDisclosure(use CandidateUse) bool {
	return use.Configuration != nil && use.Configuration.Check == CheckDirectoryListing &&
		use.Completeness != nil && len(use.Completeness.Evidence[DirectoryInventoryEvidence]) > 0
}

func RenderedDocumentDisclosure(use CandidateUse) bool {
	return use.Exposure != nil && use.Exposure.Subject == ExposureRenderedDocument
}
