# Changelog

All notable changes to Conch are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.28] - 2026-12-14
### Added
- Compatible clients can probe a direct transfer route before staging a file.
  A trusted destination can fetch each chunk using a single-use encrypted read.
  If the probe fails, clients can still relay the file.

### Changed
- Linux and Windows installers show setup progress, manage PATH and start the
  service by default. Use the existing no-start option to skip startup.

### Compatibility
- Upgrade the servers at both ends before enabling direct transfers in a client.
  Existing clients and older servers can continue using relayed transfers.
  Delegate reads only to trusted destinations. Each grant lets the destination
  read that chunk and its path without sharing a persistent source credential.

## [1.0.27] - 2026-11-24
### Changed
- Foreground shell executions that exceed `timeout_ms` are no longer killed. The
  server emits a `backgrounded` SSE event carrying the job id, releases the
  foreground response, and keeps the process tree running as a durable job until
  the runtime cap. This matches the wait-budget semantics of other coding agents
  and removes surprise termination of long builds started in the foreground.
- `timeout_ms` on `shell_execute` now means the foreground wait budget;
  `timeout_ms` on `shell_start` remains the runtime cap at which the process
  tree is killed. Background jobs clamp `timeout_ms` to the runtime cap.
- `CONCH_MAX_JOB_TIMEOUT_SECONDS` now defaults to 1800 seconds (30 minutes) with
  a hard maximum of 7200 seconds (2 hours), down from a 24 hour default. Job
  output retention is unchanged.
- Job state `timed_out` is reported separately from `failed`. Foreground jobs
  that were backgrounded and later hit the runtime cap settle as `timed_out`
  without an exit code; genuine process or spawn failures still report `failed`.
### Added
- Capability flag `foreground_backgrounding` so clients can detect wait-budget
  semantics instead of guessing from the version string.
- The MCP transport parses the `backgrounded` event and `shell_execute` reports
  the surviving job id with instructions to poll `shell_job_get` or stop the job
  with `shell_job_stop`.
### Compatibility
- Older clients that do not know the `backgrounded` SSE event fail closed on
  foreground timeouts instead of waiting for a completion that already arrived.
  Upgrade Agora together with or before the servers it talks to.

## [1.0.26] - 2026-11-17
### Added
- Add authenticated binary file transfer endpoints for bounded source reads,
  private destination staging, SHA-256 and size verification, atomic publication,
  status reconciliation and cancellation cleanup. Transfers support regular files
  up to 1 GiB in 256 KiB chunks, without exposing binary bodies to model context.
- Retain up to 64 process-local transfer receipts for 15 idle minutes and remove
  journaled abandoned staging at startup. Uncertain mutations are reconciled through
  status queries rather than automatically replayed.
### Fixed
- Use Linux `renameat2(RENAME_NOREPLACE)` for atomic no-overwrite publication,
  including Android environments that prohibit hard links. Fall back to atomic
  hard linking only when the rename operation is unsupported; unsupported
  filesystems fail without a check-then-overwrite fallback.
- Reject destinations that collide with their transfer staging path, including
  case-insensitive Windows names, before creating files, journals or receipts.
### Compatibility
- Upgrade Conch servers before enabling binary transfers in Agora. Existing clients,
  configurations, credentials and encrypted transport remain compatible; clients
  must probe transfer capabilities and never fall back to plaintext or replay an
  uncertain mutation. This HTTP API does not add a `conch-mcp` tool.
- Destination parents must exist and overwrite is disabled by default. Sources are
  retained; destination filesystems must support atomic no-overwrite publication
  or explicit atomic replacement. Status receipts do not survive server restart,
  so an unavailable receipt after an uncertain commit requires destination inspection.

## [1.0.25] - 2026-10-31
### Fixed
- Reject encrypted HTTP response bytes arriving after the authenticated terminal
  frame, including delayed trailing data. Require completion of the outer HTTP
  response body while retaining connection reuse and cancellation behavior.
- Propagate encrypted HTTP flush failures through response-controller wrappers to
  streaming applications. Preserve the first failure and stop later frames so
  disconnected or slow readers do not retain application resources.
### Compatibility
- The encrypted HTTP wire format and required capabilities are unchanged. Upgrade
  servers before clients as usual; no plaintext fallback or mutation retry is added.
  These library fixes do not add a Conch listener or alter existing credentials.

## [1.0.24] - 2026-10-30
### Added
- Record a shell call description in durable job metadata and accept `description`
  on all MCP shell tools.
- Support combined `head_lines` and `tail_lines` output previews without repeated
  overlap, with an omitted-line count and terminal evidence preserved.
- Page retained job listings with `offset`, `limit`, `total`, `next_offset` and
  `has_more`; cap each metadata page at 100 jobs and 8 MiB of encoded JSON.
### Changed
- Persist foreground shell executions as durable jobs before reporting completion.
  Completed output remains available after acknowledgement and server restart until
  the configured time retention expires.
- Remove count-based job eviction. `CONCH_MAX_JOBS` is deprecated and ignored;
  `CONCH_JOB_RETENTION_HOURS` and the existing per-job output limit still apply.
### Fixed
- Report a missing, inaccessible or non-directory `workdir` with its supplied path.
  Shell startup and output-pipe failures now identify the failed operation and OS
  reason instead of returning an undifferentiated `internal error`.
- Preserve failed job snapshots when the job's own error is returned, instead of
  mistaking an existing failed job for a transport failure.
### Compatibility
- Upgrade servers before MCP clients to enable retained foreground jobs, description
  persistence and paged history. Existing wire callers may omit descriptions; the
  MCP schemas require a description for new calls. No authentication or encryption
  downgrade is introduced. Existing configurations and credential bytes are retained.

## [1.0.23] - 2026-10-17
### Added
- `/file/read` responses carry `sha256`, the hash of the whole file (also for
  partial and offset reads), so a client can pass it as `expected_sha256` to a
  later write or edit without writing first. Omitted above the 16 MB editable
  size; older servers omit it as well.
- Capability `file_read_sha256`.
### Changed
- Windows: a run that emitted a non-terminating PowerShell error (for example
  `Get-Item` on a missing path) now exits 1 instead of 0 when it would otherwise
  succeed. A non-zero native `$LASTEXITCODE` still wins. Native command stderr
  alone does not count, so tools that print progress to stderr keep exit 0.
  Scripts that relied on exit 0 after such errors should use
  `-ErrorAction SilentlyContinue` or handle the error.
## [1.0.22] - 2026-10-17
### Added
- `/file/edit` responses carry `snippets`: numbered excerpts of the edited
  regions in the final file, with 3 lines of context, adjacent regions merged,
  positions tracked across later edits in the same batch. At most 10 snippets and
  60 lines in total; `snippetsTruncated` reports the cut. MCP `file_edit` and
  `file_multi_edit` append the excerpts to their text result.
- Capability `file_edit_snippets`.
### Fixed
- Windows shell output no longer leaks PowerShell CLIXML (`#< CLIXML` blocks,
  `_x000D__x000A_` escapes, progress records). Error/warning text is decoded to
  plain lines.
- Native command stderr on Windows is shown as the original lines instead of the
  `NativeCommandError` ErrorRecord view (`At line:`, `+ ...`, `CategoryInfo`,
  `FullyQualifiedErrorId`), both in the bootstrap pipeline and when relayed by
  `Out-Host` or a nested `powershell.exe`. In the relayed plain-text case the
  first `cmd : message` line is kept as printed. Other ErrorRecords keep their
  full view.
### Compatibility
- Additive response fields and capability only; clients and servers can upgrade
  in any order. Clients must tolerate `snippets` being absent from older servers.
## [1.0.21] - 2026-10-17
### Added
- MCP tool `file_multi_edit` for atomic batched replacements; `edits` is required
  and each item takes `old_string`, `new_string` and optional `replace_all`.
### Changed
- MCP `file_edit` is single-edit only again, with `old_string` and `new_string`
  required; a call carrying `edits` is rejected with a pointer to
  `file_multi_edit`. `file_multi_edit` reads only `edits` and ignores top-level
  single-edit fields. The HTTP `/file/edit` endpoint is unchanged.
### Fixed
- `file_read` `lines` and `totalLines` no longer count a phantom empty line after
  a trailing newline (`"a\nb\n"` is 2 lines, not 3).
### Compatibility
- No protocol or capability change; clients and servers can upgrade in any order.
  MCP callers that batched through `file_edit` must switch to `file_multi_edit`.
  Clients relying on the old `totalLines` value see one fewer line for files that
  end with a newline.
## [1.0.20] - 2026-10-16
### Added
- `file_edit` accepts an `edits` array of up to 100 ordered replacements applied
  atomically: every edit sees the previous result and nothing is written if any
  edit fails. The response reports `edits`; single-edit requests and error text
  are unchanged.
- `file_grep` accepts `case_insensitive` and `context` (0-10 lines before and
  after each match), reports `skippedLargeFiles` for candidates over 500KB and
  advertises `contextSupported`.
- `file_read` reports `bytesRead`, the raw bytes consumed including split UTF-8
  bytes trimmed from either end, so clients can page exactly.
- Capabilities `file_edit_batch`, `file_grep_context` and `file_read_bytes_read`.
### Fixed
- `file_read` fills the requested slice with a full read and trims only a rune
  actually cut by the slice end; invalid bytes are returned instead of stalling
  paging, and a leading partial rune is no longer confused with a trailing one.
- `file_grep` no longer aborts the whole search on a line over the scanner limit,
  truncates long lines on a UTF-8 boundary, applies doublestar glob semantics
  (basename at any depth without `/`, `**` across directories), and skips `.git`,
  `.hg` and `.svn`.
- `file_glob` and `file_grep` report `truncated` only when results were actually
  dropped, not when exactly hitting the cap; `file_glob` skips VCS directories.
- Windows user-mode installer: start the task without a console window through a
  hidden wscript launcher that supervises the server (adopts a running instance,
  gives up after five fast exits), stop the server as well as the task in the
  restart hint, fail loudly when task registration is denied, repair task file
  ownership after an elevated registration, and protect the secret file with a
  DACL-only `icacls` rewrite so non-elevated upgrades no longer roll back.
- Linux installer: fix the systemd environment file path.
### Changed
- Completed jobs are retained for 24 hours by default (was 168), in the config
  fallback and both installers. Existing `CONCH_JOB_RETENTION_HOURS` values are kept.
- Conch is licensed under GPL-3.0-only from this version; earlier releases keep
  their original license. Release assets include THIRD_PARTY_NOTICES.txt.
### Compatibility
- Older clients are unaffected. Newer clients detect batch edit support from the
  `edits` response field and context support from `contextSupported`, and keep
  working against v1.0.19 servers with an explicit upgrade hint.

## [1.0.19] - 2026-09-15

### Added

- Add isolated per-user installation on Linux through a systemd user service and
  on Windows through a Scheduled Task owned by the current user.
- Default new installations to least-privilege user mode while automatically
  retaining the one detected existing mode during an update.
- Add installer lifecycle regressions for user-mode install, upgrade, stale-file
  recovery and uninstall, including prefixes containing spaces.

### Fixed

- Make Windows user-mode tasks own the Conch process through a synchronous
  PowerShell launcher, retain the native process handle, and propagate the real
  exit code so task restart-on-failure remains effective.
- Scope stop, restart, rollback and uninstall to the installed binary instead of
  unrelated processes with the same name.
- Preserve an existing Windows service's account, start type, display name and
  recovery policy; refuse a same-name service or install-prefix migration.
- Keep system and user installations isolated during detection and uninstall,
  refuse implicit mode migration, and restore a replaced Windows task on rollback.
- Quote Linux systemd paths, fail when auto-start cannot be enabled, and leave
  persistent user linger policy to an explicit administrator decision.
- Roll back new binaries, configuration directories, launchers, unit definitions
  and previous systemd enablement when registration or first start fails.
- Allow user-mode Linux uninstall after logout even when the user systemd manager
  is unavailable, without pretending that manager operations succeeded.

### Verification

- Require both installer suites in CI and in tagged release qualification,
  including a Windows release gate before publishing assets.
- Publish tagged assets through a draft Release without `--clobber`, and refuse
  to replace any Release that already exists for the tag.
- Enforce LF endings for scripts, tests, workflows and documentation.


## [1.0.18] - 2026-09-13

### Security

- Authenticate fresh server handshakes, bind signed responses to the request and
  HTTP status, and reject reflected, forged or unsigned responses.
- Prevent mutation replay after network failures, key changes and server restarts;
  require sequenced, authenticated terminal events for streamed operations.
- Bound unauthenticated request readers, concurrency, slow bodies and memory use;
  reject expired requests and authenticated transport redirects.
- Restrict Windows service credential files, backups and secret-bearing registry
  keys to Administrators and SYSTEM while preserving existing key bytes.

### Added

- Expose the shared encrypted HTTP gateway and Go client used by Filo for bounded,
  authenticated requests, responses, errors, streams, images and file transfers.
- Document the release-to-installation verification contract in RELEASING.md.

### Upgrade

- Upgrade Conch servers before upgrading their MCP clients. Current clients require
  the authenticated security capabilities and do not downgrade to older servers.
- Existing API keys and service settings are retained. Old clients connecting to a
  new server do not automatically acquire the new client-side security guarantees.
- This is the first formal release of the security changes previously deployed as
  an unpublished v1.0.17+f7edc900 build.

### Verification

- Regression coverage includes handshake tampering, response reflection, restart
  replay, sequenced streams, authenticated HTTP APIs and slow-reader limits.
- Release qualification includes Linux and Windows tests, race detection, vet,
  repeated shell/handler/MCP tests, installer checks, deterministic six-target
  builds, downloaded checksums and provenance, followed by installed-version checks.
## [1.0.17] - 2026-08-28

### Fixed

- Removed the MCP `list_devices.available` property because it represented cached last-operation state rather than live device reachability; configured device metadata and diagnostic errors remain available.
- Made `file_edit` treat LF and CRLF line breaks as equivalent while matching, then preserve each matched region's line-ending style for multiline replacements, including mixed-ending `replace_all` operations.

### Verification

- Added a raw-JSON regression requiring `list_devices` results to omit `available`.
- Added handler regressions for LF requests editing CRLF files, CRLF requests editing LF files, per-match line-ending preservation in mixed files, and multiline insertion from a single-line match.

## [1.0.16] - 2026-08-21

### Fixed

- Removed the MCP bridge's independent 130-second HTTP limit for `shell_execute`; each request now uses its explicit `timeout_ms` plus a small settlement margin while the server remains the hard 30-minute ceiling.
- Made `shell_execute.timeout_ms` required and rejected non-integer or out-of-range values outside 1–1800000 milliseconds instead of silently applying a transport default.

### Verification

- Added schema, validation, deadline derivation, control-client isolation, cancellation, and retry-safety regressions for the per-call timeout contract.

## [1.0.15] - 2026-08-21

### Changed

- Raised the default synchronous shell timeout ceiling from 120 seconds to 1800 seconds (30 minutes) across the server configuration and both installers.
- Kept the ordinary per-command timeout default at 30 seconds, so long-running calls still require an explicit `timeout_ms`.

### Verification

- Added regressions requiring the 30-second command default and 30-minute maximum, plus installer contracts that keep both platform defaults at 1800 seconds.

## [1.0.14] - 2026-08-18

### Fixed

- Rendered PowerShell 5.1 `Format-List` / `Format-Table` output correctly by buffering the internal formatting-object sequence and formatting it as a whole instead of per object, which previously threw a `NullReferenceException` from `out-lineoutput`.

### Verification

- Added a regression covering `Format-List` and `Format-Table` output, asserting exit 0, no `Object reference not set`, and the expected content.

## [1.0.13] - 2026-08-18

### Fixed

- Rendered PowerShell 5.1 parser errors as plain text instead of CLIXML when a command is not valid PowerShell (for example bash-style `||` input), by catching `[ScriptBlock]::Create` failures in the executor bootstrap.

### Verification

- Added a bash-style parse-error regression asserting no `#< CLIXML` and no `_xHHHH_` escapes, and strengthened the existing parser-error test with the same assertions.

## [1.0.12] - 2026-08-18

### Fixed

- Removed metadata-only `structuredContent` from every MCP tool result so clients that prefer structuredContent (per spec) display the full payload instead of an empty summary shell.
- Rendered PowerShell 5.1 stderr as plain text instead of CLIXML-serialized records with `_xHHHH_` escapes.
- Trimmed partial UTF-8 sequences at both ends of file_read ranges so limits and offsets that cut multi-byte runes return valid UTF-8 without U+FFFD replacement characters.
- Reported the whole-file line count for truncated file_read responses instead of a constant zero.
- Refreshed a stale cached checksum manifest once when a verified download fails, so releases updated under the same version string no longer strand installs on old hashes.
- Made Find-Nssm prefer the installer's own nssm.exe, avoiding the slow winget fallback on upgrades.
- Defaulted unattended prompts (CONCH_YES=1, redirected stdin, port held by an existing Conch process) so piped or elevated installs cannot hang waiting for input.

### Verification

- Added regressions for tool-result payload shape (including an encrypted file_read round trip), plain-text stderr with CJK messages, rune-boundary truncation and offsets, whole-file line counts, and installer hardening contracts.
- Passed gofmt, go vet, the full Go test suite, a 20-run stability gate, the race detector, and PowerShell 5 installer regressions.

## [1.0.11] - 2026-08-12

### Fixed

- Suppressed the false `file already closed` stream warning produced when Conch intentionally closes its owned pipe reader after the bounded detached-descendant drain window.
- Kept genuine non-EOF stream read failures visible while preserving output, exit codes, durable terminal state, and detached-process completion behavior.

### Verification

- Added Executor and durable JobManager regressions requiring bounded drain closure to complete silently.
- Repeated the retained-handle, terminal settlement, and high-volume tail-output contracts, then passed the complete test, vet, and PowerShell 5 installer gates.

## [1.0.10] - 2026-08-12

### Fixed

- Made Windows PowerShell 5.1 command transport reliably execute single- and double-quoted here-strings, literal `@` characters, following statements, and commands up to the existing 64 KiB limit.
- Preserved CJK text, accented characters, and emoji through explicit UTF-8 command input and output without requiring a BOM or temporary script file.
- Made PowerShell parser errors and nonzero process outcomes report failure instead of an empty successful result.
- Prevented detached descendants that retain inherited output handles from leaving completed durable jobs stuck in `running`, while preserving a bounded final output-drain window and root-process exit metadata.
- Kept Linux installer output machine-readable where callers consume checksum data, and hardened existing-installation upgrades and ASCII-only status output.

### Verification

- Added regressions for PowerShell here-strings, Unicode, parser failures, file side effects, maximum command size, retained descendant handles, durable terminal settlement, and high-volume tail output.
- Verified Linux and Windows tests, Linux race detection, vet, Bash and PowerShell installer regressions, deterministic six-target builds, release checksums, and provenance attestation.

[Unreleased]: https://github.com/newo-ether/conch/compare/v1.0.28...HEAD
[1.0.28]: https://github.com/newo-ether/conch/compare/v1.0.27...v1.0.28
[1.0.21]: https://github.com/newo-ether/conch/compare/v1.0.20...v1.0.21
[1.0.20]: https://github.com/newo-ether/conch/compare/v1.0.19...v1.0.20
[1.0.19]: https://github.com/newo-ether/conch/compare/v1.0.18...v1.0.19
[1.0.18]: https://github.com/newo-ether/conch/compare/v1.0.17...v1.0.18
[1.0.17]: https://github.com/newo-ether/conch/compare/v1.0.16...v1.0.17
[1.0.16]: https://github.com/newo-ether/conch/compare/v1.0.15...v1.0.16
[1.0.15]: https://github.com/newo-ether/conch/compare/v1.0.14...v1.0.15
[1.0.14]: https://github.com/newo-ether/conch/compare/v1.0.13...v1.0.14
[1.0.13]: https://github.com/newo-ether/conch/compare/v1.0.12...v1.0.13
[1.0.12]: https://github.com/newo-ether/conch/compare/v1.0.11...v1.0.12
[1.0.11]: https://github.com/newo-ether/conch/compare/v1.0.10...v1.0.11
[1.0.10]: https://github.com/newo-ether/conch/compare/v1.0.9...v1.0.10
