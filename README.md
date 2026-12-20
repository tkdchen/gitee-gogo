# gitee-gogo

This package implements the following Gitee v5 API endpoints. All paths are
relative to `/api/v5`.

## Branches

- `GET /repos/{owner}/{repo}/branches` — `BranchesService.List`
- `GET /repos/{owner}/{repo}/branches/{branch}` — `BranchesService.Get`
- `POST /repos/{owner}/{repo}/branches` — `BranchesService.Create`

Please note that Gitee does not provide an API for deleting a branch.

## PullRequests

- `GET /repos/{owner}/{repo}/pulls` — `PullRequestsService.List`
- `POST /repos/{owner}/{repo}/pulls` — `PullRequestsService.Create`

## Repositories

- `GET /repos/{owner}/{repo}` — `RepositoriesService.Get`
- `GET /repos/{owner}/{repo}/compare/{base}...{head}` — `RepositoriesService.Compare`

## RepositoryFiles

- `GET /repos/{owner}/{repo}/raw/{path}` — `RepositoryFilesService.GetRawFile`
- `GET /repos/{owner}/{repo}/contents/{path}` — `RepositoryFilesService.GetFileInfo`
- `GET /repos/{owner}/{repo}/contents/{path}` — `RepositoryFilesService.ListDirectory`
- `POST /repos/{owner}/{repo}/contents/{path}` — `RepositoryFilesService.CreateFile`
- `PUT /repos/{owner}/{repo}/contents/{path}` — `RepositoryFilesService.UpdateFile`
- `DELETE /repos/{owner}/{repo}/contents/{path}` — `RepositoryFilesService.DeleteFile`

## Webhooks

- `GET /repos/{owner}/{repo}/hooks` — `WebhooksService.List`
- `POST /repos/{owner}/{repo}/hooks` — `WebhooksService.Create`
- `PATCH /repos/{owner}/{repo}/hooks/{id}` — `WebhooksService.Update`
- `DELETE /repos/{owner}/{repo}/hooks/{id}` — `WebhooksService.Delete`

This module is under development and is not yet suitable for production use.

## Authentication

The client authenticates against the Gitee API with a personal access token.
The token is passed to `NewClient` / `NewClientWithOptions` and is sent in the
`Authorization: token <token>` header on every request. It is never added to the
request URL or body.
