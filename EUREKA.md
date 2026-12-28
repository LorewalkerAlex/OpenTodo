# Personal downstream maintenance

This fork keeps OpenTodo's application and upstream release history, with a small external-assistant adapter for the private Eureka service. It is a personal deployment, not a second distribution.

## Branches and releases

- `main` remains the upstream default-branch history.
- `eureka` is the downstream default and deployable branch.
- Develop in short-lived branches and merge into `eureka` after the focused checks pass.
- Follow upstream stable tags, not upstream `main`. Merge an upstream tag into a `sync/upstream-vX.Y.Z` branch, review it and run the checks before merging into `eureka`.
- Tag downstream releases as `vX.Y.Z-eureka.N`, where `X.Y.Z` is the upstream baseline and `N` restarts at 1 after each upstream update.
- Never rebase or force-push shared branches or move a release tag.
- Only the `Eureka downstream` workflow is enabled in this personal fork. Upstream workflows remain in source for future merges but are disabled to avoid unrelated releases and scheduled work.

## Local development

The persistent checkout is `/srv/apps/opentodo/src`, owned by `eureka:eureka`. Its `origin` is the personal fork and `upstream` is `OpenTodoApp/OpenTodo`. Credentials, application data and local build output stay outside Git.

The focused local checks match the downstream workflow:

```sh
# Use the pinned Go and Node containers on the home server.
# See docs/README.md in the deployment directory for the current commands.
```

Production Compose uses the tagged GHCR image. A local source build is only for development and emergency verification, with a `local:*` tag that is never used as a release.

## Release

Pushing `vX.Y.Z-eureka.N` runs the focused Go/Web checks and builds linux/amd64 images:

- `ghcr.io/lorewalkeralex/opentodo:vX.Y.Z-eureka.N`
- `ghcr.io/lorewalkeralex/opentodo-echo:vX.Y.Z-eureka.N` while the temporary echo integration is still deployed

Record the image digests in the deployment directory. Do not deploy `latest`, automatically follow upstream or automatically update production. Keep the previous image digests for rollback and never restore an old database over newer data.

When Eureka replaces the temporary echo service, remove the echo image from this workflow and from production Compose in the same downstream release.
