<div align="center">

# 🗄️ Database Backend

**Structured Configuration Storage for go-broadcast**

[![SQLite](https://img.shields.io/badge/SQLite-3-003B57?logo=sqlite&logoColor=white)](https://sqlite.org/)
[![GORM v2](https://img.shields.io/badge/GORM-v2-00ADD8?logo=go&logoColor=white)](https://gorm.io/)
[![Pure Go](https://img.shields.io/badge/Pure%20Go-No%20CGO-00ADD8?logo=go&logoColor=white)](https://go.dev/)

</div>

<br>

## 📑 Navigation

<table align="center">
  <tr>
    <td align="center" width="33%">
       🚀&nbsp;<a href="#-quick-start"><code>Quick&nbsp;Start</code></a>
    </td>
    <td align="center" width="33%">
       📊&nbsp;<a href="#-schema-reference"><code>Schema&nbsp;Reference</code></a>
    </td>
    <td align="center" width="33%">
       🔄&nbsp;<a href="#-importexport"><code>Import/Export</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       ⌨️&nbsp;<a href="#-cli-commands"><code>CLI&nbsp;Commands</code></a>
    </td>
    <td align="center">
       🤖&nbsp;<a href="#crud-commands"><code>CRUD&nbsp;Commands</code></a>
    </td>
    <td align="center">
       🔍&nbsp;<a href="#-queries"><code>Queries</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       🧪&nbsp;<a href="#-testing"><code>Testing</code></a>
    </td>
    <td align="center">
       ⚡&nbsp;<a href="#-performance"><code>Performance</code></a>
    </td>
    <td align="center">
       🏗️&nbsp;<a href="#-architecture"><code>Architecture</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       ⚙️&nbsp;<a href="#-configuration"><code>Configuration</code></a>
    </td>
    <td align="center">
       📈&nbsp;<a href="#-metrics-command"><code>Metrics&nbsp;Command</code></a>
    </td>
    <td align="center">
    </td>
  </tr>
</table>

<br>

## 🚀 Quick Start

### Initialize Database

```bash
# Create a new database
go-broadcast db init

# Check database status
go-broadcast db status
```

### Import Existing YAML Configuration

```bash
# Import your existing sync.yaml
go-broadcast db import sync.yaml
```

### Query Configuration

```bash
# Which repos sync this file?
go-broadcast db query --file .github/workflows/ci.yml

# What files sync to this repo?
go-broadcast db query --repo owner/my-repo

# Which targets use this file list?
go-broadcast db query --file-list ai-files
```

### Export to YAML or JSON

```bash
# Export entire configuration
go-broadcast db export --output sync-exported.yaml

# Export single group
go-broadcast db export --group my-tools --output group.yaml

# Export to stdout (only the document goes to stdout; progress goes to stderr)
go-broadcast db export --stdout

# Export as JSON (same keys, same order as the YAML)
go-broadcast db export --stdout --format json
```

### Use Database Configuration

The `--from-db` flag works with all configuration-based commands:

```bash
# Sync from database
go-broadcast sync --from-db
go-broadcast sync --from-db --groups "core,security"
go-broadcast sync --from-db --dry-run

# Check status from database
go-broadcast status --from-db
go-broadcast status --from-db --json

# Validate database configuration
go-broadcast validate --from-db

# Cancel operations using database configuration
go-broadcast cancel --from-db --groups "my-group"

# List modules from database
go-broadcast modules list --from-db
```

<br>

## 📊 Schema Reference

### Entity Relationship Diagram

```
    ┌──────────────┐
    │   clients    │
    └──────┬───────┘
           │ 1:N
           ▼
    ┌──────────────┐
    │organizations │
    └──────┬───────┘
           │ 1:N
           ▼
    ┌──────────────┐
    │    repos     │
    └──────────────┘
           ▲
           │ repo_id FK
           │
           │ ┌──────────────┐
           │ │   configs    │
           │ └──────┬───────┘
           │        │
           ├────────┴───────────┐
           │                    │
           ▼                    ▼
    ┌──────────────┐       ┌──────────────┐
    │    groups    │       │  file_lists  │
    └──────┬───────┘       └──────┬───────┘
           │                      │
           ├────┐                 │
           │    │                 ▼
           ▼    ▼         ┌─────────────────┐
    ┌─────────┐ │         │ file_mappings   │
    │ sources │─┘         │  (polymorphic)  │
    └─────────┘           └─────────────────┘
           │
           ▼
    ┌──────────────┐
    │   targets    │◄────────┐
    └──────┬───────┘         │
           │                 │
           ├─────────────────┤
           │                 │
           ▼                 │
    ┌──────────────┐         │
    │  transforms  │         │
    │ (polymorphic)│         │
    └──────────────┘         │
                             │
    ┌────────────────────────┤
    │ target_file_list_refs  │
    └────────────────────────┘
```

### Analytics Entity Relationship Diagram

```
    ┌──────────────┐
    │organizations │
    └──────┬───────┘
           │ 1:N
           ▼
    ┌──────────────┐
    │    repos     │  (unified: config + analytics)
    └──────┬───────┘
           │
           ├── 1:N ──►  ┌──────────────────────┐
           │            │ repository_snapshots │
           │            └──────────────────────┘
           │
           ├── 1:N ──►  ┌─────────────────┐
           │            │ security_alerts │
           │            └─────────────────┘
           │
           └── 1:N ──►  ┌──────────────────────┐
                        │ ci_metrics_snapshots │
                        └──────────────────────┘

    ┌──────────────┐
    │  sync_runs   │  (standalone)
    └──────────────┘
```

### Broadcast Sync Tracking Entity Relationship Diagram

```
    ┌──────────────────────────────┐
    │     broadcast_sync_runs      │
    └──────────────┬───────────────┘
                   │ 1:N
                   ▼
    ┌──────────────────────────────────┐
    │  broadcast_sync_target_results   │
    └──────────────┬───────────────────┘
                   │ 1:N
                   ▼
    ┌──────────────────────────────┐
    │  broadcast_sync_file_changes │
    └──────────────────────────────┘
```

<details>
<summary><b>clients</b> — Top-level owner entities</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `name` | text | Client name (unique) |
| `description` | text | Client description |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Has many `organizations`

</details>

<details>
<summary><b>organizations</b> — GitHub organizations</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `client_id` | uint | Foreign key to `clients` |
| `name` | text | Organization name (unique, e.g. "my-org") |
| `description` | text | Organization description |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `clients`
- Has many `repos`

</details>

<details>
<summary><b>repos</b> — Repository records with comprehensive GitHub metadata</summary>

This table stores configuration repositories with rich metadata automatically synced from GitHub during analytics collection.

**Base Fields:**

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `organization_id` | uint | Foreign key to `organizations` |
| `name` | text | Short repo name (e.g. "go-broadcast") |
| `full_name` | text | Persisted "org/repo" format (unique) |
| `description` | text | Repository description |
| `metadata` | text | JSON metadata for extensibility |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**GitHub Metadata Fields:**

*Language & Topics:*
| Column | Type | Description |
|--------|------|-------------|
| `language` | text | Primary programming language (indexed) |
| `topics` | text | JSON array of repository topics/tags |
| `license` | text | License key (e.g. "MIT") (indexed) |

*Repository Status:*
| Column | Type | Description |
|--------|------|-------------|
| `is_private` | bool | Private repository flag (indexed) |
| `is_archived` | bool | Archived repository flag (indexed) |
| `is_fork` | bool | Fork status (indexed) |
| `fork_parent` | text | Parent repo full name if forked (e.g. "owner/repo") |
| `default_branch` | text | Default branch name (e.g. "main", "master") |

*Repository Features:*
| Column | Type | Description |
|--------|------|-------------|
| `has_issues_enabled` | bool | Issues feature enabled |
| `has_wiki_enabled` | bool | Wiki feature enabled |
| `has_discussions_enabled` | bool | Discussions feature enabled |

*URLs:*
| Column | Type | Description |
|--------|------|-------------|
| `homepage_url` | text | Project homepage URL |
| `html_url` | text | GitHub web URL |
| `ssh_url` | text | SSH clone URL |
| `clone_url` | text | HTTPS clone URL |

*Size & Timestamps:*
| Column | Type | Description |
|--------|------|-------------|
| `disk_usage_kb` | int | Repository size in kilobytes |
| `github_created_at` | datetime | Repository creation date on GitHub |
| `last_pushed_at` | datetime | Last code push timestamp |
| `github_updated_at` | datetime | Last metadata update on GitHub |

*Analytics Sync Fields:*
| Column | Type | Description |
|--------|------|-------------|
| `metadata_etag` | text | ETag for conditional metadata API requests |
| `security_etag` | text | ETag for conditional security API requests |
| `last_sync_at` | datetime | Last analytics sync timestamp |
| `last_sync_run_id` | uint | Links to the SyncRun that last processed this repo |

*Broadcast Sync Fields:*
| Column | Type | Description |
|--------|------|-------------|
| `last_broadcast_sync_at` | datetime | Last broadcast sync timestamp |
| `last_broadcast_sync_run_id` | uint | FK to broadcast_sync_runs |

**Relations:**
- Belongs to `organizations`
- Has many `repository_snapshots`
- Has many `security_alerts`
- Has many `ci_metrics_snapshots`

**Indexes:**
- Unique composite: `(organization_id, name)`
- Unique: `full_name`
- Single column: `language`, `license`, `is_private`, `is_archived`, `is_fork`

**Sync Flow:**
```
GitHub GraphQL API (analytics sync)
    ↓
repos table (direct write — single source of truth)
```

**Use Cases:**

```sql
-- Filter repositories by programming language
SELECT name, language FROM repos WHERE language = 'Go';

-- Find archived repositories
SELECT name, is_archived FROM repos WHERE is_archived = true;

-- Query by license type
SELECT name, license FROM repos WHERE license = 'MIT';

-- Search topics (JSON contains)
SELECT name, topics FROM repos WHERE topics LIKE '%golang%';

-- Active private repositories
SELECT name FROM repos WHERE is_private = true AND is_archived = false;

-- Find forks and their parents
SELECT name, fork_parent FROM repos WHERE is_fork = true;

-- Repositories with discussions enabled
SELECT name FROM repos WHERE has_discussions_enabled = true;

-- Get clone URLs for all repos
SELECT name, clone_url, ssh_url FROM repos;
```

</details>

<details>
<summary><b>configs</b> — Root configuration container</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `external_id` | text | User-facing ID (unique) |
| `name` | text | Configuration name |
| `version` | int | Schema version |
| `metadata` | text | JSON metadata for extensibility |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Has many `groups`
- Has many `file_lists`
- Has many `directory_lists`

</details>

<details>
<summary><b>groups</b> — Sync group definitions</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `config_id` | uint | Foreign key to `configs` |
| `external_id` | text | User-facing ID (unique) |
| `name` | text | Group name |
| `description` | text | Group description |
| `priority` | int | Execution priority |
| `enabled` | *bool | Enable/disable group |
| `position` | int | Ordering for export |
| `metadata` | text | JSON metadata |

**Relations:**
- Belongs to `configs`
- Has one `sources` (source repository)
- Has one `group_globals` (global settings)
- Has one `group_defaults` (default PR settings)
- Has many `targets` (target repositories)
- Has many `group_dependencies` (dependency graph)

</details>

<details>
<summary><b>group_globals</b> — Group-level global PR settings</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `group_id` | uint | Foreign key to `groups` (1:1, unique) |
| `pr_labels` | text | JSON array of PR labels |
| `pr_assignees` | text | JSON array of assignees |
| `pr_reviewers` | text | JSON array of reviewers |
| `pr_team_reviewers` | text | JSON array of team reviewers |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `groups` (1:1)

**Purpose:**
- Stores global PR settings that apply to all targets in a group
- Can be overridden by target-specific PR settings

</details>

<details>
<summary><b>group_defaults</b> — Group-level default settings</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `group_id` | uint | Foreign key to `groups` (1:1, unique) |
| `branch_prefix` | text | Default branch prefix for PRs |
| `pr_labels` | text | JSON array of default PR labels |
| `pr_assignees` | text | JSON array of default assignees |
| `pr_reviewers` | text | JSON array of default reviewers |
| `pr_team_reviewers` | text | JSON array of default team reviewers |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `groups` (1:1)

**Purpose:**
- Provides default values for targets that don't specify their own settings

</details>

<details>
<summary><b>group_dependencies</b> — Group dependency graph</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `group_id` | uint | Foreign key to `groups` |
| `depends_on_id` | text | External ID of dependency group |
| `position` | int | Ordering for dependency resolution |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |

**Relations:**
- Belongs to `groups`

**Purpose:**
- Tracks which groups depend on other groups
- Used for execution ordering and circular dependency detection

**Indexes:**
- `group_id` for fast dependency lookups

</details>

<details>
<summary><b>sources</b> — Source repository configuration</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `group_id` | uint | Foreign key to `groups` (1:1) |
| `repo_id` | uint | Foreign key to `repos` |
| `branch` | text | Branch name |
| `blob_size_limit` | text | Max blob size |
| `security_email` | text | Security contact |
| `support_email` | text | Support contact |
| `metadata` | text | JSON metadata |

**Relations:**
- Belongs to `groups` (1:1)
- Belongs to `repos` (via `repo_id`)

**Validation:**
- `repo_id`: Must reference a valid repo
- `branch`: Must be valid branch name
- Emails: Must be valid email addresses

</details>

<details>
<summary><b>targets</b> — Target repository configuration</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `group_id` | uint | Foreign key to `groups` |
| `repo_id` | uint | Foreign key to `repos` |
| `branch` | text | Branch name |
| `blob_size_limit` | text | Max blob size limit |
| `clone_mode` | text | How syncs clone the target: `sparse` (default when empty) or `full` |
| `security_email` | text | Security contact email |
| `support_email` | text | Support contact email |
| `pr_labels` | text | JSON array of PR labels |
| `pr_assignees` | text | JSON array of assignees |
| `pr_reviewers` | text | JSON array of reviewers |
| `pr_team_reviewers` | text | JSON array of team reviewers |
| `position` | int | Ordering for export |
| `metadata` | text | JSON metadata |

**Relations:**
- Belongs to `groups`
- Belongs to `repos` (via `repo_id`)
- Has many `file_mappings` (polymorphic)
- Has many `directory_mappings` (polymorphic)
- Has zero or one `transforms` (polymorphic)
- Many-to-many with `file_lists` via `target_file_list_refs`
- Many-to-many with `directory_lists` via `target_directory_list_refs`

</details>

<details>
<summary><b>file_lists</b> — Reusable file mapping lists</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `config_id` | uint | Foreign key to `configs` |
| `external_id` | text | User-facing ID (unique) |
| `name` | text | List name |
| `description` | text | List description |
| `position` | int | Ordering for export |
| `metadata` | text | JSON metadata |

**Relations:**
- Belongs to `configs`
- Has many `file_mappings` (polymorphic)
- Many-to-many with `targets` via `target_file_list_refs`

</details>

<details>
<summary><b>file_mappings</b> — File source/destination mappings (polymorphic)</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `owner_type` | text | "target" or "file_list" |
| `owner_id` | uint | Foreign key to owner |
| `src` | text | Source file path |
| `dest` | text | Destination file path |
| `delete_flag` | bool | Delete this file from target |
| `position` | int | Ordering for export |
| `metadata` | text | JSON metadata |

**Validation:**
- `src`: Required unless `delete_flag=true`
- `dest`: Always required
- Paths: No directory traversal (`../`)

**Indexes:**
- Composite: `(owner_type, owner_id)` for polymorphic lookups
- `dest` for query-by-file

</details>

<details>
<summary><b>directory_mappings</b> — Directory sync mappings (polymorphic)</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `owner_type` | text | "target" or "directory_list" |
| `owner_id` | uint | Foreign key to owner |
| `src` | text | Source directory path |
| `dest` | text | Destination directory path |
| `exclude` | text | JSON array of exclusion patterns |
| `include_only` | text | JSON array of inclusion patterns |
| `preserve_structure` | *bool | Preserve directory structure |
| `include_hidden` | *bool | Include hidden files |
| `delete_flag` | bool | Delete this directory from target |
| `module_config` | text | JSON module configuration |
| `position` | int | Ordering for export |
| `metadata` | text | JSON metadata |

**Relations:**
- Polymorphic: Belongs to `targets` or `directory_lists`
- Has zero or one `transforms` (polymorphic)

</details>

<details>
<summary><b>transforms</b> — Template variable transformations (polymorphic)</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `owner_type` | text | "target" or "directory_mapping" |
| `owner_id` | uint | Foreign key to owner |
| `repo_name` | bool | Enable repo name variable |
| `variables` | text | JSON map of custom variables |
| `metadata` | text | JSON metadata |

**Variables:**
- `{{ repo_name }}`: Target repository name
- Custom variables from `variables` JSON map

</details>

<details>
<summary><b>target_file_list_refs</b> — Many-to-many join table</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `target_id` | uint | Foreign key to `targets` |
| `file_list_id` | uint | Foreign key to `file_lists` |
| `position` | int | Ordering for export |
| `metadata` | text | JSON metadata |

**Indexes:**
- Unique composite: `(target_id, file_list_id)`

</details>

<details>
<summary><b>target_directory_list_refs</b> — Many-to-many join table for directory lists</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `target_id` | uint | Foreign key to `targets` |
| `directory_list_id` | uint | Foreign key to `directory_lists` |
| `position` | int | Ordering for export |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |

**Relations:**
- Belongs to `targets`
- Belongs to `directory_lists`

**Indexes:**
- Unique composite: `(target_id, directory_list_id)`

</details>

<details>
<summary><b>schema_migrations</b> — Schema version tracking</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `version` | text | Schema version string (unique) |
| `applied_at` | datetime | When migration was applied |
| `description` | text | Human-readable description |
| `checksum` | text | Integrity verification hash |

**Purpose:**
- Tracks applied schema migrations
- Enables safe schema evolution

**Indexes:**
- Unique index on `version`

</details>

<details>
<summary><b>repository_snapshots</b> — Point-in-time repository metrics</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `repository_id` | uint | Foreign key to `repos` |
| `snapshot_at` | datetime | Timestamp of snapshot |
| `stars` | int | Stargazers count |
| `forks` | int | Forks count |
| `watchers` | int | Watchers count |
| `open_issues` | int | Open issues count |
| `open_prs` | int | Open pull requests count |
| `branch_count` | int | Total branches |
| `latest_release` | text | Latest release tag name |
| `latest_release_at` | datetime | Latest release date |
| `latest_tag` | text | Latest tag name |
| `latest_tag_at` | datetime | Latest tag date |
| `repo_updated_at` | datetime | Last activity on repo |
| `pushed_at` | datetime | Last code push timestamp |
| `dependabot_alert_count` | int | Open Dependabot alert count |
| `code_scanning_alert_count` | int | Open code scanning alert count |
| `secret_scanning_alert_count` | int | Open secret scanning alert count |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `repos`

**Indexes:**
- Index on `repository_id`
- Index on `snapshot_at`

**Purpose:**
- Captures point-in-time metrics for trend analysis
- Uses timestamp (not date-only) to support future hourly snapshots

</details>

<details>
<summary><b>security_alerts</b> — Security alert tracking (Dependabot, code scanning, secret scanning)</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `repository_id` | uint | Foreign key to `repos` |
| `alert_type` | text | Alert source: `dependabot`, `code_scanning`, `secret_scanning` |
| `alert_number` | int | Alert number from GitHub API |
| `state` | text | Alert state: `open`, `fixed`, `dismissed` |
| `severity` | text | Severity level: `critical`, `high`, `medium`, `low` |
| `summary` | text | Short summary |
| `description` | text | Full description |
| `html_url` | text | Link to alert on GitHub |
| `alert_created_at` | datetime | When GitHub alert was created |
| `fixed_at` | datetime | When alert was fixed |
| `dismissed_at` | datetime | When alert was dismissed |
| `dismissed_reason` | text | Reason for dismissal |
| `alert_data` | text | JSON blob of type-specific data (CVSS, CWE, package info) |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | DB record creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `repos`

**Indexes:**
- Index on `repository_id`
- Index on `alert_type`
- Index on `state`
- Index on `severity`
- Index on `alert_number`

</details>

<details>
<summary><b>ci_metrics_snapshots</b> — Point-in-time CI metrics from GoFortress workflow artifacts</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `repository_id` | uint | Foreign key to `repos` |
| `snapshot_at` | datetime | Timestamp of snapshot |
| `workflow_run_id` | int64 | GitHub Actions workflow run ID |
| `workflow_run_attempt` | int | Attempt of the workflow run (re-running a run keeps its ID and increments this) |
| `branch` | text | Branch the workflow ran on |
| `commit_sha` | text | Commit SHA of the workflow run |
| `artifacts_complete` | bool | Every artifact the collector tried to read was downloaded |
| `reused` | bool | Metrics were carried forward from the previous snapshot because the newest successful run was unchanged |
| `go_files_loc` | int | Lines of code in Go files |
| `test_files_loc` | int | Lines of code in test files |
| `go_files_count` | int | Number of Go source files |
| `test_files_count` | int | Number of test files |
| `test_count` | int | Total unit test count |
| `benchmark_count` | int | Total benchmark count |
| `coverage_percent` | float64 | Code coverage percentage (nullable) |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `repos`

**Indexes:**
- Index on `repository_id`
- Index on `snapshot_at`
- Index on `workflow_run_id`

**Purpose:**
- Captures CI metrics from GoFortress workflow artifacts for trend analysis
- Sources:
  - **LOC metrics**: `loc-stats` (JSON - primary), `statistics-section` (markdown - fallback)
  - **Test count**: `ci-results-*/.mage-x/ci-results.jsonl` (JSONL - primary), `tests-section` (markdown - fallback)
  - **Coverage**: `coverage-stats-internal` (JSON)
  - **Benchmarks**: `bench-stats-*` (JSON)
- Tracks code size, test coverage, and test/benchmark counts over time
- Test count uses `unique_total` from ci-results for accurate unique test function count
- A new snapshot is written on every analytics sync. When the newest successful run
  (same ID and attempt) is the run behind the previous snapshot, that snapshot had
  coverage, and all of its artifacts were downloaded, the metrics are carried forward
  (`reused = true`) instead of downloading the same artifacts again. A completed run's
  artifacts never change, so the values are identical. `analytics sync --full` always
  downloads.

</details>

<details>
<summary><b>sync_runs</b> — Analytics sync execution tracking</summary>

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `started_at` | datetime | When sync started |
| `completed_at` | datetime | When sync completed |
| `status` | text | Execution status: `running`, `completed`, `failed`, `partial` |
| `sync_type` | text | Sync type: `full`, `security_only`, `metadata_only` |
| `org_filter` | text | Organization filter (empty = all orgs) |
| `repo_filter` | text | Repository filter (empty = all repos) |
| `repos_processed` | int | Total repos processed |
| `repos_skipped` | int | Skipped via change detection |
| `repos_failed` | int | Failed to process |
| `snapshots_created` | int | New snapshots written |
| `ci_snapshots_reused` | int | CI snapshots carried forward from an unchanged workflow run |
| `alerts_upserted` | int | Alerts created/updated |
| `api_calls_made` | int | REST requests charged to the GitHub primary rate limit during the run (0 when unmeasured) |
| `graphql_points_used` | int | Points charged to the GitHub GraphQL rate limit during the run |
| `api_usage_lower_bound` | bool | A rate-limit window reset mid-run, so the API counts are minimums |
| `duration_ms` | int | Total execution time in milliseconds |
| `errors` | text | JSON array of error details |
| `last_processed_repo` | text | For future resume support |
| `metadata` | text | JSON metadata |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Standalone (no foreign keys)

**Indexes:**
- Index on `status`

**Purpose:**
- Tracks each analytics sync execution for observability
- Provides detailed metrics about API usage, processing time, and errors
- Supports incremental sync via `last_processed_repo`

API usage is measured by reading the free `GET /rate_limit` endpoint before and after
the run. It is GitHub's own accounting for the token, so requests that other tools
make with the same token while the run is in progress are included.

</details>

<details>
<summary><b>broadcast_sync_runs</b> — Broadcast sync execution tracking</summary>

Tracks each `go-broadcast sync` invocation with timing, scope, and aggregate statistics.

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `external_id` | text | User-facing ID (`SR-{YYYYMMDD}-{random6}`, unique) |
| `group_id` | uint | FK to `groups` (nullable — null means full sync) |
| `source_repo_id` | uint | FK to `repos` at time of sync (nullable) |
| `source_branch` | text | Source branch name |
| `source_commit` | text | Source commit SHA at sync time |
| `started_at` | datetime | Sync start time (not null) |
| `ended_at` | datetime | Sync end time (nullable) |
| `duration_ms` | int64 | Total duration in milliseconds |
| `status` | text | `pending`, `running`, `success`, `partial`, `failed`, `skipped` |
| `trigger` | text | How sync was initiated: `manual`, `cron`, `ci` |
| `options` | text | JSON blob of sync options used |
| `total_targets` | int | Total target repos in this sync |
| `successful_targets` | int | Targets that completed successfully |
| `failed_targets` | int | Targets that failed |
| `skipped_targets` | int | Targets that were skipped |
| `total_files_changed` | int | Aggregated file change count across all targets |
| `total_lines_added` | int | Aggregated lines added across all targets |
| `total_lines_removed` | int | Aggregated lines removed across all targets |
| `api_calls_made` | int | REST requests charged to the GitHub primary rate limit during the group sync, including state discovery (0 when unmeasured) |
| `api_usage_lower_bound` | bool | A rate-limit window reset mid-run, so `api_calls_made` is a minimum |
| `error_summary` | text | Human-readable error summary (nullable) |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Has many `broadcast_sync_target_results`

**Indexes:**
- Unique index on `external_id`
- Index on `status`

**Status Values:**
- `pending` — Created but not yet started
- `running` — Currently in progress
- `success` — All targets completed successfully
- `partial` — Some targets succeeded, some failed
- `failed` — All targets failed or fatal error occurred
- `skipped` — Sync was skipped (e.g. no changes)

**Trigger Values:**
- `manual` — Invoked directly by user
- `cron` — Invoked by scheduled job
- `ci` — Invoked by CI pipeline

</details>

<details>
<summary><b>broadcast_sync_target_results</b> — Per-target sync results</summary>

Tracks the result of syncing each individual target repository within a broadcast sync run.

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `broadcast_sync_run_id` | uint | FK to `broadcast_sync_runs` (not null) |
| `target_id` | uint | FK to `targets` (not null) |
| `repo_id` | uint | FK to `repos` (not null) |
| `started_at` | datetime | Target sync start time (not null) |
| `ended_at` | datetime | Target sync end time (nullable) |
| `duration_ms` | int64 | Duration in milliseconds |
| `status` | text | `pending`, `success`, `failed`, `skipped`, `no_changes` |
| `branch_name` | text | Working branch created for this sync |
| `source_commit_sha` | text | Source commit SHA |
| `files_processed` | int | Total files evaluated |
| `files_changed` | int | Files that were actually modified |
| `files_deleted` | int | Files that were deleted |
| `lines_added` | int | Aggregated lines added across all file changes |
| `lines_removed` | int | Aggregated lines removed across all file changes |
| `bytes_changed` | int64 | Total bytes changed |
| `pr_number` | int | Pull request number (nullable — only set if PR created) |
| `pr_url` | text | Pull request URL (nullable) |
| `pr_state` | text | PR state: `open`, `merged`, `closed` (nullable) |
| `error_message` | text | Error message if failed (nullable) |
| `error_details` | text | JSON blob with additional error context (nullable) |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `broadcast_sync_runs`
- Has many `broadcast_sync_file_changes`

**Indexes:**
- Index on `broadcast_sync_run_id`
- Index on `target_id`
- Index on `repo_id`
- Index on `status`

**Status Values:**
- `pending` — Not yet processed
- `success` — Sync completed and PR created (or changes applied)
- `failed` — Error occurred during sync
- `skipped` — Target was intentionally skipped
- `no_changes` — No file differences detected; no PR created

</details>

<details>
<summary><b>broadcast_sync_file_changes</b> — Per-file change records</summary>

Tracks individual file-level changes within a target sync result, including diff statistics.

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint | Primary key |
| `broadcast_sync_target_result_id` | uint | FK to `broadcast_sync_target_results` (not null) |
| `file_path` | text | Destination file path in target repo (not null) |
| `source_path` | text | Source file path if different from destination (nullable) |
| `change_type` | text | `added`, `modified`, `deleted` |
| `lines_added` | int | Lines added to this file |
| `lines_removed` | int | Lines removed from this file |
| `size_bytes` | int64 | File size in bytes after change |
| `position` | int | Ordering within the target result |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |
| `deleted_at` | datetime | Soft delete timestamp |

**Relations:**
- Belongs to `broadcast_sync_target_results`

**Indexes:**
- Index on `broadcast_sync_target_result_id`
- Index on `file_path`

**Change Type Values:**
- `added` — File did not exist in target; was created
- `modified` — File existed and was updated
- `deleted` — File was removed from target

</details>

<br>

## 🔄 Import/Export

### Import Workflow

```bash
# 1. Validate YAML before import
go-broadcast validate

# 2. Initialize database (if needed)
go-broadcast db init

# 3. Import configuration
go-broadcast db import sync.yaml

# 4. Verify import
go-broadcast db status
```

### Import Behavior

By default, import performs a **full replacement**: all existing data is deleted and replaced with the imported configuration. All operations are performed within a transaction - if import fails, no changes are made to the database.

### Export Workflow

```bash
# Export entire configuration
go-broadcast db export --output backup.yaml

# Export single group for review
go-broadcast db export --group my-tools --output review.yaml

# Export to stdout (pipe to other tools)
go-broadcast db export --stdout | yq eval '.groups[0].name'

# Export as JSON for tools that read JSON
go-broadcast db export --stdout --format json | jq '.groups[0].name'
```

With `--stdout`, stdout carries the exported document alone: progress
messages go to stderr, so the output can be piped or parsed as is.
`--format json` writes the same document as JSON, with the same keys in the
same order as the YAML; `db import` reads it back (JSON is a subset of YAML).

### Round-Trip Guarantee

The converter preserves:
- ✅ All field values (no data loss)
- ✅ Group ordering (via `position`)
- ✅ Target ordering within groups
- ✅ File/directory mapping order
- ✅ Metadata fields
- ✅ Transform configurations
- ✅ Dependency relationships

**Tested with:**
- Real `sync.yaml` (1857 lines, 50+ repos)
- Complex nested structures
- All field types

<br>

## ⌨️ CLI Commands

### Database Management

<details>
<summary><code>db init</code> — Initialize database</summary>

```bash
# Create new database
go-broadcast db init

# Force re-initialization (drops all data)
go-broadcast db init --force

# Use custom path
go-broadcast db init --db-path /tmp/test.db
```

**What it does:**
- Creates SQLite database file
- Runs auto-migrations (creates all tables)
- Applies WAL mode + pragmas
- Creates initial schema version

</details>

<details>
<summary><code>db status</code> — Show database information</summary>

```bash
# Show database status
go-broadcast db status
```

**Output:**
- Database path
- Connection status
- Schema version
- Record counts (configs, groups, targets, file lists, etc.)
- Size on disk

</details>

<details>
<summary><code>db import</code> — Import YAML or JSON configuration</summary>

```bash
# Basic import (replaces all data)
go-broadcast db import sync.yaml

# Custom database path
go-broadcast db import sync.yaml --db-path /tmp/test.db
```

**Transaction safety:**
- All-or-nothing: Import fails → no changes
- Validation runs before write
- Circular dependencies detected

</details>

<details>
<summary><code>db export</code> — Export to YAML or JSON</summary>

```bash
# Export to file
go-broadcast db export --output sync.yaml

# Export single group
go-broadcast db export --group my-tools --output group.yaml

# Export to stdout (only the document; progress goes to stderr)
go-broadcast db export --stdout

# Export as JSON (to stdout, or to a file with --output)
go-broadcast db export --stdout --format json
go-broadcast db export --format json --output sync.json
```

</details>

<details>
<summary><code>db query</code> — Query configuration</summary>

```bash
# Which repos sync this file?
go-broadcast db query --file .github/workflows/ci.yml

# What files sync to this repo?
go-broadcast db query --repo owner/my-repo

# Which targets use this file list?
go-broadcast db query --file-list ai-files

# Search file paths (pattern matching)
go-broadcast db query --contains "workflows"

# JSON output for scripting
go-broadcast db query --file .github/workflows/ci.yml --json
```

</details>

<details>
<summary><code>db validate</code> — Validate database consistency</summary>

```bash
# Run all validation checks
go-broadcast db validate

# JSON output
go-broadcast db validate --json
```

**Checks:**
- Orphaned file list references
- Circular dependencies in groups
- Invalid foreign keys
- Broken polymorphic associations
- Constraint violations

</details>

<details>
<summary><code>db diff</code> — Compare YAML vs Database</summary>

```bash
# Show differences
go-broadcast db diff sync.yaml

# Detailed output
go-broadcast db diff sync.yaml --detail
```

</details>

### CRUD Commands

These commands provide granular, AI-agent-friendly access to individual database records. All commands support `--json` for structured output with a standard response envelope:

```json
{
  "success": true,
  "action": "created",
  "type": "group",
  "data": { ... },
  "count": 1,
  "error": "",
  "hint": ""
}
```

#### Group Management — `db group`

<details>
<summary><code>db group list</code> — List all groups</summary>

```bash
go-broadcast db group list
go-broadcast db group list --json
```

**Output:** Group ID, name, enabled state, and target count for each group.

</details>

<details>
<summary><code>db group get &lt;id&gt;</code> — Show group details</summary>

```bash
go-broadcast db group get my-tools
go-broadcast db group get my-tools --json
```

**Output:** Full group details including source repo, branch, global/default settings, and all targets.

</details>

<details>
<summary><code>db group create</code> — Create a new group</summary>

```bash
go-broadcast db group create \
  --id my-tools \
  --name "My Tools" \
  --source-repo owner/my-project \
  --source-branch main \
  --json

# With optional fields
go-broadcast db group create \
  --id security-group \
  --name "Security Group" \
  --source-repo owner/my-project \
  --source-branch main \
  --description "Security-related files" \
  --priority 10 \
  --disabled \
  --json
```

**What it does:**
- Creates the group, source, group_globals, and group_defaults records atomically in a single transaction
- Auto-creates the organization and repo records if they don't exist

</details>

<details>
<summary><code>db group update &lt;id&gt;</code> — Update group fields</summary>

```bash
go-broadcast db group update my-tools --name "My Tools v2" --json
go-broadcast db group update my-tools --description "Updated description" --priority 5 --json
```

**Updatable fields:** `--name`, `--description`, `--priority`

</details>

<details>
<summary><code>db group delete &lt;id&gt;</code> — Delete a group</summary>

```bash
# Soft delete (reversible)
go-broadcast db group delete my-tools --json

# Hard delete (permanent, requires no FK dependencies)
go-broadcast db group delete my-tools --hard --json
```

</details>

<details>
<summary><code>db group enable/disable &lt;id&gt;</code> — Toggle group enabled state</summary>

```bash
go-broadcast db group enable my-tools --json
go-broadcast db group disable my-tools --json
```

</details>

#### Target Management — `db target`

<details>
<summary><code>db target list</code> — List targets in a group</summary>

```bash
go-broadcast db target list --group my-tools --json
```

**Output:** All targets in the group with repo name, branch, and PR settings.

</details>

<details>
<summary><code>db target get</code> — Show target details</summary>

```bash
go-broadcast db target get --group my-tools --repo owner/go-api --json
```

**Output:** Full target details including inline mappings, file list refs, directory list refs, and transforms.

</details>

<details>
<summary><code>db target add</code> — Add a target to a group</summary>

```bash
go-broadcast db target add --group my-tools --repo owner/new-repo --json

# With optional settings
go-broadcast db target add \
  --group my-tools \
  --repo owner/new-repo \
  --branch main \
  --json
```

**Idempotent:** Returns `"already_exists"` action if the target already exists in the group.

</details>

<details>
<summary><code>db target remove</code> — Remove a target from a group</summary>

```bash
# Soft delete
go-broadcast db target remove --group my-tools --repo owner/old-repo --json

# Hard delete
go-broadcast db target remove --group my-tools --repo owner/old-repo --hard --json
```

</details>

<details>
<summary><code>db target update</code> — Update target settings</summary>

```bash
go-broadcast db target update \
  --group my-tools \
  --repo owner/go-api \
  --branch develop \
  --pr-labels "sync,automated" \
  --pr-assignees "contributor" \
  --pr-reviewers "reviewer1,reviewer2" \
  --json

# Set or correct the contact emails directly
go-broadcast db target update \
  --group my-tools \
  --repo owner/go-api \
  --security-email security@example.com \
  --support-email support@example.com \
  --json

# Use a full clone instead of the default sparse clone when syncing this target
go-broadcast db target update \
  --group my-tools \
  --repo owner/go-api \
  --clone-mode full \
  --json
```

**Updatable fields:** `--branch`, `--pr-labels`, `--pr-assignees`, `--pr-reviewers`, `--security-email`, `--support-email`, `--clone-mode` (`sparse` or `full`; see [Clone Mode](configuration-guide.md#clone-mode))

Omitted flags leave the existing value unchanged; passing an empty string clears the field.

</details>

<details>
<summary><code>db target clone</code> — Clone a target with all its mappings</summary>

Deep-copy a target and all its child records (file mappings, directory mappings, transforms, list refs) to a new repository within the same group.

```bash
# Clone all settings from one target to a new repo
go-broadcast db target clone \
  --group my-tools \
  --from owner/existing-repo \
  --to owner/new-repo \
  --json

# Clone with overrides
go-broadcast db target clone \
  --group my-tools \
  --from owner/existing-repo \
  --to owner/new-repo \
  --branch develop \
  --pr-labels "sync,automated" \
  --pr-reviewers "reviewer1" \
  --security-email security@example.com \
  --json
```

**What gets cloned:**
- Target scalar fields: `branch`, `blob_size_limit`, `clone_mode`, `security_email`, `support_email`, `pr_labels`, `pr_assignees`, `pr_reviewers`, `pr_team_reviewers`
- Inline file mappings (`src`, `dest`, `delete_flag`, `position`)
- Inline directory mappings (`src`, `dest`, `exclude`, `include_only`, `preserve_structure`, `include_hidden`, `delete_flag`, `module_config`, `position`)
- Target-level transform (`repo_name`, `variables`)
- Directory-level transforms (`repo_name`, `variables`)
- File list references — new join rows pointing to the same shared `file_lists` (not duplicated)
- Directory list references — new join rows pointing to the same shared `directory_lists` (not duplicated)

**Contact email handling (`security_email` / `support_email`):** Each email column is resolved
independently when cloning:
- **Rebased** when the source email follows the per-repo `<repo>@domain` convention — i.e. its
  local-part exactly (case-sensitive) equals the source repo's short name. The destination repo's
  short name is substituted as the new local-part and the domain is preserved
  (e.g. cloning `existing-repo@example.com` to `owner/new-repo` yields `new-repo@example.com`).
- **Copied verbatim** otherwise — a shared or org-wide email (local-part does not match the source
  repo short name, e.g. `security@example.org`) is carried over unchanged, never rebased.
- **Verbatim fallback with a warning** if a rebase would produce an address that fails email
  validation (an exotic destination repo name). The source value is copied as-is and a warning is
  printed; the clone still succeeds. Set the address explicitly with `--security-email` /
  `--support-email` to correct it.

**Override flags:** `--branch`, `--pr-labels`, `--pr-assignees`, `--pr-reviewers`, `--pr-team-reviewers`, `--security-email`, `--support-email` (omitted flags inherit from source; a set `--security-email` / `--support-email` wins over the rebase/verbatim resolution)

**Auto-creates:** The destination repo and organization if they don't exist in the database.

**Transaction safety:** All records are created atomically — if any step fails, the entire clone rolls back.

</details>

#### File List Management — `db file-list`

<details>
<summary><code>db file-list list</code> — List all file lists</summary>

```bash
go-broadcast db file-list list --json
```

</details>

<details>
<summary><code>db file-list get &lt;id&gt;</code> — Show file list with mappings</summary>

```bash
go-broadcast db file-list get ai-files --json
```

**Output:** File list details and all file mappings (src, dest, delete_flag).

</details>

<details>
<summary><code>db file-list create</code> — Create a new file list</summary>

```bash
go-broadcast db file-list create --id security-files --name "Security Files" --json
```

</details>

<details>
<summary><code>db file-list delete &lt;id&gt;</code> — Delete a file list</summary>

```bash
go-broadcast db file-list delete security-files --json
go-broadcast db file-list delete security-files --hard --json
```

</details>

<details>
<summary><code>db file-list add-file &lt;id&gt;</code> — Add a file mapping to a file list</summary>

```bash
go-broadcast db file-list add-file ai-files --src SECURITY.md --dest SECURITY.md --json

# With delete flag (marks file for deletion in targets)
go-broadcast db file-list add-file ai-files --src "" --dest old-file.txt --delete-flag --json
```

</details>

<details>
<summary><code>db file-list remove-file &lt;id&gt;</code> — Remove a file mapping by destination path</summary>

```bash
go-broadcast db file-list remove-file ai-files --dest SECURITY.md --json
```

</details>

#### Directory List Management — `db dir-list`

<details>
<summary><code>db dir-list list</code> — List all directory lists</summary>

```bash
go-broadcast db dir-list list --json
```

</details>

<details>
<summary><code>db dir-list get &lt;id&gt;</code> — Show directory list with mappings</summary>

```bash
go-broadcast db dir-list get github-workflows --json
```

</details>

<details>
<summary><code>db dir-list create</code> — Create a new directory list</summary>

```bash
go-broadcast db dir-list create --id ci-configs --name "CI Configurations" --json
```

</details>

<details>
<summary><code>db dir-list delete &lt;id&gt;</code> — Delete a directory list</summary>

```bash
go-broadcast db dir-list delete ci-configs --json
go-broadcast db dir-list delete ci-configs --hard --json
```

</details>

<details>
<summary><code>db dir-list add-dir &lt;id&gt;</code> — Add a directory mapping to a directory list</summary>

```bash
go-broadcast db dir-list add-dir github-workflows \
  --src .github/workflows \
  --dest .github/workflows \
  --json

# With options
go-broadcast db dir-list add-dir github-workflows \
  --src .github/workflows \
  --dest .github/workflows \
  --exclude "*.tmp,*.bak" \
  --preserve-structure \
  --json
```

</details>

<details>
<summary><code>db dir-list remove-dir &lt;id&gt;</code> — Remove a directory mapping by destination path</summary>

```bash
go-broadcast db dir-list remove-dir github-workflows --dest .github/workflows --json
```

</details>

#### Inline File Mappings — `db file`

Manage file mappings directly on targets (owner_type="target"):

<details>
<summary><code>db file list</code> — List inline file mappings on a target</summary>

```bash
go-broadcast db file list --group my-tools --repo owner/go-api --json
```

</details>

<details>
<summary><code>db file add</code> — Add an inline file mapping to a target</summary>

```bash
go-broadcast db file add \
  --group my-tools \
  --repo owner/go-api \
  --src .cursorrules \
  --dest .cursorrules \
  --json
```

</details>

<details>
<summary><code>db file remove</code> — Remove an inline file mapping from a target</summary>

```bash
go-broadcast db file remove \
  --group my-tools \
  --repo owner/go-api \
  --dest .cursorrules \
  --json
```

</details>

#### Inline Directory Mappings — `db dir`

Manage directory mappings directly on targets (owner_type="target"):

<details>
<summary><code>db dir list</code> — List inline directory mappings on a target</summary>

```bash
go-broadcast db dir list --group my-tools --repo owner/go-api --json
```

</details>

<details>
<summary><code>db dir add</code> — Add an inline directory mapping to a target</summary>

```bash
go-broadcast db dir add \
  --group my-tools \
  --repo owner/go-api \
  --src .github/workflows \
  --dest .github/workflows \
  --exclude "*.tmp" \
  --preserve-structure \
  --json
```

</details>

<details>
<summary><code>db dir remove</code> — Remove an inline directory mapping from a target</summary>

```bash
go-broadcast db dir remove \
  --group my-tools \
  --repo owner/go-api \
  --dest .github/workflows \
  --json
```

</details>

#### Reference Management — `db ref`

Attach or detach shared file lists and directory lists to/from individual targets:

<details>
<summary><code>db ref add-file-list</code> — Attach a file list to a target</summary>

```bash
go-broadcast db ref add-file-list \
  --group my-tools \
  --repo owner/go-api \
  --file-list ai-files \
  --json
```

**Idempotent:** Returns `"already_attached"` action if the reference already exists.

</details>

<details>
<summary><code>db ref remove-file-list</code> — Detach a file list from a target</summary>

```bash
go-broadcast db ref remove-file-list \
  --group my-tools \
  --repo owner/go-api \
  --file-list ai-files \
  --json
```

</details>

<details>
<summary><code>db ref add-dir-list</code> — Attach a directory list to a target</summary>

```bash
go-broadcast db ref add-dir-list \
  --group my-tools \
  --repo owner/go-api \
  --dir-list github-workflows \
  --json
```

</details>

<details>
<summary><code>db ref remove-dir-list</code> — Detach a directory list from a target</summary>

```bash
go-broadcast db ref remove-dir-list \
  --group my-tools \
  --repo owner/go-api \
  --dir-list github-workflows \
  --json
```

</details>

#### Bulk Operations — `db bulk`

Apply changes to all targets in a group at once:

<details>
<summary><code>db bulk add-file-list</code> — Attach a file list to all targets in a group</summary>

```bash
go-broadcast db bulk add-file-list --group my-tools --file-list ai-files --json
```

**Response includes:** Number of affected targets. Idempotent — skips targets that already have the reference.

</details>

<details>
<summary><code>db bulk remove-file-list</code> — Detach a file list from all targets in a group</summary>

```bash
go-broadcast db bulk remove-file-list --group my-tools --file-list ai-files --json
```

</details>

<details>
<summary><code>db bulk add-dir-list</code> — Attach a directory list to all targets in a group</summary>

```bash
go-broadcast db bulk add-dir-list --group my-tools --dir-list github-workflows --json
```

</details>

<details>
<summary><code>db bulk remove-dir-list</code> — Detach a directory list from all targets in a group</summary>

```bash
go-broadcast db bulk remove-dir-list --group my-tools --dir-list github-workflows --json
```

</details>

### Analytics Commands

<details>
<summary><code>analytics sync</code> — Collect repository analytics data</summary>

```bash
# Full sync for all organizations
go-broadcast analytics sync

# Sync specific organization only
go-broadcast analytics sync --org my-org

# Sync specific repository
go-broadcast analytics sync --repo owner/my-project

# Security alerts only (skip metadata)
go-broadcast analytics sync --security-only

# Force full sync (ignore change detection and re-download unchanged CI artifacts)
go-broadcast analytics sync --full

# Preview what would be synced
go-broadcast analytics sync --dry-run
```

**What it does:**
- **Only syncs repos configured in your go-broadcast database** (from the `repos` table)
- Does NOT discover new repos from GitHub - only updates analytics for repos you've already imported
- Collects repository metadata using batched GraphQL queries (25 repos per query)
- Queries a repo again on its own when its batch does not return it (the response left it
  out, or the query failed), in every mode including `--org`; only a repo that the retry
  also misses is recorded as failed, and the error in `sync_runs` keeps the reason
  (rate-limited repos are recorded without a retry)
- Fetches security alerts (Dependabot, code scanning, secret scanning) concurrently
- Collects CI metrics from GoFortress workflow artifacts (test counts, LOC, coverage, benchmarks)
- Creates point-in-time snapshots and upserts security alerts
- Tracks sync progress in `sync_runs` table, including the GitHub API requests the run used
  (also printed in the summary with the REST budget remaining)

**Important:** The `--org` flag filters by configured repos in that organization, it does not discover all repos owned by that GitHub org/user. You must first import your configuration (`go-broadcast db import sync.yaml`) before running analytics sync.

**CI Metrics Collected:**
- Lines of Code (LOC): Go files and test files
- File Counts: Number of Go source and test files
- Test Count: Unique test functions from test execution (not just file-based count)
- Benchmark Count: Number of benchmark functions
- Coverage Percentage: Code coverage from GoFortress runs
- Sources artifact data from the latest successful GoFortress workflow run
- When that run (same ID and attempt) already produced the previous snapshot with coverage
  and every artifact downloaded, its metrics are reused instead of downloaded again; see
  `ci_metrics_snapshots`

</details>

<details>
<summary><code>analytics status</code> — Show analytics status for repositories</summary>

```bash
# Show analytics status for all repositories
go-broadcast analytics status

# Show status for specific repository
go-broadcast analytics status owner/my-project
```

**Output:**
- Repository metrics (stars, forks, open issues, PRs)
- Security alert summary by severity
- Last sync timestamp and duration

</details>

<br>

## 📈 Metrics Command

The `metrics` command queries broadcast sync history stored in the `broadcast_sync_runs`, `broadcast_sync_target_results`, and `broadcast_sync_file_changes` tables. It is a top-level command (not under `db` or `analytics`).

```bash
# Show summary statistics (default mode)
go-broadcast metrics

# Show runs from the last 7 days
go-broadcast metrics --last 7d

# Show sync history for a specific target repository
go-broadcast metrics --repo owner/example-repo

# Show detailed information for a specific run
go-broadcast metrics --run SR-20260215-abc123

# Output as JSON for scripting/automation
go-broadcast metrics --json
go-broadcast metrics --last 24h --json
```

### Flags

| Flag | Type | Description |
|------|------|-------------|
| `--last <period>` | string | Show runs from last period (e.g., `7d`, `24h`, `30d`, `1w`) |
| `--repo <owner/name>` | string | Filter by target repository full name |
| `--run <external_id>` | string | Show details for a specific run by its external ID |
| `--json` | bool | Output as JSON instead of formatted table |

### Modes

**1. Summary (default)**

Shows aggregate statistics across all broadcast sync runs:
- Total run count and success rate
- Average sync duration
- Runs and files changed in the last 7 days
- Timestamp of the last sync run

**2. Recent Runs (`--last`)**

Lists recent sync runs in a table view. Supported duration suffixes: `h` (hours), `d` (days), `w` (weeks), `m` (months), `y` (years).

**3. Repository History (`--repo`)**

Shows sync history filtered to runs that targeted a specific repository, including per-run status, files changed, duration, and PR info.

**4. Run Detail (`--run`)**

Shows full details for a single sync run identified by its external ID (`SR-{YYYYMMDD}-{random6}` format), including all per-target results and error information.

### External ID Format

Each sync run is assigned a human-readable external ID:

```
SR-20260217-a3b9c1
```

- `SR` — Sync Run prefix
- `20260217` — Date in YYYYMMDD format
- `a3b9c1` — 6-character random suffix

<br>

## 🔍 Queries

### Common Query Patterns

**1. Which repos sync a specific file?**

```bash
go-broadcast db query --file .github/workflows/ci.yml
```

**Output:**
```
File: .github/workflows/ci.yml
Synced to 12 repositories:

Group: tools
  • owner/go-api
```

**2. What files sync to a repository?**

```bash
go-broadcast db query --repo owner/my-project
```

**Output:**
```
Repository: owner/my-project
Group: tools

Inline Files:
  • .github/workflows/ci.yml → .github/workflows/ci.yml
  • .github/workflows/codeql.yml → .github/workflows/codeql.yml

From File Lists:
  [ai-files]
    • .github/copilot-instructions.md
    • .cursorrules

  [codecov-default]
    • .github/codecov.yml
```

**3. Which targets use a file list?**

```bash
go-broadcast db query --file-list ai-files
```

**Output:**
```
File List: ai-files (AI development guidelines)
Used by 47 targets:

Group: my-tools (15 targets)
Group: org-repos (32 targets)
```

**4. Search by pattern**

```bash
go-broadcast db query --contains "dependabot"
```

**Output:**
```
Found 3 file mappings matching "dependabot":

• .github/dependabot.yml
  → synced to 42 repos (via file list "github-security")

• .github/workflows/dependabot-auto-merge.yml
  → synced to 12 repos (group: my-tools)
```

**5. View CI metrics for a repository**

```bash
# Using direct SQLite query
sqlite3 ~/.config/go-broadcast/broadcast.db "
SELECT
  snapshot_at,
  test_count,
  benchmark_count,
  coverage_percent,
  go_files_loc,
  test_files_loc
FROM ci_metrics_snapshots cms
JOIN repos r ON cms.repository_id = r.id
WHERE r.full_name = 'owner/my-project'
ORDER BY snapshot_at DESC
LIMIT 5;
"
```

**Example Output:**
```
2026-02-14 13:49:01|7958|176|78.9|38548|115498
2026-02-13 10:22:15|7945|176|78.5|38421|115200
2026-02-12 14:33:42|7920|174|78.2|38300|114850
```

This shows test count growth from 7920 → 7958 unique tests, stable benchmark count at 176, and coverage improving from 78.2% to 78.9%.

<br>

## 🧪 Testing

### Run All Tests

```bash
# Full test suite
go test ./internal/db/... -v -race -cover

# With coverage report
go test ./internal/db/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Test Categories

| Category | Files | Coverage Target |
|----------|-------|-----------------|
| Unit Tests | `models_test.go` | >90% |
| Repository Tests | `repository_test.go` | >85% |
| Converter Tests | `converter_test.go` | >85% |
| Query Tests | `query_test.go` | >85% |
| Dependency Tests | `dependency_test.go` | >95% |
| Concurrent Tests | `concurrent_test.go` | >80% |
| Analytics Model Tests | `models_analytics_test.go` | >85% |
| Analytics Repository Tests | `repository_analytics_test.go` | >85% |
| File Mapping Repository | `repository_file_mapping_test.go` | >80% |
| Directory Mapping Repository | `repository_directory_mapping_test.go` | >80% |
| Bulk Repository | `repository_bulk_test.go` | >80% |
| CLI CRUD Tests | `db_crud_test.go` | >80% |
| Sync Model Tests | `models_sync_test.go` | >85% |
| Sync Repository Tests | `repository_sync_test.go` | >85% |
| Sync Integration Tests | `sync/metrics_integration_test.go` | >80% |
| Metrics CLI Tests | `cli/metrics_test.go` | >80% |

### Key Test Scenarios

**Metadata Round-Trip:**
- Create model with complex metadata → read back → verify
- Tested on all 18 models

**Validation Hooks:**
- Invalid repo format → error
- Path traversal → rejected
- Invalid email → error
- Delete flag → skip src validation

**Converter Round-Trip:**
- Import real `sync.yaml` (1857 lines)
- Export to config
- Assert structural equality
- Verify: ordering, refs, transforms

**Concurrent Access:**
- 100 goroutines reading simultaneously
- 20 goroutines writing to different groups
- No data corruption or deadlocks

<br>

## ⚡ Performance

### Benchmarks

Run with `bench_heavy` build tag:

```bash
go test ./internal/db/... -tags bench_heavy -bench=. -benchtime=10s
```

**Results** (Apple M3 Max, 36GB RAM):

| Operation | Latency | Throughput |
|-----------|---------|------------|
| Import sync.yaml (50 repos) | ~150ms | — |
| Export to YAML | ~80ms | — |
| Query by file | <1ms | 10,000+ ops/s |
| Query by repo | <1ms | 10,000+ ops/s |
| List all groups | <1ms | 10,000+ ops/s |
| Create target | <0.5ms | 20,000+ ops/s |

**Database Size:**
- sync.yaml: 1857 lines → 420KB SQLite
- 6 groups, 50+ targets → <1MB database

<br>

## 🏗️ Architecture

### Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| **SQLite Driver** | `glebarez/sqlite` (pure Go) | No CGO → cross-compilation works |
| **Transform Storage** | Separate `transforms` table | Flexibility, future growth |
| **Metadata** | JSON `metadata` on every table | Extensibility without schema changes |
| **Polymorphic Associations** | `owner_type` + `owner_id` | Single table serves multiple parents |
| **Ordering** | `position int` on all child tables | Preserves YAML ordering |

### SQLite Configuration

**Write-Ahead Logging (WAL):**
```
PRAGMA journal_mode=WAL
```
- Concurrent reads while writing
- Better crash recovery
- ~3x faster for write-heavy workloads

**Pragmas:**
```sql
PRAGMA synchronous=NORMAL       -- Good durability with WAL
PRAGMA busy_timeout=5000        -- 5s lock contention timeout
PRAGMA foreign_keys=ON          -- Enforce FK constraints
PRAGMA cache_size=-20000        -- 20MB page cache
PRAGMA temp_store=MEMORY        -- Temp tables in memory
PRAGMA mmap_size=268435456      -- 256MB memory-mapped I/O
```

**Connection Pool:**
- `MaxOpenConns=1` (SQLite single-writer)
- `MaxIdleConns=1`

### Transaction Strategy

**Import:**
- Single transaction for entire import
- Any error → full rollback
- Reference resolution: Create all lists first → build ID map → resolve FK refs

**Export:**
- Read-only queries with preloading
- Ordered by `position` for faithful YAML reproduction

<br>

## ⚙️ Configuration

### Database Path

**Default:**
```
~/.config/go-broadcast/broadcast.db
```

**Override via flag:**
```bash
go-broadcast db <command> --db-path /custom/path.db
```

**Precedence:**
1. `--db-path` flag (if provided)
2. Default path

### Connection Settings

Configured in `internal/db/sqlite.go`:

```go
// Connection pool
MaxOpenConns: 1          // SQLite single-writer
MaxIdleConns: 1
ConnMaxLifetime: time.Hour  // 1 hour connection reuse limit
```

<br>

## 📚 Migration Guide

### From YAML-Only to Database-Backed

**Step 1: Backup**
```bash
cp sync.yaml sync.yaml.backup
```

**Step 2: Initialize Database**
```bash
go-broadcast db init
```

**Step 3: Import & Verify**
```bash
go-broadcast db import sync.yaml
go-broadcast db validate
```

**Step 4: Test Export**
```bash
go-broadcast db export --output test-export.yaml
diff sync.yaml test-export.yaml  # Should be structurally equivalent
```

**Step 5: Test Sync (Dry-Run)**
```bash
go-broadcast sync --from-db --dry-run
```

**Step 6: Switch to Database**
```bash
# Update your workflows to use --from-db
go-broadcast sync --from-db
```

### Rollback Plan

Database backend is purely additive:

1. **Keep YAML file:** Database doesn't replace it
2. **Export anytime:** `go-broadcast db export --output sync.yaml`
3. **Fall back:** Remove `--from-db` flag → uses YAML

<br>

## 🔗 Related Documentation

- [README](../README.md) — Project overview
- [Configuration Guide](./configuration-guide.md) — YAML format reference
- [CLI Reference](../README.md#essential-commands) — All commands
- [Development Guide](../.github/CONTRIBUTING.md) — Contributing

<br>

<div align="center">

**Questions or Issues?**

[Open an issue](https://github.com/mrz1836/go-broadcast/issues) • [View source](https://github.com/mrz1836/go-broadcast)

</div>
