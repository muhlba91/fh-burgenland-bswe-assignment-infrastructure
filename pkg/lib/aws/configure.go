package aws

import (
	"slices"

	"github.com/muhlba91/pulumi-shared-library/pkg/util/defaults"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/iam"
	"github.com/pulumi/pulumi-github/sdk/v6/go/github"
	"github.com/pulumi/pulumi-gitlab/sdk/v10/go/gitlab"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/rs/zerolog/log"

	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/lib/config"
	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/model/config/repository"
	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/util/feature"
	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/util/provider"
)

// Configure sets up AWS resources based on the provided configuration.
// ctx: Pulumi context for resource management.
// repositories: List of repository configurations.
// githubRepositories: list of created GitHub repositories.
// gitlabRepositories: list of created GitLab projects.
func Configure(ctx *pulumi.Context,
	repositories []*repository.Config,
	githubRepositories map[string]*github.Repository,
	gitlabRepositories map[string]*gitlab.Project,
) (map[string]*pulumi.StringOutput, error) {
	accounts := make(map[string]*pulumi.StringOutput)

	if !feature.AWS() {
		log.Info().Msg("[aws] feature is disabled, skipping aws configuration")
		return accounts, nil
	}

	providers, pErr := lookupProviders(ctx, repositories)
	if pErr != nil {
		return nil, pErr
	}

	for _, repo := range repositories {
		if !usesAWS(repo) {
			if defaults.GetOrDefault(repo.AWS, false) {
				log.Warn().
					Msgf("[aws] repository %s is disabled or has no provider, skipping its ci role", repo.Name)
			}
			continue
		}

		roleArn, iamErr := createAccountIAM(ctx, repo, providers, githubRepositories, gitlabRepositories)
		if iamErr != nil {
			log.Err(iamErr).Msgf("[aws] error creating the ci role: %s", repo.Name)
			return nil, iamErr
		}
		accounts[repo.Name] = &roleArn
	}

	return accounts, nil
}

// lookupProviders looks up the identity providers and IDs which the trust policies of the CI roles require.
// ctx: Pulumi context for resource management.
// repositories: List of repository configurations.
func lookupProviders(ctx *pulumi.Context, repositories []*repository.Config) (*identityProviders, error) {
	providers := &identityProviders{}

	useGitHub := slices.ContainsFunc(repositories, func(repo *repository.Config) bool {
		return usesAWS(repo) && provider.GitHub(repo)
	})
	if useGitHub {
		githubOidcURL := "https://" + githubIssuer
		oidc, oErr := iam.LookupOpenIdConnectProvider(ctx, &iam.LookupOpenIdConnectProviderArgs{
			Url: &githubOidcURL,
		})
		if oErr != nil {
			log.Err(oErr).Msg("[aws] error looking up the github identity provider")
			return nil, oErr
		}

		organization, orgErr := github.GetOrganization(ctx, &github.GetOrganizationArgs{
			Name:        config.Classroom.Github.Owner,
			SummaryOnly: pulumi.BoolRef(true),
		})
		if orgErr != nil {
			log.Err(orgErr).Msg("[aws] error looking up the github organization")
			return nil, orgErr
		}

		providers.githubArn = oidc.Arn
		providers.githubOwnerID = organization.Id
	}

	useGitLab := slices.ContainsFunc(repositories, func(repo *repository.Config) bool {
		return usesAWS(repo) && provider.GitLab(repo)
	})
	if useGitLab {
		url := gitlabURL
		oidc, oErr := iam.LookupOpenIdConnectProvider(ctx, &iam.LookupOpenIdConnectProviderArgs{
			Url: &url,
		})
		if oErr != nil {
			log.Err(oErr).Msg("[aws] error looking up the gitlab identity provider")
			return nil, oErr
		}

		providers.gitlabArn = oidc.Arn
	}

	return providers, nil
}

// usesAWS checks if the repository requires AWS access and exists, being enabled and hosted on GitHub or GitLab.
// repo: The configuration for the repository.
func usesAWS(repo *repository.Config) bool {
	return defaults.GetOrDefault(repo.Enabled, true) && defaults.GetOrDefault(repo.AWS, false) &&
		(provider.GitHub(repo) || provider.GitLab(repo))
}
