# Changelog

## 0.6.0 preview — focused scope (unreleased)

This entry describes the in-development, unreleased 0.6.0 focused preview on
`refocus/v0.6-core`. The public `main` branch remains 0.5.0. Nothing here is a
release or verification claim; see [docs/VALIDATION.md](docs/VALIDATION.md).

### Added

- A focused first-run path built around a local project or bundled sample, an
  existing Linux VM, and a read-only Environment check (Doctor) of host and
  active-connection capabilities.
- The bundled shipping example now runs three unittest checks directly. Its
  intentional boundary failure exits 1; after the user fixes the local file and
  reruns, a successful run exits 0 and writes `output/shipping.csv` for review
  and retrieval. A failed new run setup is saved so it can be retried.
- Structured run setups with a Python-first workflow: interpreter and
  virtual-environment checks, optional approved dependency installation, a
  visible step plan, bounded logs, exit status, and separate result retrieval.
- Local workspace review for small UTF-8 text files, including diffs, backups
  before replacement, and a reviewed path for tracked guest-side text changes.
- Windows DPAPI protection for workspace data, Credential Manager storage for
  long-lived secrets, and an AI-off-by-default policy with an explicit
  outbound review.
- Optional single-shot text diagnosis (`AssistOnce`) for text the user explicitly
  supplies. It returns text only and has no automatic tool execution.

### Changed

- The focused preview is a controlled execution and acceptance layer, not a
  general-purpose AI workspace. The core flow is: local project, reviewed
  sync, structured run setup, logs and exit status, reviewed results.
- Python is the flagship workflow. Maven and custom script run setups move to
  secondary paths; Windows Maven/Wrapper packaging is deferred.
- The default interface no longer presents a terminal or direct command
  execution. The supported renderer binding (`PublicAPI`) does not expose the
  legacy terminal or direct-command methods; their old engine code remains
  outside the supported surface.

### Cut from the default preview

- General-purpose in-app AI chat and agent modes, model-driven profile drafts,
  and automatic tool execution.
- Conversation history, VM and environment memory, and thread management.
- VM metrics, selected-service checks, and temporary SSH service forwarding.
- VMware snapshot and restore workflows, and snapshot controls in the default
  interface.

### Preserved

- Three-way sync conflict protection, no deletion propagation, first-upload
  review, host-key verification, per-account VM and project identity, pinned
  Windows file handles, canonical-path checks, backups, and bounded output.
- Local tests and loopback fixtures for the Windows-side workflow, plus one
  owner-authorized Ubuntu 22.04.5 guest check of real SSH/SFTP, the shipping
  failure → reviewed fix → passing rerun and CSV pull. That single check is not
  a support matrix; details and remaining gaps are in
  [docs/VALIDATION.md](docs/VALIDATION.md).

## 0.5.0

- Persistent Windows and guest folder pairs, root ignore files, incremental push and conflict detection.
- Review a guest text diff and pull a tracked fix with a local backup.
- Run approved project commands without a model, inspect exit status and draft an AI request from the result.
- Embedded Python shipping example with a deliberately failing boundary test.

## 0.4.0

- Configurable task limits, context compression, continuation and approval policies.

## 0.3.0

- Confirmed local thread and project deletion, preserving detached restore handles.
- Windows folder drop to existing projects and new project creation with upload review.

## 0.2.0

- Project folders, reviewed Windows-to-guest SFTP uploads and test prompts.
- Resumable conversations with per-turn task details and legacy history support.

## 0.1.0 — local Windows preview

- VMware Workstation discovery, SSH login, fingerprint verification, reconnect and an independent xterm.js terminal.
- VM-scoped memory, recent task summaries and opt-in summary reuse.
- OpenAI-compatible streaming, tool calls, Chat, Assist and exact-action Agent permissions.
- Experimental task-linked snapshots and typed restore confirmation.
- Chinese and English UI, themes, portable Windows build, local integration fixtures and Windows CI definition.

See docs/VALIDATION.md for the distinction between implemented and verified behavior.
