package repositories

import (
	"sort"
	"strings"

	"github.com/pulumi/pulumi-github/sdk/v6/go/github"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	libRepo "github.com/muhlba91/pulumi-shared-library/pkg/lib/github/repository"
	"github.com/muhlba91/pulumi-shared-library/pkg/util/defaults"

	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/lib/config"
	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/model/config/repository"
	"github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pkg/util/provider"
)

// defaultVisibility is the default visibility for GitHub repositories.
const defaultVisibility = "private"

// Create creates multiple GitHub repositories based on the provided configuration.
// ctx: The Pulumi context for resource creation.
// repositories: A slice of repository configurations to create.
// githubTeams: A map of GitHub teams for potential repository team associations.
func Create(
	ctx *pulumi.Context,
	repositories []*repository.Config,
	githubTeams map[string]*github.Team,
) (map[string]*github.Repository, error) {
	repos := make(map[string]*github.Repository)

	for _, repo := range repositories {
		if !defaults.GetOrDefault(repo.Enabled, true) || !provider.GitHub(repo) {
			continue
		}

		ghRepo, err := create(ctx, repo, githubTeams)
		if err != nil {
			return nil, err
		}
		repos[repo.Name] = ghRepo
	}

	return repos, nil
}

// create creates a single GitHub repository based on the provided configuration.
// ctx: The Pulumi context for resource creation.
// repository: The configuration for the repository to create.
// githubTeams: A map of GitHub teams for potential repository team associations.
func create(
	ctx *pulumi.Context,
	repository *repository.Config,
	githubTeams map[string]*github.Team,
) (*github.Repository, error) {
	topics := []string{
		config.Classroom.Tag,
		config.Environment,
		repository.Service,
	}
	for i, topic := range topics {
		// GitHub only accepts lowercase topics
		topics[i] = strings.ToLower(topic)
	}
	sort.Strings(topics)

	defVis := defaultVisibility
	repo, err := libRepo.Create(ctx, repository.Name, &libRepo.CreateOptions{
		Name: pulumi.Sprintf("%s-%s-%s", config.Classroom.Tag, config.Environment, repository.Name),
		Description: pulumi.Sprintf(
			"%s %s: %s repository",
			config.Classroom.Name,
			config.Environment,
			repository.Service,
		),
		EnableDiscussions: pulumi.Bool(false),
		EnableWiki:        pulumi.Bool(true),
		Topics:            topics,
		Visibility:        &defVis,
		Protected:         !defaults.GetOrDefault(repository.DeleteOnDestroy, false),
	})
	if err != nil {
		return nil, err
	}

	rsErr := createRuleset(ctx, repository, repo)
	if rsErr != nil {
		return nil, rsErr
	}

	raErr := createAccess(ctx, repository, repo, githubTeams)
	if raErr != nil {
		return nil, raErr
	}

	return repo, nil
}
