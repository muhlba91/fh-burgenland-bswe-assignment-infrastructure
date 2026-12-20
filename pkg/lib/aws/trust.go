package aws

import (
	"encoding/json"
	"fmt"
)

const (
	// githubIssuer is the host of the GitHub Actions token issuer.
	githubIssuer = "token.actions.githubusercontent.com"
	// gitlabURL is the issuer URL of the GitLab CI identity provider, which is also the audience of its ID tokens.
	gitlabURL = "https://gitlab.com"
)

// githubTrustPolicy builds the assume role policy for the CI of a GitHub repository with immutable subject claims.
// identityProviderArn: ARN of the AWS IAM Identity Provider for GitHub OIDC.
// owner: Owner of the GitHub repository.
// ownerID: Numeric ID of the owner.
// repository: Name of the GitHub repository.
// repositoryID: Numeric ID of the repository.
func githubTrustPolicy(identityProviderArn, owner, ownerID, repository string, repositoryID int) (string, error) {
	return trustPolicy(
		identityProviderArn,
		githubIssuer,
		"sts.amazonaws.com",
		fmt.Sprintf("repo:%s@%s/%s@%d:*", owner, ownerID, repository, repositoryID),
	)
}

// gitlabTrustPolicy builds the assume role policy for the CI of a GitLab project.
// identityProviderArn: ARN of the AWS IAM Identity Provider for GitLab OIDC.
// projectPath: Path of the GitLab project including its namespaces.
func gitlabTrustPolicy(identityProviderArn, projectPath string) (string, error) {
	return trustPolicy(
		identityProviderArn,
		"gitlab.com",
		gitlabURL,
		fmt.Sprintf("project_path:%s:*", projectPath),
	)
}

// trustPolicy builds an assume role policy for an OIDC identity provider.
// identityProviderArn: ARN of the AWS IAM Identity Provider.
// issuer: Host of the token issuer, which prefixes the condition keys.
// audience: Audience the token must carry.
// subject: Pattern the subject of the token must match.
func trustPolicy(identityProviderArn, issuer, audience, subject string) (string, error) {
	policy, err := json.Marshal(map[string]any{
		"Version": "2012-10-17",
		"Statement": []map[string]any{
			{
				"Effect": "Allow",
				"Action": "sts:AssumeRoleWithWebIdentity",
				"Principal": map[string]any{
					"Federated": identityProviderArn,
				},
				"Condition": map[string]any{
					"StringEquals": map[string]any{
						issuer + ":aud": audience,
					},
					"StringLike": map[string]any{
						issuer + ":sub": subject,
					},
				},
			},
		},
	})
	return string(policy), err
}
