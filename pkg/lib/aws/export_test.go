package aws

// Exports of unexported identifiers for the external tests (package aws_test).

// GitHubTrustPolicy exports githubTrustPolicy.
// identityProviderArn: ARN of the identity provider.
// owner: Owner of the repository.
// ownerID: Numeric ID of the owner.
// repository: Name of the repository.
// repositoryID: Numeric ID of the repository.
func GitHubTrustPolicy(identityProviderArn, owner, ownerID, repository string, repositoryID int) (string, error) {
	return githubTrustPolicy(identityProviderArn, owner, ownerID, repository, repositoryID)
}

// GitLabTrustPolicy exports gitlabTrustPolicy.
// identityProviderArn: ARN of the identity provider.
// projectPath: Path of the project including its namespaces.
func GitLabTrustPolicy(identityProviderArn, projectPath string) (string, error) {
	return gitlabTrustPolicy(identityProviderArn, projectPath)
}
