package aws

import (
	"fmt"

	"github.com/muhlba91/pulumi-shared-library/pkg/lib/aws/iam/policy"
	"github.com/muhlba91/pulumi-shared-library/pkg/lib/aws/iam/role"
	"github.com/muhlba91/pulumi-shared-library/pkg/lib/random"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/iam"
	"github.com/pulumi/pulumi-github/sdk/v6/go/github"
	"github.com/pulumi/pulumi-gitlab/sdk/v10/go/gitlab"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/lib/config"
	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/model/config/repository"
	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/util/secret"
)

// identityProviders holds the values which the trust policies of the CI roles require.
type identityProviders struct {
	githubArn     string
	githubOwnerID string
	gitlabArn     string
}

// createAccountIAM creates AWS IAM roles for Continuous Integration for the specified repository account.
// ctx: Pulumi context for resource management.
// repository: The configuration of the repository for which to create the IAM role.
// providers: Identity providers and IDs for the trust policy.
// githubRepositories: Map of created GitHub repositories to ensure the repository exists before creating IAM roles.
// gitlabRepositories: Map of created GitLab projects to ensure the project exists before creating IAM roles.
func createAccountIAM(ctx *pulumi.Context,
	repository *repository.Config,
	providers *identityProviders,
	githubRepositories map[string]*github.Repository,
	gitlabRepositories map[string]*gitlab.Project,
) (pulumi.StringOutput, error) {
	tags := config.CommonLabels()
	tags["organization"] = "fh-burgenland-bswe"

	truncatedRepository := repository.Name[:min(maxRepositoryLength, len(repository.Name))]

	postfix, pfErr := random.CreateString(
		ctx,
		fmt.Sprintf("random-string-aws-iam-role-%s", repository.Name),
		&random.StringOptions{
			Length:  postfixLength,
			Special: false,
		},
	)
	if pfErr != nil {
		return pulumi.StringOutput{}, pfErr
	}

	trustDoc, tpErr := assumeRolePolicy(repository, providers, githubRepositories, gitlabRepositories)
	if tpErr != nil {
		return pulumi.StringOutput{}, tpErr
	}

	ciRole, cirErr := createRole(ctx, repository.Name, trustDoc, tags, truncatedRepository, postfix.Text)
	if cirErr != nil {
		return pulumi.StringOutput{}, cirErr
	}
	if polErr := createPolicy(ctx, repository.Name, ciRole, tags, truncatedRepository, postfix.Text); polErr != nil {
		return pulumi.StringOutput{}, polErr
	}

	arnErr := secret.WriteUnmasked(
		ctx,
		repository,
		githubRepositories,
		gitlabRepositories,
		"AWS_IDENTITY_ROLE_ARN",
		ciRole.Arn,
	)
	if arnErr != nil {
		return pulumi.StringOutput{}, arnErr
	}
	regErr := secret.WriteUnmasked(
		ctx,
		repository,
		githubRepositories,
		gitlabRepositories,
		"AWS_REGION",
		pulumi.String(config.AWSDefaultRegion),
	)
	if regErr != nil {
		return pulumi.StringOutput{}, regErr
	}

	return ciRole.Arn, nil
}

// assumeRolePolicy builds the assume role policy for the platform which hosts the repository.
// repository: The configuration of the repository.
// providers: Identity providers and IDs for the trust policy.
// githubRepositories: Map of created GitHub repositories.
// gitlabRepositories: Map of created GitLab projects.
func assumeRolePolicy(
	repository *repository.Config,
	providers *identityProviders,
	githubRepositories map[string]*github.Repository,
	gitlabRepositories map[string]*gitlab.Project,
) (pulumi.StringOutput, error) {
	if project, exists := gitlabRepositories[repository.Name]; exists {
		doc, _ := project.PathWithNamespace.ApplyT(func(path string) (string, error) {
			return gitlabTrustPolicy(providers.gitlabArn, path)
		}).(pulumi.StringOutput)
		return doc, nil
	}

	if repo, exists := githubRepositories[repository.Name]; exists {
		doc, _ := pulumi.All(repo.Name, repo.RepoId).ApplyT(func(args []any) (string, error) {
			name, _ := args[0].(string)
			id, _ := args[1].(int)
			return githubTrustPolicy(
				providers.githubArn,
				config.Classroom.Github.Owner,
				providers.githubOwnerID,
				name,
				id,
			)
		}).(pulumi.StringOutput)
		return doc, nil
	}

	return pulumi.StringOutput{}, fmt.Errorf("repository %q was not created on github or gitlab", repository.Name)
}

// createRole creates an AWS IAM role for Continuous Integration for the specified repository account.
// ctx: Pulumi context for resource management.
// repository: The name of the repository.
// trustDoc: The trust policy of the role.
// tags: Tags to be applied to the IAM role.
// truncatedRepository: Truncated name of the repository for naming purposes.
// ciPostfix: Random postfix for ensuring unique role names.
func createRole(ctx *pulumi.Context,
	repository string,
	trustDoc pulumi.StringInput,
	tags map[string]string,
	truncatedRepository string,
	ciPostfix pulumi.StringOutput,
) (*iam.Role, error) {
	return role.Create(ctx, repository, &role.CreateOptions{
		Name:             pulumi.Sprintf("%s-%s", truncatedRepository, ciPostfix),
		Description:      pulumi.Sprintf("%s GitHub Repository: %s", config.Classroom.Name, repository),
		AssumeRolePolicy: trustDoc,
		Labels:           tags,
	})
}

// createPolicy creates an AWS IAM policy for Continuous Integration for the specified repository account.
// ctx: Pulumi context for resource management.
// repository: The name of the GitHub repository.
// ciRole: The IAM role to attach the policy to.
// tags: Tags to be applied to the IAM role.
// truncatedRepository: Truncated name of the repository for naming purposes.
// ciPostfix: Random postfix for ensuring unique role names.
func createPolicy(ctx *pulumi.Context,
	repository string,
	ciRole *iam.Role,
	tags map[string]string,
	truncatedRepository string,
	ciPostfix pulumi.StringOutput,
) error {
	allow := "Allow"
	policyDoc, polErr := iam.GetPolicyDocument(ctx, &iam.GetPolicyDocumentArgs{
		Statements: []iam.GetPolicyDocumentStatement{
			{
				Effect:  &allow,
				Actions: []string{"s3:*"},
				Resources: []string{
					fmt.Sprintf("arn:aws:s3:::bswe-%s-%s-*", config.Classroom.Tag, config.Environment),
					fmt.Sprintf("arn:aws:s3:::bswe-%s-%s-*/*", config.Classroom.Tag, config.Environment),
				},
			},
			{
				Effect:  &allow,
				Actions: []string{"cloudfront:*"},
				Resources: []string{
					fmt.Sprintf("arn:aws:cloudfront::%s:distribution/*", config.AWSAccountID),
					fmt.Sprintf("arn:aws:cloudfront::%s:origin-access-identity/*", config.AWSAccountID),
					fmt.Sprintf("arn:aws:cloudfront::%s:origin-request-policy/*", config.AWSAccountID),
					fmt.Sprintf("arn:aws:cloudfront::%s:response-headers-policy/*", config.AWSAccountID),
					fmt.Sprintf("arn:aws:cloudfront::%s:origin-access-control/*", config.AWSAccountID),
				},
			},
		},
	})
	if polErr != nil {
		return polErr
	}

	ciPolicy, cipolErr := policy.Create(ctx, repository, &policy.CreateOptions{
		Name:        pulumi.Sprintf("%s-%s", truncatedRepository, ciPostfix),
		Description: pulumi.Sprintf("%s GitHub Repository: %s", config.Classroom.Name, repository),
		Policy:      pulumi.String(policyDoc.Json),
		Labels:      tags,
	})
	if cipolErr != nil {
		return cipolErr
	}

	_, paErr := role.CreatePolicyAttachment(ctx, repository, &role.CreatePolicyAttachmentOptions{
		Roles:     pulumi.StringArray{ciRole.Name},
		PolicyArn: ciPolicy.Arn,
		PulumiOptions: []pulumi.ResourceOption{
			pulumi.DependsOn([]pulumi.Resource{ciRole, ciPolicy}),
		},
	})
	return paErr
}
