## What changed

Describe the problem and the focused change in this pull request.

## Why it belongs in scope

Link the issue or explain why this is part of the current Windows → existing Linux VM → reviewed run → results workflow. Note any feature that is intentionally postponed or out of scope.

## Verification

Commands actually run and their outcomes:

- [ ] `npm.cmd test` (from `ui/`)
- [ ] `npm.cmd run build` (from `ui/`)
- [ ] `go test -count=1 .`
- [ ] `go vet .`
- [ ] Not run or not applicable; explained below

Add the relevant output, skipped checks, and any manual verification. Do not claim a green CI run, a real Linux guest check, or a completed release unless it is linked and current.

## Boundary and data checks

- [ ] The change keeps file, approval, host-key, synchronization, and result-retrieval boundaries intact, or explains the reviewed boundary change.
- [ ] There are no credentials, real workspace files or paths, private keys, real VM images, or host fingerprints in the diff, tests, fixtures, or logs.
- [ ] Documentation reflects what was actually verified and distinguishes local/loopback fixtures from a real Linux guest.
- [ ] Generated output is left under `build/` or `ui/dist/`, with no release, tag, or automatic publication.
