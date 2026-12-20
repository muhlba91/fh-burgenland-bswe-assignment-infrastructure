# Hochschule Burgenland: BSWE - Assignment Infrastructure

[![Build status](https://img.shields.io/github/actions/workflow/status/muhlba91/fh-burgenland-bswe-assignment-infrastructure/pipeline.yml?style=for-the-badge)](https://github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/actions/workflows/pipeline.yml)
[![License](https://img.shields.io/github/license/muhlba91/fh-burgenland-bswe-assignment-infrastructure?style=for-the-badge)](LICENSE.md)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure/badge?style=for-the-badge)](https://scorecard.dev/viewer/?uri=github.com/muhlba91/fh-burgenland-bswe-assignment-infrastructure)

This repository contains the automation for the required assignment infrastructure for the Hochschule Burgenland "Softwaremanagent II" course using [Pulumi](http://pulumi.com).

---

## Requirements

- [mise](https://mise.jdx.dev) for the tools in `mise.toml` (see [Development](#development))

## Creating the Infrastructure

To create the services, a [Pulumi Stack](https://www.pulumi.com/docs/concepts/stack/) with the correct configuration needs to exists.

The stack requires:

- in the stack's AWS account, the IAM OIDC provider of each platform which hosts a repository with `aws: true`, created by [github-infrastructure](https://github.com/muhlba91/github-infrastructure) (`aws.account.<ACCOUNT_ID>.oidc`)

The stack can be deployed via:

```bash
pulumi up
```

## Destroying the Infrastructure

The entire infrastructure can be destroyed via:

```bash
pulumi destroy
```

**Attention**: you must set `ALLOW_REPOSITORY_DELETION="true"` as an environment variable to be able to delete repositories!

## Secrets

[fnox](https://fnox.jdx.dev) loads the secrets from Vault (`fnox.toml`). CI logs in to Vault through GitHub OIDC (repository secrets `VAULT_ADDR`, `VAULT_PATH`, `VAULT_ROLE`; Pulumi's Vault provider uses that token) and assumes the AWS CI role by OIDC. Locally (`FNOX_PROFILE=dev`) fnox adds the Pulumi token (account `muhlba91`), `GITHUB_TOKEN`, a short-lived `VAULT_TOKEN` with this repository's CI policy (the `vault` lease) and the same AWS role as CI (the `aws` lease, from your IAM Identity Center login):

```bash
aws sso login --profile ci-assume   # once per session
fnox exec -- pulumi preview --stack ws2026
```

Local overrides go into `fnox.local.toml` (gitignored).

---

## Configuration

The following section describes the configuration which must be set in the Pulumi Stack.

***Attention:*** do use [Secrets Encryption](https://www.pulumi.com/docs/concepts/secrets/#:~:text=Pulumi%20never%20sends%20authentication%20secrets,“secrets”%20for%20extra%20protection.) provided by Pulumi for secret values!

### YAML Configuration

Repositories and teams are defined in YAML format in the file `assets/data_<stack>.yml` where `<stack>` is the name of the Pulumi stack.

```yaml
---
teams:
  - name: name
    enabled: true # enables or disables the team (optional, default: true)
    deleteOnDestroy: false # deletes the team on stack destroy (optional, default: false)
    members:
      - user-a
      - user-b
repositories:
  - name: name
    enabled: true # enables or disables the repository (optional, default: true)
    service: service # the service name
    provider: github # the hosting platform, github or gitlab (optional, default: none)
    teams: # provides access to the repository
      - name: team-a
        role: developer
      - name: team-b
        role: viewer
    approvers: 1 # the number of required approvers (optional, default: 1)
    deleteOnDestroy: false # deletes the repository on stack destroy (optional, default: false)
    aws: false # creates an OIDC CI role and stores AWS_IDENTITY_ROLE_ARN and AWS_REGION, skipped without a provider (optional, default: false)
    terraform: false # creates a Terraform backend bucket
    harbor: false # creates a Harbor project and robot accounts
    requiredChecks: [] # sets required checks for the repository
```

---

## Outputs

The following outputs are available after the stack has been created:

- `aws`: a map containing the repositories with AWS access and their role ARN for authentication
- `terraform`: a map containing the repositories with Terraform backend bucket information
- `teams`: a list of all created teams
- `repositories`: a list of all created repositories
- `harbor.projects`: a list of all created Harbor projects
- `harbor.robotAccounts`: a list of all created Harbor robot accounts

GitLab CI jobs which assume an AWS role need an [ID token](https://docs.gitlab.com/ci/secrets/id_token_authentication/):

```yaml
id_tokens:
  AWS_ID_TOKEN:
    aud: https://gitlab.com
```

---

## Continuous Integration and Automations

- [GitHub Actions](https://docs.github.com/en/actions) are linting, and verifying the code.
- [Renovate Bot](https://github.com/renovatebot/renovate) is updating Go modules, and GitHub Actions.

## Development

Tool versions (Go, golangci-lint, Pulumi) are managed with [mise](https://mise.jdx.dev): run `mise trust` and `mise install` once, then use the usual commands (`make ...`, `go test ./...`, `pulumi up`).
