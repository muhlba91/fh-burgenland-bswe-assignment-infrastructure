package aws_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/lib/aws"
)

func TestGitHubTrustPolicy(t *testing.T) {
	policy, err := aws.GitHubTrustPolicy("arn", "owner", "1", "repo", 2)

	require.NoError(t, err)
	assert.JSONEq(t, `{"Version":"2012-10-17","Statement":[{"Effect":"Allow",
		"Action":"sts:AssumeRoleWithWebIdentity","Principal":{"Federated":"arn"},"Condition":{
		"StringEquals":{"token.actions.githubusercontent.com:aud":"sts.amazonaws.com"},
		"StringLike":{"token.actions.githubusercontent.com:sub":"repo:owner@1/repo@2:*"}}}]}`, policy)
}

func TestGitLabTrustPolicy(t *testing.T) {
	policy, err := aws.GitLabTrustPolicy("arn", "group/sub/project")

	require.NoError(t, err)
	assert.JSONEq(t, `{"Version":"2012-10-17","Statement":[{"Effect":"Allow",
		"Action":"sts:AssumeRoleWithWebIdentity","Principal":{"Federated":"arn"},"Condition":{
		"StringEquals":{"gitlab.com:aud":"https://gitlab.com"},
		"StringLike":{"gitlab.com:sub":"project_path:group/sub/project:*"}}}]}`, policy)
}
