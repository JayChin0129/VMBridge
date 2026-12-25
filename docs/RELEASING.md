# Release engineering · VMBridge

This is the maintainer guide for building, verifying, packaging and manually
publishing VMBridge. It describes a procedure; it does not mean that a version
has already been released. One owner-authorized Ubuntu 22.04.5 check is
recorded in [VALIDATION.md](VALIDATION.md); it is not a broad support matrix.

## Scope and prerequisites

The product is currently a **Windows x64-only** Wails desktop app. Packaging
produces a Windows zip; no installer, code signing or GitHub Release is
created automatically.

For a clean build, use an x64 Windows machine with PowerShell 7, Go 1.27.5 on
`PATH`, Node 24, npm, Python 3 and the WebView2 runtime. The ignored `.tools/`
directory is a convenience for this checkout, not a fresh-clone requirement.
The first build may need network access for npm and Go modules.

Close VMBridge before running the build. `build.ps1` refuses to overwrite a
running `build/VMBridge.exe`.

## Build and test from a clean clone

From the repository root in PowerShell:

```powershell
./build.ps1
```

`build.ps1` keeps the established order: `npm ci`, front-end tests, Vite and
TypeScript build, Go tests, `go vet`, the production Go build, third-party
notices, and copying release documents into the generated `build/` directory.
Generated output belongs under `ui/dist/` and `build/`; do not edit it by hand.

The workflow runs these checks on every push and pull request through
`build.ps1`. `ui/dist` is generated and not committed, so Go steps that import
the embedded UI must run only after the front-end build. A clean build is not
proof of a live guest integration; see the validation matrix below.

### Optional Maven integration fixture

`TestMavenRun` is opt-in because it needs a JDK with `javac`/`java`, Maven,
and a **pre-populated local Maven cache**. The fixture generates a project
with empty Maven settings, enables Maven offline mode and expects these
plugins and their transitive dependencies in the default local repository:

- `maven-resources-plugin:3.3.1`
- `maven-compiler-plugin:3.13.0`
- `maven-surefire-plugin:3.5.2`
- `maven-jar-plugin:3.4.2`

For a focused local check with a helpful preflight:

```powershell
./scripts/test-maven.ps1
```

The script checks for the tools and the four plugin directories, sets
`VMBRIDGE_MAVEN=1` for its own process, and runs the focused integration test:
`go test -run '^TestMavenRun$' -count=1 -v .`. It only checks the direct plugin
directories; Maven still resolves transitive artifacts offline. It **never
downloads or installs dependencies**. If the cache is missing it stops with
instructions to populate it separately.

You can also opt in during a full build:

```powershell
./build.ps1 -IncludeMavenFixtures
```

That switch only sets the test opt-in; it does not warm the cache. To prepare
a cache, use a separately authorized, network-enabled Maven step before
running the tests, then re-run offline. Do not add dependency downloads to the
test or make a normal build depend on the network cache.

**Default CI does not run the Maven fixture.** GitHub's hosted
`windows-latest` image is not guaranteed to contain this exact offline
repository. The workflow intentionally leaves `VMBRIDGE_MAVEN` unset, so
`TestMavenRun` skips and a green CI run is not evidence that the Maven path
passed. If a prepared self-hosted runner is available, it can call
`scripts/test-maven.ps1` explicitly; that runner setup is not part of the
current workflow. Do not enable the fixture blindly on a clean hosted runner
and call it coverage.

### Boundaries not covered by this procedure

- The automated suite uses Windows tools and loopback SSH/SFTP and model
  fixtures. It does not establish real Linux login, PTY behaviour, venv/pip,
  Linux Maven, real sshd forwarding or remote signals. The manual record in
  `VALIDATION.md` currently covers one Ubuntu guest's SSH/SFTP, Python
  example loop, Environment check and CSV pull; keep broader claims manual and
  evidence-based.
- `VMBRIDGE_LIVE=1` is a separate, opt-in discovery and pre-login host-key
  check. It is not part of CI. Never automate snapshots or restore on a real
  VM.
- The suite uses the isolated intentionally failing shipping example. Do not
  run broad Python test discovery over the checkout itself.

## Package a release

After a successful build, package the preview with:

```powershell
./scripts/package-release.ps1 -Version 0.6.0
```

The default output is:

```text
build/release/VMBridge-0.6.0-windows-x64.zip
build/release/VMBridge-0.6.0-windows-x64.zip.sha256
```

The command runs `build.ps1` first unless `-SkipBuild` is supplied. Use
`-SkipBuild` only when `build/VMBridge.exe` and `build/THIRD-PARTY.txt` are
already the outputs you intend to ship (for example after signing the built
executable). A relative `-OutputDirectory` is resolved from the caller's
location; the default is `build/release` under the repository root.

```powershell
# Re-package the current build into a different directory.
./scripts/package-release.ps1 -Version 0.6.0 -SkipBuild -OutputDirectory .\dist
```

The zip has one top-level folder, `VMBridge-<version>-windows-x64/`, containing:

- `VMBridge.exe`, `THIRD-PARTY.txt`, `README.md`, `README.zh-CN.md`, `LICENSE`,
  `SECURITY.md`, `AGENTS.md` and `CHANGELOG.md`;
- `docs/` (including this guide) and `examples/`.

It is assembled from an explicit allowlist, not by zipping `build/` or the
repository. It excludes source, `ui/`, `ui/node_modules`, `.tools`, build
intermediate files, `build/design-edge`, environment/key files and local
design artifacts. The packager re-opens its archive to check required files,
the single root folder and the top-level allowlist. The adjacent `.sha256`
file contains the lowercase SHA-256 and the zip basename in the usual
`<hash>  <filename>` form. Files with the same names are replaced only after a
new archive has passed these checks.

The checksum is an integrity check for the downloaded file, not a signature.
`THIRD-PARTY.txt` is generated by `build.ps1` through `scripts/notices.ps1`;
regenerate it before packaging whenever Go or front-end dependencies change.

## Signing status

**The current preview executables are unsigned.** Neither `build.ps1` nor
`package-release.ps1` signs anything or fabricates a signature. Keep the
unsigned wording in preview release notes.

If a trusted Authenticode certificate is available in a later release, sign
`build/VMBridge.exe` manually after the clean build, verify the signature
with `Get-AuthenticodeSignature`, then package with `-SkipBuild` so the zip
contains that exact signed binary. Downloaders still need to verify the
signature and checksum themselves. Do not replace the build output after the
checksum is published.

## Tag, CI artifact and manual publication

Pushing a tag does not create a GitHub Release. The workflow has
`contents: read` and only uploads an Actions artifact; it never calls the
Releases API and requests no write permission.

Before tagging:

1. Choose the version, update the matching `CHANGELOG.md` heading and make
   sure `docs/VALIDATION.md`, `README.md` and `README.zh-CN.md` describe what was
   actually verified. The 0.6 preview is not broad evidence of real Linux
   support; the recorded check is scoped in that file.
2. From a clean worktree, run the normal build and tests. Add the Maven
   fixture only in the prepared environment described above. Review
   `git status`; do not ship unrelated edits or generated output.
3. Run the packager locally and inspect the zip contents, checksum and
   third-party notices. Sign manually first only if a trusted certificate is
   part of your release process; otherwise keep the preview clearly unsigned.
4. Commit the reviewed state and create an annotated tag whose name is
   `v` plus the version, for example `v0.6.0` or `v0.6.0-rc.1`:

   ```powershell
   git tag -a v0.6.0 -m "VMBridge 0.6.0 preview"
   git push origin v0.6.0
   ```

   Use the real release version in place of `0.6.0`. Do not move or reuse a
   public tag.

On a matching tag push, the Windows workflow:

1. validates the `v<semver>` tag shape and requires a `## <version>` heading
   in `CHANGELOG.md`;
2. builds and tests the tagged commit through `build.ps1`;
3. invokes `scripts/package-release.ps1 -SkipBuild -Version <version>`;
4. uploads only `build/release/VMBridge-*-windows-x64.zip` and its `.sha256`
   as a workflow artifact.

A non-tag push or pull request validates the build but does not upload a
release package. If the tag does not match the changelog, the tag run fails
before packaging.

After the tag workflow succeeds, a maintainer must:

1. download the artifact from that workflow run and verify its checksum
   against the adjacent `.sha256` file;
2. inspect the archive layout and required files, and review the release
   notes, validation wording, third-party notices and signing status;
3. run the Windows launch smoke check from the extracted bundle in a clean
   environment;
4. only then manually create the GitHub prerelease/release and attach the
   verified zip and checksum. This publication is always a human action; no
   automatic upload or release job is configured.

## Post-release checks

Download the assets from the published release into a new directory and
verify the checksum independently:

```powershell
$zip = '.\VMBridge-0.6.0-windows-x64.zip'
$expected = ((Get-Content "${zip}.sha256" -Raw).Trim() -split '\s+')[0].ToLowerInvariant()
$actual = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -ne $expected) { throw 'SHA-256 mismatch' }
```

Then inspect the archive before running anything:

```powershell
Add-Type -AssemblyName System.IO.Compression.FileSystem
$archive = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path $zip))
try { $archive.Entries | ForEach-Object FullName } finally { $archive.Dispose() }
```

Confirm there is exactly one `VMBridge-0.6.0-windows-x64/` root; that
`VMBridge.exe`, the two READMEs, `LICENSE`, `SECURITY.md`, `AGENTS.md`,
`CHANGELOG.md`, `THIRD-PARTY.txt`, `docs/` and `examples/` are present; and
that there is no source, `.tools`, `node_modules`, `build/design-edge`, key or
environment file. Extract to a fresh directory and confirm
`THIRD-PARTY.txt` includes the intended Go modules and front-end packages.
The zip checksum and the Windows code signature are different checks: verify
both when a signed build becomes available.

Record the published version, tag, artifact checksum and any real-guest
results in the validation record. A tag, artifact or successful checksum does
not turn unverified Linux behaviour into a verified claim.
