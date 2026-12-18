# ADR 0015: Keyless deploys: GitHub OIDC, an execution-role split, an immutable-ID subject

Status: Accepted (18 Dec 2026)

## Context

The pipeline must deploy without long-lived AWS keys, and a compromised or mistaken workflow must not be able to create arbitrary resources or roles.

## Decision

A small bootstrap stack (`infra/bootstrap.yaml`, deployed once by an administrator) creates the OIDC provider, an artifacts bucket and two roles. `GitHubDeployRole` is the only identity GitHub Actions can become. Its trust policy uses `StringEquals` on the audience and on the subject `repo:<owner>@<owner-id>/<repo>@<repo-id>:environment:production`: exactly this repository and exactly the `production` environment, which only accepts deployments from `main`. It can ask CloudFormation to deploy the one named stack through change sets, read and write the package bucket, upload the site to the web bucket and invalidate the CloudFront cache, and pass one role, `CfnExecutionRole`, to CloudFormation only. `CfnExecutionRole` is assumed by the CloudFormation service (with a confused-deputy account condition) and is scoped to resources named `recovery-quiz-*`; it may manage only roles with that prefix. So GitHub never creates resources itself.

## Alternatives considered

- Long-lived access keys in GitHub secrets. Rejected: a leaked key works from anywhere, forever.
- Trusting the branch ref (`repo:owner/repo:ref:refs/heads/main`). Rejected: a job that declares an environment gets an environment subject instead; trusting the environment, which itself accepts only `main`, is what actually matched.
- Trusting the repository by name. Rejected, see below.

## Consequences

- The numeric IDs in the subject are stronger than names. A repository deleted and re-created under the same name gets a new ID, so it can never inherit the trust. CloudTrail showed GitHub's real subject carries these IDs.
- Changing the bootstrap stack needs an administrator by hand, before the change that needs it merges: the pipeline's role cannot edit its own permissions (`infra/README.md`).
