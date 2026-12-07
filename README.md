<div align="center">

# 📡&nbsp;&nbsp;go-broadcast

**Stateless File Sync Orchestrator for Repository Management**

<br/>

<a href="https://github.com/mrz1836/go-broadcast/releases"><img src="https://img.shields.io/github/release-pre/mrz1836/go-broadcast?include_prereleases&style=flat-square&logo=github&color=black" alt="Release"></a>
<a href="https://golang.org/"><img src="https://img.shields.io/github/go-mod/go-version/mrz1836/go-broadcast?style=flat-square&logo=go&color=00ADD8" alt="Go Version"></a>
<a href="https://github.com/mrz1836/go-broadcast/blob/master/LICENSE"><img src="https://img.shields.io/github/license/mrz1836/go-broadcast?style=flat-square&color=blue&v=1" alt="License"></a>

<br/>

<table align="center" border="0">
  <tr>
    <td align="right">
       <code>CI / CD</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://github.com/mrz1836/go-broadcast/actions"><img src="https://img.shields.io/github/actions/workflow/status/mrz1836/go-broadcast/fortress.yml?branch=master&label=build&logo=github&style=flat-square" alt="Build"></a>
       <a href="https://github.com/mrz1836/go-broadcast/actions"><img src="https://img.shields.io/github/last-commit/mrz1836/go-broadcast?style=flat-square&logo=git&logoColor=white&label=last%20update" alt="Last Commit"></a>
    </td>
    <td align="right">
       &nbsp;&nbsp;&nbsp;&nbsp; <code>Quality</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://mrz1836.github.io/go-broadcast/"><img src="https://mrz1836.github.io/go-broadcast/coverage-flat-square.svg?style=flat-square&logo=codecov&logoColor=white" alt="Coverage"></a>
    </td>
  </tr>

  <tr>
    <td align="right">
       <code>Security</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://scorecard.dev/viewer/?uri=github.com/mrz1836/go-broadcast"><img src="https://api.scorecard.dev/projects/github.com/mrz1836/go-broadcast/badge?style=flat-square" alt="Scorecard"></a>
       <a href=".github/SECURITY.md"><img src="https://img.shields.io/badge/policy-active-success?style=flat-square&logo=security&logoColor=white" alt="Security"></a>
    </td>
    <td align="right">
       &nbsp;&nbsp;&nbsp;&nbsp; <code>Community</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://github.com/mrz1836/go-broadcast/graphs/contributors"><img src="https://img.shields.io/github/contributors/mrz1836/go-broadcast?style=flat-square&color=orange" alt="Contributors"></a>
       <a href="https://mrz1818.com/"><img src="https://img.shields.io/badge/donate-bitcoin-ff9900?style=flat-square&logo=bitcoin" alt="Bitcoin"></a>
    </td>
  </tr>
</table>

</div>

<br/>
<br/>

<div align="center">

### <code>Project Navigation</code>

</div>

<table align="center">
  <tr>
    <td align="center" width="33%">
       🚀&nbsp;<a href="#-quick-start"><code>Quick Start</code></a>
    </td>
    <td align="center" width="33%">
       📚&nbsp;<a href="#-documentation"><code>Documentation</code></a>
    </td>
    <td align="center" width="33%">
       ⚡&nbsp;<a href="#-performance"><code>Performance</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       ✨&nbsp;<a href="#-key-features"><code>Key Features</code></a>
    </td>
    <td align="center">
       🧪&nbsp;<a href="#-examples--tests"><code>Examples&nbsp;&&nbsp;Tests</code></a>
    </td>
    <td align="center">
       👥&nbsp;<a href="#-maintainers"><code>Maintainers</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       🔍&nbsp;<a href="#-how-it-works"><code>How&nbsp;It&nbsp;Works</code></a>
    </td>
    <td align="center">
       🛠️&nbsp;<a href="#-code-standards"><code>Code Standards</code></a>
    </td>
    <td align="center">
       🤝&nbsp;<a href="#-contributing"><code>Contributing</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       💡&nbsp;<a href="#-usage-examples"><code>Usage&nbsp;Examples</code></a>
    </td>
    <td align="center">
       🤖&nbsp;<a href="#-ai-usage--assistant-guidelines"><code>AI&nbsp;Usage</code></a>
    </td>
    <td align="center">
       ⚖️&nbsp;<a href="#-license"><code>License</code></a>
    </td>
  </tr>
</table>
<br/>

<br>

## ⚡ Quick Start

Get up and running with go-broadcast in under 5 minutes!

### Prerequisites
- [GitHub CLI](https://cli.github.com/) installed (go-broadcast drives `gh` for its GitHub operations)
- GitHub authentication: `gh auth login`
- [Go 1.26+](https://golang.org/doc/install) ([supported release](https://golang.org/doc/devel/release.html#policy)) and [MAGE-X](https://github.com/mrz1836/mage-x) — only for building from source

<br/>

### Installation

go-broadcast ships as a single static binary for macOS and Linux. Install the latest
prebuilt release into `~/.local/bin` — a user-writable directory, so no `sudo`, and
`go-broadcast update` can self-update in place afterward.

No `curl … | sudo bash` here — we don't ask you to pipe a mystery script into your shell
and hope for the best. Every line below is in the open, and the download is checked against
the release's published SHA-256 checksums before anything lands on your `PATH`:

```bash
# Install the latest go-broadcast release into ~/.local/bin, verified against checksums.txt
VER=$(curl -fsSLI -o /dev/null -w '%{url_effective}' https://github.com/mrz1836/go-broadcast/releases/latest | sed 's#.*/v##')
OS=$(uname -s | tr '[:upper:]' '[:lower:]'); ARCH=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
F="go-broadcast_${VER}_${OS}_${ARCH}.tar.gz"; U="https://github.com/mrz1836/go-broadcast/releases/download/v${VER}"
mkdir -p ~/.local/bin && cd "$(mktemp -d)" && curl -fsSLO "$U/$F" \
  && WANT=$(curl -fsSL "$U/go-broadcast_${VER}_checksums.txt" | awk -v f="$F" '$2==f{print $1}') \
  && GOT=$( { command -v sha256sum >/dev/null && sha256sum "$F" || shasum -a 256 "$F"; } | awk '{print $1}') \
  && [ -n "$WANT" ] && [ "$WANT" = "$GOT" ] \
  && tar -xzf "$F" -C ~/.local/bin go-broadcast
go-broadcast --version
```

Not on your `PATH`? Add `export PATH="$HOME/.local/bin:$PATH"` to your `~/.zshrc` or `~/.bashrc`.

<details>
<summary><strong>Other ways to install</strong></summary>

<br/>

**GitHub CLI** — auto-detects your platform, then downloads, verifies, and extracts:

```bash
OS=$(uname -s | tr '[:upper:]' '[:lower:]'); ARCH=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
cd "$(mktemp -d)" \
  && gh release download --repo mrz1836/go-broadcast --pattern "*_${OS}_${ARCH}.tar.gz" --pattern '*_checksums.txt' \
  && F=$(ls *_${OS}_${ARCH}.tar.gz) \
  && WANT=$(awk -v f="$F" '$2==f{print $1}' *_checksums.txt) \
  && GOT=$( { command -v sha256sum >/dev/null && sha256sum "$F" || shasum -a 256 "$F"; } | awk '{print $1}') \
  && [ -n "$WANT" ] && [ "$WANT" = "$GOT" ] \
  && mkdir -p ~/.local/bin && tar -xzf "$F" -C ~/.local/bin go-broadcast
```

**Direct download** — grab any release for your platform from
[GitHub Releases](https://github.com/mrz1836/go-broadcast/releases). Each ships alongside
`go-broadcast_<ver>_checksums.txt`, so you can verify it yourself with `shasum -a 256 -c`.

**Build from source** (contributors) — requires a
[supported release of Go](https://golang.org/doc/devel/release.html#policy) (Go 1.26+).
Install into `~/.local/bin` so `go-broadcast update` keeps working afterward — a binary in
the Go toolchain's `~/go/bin` is refused by self-update rather than overwritten:

```bash
git clone https://github.com/mrz1836/go-broadcast.git && cd go-broadcast
go build -o ~/.local/bin/go-broadcast ./cmd/go-broadcast
```

</details>

<br/>

### Keep go-broadcast up to date

`go-broadcast update` (alias `go-broadcast upgrade`) downloads the latest release, verifies
its SHA-256 checksum against the published `go-broadcast_<ver>_checksums.txt`, and atomically
replaces the running binary — no `sudo` when it lives in `~/.local/bin`.

```bash
go-broadcast update            # download & install the latest release
go-broadcast update --check    # report whether a newer version is available
go-broadcast update --force    # reinstall the latest even if already current
go-broadcast update --verbose  # narrate each step
```

Every other command also runs a passive, cached background check and prints a one-line
"a new version is available" notice. It never blocks or fails a command, is skipped for
development builds, and is silenced by `GO_BROADCAST_NO_UPDATE_CHECK=1` (or the shared
`NO_UPDATE_CHECK` / `CI`). If you hit GitHub API rate limits, a token is read from
`GO_BROADCAST_GITHUB_TOKEN`, then `GITHUB_TOKEN`, then `GH_TOKEN`.

The install target is the resolved path of the running binary. When that directory is not
writable, `go-broadcast update` exits with a clear error naming the directory rather than
installing elsewhere — install into `~/.local/bin` (above) to keep self-update working
without `sudo`.

> **Heads up:** a binary that another installer owns — the Go toolchain's `~/go/bin`, or a
> Homebrew prefix — is **refused** by `go-broadcast update` rather than overwritten (that
> would break the tool that owns it).

<br/>

### Create Configuration

Create a `sync.yaml` file:

```yaml
version: 1
groups:
  - name: "Default Sync"
    id: "default"
    description: "Basic file and directory synchronization"
    priority: 1
    enabled: true
    source:
      repo: "mrz1836/template-repo"
      branch: "master"
    targets:
      - repo: "mrz1836/target-repo"
        files:
          - src: ".github/workflows/ci.yml"
            dest: ".github/workflows/ci.yml"
        directories:
          - src: ".github/actions"
            dest: ".github/actions"
            exclude: ["*.out", "*.test"]
        transform:
          repo_name: true
```

<br/>

### Run Sync

```bash
# Validate configuration
go-broadcast validate --config sync.yaml

# Preview changes (dry run)
go-broadcast sync --dry-run --config sync.yaml

# Execute sync
go-broadcast sync --config sync.yaml
```

<br/>

#### Example Dry-Run Output

When using `--dry-run`, go-broadcast provides clean, readable output showing exactly what would happen:

```
🔍 📋 COMMIT PREVIEW
┌─────────────────────────────────────────────────────────────────
│ Message: sync: update 2 files from source repository
│ Files: 2 changed
│ README.md, .mage.yaml
└─────────────────────────────────────────────────────────────────

📄 FILE CHANGES:
   ✨ README.md (added) (+1249 bytes)
   📝 .mage.yaml (modified) (+45 bytes)

🔍 DRY-RUN: Pull Request Preview
┌─────────────────────────────────────────────────────────────────
│ Repository: company/service-name
│ Branch: chore/sync-files-service-name-20250130-143052-abc123f
├─────────────────────────────────────────────────────────────────
│ Title: [Sync] Update project files from source repository (abc123f)
├─────────────────────────────────────────────────────────────────
│ ## What Changed
│ * Updated project files to synchronize with the latest ch...
│
│ ## Changed Files
│
│ - `README.md` (added)
│ - `.mage.yaml` (modified)
└─────────────────────────────────────────────────────────────────

✅ DRY-RUN SUMMARY: Repository sync preview completed successfully
   📁 Repository: company/service-name
   🌿 Branch: chore/sync-files-service-name-20250130-143052-abc123f
   📝 Files: 2 would be changed
   🔗 Commit: dry-run-commit-sha
   💡 Run without --dry-run to execute these changes
```

**That's it!** 🎉 go-broadcast automatically:
- Executes each group in priority order
- Clones your template repository
- Applies configured transformations
- Creates a branch in each target repository
- Commits synchronized files
- Opens a pull request for review

> **💡 Pro tip:** go-broadcast includes a [built-in coverage system](https://github.com/mrz1836/go-coverage), [enterprise performance](#-performance), and comprehensive logging & debugging - explore the features below!

<br/>

### Rate-limit aware sync preflight

Before any write, go-broadcast estimates how many GitHub API requests the whole
run will need (summed across every resolved target in every filtered/enabled
group) and checks that estimate against your remaining budget. This prevents the
mid-run failure where a multi-repo sync dies partway through with a raw
`gh: API rate limit exceeded ... (HTTP 403)` and leaves partially-applied state.

The gate is **on by default** and runs once, whole-run (all-or-nothing):

- **Primary limit (live):** queries the free `GET /rate_limit` endpoint and reads
  the remaining hourly budget (`resources.core.remaining`).
- **Secondary limit (static caps):** GitHub does **not** expose the secondary
  content-creation budget via `GET /rate_limit`, so the run's estimated
  content-creating requests are compared against the documented caps
  (≤ 80/min, ≤ 500/hr). Source: [GitHub REST API rate limits](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api) (retrieved 2026-06-07).
- **Safety margin (default):** keep 20% of the primary budget as headroom and
  reserve 10 of the 80/min secondary content-write slots.

A human-readable estimate-vs-budget summary is printed before any write. If the
run would exceed the budget (after the margin), the sync **hard-halts** with an
actionable message and the reset time — no partial writes, no raw 403 dump — and
exits non-zero. If the `GET /rate_limit` probe itself is unavailable, the gate
**fails open** with a loud warning by default (configurable to fail-closed).

The estimate is a worst case. At run time each target's files are compared against
one Git tree listing of its target branch, so unchanged files cost no requests and
only files whose content differs are downloaded. When each group finishes,
go-broadcast prints the GitHub API requests it actually used and records them in the
sync history (`broadcast_sync_runs.api_calls_made`).

```bash
# Default: preflight runs automatically
go-broadcast sync --config sync.yaml

# Force a sync through even if the preflight would halt it
go-broadcast sync --config sync.yaml --ignore-rate-limit-preflight

# Disable the preflight entirely
go-broadcast sync --config sync.yaml --rate-limit-preflight=false
```

| Flag | Default | Description |
|------|---------|-------------|
| `--rate-limit-preflight` | `true` | Enable/disable the preflight gate |
| `--ignore-rate-limit-preflight` | `false` | Force the sync through even if the gate would halt |
| `--rate-limit-margin-percent` | `20` | Percent of the primary budget to keep as headroom |
| `--rate-limit-secondary-reserve` | `10` | Number of the 80/min secondary content-write slots to reserve |
| `--rate-limit-fail-closed` | `false` | Halt (instead of failing open) when the probe is unavailable |

The same knobs are configurable via the `rate_limit_preflight` config block — see
the [Configuration Guide](docs/configuration-guide.md#rate-limit-preflight). For
the over-budget halt message, see
[Troubleshooting](docs/troubleshooting.md#sync-halted-rate-limit-preflight).

<br/>

### Blast-radius confirmation guard

`sync` is designed around a **one-group-at-a-time default**: scope is resolved up
front, so `sync org/repo` and `--groups`/`--skip-groups` always narrow the run to
exactly what you named, even when the configuration holds many groups. The resolved
scope (groups, repo list, repo count, estimated writes) is printed **before any
write on every invocation** — not only under `--dry-run`.

On top of that, a separate **blast-radius confirmation guard** trips when the
resolved scope is large — **more than 1 group OR more than 5 repositories**. A
large sync cannot write until it is explicitly confirmed:

- **Interactive (TTY):** the guard lists every group and repository it will touch
  and requires you to type the exact **resolved repository count** before it
  proceeds. Any other value aborts with zero writes.
- **Non-interactive (agents, CI, no TTY):** the guard **hard-refuses** (non-zero
  exit, zero writes) unless you pass `--confirm-scope=<N>`, where `N` equals the
  resolved repository count. A boolean always-pass token is intentionally not
  accepted, so a single-group command copied into a multi-group context fails
  closed. `N` is always the **repository** count — for a single group syncing 6
  repos, `--confirm-scope=1` is rejected and `--confirm-scope=6` proceeds.

This guard is independent of the rate-limit preflight:
`--ignore-rate-limit-preflight` cannot widen scope and does **not** bypass it.

```bash
# Small single-group sync (<=5 repos): runs without confirmation
go-broadcast sync --config sync.yaml --groups core

# Large sync (>1 group or >5 repos), non-interactive: confirm the repo count
go-broadcast sync --config sync.yaml --groups "core,security" --confirm-scope 12

# --ignore-rate-limit-preflight does NOT bypass the guard
go-broadcast sync --config sync.yaml --ignore-rate-limit-preflight --confirm-scope 12
```

| Flag | Default | Description |
|------|---------|-------------|
| `--confirm-scope` | _(unset)_ | Confirm a large sync (>1 group or >5 repos) by stating the exact number of repositories it will write to; required (matching the resolved repo count) in non-interactive contexts |

<br/>

### Sync a single repository (and retry a partially failed sync)

Any repositories passed as arguments narrow the run to just those targets. This
works with `--groups`, `--from-db`, `--automerge`, and every other `sync` flag, and
is the safest way to retry a target that failed in a larger run:

```bash
# Preview, then sync, one repository from a group
go-broadcast sync --dry-run --groups "core" --from-db org/service-a
go-broadcast sync --groups "core" --from-db org/service-a

# Retry several failed targets at once
go-broadcast sync --automerge --groups "core" --from-db org/service-a org/service-b
```

When a run finishes, go-broadcast prints a summary with one line per repository,
so a partial failure shows exactly what landed and what did not:

```
Sync summary for group "core": 2 succeeded, 1 failed
  ✓ org/service-b  https://github.com/org/service-b/pull/106
  ✓ org/service-c  already in sync, no PR needed
  ✗ org/service-a  failed to create/update PR: ... connect: operation timed out
To retry, re-run the same command: targets that already have an open sync PR for abc123f are skipped.
To retry only the failed targets, append them to the command: org/service-a
```

Either retry is safe:

- **Re-running the whole command** skips any target that already has an open sync
  PR for the current source commit, so it will not open duplicate PRs. Targets
  with an open PR from an *older* commit are still synced as usual.
- **Appending the failed repositories** limits the run to exactly those targets.

If a target failed after its branch was pushed but before its PR was opened, the
retry creates a fresh branch and PR. The leftover branch is deleted automatically
by a later sync once it is more than an hour old and still has no PR.

Transient network and GitHub errors (timeouts, dropped connections, 5xx responses)
are retried automatically (up to 3 attempts with backoff), so a single blip rarely
fails a target in the first place.

<br/>

### Install [MAGE-X](https://github.com/mrz1836/mage-x) build tool
Want to contribute to go-broadcast? Use MAGE-X for building, testing, linting, and more.

```bash
# Install MAGE-X for development and building
go install github.com/mrz1836/mage-x/cmd/magex@latest
magex update:install
```

<br/>

## ✨ Key Features

**go-broadcast** is a production-grade repository synchronization platform with enterprise performance:

### 🚀 **Core Synchronization Engine**
- **Stateless architecture** - All state derived from GitHub (branches, PRs, commits)
- **File & directory sync** - Individual files or entire directories with intelligent filtering
- **Mixed sync operations** - Combine files and directories in single configurations
- **Smart diff detection** - Only syncs files that actually changed (content-based)
- **Zero-downtime operations** - Works at any scale without state corruption
- **Full audit trail** - Every operation tracked in Git history with metadata

### ⚡ **Enterprise Performance**
- **587M+ ops/sec** - Binary detection with zero memory allocations
- **239M+ ops/sec** - Content comparison for identical files
- **32ms/1000 files** - Directory processing with concurrent workers
- **90%+ API reduction** - GitHub Tree API optimization
- **Worker pools** - Concurrent task execution with panic recovery
- **TTL caching** - High-performance cache with 13.5M+ ops/sec

### 🎯 **Intelligent Configuration**
- **Group-based organization** - Logical grouping with names, IDs, and descriptions
- **Priority execution** - Groups execute in order (lower number = higher priority)
- **Dependency management** - Groups can depend on successful completion of others
- **Enable/disable control** - Toggle groups without removing configuration
- **Reusable lists** - Define file/directory lists once, use everywhere
- **Module-aware sync** - Version management for Go modules with semantic versioning

### 🗄️ **Database Backend**
- **SQLite storage** - Structured configuration in queryable database (pure Go, no CGO)
- **YAML import/export** - Seamless migration and backwards compatibility
- **Universal --from-db flag** - Works with all commands (sync, status, cancel, validate, modules)
- **Write-time validation** - Catch errors before they affect repositories
- **Queryable config** - "Which repos sync this file?" answered instantly
- **CLI management** - Full CRUD operations without editing YAML
- **Transaction safety** - All-or-nothing imports with automatic rollback
- **Repository analytics** - Track stars, forks, issues, PRs, and security alerts across orgs
- **Batched GraphQL collection** - Collect metadata for 25 repos per API call (96% reduction)
- **Security alert tracking** - Dependabot, code scanning, and secret scanning alerts with severity
- **Point-in-time snapshots** - Historical trend data for repository metrics
- **[Full documentation →](docs/database.md)**

### 🔄 **Advanced Transformations**
- **Variable substitution** - Template variables ({{VAR}} and ${VAR} syntax)
- **Go module updates** - Automatic repository name transformation
- **Pattern-based transforms** - Apply to all files in directories
- **Context-aware** - Different transforms per target repository

### 🤖 **Automation & CI/CD**
- **Automatic PR creation** - Creates pull requests with rich metadata & AI-generated descriptions
- **PR management** - Auto-assign reviewers, assignees, and labels
- **Automerge labels** - Add configurable automerge labels to PRs with `--automerge` flag
- **Global settings** - Organization-wide PR assignments
- **Branch naming** - Encoded metadata for state tracking
- **Cancel operations** - Abort active syncs with cleanup
- **Repository scaffolding** - Create new repos with preset settings, labels, and rulesets ([docs →](docs/settings.md))
- **Settings management** - Apply and audit repository settings against presets
- **Self-updating** - Built-in `update` command with checksum-verified, atomic in-place installs

### 📊 **Developer Experience**
- **Rich dry-run mode** - Beautiful previews with exact change details
- **Component debugging** - Targeted debugging (--debug-git, --debug-api)
- **Verbose logging** - Multi-level verbosity (-v, -vv, -vvv)
- **Progress tracking** - Real-time sync progress with statistics
- **Diagnostic tool** - Comprehensive system information collection
- **Status command** - Repository synchronization status overview

### 🛡️ **Production Ready**
- **85%+ test coverage** - Comprehensive unit and integration tests
- **Fuzz testing** - Security-critical components fuzz tested
- **60+ linters** - Zero tolerance for code issues via golangci-lint
- **Vulnerability scanning** - govulncheck, nancy, CodeQL, OSSAR
- **OpenSSF Scorecard** - Supply chain security assessment
- **Secret detection** - gitleaks integration prevents leaks

### 🎨 **Smart Defaults & Exclusions**
- **Automatic exclusions** - Filters out *.out, *.test, *.exe, .DS_Store, tmp/
- **Custom patterns** - Add your own exclusion patterns per directory
- **Hidden file control** - Include or exclude dotfiles as needed
- **Binary detection** - Intelligent binary file detection prevents corruption
- **Preserve structure** - Maintains nested directory hierarchies

<br/>


## 🔍 How It Works

**go-broadcast** uses a **stateless architecture** that tracks synchronization state through GitHub itself - no databases or state files needed!

### State Tracking Through Branch Names

Every sync operation creates a branch with encoded metadata:

```
[chore/sync-files]-[group1]-[20250123-143052]-[abc123f]
        │             │              │            │
        │             │              │            └─── Source branch commit SHA (7 chars)
        │ 		 	  │              └──────────────── Timestamp (YYYYMMDD-HHMMSS)
        │ 			  └─────────────────────────────── Group ID (from config)
        └───────────────────────────────────────────── Configurable prefix
```

<br/>

### How go-broadcast Determines What to Sync

1. **State Discovery** - Queries GitHub to find:
   - Latest commit in source repository
   - All sync branches in target repositories
   - Open sync pull requests

2. **Smart Comparison** - For each target:
   ```
   Source commit: abc123f (latest)
   Target's last sync: def456g (from branch name)
   Status: Behind → Needs sync ✓
   ```

3. **Content-Based Sync** - Only syncs files that actually changed:
   - Fetches current files from target (individual files or directory contents)
   - Applies transformations to source files
   - Compares content byte-by-byte with smart exclusion filtering
   - Skips unchanged files and processes directories concurrently

<br/>

### Pull Request Metadata

Each PR includes structured metadata for complete traceability:

```text
<!-- go-broadcast metadata
group:
  id: default
  name: Default Sync
source:
  repo: company/template-repo
  branch: master
  commit: abc123f7890
files:
  - src: .github/workflows/ci.yml
    dest: .github/workflows/ci.yml
directories:
  - src: .github/actions
    dest: .github/actions
    excluded: ["*.out", "*.test"]
    files_synced: 87
    processing_time_ms: 4
performance:
  total_files: 88
  api_calls_saved: 79
timestamp: 2025-01-23T14:30:52Z
-->
```

<br/>

### Why This Approach is Powerful

- **No State Files** - Everything lives in GitHub
- **Atomic Operations** - Each sync is self-contained
- **Full Audit Trail** - Branch and PR history shows all syncs
- **Disaster Recovery** - State can be reconstructed from GitHub
- **Works at Scale** - No state corruption with concurrent syncs

<br/>


## 💡 Usage Examples

### Common Use Cases

<details>
<summary><strong>Sync CI/CD workflows across microservices</strong></summary>

```yaml
version: 1
groups:
  - name: "CI/CD Templates"
    id: "ci-cd"
    priority: 1
    enabled: true
    source:
      repo: "company/ci-templates"
      branch: "main"
    targets:
      - repo: "company/user-service"
        blob_size_limit: "0"  # Disable filter for this target
        files:
          - src: "workflows/ci.yml"
            dest: ".github/workflows/ci.yml"
        transform:
          variables:
            SERVICE_NAME: "user-service"
```
</details>

<details>
<summary><strong>Sync entire directories with smart exclusions</strong></summary>

```yaml
version: 1
groups:
  - name: "GitHub Configuration"
    id: "github-config"
    priority: 1
    enabled: true
    source:
      repo: "company/ci-templates"
      branch: "main"
    targets:
      - repo: "company/microservice-a"
        directories:
          - src: ".github/workflows"
            dest: ".github/workflows"
            exclude: ["*-local.yml", "*.disabled"]
          - src: ".github/actions"
            dest: ".github/actions"
            # Smart defaults automatically exclude: *.out, *.test, *.exe, **/.DS_Store
        transform:
          repo_name: true
```
</details>

<details>
<summary><strong>Mixed file and directory synchronization</strong></summary>

```yaml
version: 1
groups:
  - name: "Mixed Content Sync"
    id: "mixed-sync"
    priority: 1
    enabled: true
    source:
      repo: "company/template-repo"
      branch: "main"
    targets:
      - repo: "company/service"
        files:
          - src: "Makefile"
            dest: "Makefile"
        directories:
          - src: "configs"
            dest: "configs"
            exclude: ["*.local", "*.secret"]
        transform:
          variables:
            SERVICE_NAME: "user-service"
```
</details>

<details>
<summary><strong>Automated PR management with assignees, reviewers, and labels</strong></summary>

```yaml
version: 1
groups:
  - name: "Security Policies"
    id: "security-sync"
    priority: 1
    enabled: true
    source:
      repo: "company/security-templates"
      branch: "main"
    defaults:
      pr_labels: ["automated-sync", "chore"]
      pr_assignees: ["tech-lead", "platform-team"]
      pr_reviewers: ["senior-dev1", "senior-dev2"]
      pr_team_reviewers: ["architecture-team"]
    targets:
      - repo: "company/critical-service"
        files:
          - src: "security/policies.yml"
            dest: "security/policies.yml"
        # Critical service needs security team review
        pr_labels: ["security-update", "high-priority"]
        pr_assignees: ["security-lead"]
        pr_reviewers: ["security-engineer"]
        pr_team_reviewers: ["security-team"]
```
</details>

<details>
<summary><strong>File and directory cleanup with deletions</strong></summary>

```yaml
version: 1
groups:
  - name: "Repository Cleanup"
    id: "cleanup-sync"
    description: "Clean up obsolete files while syncing new ones"
    priority: 1
    enabled: true
    source:
      repo: "company/template-repo"
      branch: "main"
    targets:
      - repo: "company/service-a"
        # Regular file syncing
        files:
          - src: ".github/workflows/new-ci.yml"
            dest: ".github/workflows/ci.yml"

        # File deletions - remove obsolete files
        # Note: src can be empty or omitted when delete: true
        files:
          - dest: ".github/workflows/old-ci.yml"
            delete: true
          - dest: "deprecated-config.json"
            delete: true

        # Directory operations
        directories:
          - src: ".github/actions"
            dest: ".github/actions"

        # Directory deletions - remove entire directories
        directories:
          - dest: "old-docs"
            delete: true
          - dest: ".github/legacy-workflows"
            delete: true

        transform:
          repo_name: true
```
</details>

<details>
<summary><strong>Target different branches for development workflows</strong></summary>

```yaml
version: 1
groups:
  - name: "Development Sync"
    id: "dev-sync"
    priority: 1
    enabled: true
    source:
      repo: "company/template-repo"
      branch: "main"
    targets:
      # Sync to main branch (production)
      - repo: "company/service-a"
        branch: "main"
        files:
          - src: ".github/workflows/production.yml"
            dest: ".github/workflows/ci.yml"

      # Sync to develop branch (staging)
      - repo: "company/service-a"
        branch: "develop"
        files:
          - src: ".github/workflows/staging.yml"
            dest: ".github/workflows/ci.yml"
        transform:
          variables:
            ENVIRONMENT: "staging"

      # Sync to feature branch
      - repo: "company/service-b"
        branch: "feature/new-deployment"
        files:
          - src: ".github/workflows/feature.yml"
            dest: ".github/workflows/ci.yml"
        transform:
          variables:
            ENVIRONMENT: "development"
```
</details>

<details>
<summary><strong>Review and merge pull requests</strong></summary>

```bash
# Review and merge a single PR
go-broadcast review-pr https://github.com/owner/repo/pull/123

# Review and merge multiple PRs in batch
go-broadcast review-pr \
  https://github.com/owner/repo/pull/123 \
  https://github.com/owner/repo/pull/124 \
  https://github.com/owner/repo/pull/125

# Use short format
go-broadcast review-pr owner/repo#123

# Review all PRs assigned to you (excludes drafts)
go-broadcast review-pr --all-assigned-prs

# Review and merge all assigned Dependabot PRs (CI gate enforced)
go-broadcast review-pr --all-assigned-prs --dependabot

# Preview what --dependabot would do without making changes
go-broadcast review-pr --all-assigned-prs --dependabot --dry-run

# Customize the review approval message
go-broadcast review-pr --message "Approved after testing" \
  https://github.com/owner/repo/pull/123

# Preview all assigned PRs without executing (dry run)
go-broadcast review-pr --all-assigned-prs --dry-run

# Review all assigned PRs with custom message
go-broadcast review-pr --all-assigned-prs --message "LGTM"

# Bypass branch protection with admin privileges (requires admin access)
go-broadcast review-pr --bypass https://github.com/owner/repo/pull/123

# Bypass and ignore status checks (dangerous - use with caution)
go-broadcast review-pr --bypass --ignore-checks https://github.com/owner/repo/pull/123
```

The `review-pr` command will:
1. Parse the PR URL(s) to extract owner, repo, and PR number (or fetch all assigned PRs with `--all-assigned-prs`)
2. Check if the PR is already merged or closed
3. Submit an approving review with your message (default: "LGTM")
4. Detect the repository's preferred merge method (squash, merge, or rebase)
5. Intelligently merge the PR using a try-and-fallback approach:
   - Tries to merge immediately first (optimistic)
   - If branch protection blocks merge, automatically enables auto-merge
   - Handles merge conflicts, pending checks, and required reviews gracefully

**All Assigned PRs Mode (`--all-assigned-prs`):**
- Automatically fetches all open pull requests assigned to you
- Excludes draft PRs from processing (only ready-for-review PRs are included)
- Cannot be used together with explicit PR URLs (mutually exclusive)
- Perfect for bulk reviewing and merging your assigned PRs
- Works with `--dry-run` to preview what would be processed
- Processes each PR sequentially with the same smart merge behavior

**Dependabot Mode (`--dependabot`):**
- Filter flag for `--all-assigned-prs` — must be combined with it (`--dependabot` alone errors out)
- Narrows the search to PRs authored by `app/dependabot` and assigned to you
  (configure `.github/dependabot.yml` with `assignees: [<your-username>]` so
  Dependabot auto-assigns new PRs)
- **Always enforces the CI gate**, regardless of `--bypass`:
  - **All checks passed** → approve + immediate merge
  - **Checks still running** → approve + enable GitHub auto-merge (non-blocking, moves on)
  - **Any check failed** → skip the PR (no review, no merge) and report in the summary
- **Bypasses the `GO_BROADCAST_AUTOMERGE_LABELS` requirement** — Dependabot PRs don't
  need the automerge label, so you don't have to configure Dependabot to apply it
- Compatible with `--bypass`: if branch protection blocks an otherwise-eligible PR,
  admin privileges are used as a fallback
- Compatible with `--dry-run`: lists matching Dependabot PRs and shows the intended
  action per PR without touching anything
- Example: `go-broadcast review-pr --all-assigned-prs --dependabot`

**Automerge Label Gating:**
- When `GO_BROADCAST_AUTOMERGE_LABELS` is configured, merge operations require the PR to have one of the specified labels
- **Label present**: Review + merge operations proceed as normal
- **Label missing**: Review/comment only, NO merge attempt (safe mode)
- **No labels configured**: Backwards compatible - merge proceeds without label check
- This prevents accidental merges and ensures only explicitly approved PRs are merged
- Configure via environment variable: `GO_BROADCAST_AUTOMERGE_LABELS=automerge,ready-to-merge`

**Ignoring Non-Required Status Checks:**
- The CI gate normally treats **any** failing check as a blocker, whereas GitHub only blocks a merge on the checks marked *required* in your branch ruleset
- Set `GO_BROADCAST_IGNORE_CHECKS` to a comma-separated list of check names to exclude from the gate — useful for advisory workflows (e.g. a repo's own "Dependabot Auto-merge" job) that report a failing check but are not required to merge
- Ignored checks are dropped from the pass/fail decision entirely; the remaining checks determine whether the PR proceeds
- Matching is **case-insensitive** and **ignores a leading emoji/symbol prefix**, so `Dependabot Auto-merge` matches the rendered `🤖 Dependabot Auto-merge`
- Configure via environment variable: `GO_BROADCAST_IGNORE_CHECKS=Dependabot Auto-merge,CodeQL`

**Smart Merge Behavior (Try-and-Fallback):**
- The command uses an intelligent try-first approach for maximum efficiency
- **Automerge label check**: If labels are configured, PRs without the label are review-only
- **Merge conflicts detected**: If the PR has merge conflicts, it enables auto-merge immediately
  - Warning: "⚠️  PR has merge conflicts - enabling auto-merge for when conflicts are resolved"
- **Optimistic merge attempt**: For PRs with the automerge label, it tries to merge immediately first
  - **Success**: If merge succeeds, the PR is merged right away ✓
  - **Branch protection detected**: If merge fails due to branch protection policies:
    - Automatically falls back to enabling auto-merge
    - Warning: "⚠️  Branch protection blocking merge - enabling auto-merge"
    - Success: "✓ Auto-merge enabled - will merge when requirements are met"
    - Handles: pending status checks, required reviews, or other protection rules
  - **Real errors**: Other errors (permissions, PR not found, etc.) fail as expected
- This ensures PRs get merged without manual intervention once all requirements are satisfied

**Admin Bypass Mode (`--bypass`):**
- Use `--bypass` to merge using admin privileges, bypassing branch protection rules
- Requires admin access to the repository
- By default, still waits for status checks to pass before merging
- Use `--ignore-checks` with `--bypass` to skip waiting for status checks (dangerous)
- Perfect for repos with "automerge" labels or other exceptions to review requirements
- Example: `go-broadcast review-pr --bypass https://github.com/owner/repo/pull/123`

**Merge Method Detection:**
- The command automatically queries the repository settings via GitHub API
- Uses the first allowed method in this priority: squash → merge → rebase
- Handles all three merge strategies supported by GitHub

**Batch Operations:**
- Process multiple PRs sequentially
- Continue on error (doesn't fail fast)
- Display summary showing:
  - How many PRs were merged immediately
  - How many have auto-merge enabled
  - How many were review-only (no automerge label)
  - How many failed
- All PRs are processed even if some fail
- Non-zero exit code if any PR fails

**Error Handling:**
- Skips PRs that are already merged (with warning)
- Reports PRs that are closed but not merged
- Provides clear error messages for failures
- Dry-run mode shows what would happen without making changes

</details>

### Essential Commands

```bash
# Validate and preview
go-broadcast validate --config sync.yaml
go-broadcast validate --skip-remote-checks        # Offline validation (no network checks)
go-broadcast validate --source-only               # Only validate source repo access
go-broadcast sync --dry-run --config sync.yaml

# Execute sync
go-broadcast sync --config sync.yaml
go-broadcast sync org/specific-repo --config sync.yaml
go-broadcast sync --clear-cache --config sync.yaml  # Clear module version cache before sync

# Database-backed configuration (alternative to YAML)
go-broadcast db init                              # Initialize database
go-broadcast db init --force                      # Force recreation (destroys existing data)
go-broadcast db import sync.yaml                  # Import existing YAML config
go-broadcast db import --force                    # Force import (replace existing config)
go-broadcast sync --from-db                       # Sync using database config
go-broadcast status --from-db                     # Check status from database
go-broadcast validate --from-db                   # Validate database config
go-broadcast cancel --from-db --groups "core"     # Cancel using database config

# Database status and inspection
go-broadcast db status                            # Show database status (version, table counts)
go-broadcast db status --json                     # Status in JSON format
go-broadcast db diff                              # Compare DB config vs YAML file
go-broadcast db diff --yaml my-config.yaml        # Compare against specific YAML file
go-broadcast db diff --detail                     # Show detailed field-level differences
go-broadcast db validate                          # Validate database consistency
go-broadcast db validate --json                   # Validation results in JSON

# Database export
go-broadcast db export --output backup.yaml       # Export entire config to YAML
go-broadcast db export --group core --output core-group.yaml  # Export specific group
go-broadcast db export --stdout                   # Export to stdout (the document only)
go-broadcast db export --stdout --format json     # Export to stdout as JSON

# Granular CLI management (full reference: docs/database.md)
go-broadcast db group list                        # List all groups
go-broadcast db group enable my-group             # Enable a group
go-broadcast db group disable my-group            # Disable a group
go-broadcast db group create                      # Create a new group
go-broadcast db group update my-group             # Update a group
go-broadcast db group delete my-group             # Delete a group
go-broadcast db target list                       # List all target repositories
go-broadcast db target add owner/repo             # Add a target repository
go-broadcast db target remove target-id           # Remove a target repository
go-broadcast db file-list list                    # List all file lists
go-broadcast db file-list create                  # Create a new file list
go-broadcast db file-list delete list-id          # Delete a file list
go-broadcast db dir-list list                     # List all directory lists
go-broadcast db dir-list create                   # Create a new directory list
go-broadcast db ref add-file-list target-id list-id   # Add file list ref to target
go-broadcast db ref add-dir-list target-id list-id    # Add dir list ref to target
go-broadcast db bulk add-file-list list-id t1 t2      # Add file list to multiple targets
go-broadcast db bulk add-dir-list list-id t1 t2       # Add dir list to multiple targets
# See docs/database.md for complete database documentation

# Repository analytics
go-broadcast analytics sync                       # Collect analytics for all orgs
go-broadcast analytics sync --org mrz1836         # Sync specific organization
go-broadcast analytics sync --security-only       # Security alerts only
go-broadcast analytics status                     # Show analytics status
go-broadcast analytics status mrz1836/go-broadcast # Status for specific repo

# Group-based sync operations
go-broadcast sync --groups "Default Sync" --config sync.yaml        # Sync only one group by name
go-broadcast sync --groups "default" --config sync.yaml             # Sync by group ID
go-broadcast sync --groups "core,security" --config sync.yaml       # Sync multiple groups
go-broadcast sync --skip-groups "experimental" --config sync.yaml   # Skip specific groups
go-broadcast sync --groups "core" org/repo1 --config sync.yaml      # Combine with target filtering
go-broadcast sync --groups "core,security" --confirm-scope 12 --config sync.yaml  # Confirm a large sync (>1 group or >5 repos) by stating the repo count

# Automerge configuration
go-broadcast sync --automerge --config sync.yaml                    # Add automerge labels to created PRs
go-broadcast sync --automerge --groups "core" --config sync.yaml    # Automerge with group filtering (adds labels)

# Monitor status of repositories
go-broadcast status --groups "core"
go-broadcast status --groups "core,security"

# Show all groups except specific ones
go-broadcast status --skip-groups "experimental"

# Troubleshooting and diagnostics
go-broadcast diagnose                    # Collect system diagnostic information
go-broadcast diagnose > diagnostics.json # Save diagnostics to file

# Cancel active syncs
go-broadcast cancel                                        # Cancel all active sync operations
go-broadcast cancel org/repo1                              # Cancel syncs for specific repository
go-broadcast cancel --groups "core"                        # Cancel syncs for specific group (much faster!)
go-broadcast cancel --groups "core,security"               # Cancel syncs for multiple groups
go-broadcast cancel --groups "core" org/repo1              # Cancel specific repo in a group
go-broadcast cancel --skip-groups "experimental"           # Cancel all except experimental group
go-broadcast cancel --dry-run                              # Preview what would be cancelled

# Query sync metrics and history
go-broadcast metrics                              # Summary statistics across all sync runs
go-broadcast metrics --last 7d                    # Runs from last 7 days
go-broadcast metrics --last 24h                   # Runs from last 24 hours
go-broadcast metrics --repo owner/repo-name       # Sync history for specific repository
go-broadcast metrics --run SR-20260215-abc123     # Details for a specific run ID
go-broadcast metrics --json                       # Output as JSON
go-broadcast metrics --last 24h --json            # Recent runs in JSON format

# Review and merge pull requests
go-broadcast review-pr <pr-url>                                      # Review and merge single PR
go-broadcast review-pr <url1> <url2> <url3>                         # Batch review and merge multiple PRs
go-broadcast review-pr --message "Looks good!" <pr-url>             # Custom review message
go-broadcast review-pr --dry-run <pr-url>                           # Preview without executing
go-broadcast review-pr owner/repo#123                               # Use short format
go-broadcast review-pr https://github.com/owner/repo/pull/123       # Use full URL
go-broadcast review-pr --all-assigned-prs                           # Review all PRs assigned to you
go-broadcast review-pr --all-assigned-prs --dry-run                 # Preview all assigned PRs
go-broadcast review-pr --all-assigned-prs --message "LGTM"          # Custom message for all assigned PRs
go-broadcast review-pr --all-assigned-prs --dependabot              # Auto-merge assigned Dependabot PRs (CI gate)
go-broadcast review-pr --all-assigned-prs --dependabot --dry-run    # Preview what --dependabot would do
go-broadcast review-pr --bypass <pr-url>                            # Bypass branch protection (admin)
go-broadcast review-pr --bypass --ignore-checks <pr-url>            # Bypass and skip status checks

# Module management
go-broadcast modules list                                         # List all modules in config
go-broadcast modules show github.com/example/module               # Show module details
go-broadcast modules versions github.com/example/module           # Show available versions for a module
go-broadcast modules validate                                     # Validate all module configurations
go-broadcast modules list --from-db                               # List modules from database config

# Scaffold and settings (docs/settings.md)
go-broadcast scaffold owner/repo "Description"               # Create repo with preset
go-broadcast scaffold owner/repo "Desc" --preset go-lib      # Use specific preset
go-broadcast scaffold owner/repo "Desc" --topics "go,tools"  # Add topics
go-broadcast scaffold owner/repo "Desc" --dry-run            # Preview without creating
go-broadcast settings apply owner/repo                       # Apply preset to existing repo
go-broadcast settings apply owner/repo --dry-run             # Preview changes
go-broadcast settings audit owner/repo                       # Audit repo against preset
go-broadcast settings audit --all                            # Audit all repos in database
go-broadcast settings audit owner/repo --json                # JSON output for CI

# Update go-broadcast (alias: upgrade)
go-broadcast update                      # Download & install the latest release
go-broadcast update --check              # Check for updates without installing
go-broadcast update --force              # Reinstall the latest even if already current
go-broadcast update --verbose            # Narrate each step and show release notes
```

### Configuration Reference

<details>
<summary><strong>🔄 File Transformations</strong></summary>

```yaml
transform:
  repo_name: true  # Updates Go module paths
  variables:
    SERVICE_NAME: "my-service"    # {{SERVICE_NAME}} → my-service
    ENVIRONMENT: "production"     # ${ENVIRONMENT} → production
```

With `repo_name`, the source's Go module path (from its root `go.mod`) becomes the module path declared in the target's root `go.mod`, which may differ from `github.com/<org>/<repo>` in case, by a `/vN` suffix, or entirely; repository URLs still use the target's `org/repo`. If either side has no `go.mod`, or it declares no module, only the `org/repo` replacement applies. A target `go.mod` that cannot be fetched (for example, after a rate limit) fails the files that need it instead of falling back, so a temporary error never reverts a target's module path.
</details>

<details>
<summary><strong>📁 File & Directory Mapping Options</strong></summary>

**File Mapping:**
```yaml
files:
  - src: "Makefile"         # Copy to same location
    dest: "Makefile"
  - src: "template.md"      # Rename during sync
    dest: "README.md"
  - src: "config/app.yml"   # Move to different directory
    dest: "configs/app.yml"
  - dest: "old-config.json" # Delete file (src can be omitted)
    delete: true
  - dest: "deprecated.yml"  # Delete file with explicit empty src
    src: ""
    delete: true
```

**Directory Mapping:**
```yaml
directories:
  - src: ".github/workflows"           # Basic directory sync
    dest: ".github/workflows"
  - src: ".github/actions"            # Directory with exclusions
    dest: ".github/actions"
    exclude: ["*.out", "*.test", "go-coverage"]
  - src: "docs"                        # Advanced directory options
    dest: "documentation"
    exclude: ["*.tmp", "**/draft/*"]
    preserve_structure: true           # Keep nested structure (default: true)
    include_hidden: true               # Include hidden files (default: true)
    transform:                         # Apply transforms to all files
      variables:
        VERSION: "v2.0"
  - dest: "legacy-docs"                # Delete entire directory
    delete: true
  - dest: "old-scripts"                # Delete directory (src can be omitted)
    src: ""
    delete: true
```

**Smart Default Exclusions:**
Automatically applied to all directories: `*.out`, `*.test`, `*.exe`, `**/.DS_Store`, `**/tmp/*`, `**/.git`

**File and Directory Deletions:**
- Set `delete: true` to remove files or directories from target repositories
- When deleting, the `src` field can be omitted or set to an empty string
- Deletions are processed alongside regular sync operations
- Perfect for cleaning up deprecated files, old CI workflows, or restructuring projects

</details>

<details>
<summary><strong>⚙️ Advanced Configuration</strong></summary>

```yaml
version: 1
groups:
  - name: "Platform Configuration"
    id: "platform-config"
    priority: 1
    enabled: true
    source:
      repo: "org/template-repo"
      branch: "master"
    # Global PR settings applied to ALL targets (merged with target-specific settings)
    global:
      pr_labels: ["automated-sync", "chore"]
      pr_assignees: ["platform-team"]
      pr_reviewers: ["platform-lead"]
      pr_team_reviewers: ["infrastructure-team"]
    # Default settings (fallback when no global or target settings)
    defaults:
      branch_prefix: "chore/sync-files"
      pr_labels: ["maintenance"]
      pr_assignees: ["maintainer1", "maintainer2"]
      pr_reviewers: ["reviewer1", "reviewer2"]
      pr_team_reviewers: ["platform-team"]
    targets:
      - repo: "org/target-repo"
        branch: "main"                        # Target branch for PRs (defaults to repo's default branch)
        files:
          - src: ".github/workflows/ci.yml"
            dest: ".github/workflows/ci.yml"
        directories:
          - src: ".github/actions"
            dest: ".github/actions"
            exclude: ["*.out", "go-coverage"]
        transform:
          repo_name: true
          variables:
            ENVIRONMENT: "production"
        # Additional PR settings merged with global settings
        # Final labels: ["automated-sync", "chore", "service-specific"]
        pr_labels: ["service-specific"]
        # Final assignees: ["platform-team", "service-owner"]
        pr_assignees: ["service-owner"]
        # Final reviewers: ["platform-lead", "service-reviewer"]
        pr_reviewers: ["service-reviewer"]
```
</details>

<details>
<summary><strong>📋 Reusable File & Directory Lists</strong></summary>

Define reusable file and directory lists to reduce configuration repetition when syncing the same files to multiple repositories.

```yaml
version: 1

# Define reusable file lists
file_lists:
  - id: "common-github-files"
    name: "Common GitHub Files"
    description: "Standard GitHub configuration files"
    files:
      - src: ".github/CODE_OF_CONDUCT.md"
        dest: ".github/CODE_OF_CONDUCT.md"
      - src: ".github/SECURITY.md"
        dest: ".github/SECURITY.md"
      - src: ".github/SUPPORT.md"
        dest: ".github/SUPPORT.md"

  - id: "editor-config"
    name: "Editor Configuration"
    description: "Editor and code formatting files"
    files:
      - src: ".editorconfig"
        dest: ".editorconfig"
      - src: ".gitattributes"
        dest: ".gitattributes"

# Define reusable directory lists
directory_lists:
  - id: "github-workflows"
    name: "GitHub Actions Workflows"
    description: "Standard CI/CD workflows"
    directories:
      - src: ".github/workflows"
        dest: ".github/workflows"
        exclude: ["*.tmp", "*.local"]

groups:
  - name: "standard-sync"
    id: "standard-sync"
    source:
      repo: "org/template-repo"
      branch: "master"
    targets:
      # Use lists for multiple repos
      - repo: "org/service-a"
        file_list_refs: ["common-github-files", "editor-config"]
        directory_list_refs: ["github-workflows"]
        # Can still add inline files
        files:
          - src: "LICENSE"
            dest: "LICENSE"

      - repo: "org/service-b"
        file_list_refs: ["common-github-files"]
        directory_list_refs: ["github-workflows"]
```

**Benefits:**
- Define file/directory lists once, use many times
- Easy updates - change lists in one place
- Mix references with inline files/directories
- Clear organization and reduced YAML duplication

</details>

<details>
<summary><strong>❌ Cancel Sync Operations</strong></summary>

When issues arise, you can cancel active sync operations to prevent unwanted changes. Group filtering makes cancellation much faster for multi-group configurations.

**Cancel sync operations when issues arise:**
```bash
# Cancel all active syncs (closes PRs and deletes branches)
go-broadcast cancel --config sync.yaml

# Cancel syncs for specific repositories only
go-broadcast cancel company/service1 company/service2

# Cancel syncs for specific groups (much faster for multi-group configs!)
go-broadcast cancel --groups "core"
go-broadcast cancel --groups "core,security"

# Cancel specific repository in a specific group
go-broadcast cancel --groups "third-party-libraries" company/repo1

# Cancel all except experimental group
go-broadcast cancel --skip-groups "experimental"

# Preview what would be cancelled without making changes
go-broadcast cancel --dry-run --config sync.yaml

# Close PRs but keep sync branches for later cleanup
go-broadcast cancel --keep-branches --config sync.yaml

# Add custom comment when closing PRs
go-broadcast cancel --comment "Cancelling due to template update" --config sync.yaml
```

**Performance Benefits:**
- **Without group filtering**: Scans all groups in your config (100+ API calls for 5 groups)
- **With `--groups "core"`**: Scans only the core group (20 API calls)
- **Result**: 5x faster cancellation for multi-group configurations

</details>

<details>
<summary><strong>🌐 Global PR Assignment Configuration</strong></summary>

The `global` section allows you to define PR assignments (labels, assignees, reviewers, team reviewers) that are **merged** with target-specific assignments rather than overridden. This provides powerful control over PR workflows across all repositories.

#### How It Works

**Merge Priority**: `global` + `target` → `defaults` (fallback)

- **Global settings** apply to ALL target repositories
- **Target settings** are merged with global settings (duplicates removed)
- **Default settings** are used only when neither global nor target settings exist

#### Example Configuration

```yaml
version: 1
groups:
  - name: "Workflow Distribution"
    id: "workflow-dist"
    priority: 1
    enabled: true
    source:
      repo: "org/template-repo"
      branch: "master"
    # Applied to ALL PRs across all targets
    global:
      pr_labels: ["automated-sync", "chore"]
      pr_assignees: ["platform-team"]
      pr_reviewers: ["platform-lead"]
      pr_team_reviewers: ["infrastructure-team"]
    # Fallback settings (used only if no global/target assignments)
    defaults:
      branch_prefix: "chore/sync-files"
      pr_labels: ["maintenance"]
    targets:
      # This repo gets ONLY global settings
      - repo: "org/service-a"
        files:
          - src: ".github/workflows/ci.yml"
            dest: ".github/workflows/ci.yml"
        # Effective PR settings:
        # Labels: ["automated-sync", "chore"]
        # Assignees: ["platform-team"]
        # Reviewers: ["platform-lead"]
        # Team reviewers: ["infrastructure-team"]
      # This repo gets global + target merged
      - repo: "org/service-b"
        files:
          - src: ".github/workflows/ci.yml"
            dest: ".github/workflows/ci.yml"
        pr_labels: ["critical", "service-b"]
        pr_assignees: ["service-b-owner"]
        # Effective PR settings (merged):
        # Labels: ["automated-sync", "chore", "critical", "service-b"]
        # Assignees: ["platform-team", "service-b-owner"]
        # Reviewers: ["platform-lead"] (from global)
        # Team reviewers: ["infrastructure-team"] (from global)
```

#### Use Cases

- **Organization-wide standards**: Apply consistent labels and assignees across all repositories
- **Platform team oversight**: Ensure platform team is always assigned to infrastructure changes
- **Security requirements**: Add security team reviewers to all template updates
- **Compliance labeling**: Automatically tag all PRs with audit/compliance labels
</details>

<details>
<summary><strong>🗄️ Database-Backed Configuration</strong></summary>

Use SQLite database instead of YAML files for dynamic configuration management, queryable config, and structured storage.

**Quick Start:**
```bash
# Initialize database
go-broadcast db init

# Import existing YAML configuration
go-broadcast db import sync.yaml

# Use database for all operations
go-broadcast sync --from-db
go-broadcast status --from-db --json
go-broadcast validate --from-db
go-broadcast cancel --from-db --groups "my-group"
```

**Query your configuration:**
```bash
# Which repos sync this file?
go-broadcast db query --file .github/workflows/ci.yml

# What files sync to this repo?
go-broadcast db query --repo company/service-name

# Which targets use this file list?
go-broadcast db query --file-list ai-files
```

**Export back to YAML (or JSON):**
```bash
# Export entire configuration
go-broadcast db export --output backup.yaml

# Export specific group
go-broadcast db export --group core --output core-group.yaml

# Export as JSON
go-broadcast db export --format json --output backup.json
```

**Benefits:**
- **Queryable**: Answer "which repos sync this file?" instantly
- **Structured**: SQLite schema with full validation
- **Backwards compatible**: Import/export YAML anytime
- **Works everywhere**: `--from-db` flag available on all commands
- **Transaction safety**: All-or-nothing imports with rollback

See the complete [Database Documentation](docs/database.md) for schema reference, CLI commands, and migration guide.

</details>

<br/>

## 📚 Documentation

- **Quick Start** – Get up and running in 5 minutes with the [Quick Start guide](#-quick-start)
- **Repository Settings** – Scaffold, apply, and audit repository settings at [docs/settings.md](docs/settings.md)
- **Configuration Guide** – Complete guide to group-based configuration at [docs/configuration-guide.md](docs/configuration-guide.md)
- **Database Backend** – Structured configuration storage with SQLite at [docs/database.md](docs/database.md)
- **Repository Analytics** – Track repo metrics and security alerts across organizations at [docs/database.md](docs/database.md#analytics-entity-relationship-diagram)
- **Module-Aware Sync** – Smart module versioning and synchronization at [docs/module-sync.md](docs/module-sync.md)
- **Group Examples** – Practical configuration patterns at [docs/group-examples.md](docs/group-examples.md)
- **Usage Examples** – Real-world scenarios in the [Usage Examples section](#-usage-examples)
- **Directory Sync Guide** – Complete guide to directory synchronization at [docs/directory-sync.md](docs/directory-sync.md)
- **Configuration Examples** – Browse practical patterns in the [examples directory](examples)
- **Troubleshooting** – Solve common issues with the [troubleshooting guide](docs/troubleshooting.md)
- **API Reference** – Dive into the godocs at [pkg.go.dev/github.com/mrz1836/go-broadcast](https://pkg.go.dev/github.com/mrz1836/go-broadcast)
- **Integration Tests** – End-to-end testing examples in [test/integration](test/integration)
- **Internal Utilities** – Shared testing and validation utilities in [internal](internal) packages
- **Performance** – Check the latest numbers in the [Performance section](#-performance)
- **Repository Features** – Full list of built-in CI/CD, security, and DX features at [.github/docs/repository-features.md](.github/docs/repository-features.md)
- **GitHub Workflows** – Workflow descriptions and the control center at [.github/docs/workflows.md](.github/docs/workflows.md)

<br/>

<details>
<summary><strong>🤖 AI-Powered Text Generation (Optional)</strong></summary>

go-broadcast can optionally use AI to generate intelligent PR descriptions and commit messages based on diff analysis.

**Quick Setup:**
```bash
export GO_BROADCAST_AI_ENABLED=true
export ANTHROPIC_API_KEY=sk-ant-...
```

**What Gets Generated:**
| Feature | AI Output | Fallback |
|---------|-----------|----------|
| PR Body | Context-aware description | Static template |
| Commit Message | Descriptive conventional commit | `sync: update N files` |

**Supported Providers:**
| Provider | Env Var | Default Model |
|----------|---------|---------------|
| Anthropic | `ANTHROPIC_API_KEY` | claude-sonnet-5-5 |
| OpenAI | `OPENAI_API_KEY` | gpt-6.1-sol |
| Google | `GEMINI_API_KEY` | gemini-4-argon |

**Performance Optimizations:**
- **Caching**: Identical diffs across repos reuse cached AI responses (SHA256-keyed)
- **Smart Truncation**: Large diffs are intelligently truncated to stay within token limits
- **Retry Logic**: Transient failures are automatically retried with exponential backoff

**Granular Control:**
```bash
GO_BROADCAST_AI_PR_ENABLED=true      # AI for PRs only
GO_BROADCAST_AI_COMMIT_ENABLED=true  # AI for commits only
```

**Important**: AI failures never block sync operations - they fall back to static templates silently.

See the [modular environment configuration](.github/env/README.md) for all AI configuration options.

</details>

<details>
<summary><strong>Repository Features</strong></summary>
<br/>

This repository includes 25+ built-in features covering CI/CD, security, code quality, developer experience, and community tooling.

**[View the full Repository Features list →](.github/docs/repository-features.md)**

</details>

<details>
<summary><strong>Library Deployment</strong></summary>
<br/>

This project uses [goreleaser](https://github.com/goreleaser/goreleaser) for streamlined binary and library deployment to GitHub. To get started, install it via:

```bash
brew install goreleaser
```

The release process is defined in the [.goreleaser.yml](.goreleaser.yml) configuration file.


Then create and push a new Git tag using:

```bash
magex version:bump push=true bump=patch branch=master
```

This process ensures consistent, repeatable releases with properly versioned artifacts and citation metadata.

</details>

<details>
<summary><strong>Build Commands</strong></summary>
<br/>

View all build commands

```bash script
magex help
```

</details>

<details>
<summary><strong>GitHub Workflows</strong></summary>
<br/>

All workflows are driven by modular configuration in [`.github/env/`](.github/env/README.md) — no YAML editing required.

**[View all workflows and the control center →](.github/docs/workflows.md)**

</details>

<details>
<summary><strong>Updating Dependencies</strong></summary>
<br/>

To update all dependencies in go.mod files, run:

```bash
# Update all dependencies
magex deps:update

# Update all modules
magex deps:update all-modules
```

This command ensures all dependencies are brought up to date in a single step, including Go modules and any tools managed by [MAGE-X](https://github.com/mrz1836/mage-x). It is the recommended way to keep your development environment and CI in sync with the latest versions.

To update the environment files with the latest tool versions, run:

```bash
# Dry run to preview changes
magex updateToolVersions

# Apply minor/patch updates (major version upgrades are skipped by default)
UPDATE_VERSIONS=true magex updateToolVersions

# Apply all updates including major version upgrades (e.g., v1.x.x to v2.x.x)
UPDATE_VERSIONS=true ALLOW_MAJOR_UPGRADES=true magex updateToolVersions

# Dry run against another repository's .github/ tree
UPDATE_VERSIONS_REPO=../go-fortress magex updateToolVersions
```

The updater reads the synced `.github/env/*.env` files (`90-*` and `99-*` overrides are never read or written) and checks only the pins those files actually set, so a repository that does not use a tool or image is left alone:

| What is pinned                                                                 | Version source            | Kept in lockstep                                                                                            |
|--------------------------------------------------------------------------------|---------------------------|-------------------------------------------------------------------------------------------------------------|
| `go install` tools (e.g. `MAGE_X_OASDIFF_VERSION`, `MAGE_X_VACUUM_VERSION`)    | Go module proxy `@latest` | Go-version holds (`MaxGoMinor`) where a baseline must keep installing on an older Go                        |
| Release binaries (e.g. `OSV_SCANNER_VERSION`, `MAGE_X_SQUAWK_VERSION`)         | GitHub Releases           | SHA-256 pins, from the release's checksum manifest (OSV-Scanner) or the Releases API asset digests (squawk) |
| Container images (`MAGE_X_POSTGRES_IMAGE`, `REDIS_IMAGE`, busybox placeholder) | Docker Hub tags           | The tag's multi-arch image index digest                                                                     |

A version bump is never written without its digests: if any pinned digest is missing for the new release, the bump is held and the reason is logged.

**Container image tracks.** Images are pinned as `<image>:<tag>@sha256:<digest>`. The updater moves a pin to the newest tag on the same track: the same major version, the same number of version components, and the same variant suffix. `postgres:18.7` follows `18.x` releases (never the floating `18`, `18.x-alpine`, or a beta), and `redis:7.4.7-alpine` follows `7.x.y-alpine` (never `-alpine3.22` or a release candidate). A newer major is reported but only applied with `ALLOW_MAJOR_UPGRADES=true`. When the tag is unchanged but was re-pushed with a new digest (a rebuild of the same release, typically for base-image security fixes), the new digest is written; set `REFRESH_IMAGE_DIGESTS=false` to keep pinned digests until the tag changes. The busybox placeholder has no env var: it is found as a `busybox:<tag>@sha256:<digest>` literal in the workflows, and a placeholder written by digest only is reported as untracked until it carries a tag.

**Copies move together.** When an image pin or a checksum digest changes, every copy of the old value across the repository's `.github/` tree (env files, workflows, composite actions, ci-tester fixtures, docs) is rewritten with it, and each changed file is logged. A dry run lists the files an update would change without writing anything; an update writes a `.backup` next to each changed file.

</details>

<details>
<summary><strong>Pre-commit Hooks</strong></summary>
<br/>

Set up the Go-Pre-commit System to run the same formatting, linting, and tests defined in [AGENTS.md](.github/AGENTS.md) before every commit:

```bash
# Install the latest go-pre-commit release into ~/.local/bin, verified against checksums.txt
VER=$(curl -fsSLI -o /dev/null -w '%{url_effective}' https://github.com/mrz1836/go-pre-commit/releases/latest | sed 's#.*/v##')
OS=$(uname -s | tr '[:upper:]' '[:lower:]'); ARCH=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
F="go-pre-commit_${VER}_${OS}_${ARCH}.tar.gz"; U="https://github.com/mrz1836/go-pre-commit/releases/download/v${VER}"
mkdir -p ~/.local/bin && cd "$(mktemp -d)" && curl -fsSLO "$U/$F" \
  && WANT=$(curl -fsSL "$U/go-pre-commit_${VER}_checksums.txt" | awk -v f="$F" '$2==f{print $1}') \
  && GOT=$( { command -v sha256sum >/dev/null && sha256sum "$F" || shasum -a 256 "$F"; } | awk '{print $1}') \
  && [ -n "$WANT" ] && [ "$WANT" = "$GOT" ] \
  && tar -xzf "$F" -C ~/.local/bin go-pre-commit

# Set up hooks in your repo, then optionally run them manually
go-pre-commit install
go-pre-commit run --all-files
```

The system is configured via the [modular environment configuration](.github/env/README.md) and provides 17x faster execution than traditional Python-based pre-commit hooks. See the [complete documentation](http://github.com/mrz1836/go-pre-commit) for details.

</details>

<details>
<summary><strong>Logging and Debugging</strong></summary>

go-broadcast provides comprehensive logging capabilities designed for debugging, monitoring, and troubleshooting. The logging system features intuitive verbose flags, component-specific debug modes, and automatic sensitive data redaction.

### Quick Start

```bash
# Basic logging levels
go-broadcast sync --log-level debug     # Debug level logging
go-broadcast sync --log-level info      # Info level logging (default)
go-broadcast sync --log-level warn      # Warning level logging
go-broadcast sync --log-level error     # Error level logging

# Collect comprehensive diagnostic information
go-broadcast diagnose                    # Display diagnostic info to stdout
go-broadcast diagnose > diagnostics.json # Save diagnostics to file for support
```

**Note**: Advanced verbose flags (`-v`, `-vv`, `-vvv`) and component-specific debug flags (`--debug-git`, `--debug-api`, etc.) are planned features not yet implemented. The current implementation supports `--log-level` for basic debugging.

### Log Levels

- **ERROR**: Critical failures that prevent operation
- **WARN**: Important issues that don't stop execution
- **INFO**: High-level operation progress (default)
- **DEBUG**: Detailed operation information (`--log-level debug`)

### Advanced Logging Features

#### Performance Monitoring
All operations are timed automatically. Look for `duration_ms` in logs:
```bash
# Find slow operations
go-broadcast sync --log-format json 2>&1 | \
  jq -r 'select(.duration_ms > 5000) | "\(.operation): \(.duration_ms)ms"'
```

#### Security and Compliance
- All tokens and secrets are automatically redacted
- Audit trail for configuration changes and repository access
- No sensitive data is ever logged

#### Troubleshooting Common Issues

**Git Authentication Issues**
```bash
# Enable debug logging to see git operations
go-broadcast sync --log-level debug

# Common indicators:
# - "Authentication failed" in git output
# - "Permission denied" errors
# - Check GH_TOKEN or GITHUB_TOKEN environment variables
```

**API Rate Limiting**
```bash
# Monitor operations with debug logging
go-broadcast sync --log-level debug 2>&1 | grep -i "rate"
```

**File Transformation Issues**
```bash
# Use debug logging to see operation details
go-broadcast sync --log-level debug

# Debug output shows:
# - File operations
# - Configuration processing
# - Error details
```

**State Discovery Problems**
```bash
# Enable debug logging for repository state information
go-broadcast sync --log-level debug

# Debug output includes:
# - Repository access attempts
# - Branch discovery
# - File discovery process
```

### Log Management

#### Debug Sessions
```bash
# Save debug session
go-broadcast sync --log-level debug 2> debug-$(date +%Y%m%d-%H%M%S).log

# Review debug logs
go-broadcast sync --log-level debug 2>&1 | tee sync-debug.log
```

#### Diagnostic Information Collection

The `diagnose` command collects comprehensive system information for troubleshooting:

```bash
# Collect all diagnostic information (JSON format)
go-broadcast diagnose

# Information collected includes:
# - System details (OS, architecture, CPU count, hostname)
# - go-broadcast --version and build information
# - Git and GitHub CLI versions
# - Environment variables (sensitive data automatically redacted)
# - Configuration file status and validation results
# - Timestamp and runtime information
```

**Note**: JSON log format (`--log-format json`) is a planned feature. The `diagnose` command provides JSON output for system information.

### Environment Variables

| Variable                  | Description            | Example |
|---------------------------|------------------------|---------|
| `NO_COLOR`                | Disable colored output | `1`     |

**Note**: Environment variables for log level and format are planned features not yet implemented.

For more detailed information, see the [comprehensive logging guide](docs/logging.md) and [enhanced troubleshooting guide](docs/troubleshooting.md).

</details>

<br/>

## 🧪 Examples & Tests

All unit tests and [examples](examples) run via [GitHub Actions](https://github.com/mrz1836/go-broadcast/actions) and use [Go version 1.26.x](https://go.dev/doc/go1.26). View the [configuration file](.github/workflows/fortress.yml).

Run all tests (fast):

```bash script
magex test
```

Run all tests with race detector (slower):
```bash script
magex test:race
```

<br/>

## ⚡ Performance

**Enterprise-grade performance** - Designed for high-scale repository management with zero-allocation critical paths.

### Performance Highlights

| Operation              | Performance     | Memory           |
|------------------------|-----------------|------------------|
| **Binary Detection**   | 587M+ ops/sec   | Zero allocations |
| **Content Comparison** | 239M+ ops/sec   | Zero allocations |
| **Cache Operations**   | 13.5M+ ops/sec  | Minimal memory   |
| **Batch Processing**   | 23.8M+ ops/sec  | Concurrent safe  |
| **Directory Sync**     | 32ms/1000 files | Linear scaling   |
| **Exclusion Engine**   | 107ns/op        | Zero allocations |

### Quick Benchmarks

<details>
<summary><strong>Commands for Benchmarking</strong></summary>

```bash
# Run quick benchmarks (CI default, <5 minutes)
magex bench

# Run heavy benchmarks manually (10-30 minutes)
# Includes worker pools, large datasets, real-world scenarios
mage benchHeavy

# Run all benchmarks (30-60 minutes)
mage benchAll

# Benchmark specific components
go test -bench=. -benchmem ./internal/algorithms
go test -bench=. -benchmem ./internal/cache

# Run heavy benchmarks with custom settings
go test -bench=. -benchmem -tags=bench_heavy -benchtime=1s ./...

# Try the profiling demo
go run ./cmd/profile_demo
```

**Note:** Heavy benchmarks (worker pools with 1000+ tasks, large directory syncs, memory efficiency tests) are excluded from CI to prevent timeouts. Use `mage benchHeavy` for comprehensive performance testing during development.

</details>

<details>
<summary><strong>Complete Benchmark Results & Profiling Tools</strong></summary>

### Performance Analysis Tools

- **🔬 100+ Benchmarks** covering all major components
- **📊 CPU & Memory Profiling** with detailed analysis
- **📈 Performance Reports** in HTML, JSON, and Markdown
- **🔍 Goroutine Analysis** for concurrency debugging
- **⚡ Zero-Allocation** operations in critical paths

### Complete Performance Results

The following benchmarks were run on Apple M1 Max (updated January 2025):

| Benchmark                      | Operations  | ns/op   | B/op  | allocs/op |
|--------------------------------|-------------|---------|-------|-----------|
| **Core Algorithms**            |
| BinaryDetection (Small Text)   | 5,852,616   | 204.5   | 0     | 0         |
| BinaryDetection (Large Text)   | 179,217     | 6,606   | 0     | 0         |
| BinaryDetection (Small Binary) | 335,143,730 | 3.6     | 0     | 0         |
| BinaryDetection (Large Binary) | 587,204,924 | 2.0     | 0     | 0         |
| DiffOptimized (Identical)      | 239,319,295 | 5.0     | 0     | 0         |
| DiffOptimized (Different)      | 4,035,818   | 297.2   | 240   | 10        |
| DiffOptimized (Large Similar)  | 250,452     | 4,711   | 5,492 | 7         |
| BatchProcessor                 | 23,842,558  | 54.3    | 25    | 1         |
| **Cache Operations**           |
| Cache Set                      | 6,067,380   | 177.4   | 48    | 4         |
| Cache Get (Hit)                | 11,481,175  | 103.8   | 7     | 1         |
| Cache Get (Miss)               | 13,565,466  | 89.4    | 32    | 2         |
| Cache GetOrLoad                | 11,330,936  | 106.2   | 16    | 1         |
| **Performance Profiling**      |
| CaptureMemStats                | 58,352      | 20,476  | 0     | 0         |
| CaptureMemoryStats             | 3,475       | 302,402 | 107   | 4         |
| MeasureOperation               | 4,032       | 316,467 | 107   | 4         |

### Performance Characteristics

go-broadcast is designed for efficiency:

- **Binary detection** executes 587M+ operations/second with zero allocations for binary files
- **Content comparison** performs 239M+ operations/second for identical files with zero allocations
- **Cache operations** handle 13.5M+ get operations/second with minimal memory usage
- **Batch processing** manages 23.8M+ operations/second for concurrent tasks
- **Memory profiling** captures detailed statistics at 58K+ operations/second
- **Performance monitoring** measures operations at 3K+ captures/second with comprehensive metrics
- **Zero-allocation paths** optimized algorithms avoid memory allocation in critical operations
- **Concurrent operations** sync multiple repositories simultaneously (configurable concurrency)
- **GitHub API optimization** reduces API calls through intelligent state discovery
- **Memory efficiency** most core operations use minimal allocations
- **Test coverage** maintained at >85% across core packages with comprehensive error handling

> Performance varies based on GitHub API rate limits, network conditions, and repository sizes.

### Profiling Documentation

📚 **Complete Performance Guide:**
- [Performance Guide](docs/performance-guide.md) - Complete benchmarking, profiling, and optimization reference

</details>

<br/>

## 🛠️ Code Standards
Read more about this Go project's [code standards](.github/CODE_STANDARDS.md).

<br/>

## 🤖 AI Usage & Assistant Guidelines
Read the [AI Usage & Assistant Guidelines](.github/tech-conventions/ai-compliance.md) for details on how AI is used in this project and how to interact with AI assistants.

<br/>

## 👥 Maintainers
| [<img src="https://github.com/mrz1836.png" height="50" width="50" alt="MrZ" />](https://github.com/mrz1836) |
|:-----------------------------------------------------------------------------------------------------------:|
|                                      [MrZ](https://github.com/mrz1836)                                      |

<br/>

## 🤝 Contributing
View the [contributing guidelines](.github/CONTRIBUTING.md) and please follow the [code of conduct](.github/CODE_OF_CONDUCT.md).

### How can I help?
All kinds of contributions are welcome :raised_hands:!
The most basic way to show your support is to star :star2: the project, or to raise issues :speech_balloon:.
You can also support this project by [becoming a sponsor on GitHub](https://github.com/sponsors/mrz1836) :clap:
or by making a [**bitcoin donation**](https://mrz1818.com/?tab=tips&utm_source=github&utm_medium=sponsor-link&utm_campaign=go-broadcast&utm_term=go-broadcast&utm_content=go-broadcast) to ensure this journey continues indefinitely! :rocket:

[![Stars](https://img.shields.io/github/stars/mrz1836/go-broadcast?label=Please%20like%20us&style=social&v=1)](https://github.com/mrz1836/go-broadcast/stargazers)

<br/>

## 📝 License

[![License](https://img.shields.io/github/license/mrz1836/go-broadcast.svg?style=flat&v=1)](LICENSE)
