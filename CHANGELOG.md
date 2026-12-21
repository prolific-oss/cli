# CHANGELOG

## next

<!-- Add manual release notes here. They will be merged into the generated changelog at release time. -->

## 1.3.6

- Added `collection duplicate <collection-id>`, which copies a collection into the same workspace and prints the new collection's ID. The copy is named `<original> (Copy)` unless you pass `--name`.
- Added `taskbuilder batch duplicate -b <batch-id>`, which copies a batch and prints the new batch's ID. The copy shares the original's dataset unless you pass `--upload-new-dataset`, and is named `<original> (Copy)` unless you pass `--name`.

### Collections

- Add duplicate commands for collections and batches (#588)

## 1.3.5

- `study create` now fails when the study file has a key the CLI doesn't recognise, such as `external_id` or `metadata`, instead of creating the study without it. The error names each unknown key and where it is, for example `'filters[0]' has invalid keys: colour`. This matches `collection update`. Remove or rename the key and run the command again. (#532)

### Study

- Reject unknown keys in the study create file (#581)

### Core

- Move the survey client code to a survey file (#574)
- Move the filter client code to the filter file (#576)
- Move the task builder client code to a task builder file (#577)
- Move the submission client code to a submission file (#578)
- Move the hook client code to a hook file (#579)

## 1.3.4

- `taskbuilder batch create` can create a review batch with the `--review-*` flags: `--review-source-batch-id`, `--review-study-id`, `--review-sample-rate-bps` (1 to 10000, where 1000 is one submission in ten), `--review-rubrics-file` or `--review-rubrics-json`, and `--review-notes`. A review covers every study on the source batch unless `--review-study-id` limits it to one, which is worth doing when the batch has several. A review batch creates its own dataset and builds its form from the rubrics, so `--dataset-id` and the batch-items flags cannot be used with them. `--dataset-id` is still required for any other batch, but a missing one now gets the CLI's own message.
- `taskbuilder batch view` shows a review batch's source batch, its rubrics and whether it has a notes box. The review link's round and status are not shown, because the API does not return them.
- `taskbuilder batch update` replaces a review batch's rubrics with `--review-rubrics-file` or `--review-rubrics-json`, and sets the notes box with `--review-notes`. They are replaced together, so leaving `--review-notes` off turns the box off. The API refuses the change once reviewers have responded, and the CLI shows its message. See `docs/examples/review-rubrics.json`.
- `study view` shows, for a study that collects data, its project, the data collection method and ID (the Task Builder batch behind it) and its annotators per task. Other studies are shown as before.
- `study increase-places` can increase the places on a Task Builder study with `--annotators-per-task`. Their places are worked out from the batch, so `--places` on a published one now stops with a message that says so, instead of an API error. An unpublished Task Builder study is unchanged unless you give `--annotators-per-task`. The API refuses a decrease on a published study, and the CLI refuses one before sending.
- The `standard-sample-taskbuilder` template uses `AI_TASK_BUILDER_BATCH`, the preferred value, instead of the deprecated `DC_TOOL`.
- Collection create and collection update accept `custom_html` through `html_file` or `html_content`.
- `html_file` must be a relative path that stays inside the template folder, or inside the `--html-dir` folder when that flag is set. Absolute paths, `..` paths, symbolic links that lead out of the folder, and symbolic links with an absolute target are refused. Use `--html-dir` on collection create and update to read HTML from another folder.
- Each `custom_html` block is limited to 300,000 bytes of UTF-8.
- `workspace create` takes a required `-d/--description` flag. The API rejects a workspace without a description, so the command failed before.
- On collection update, set `id` on a `custom_html` item to update the stored block. Without `id`, the API creates a new block and deletes the stored block.
- Bump Go version to 1.27 across the project (go.mod, CI, Docker)

### Task Builder

- Add `prolific taskbuilder file upload -w <workspace_id> -f <video>` to upload an `.mp4` or `.webm` video and print its public URL, and `prolific taskbuilder file delete <public-url>` to remove it. Deleting a file that is already gone is not an error.
- Support the `audio_recording` instruction type. `prolific taskbuilder batch responses` now shows the recording ID, duration, file name, size, content type and file key for recorded answers, and an empty `Recording:` line when an optional recording was skipped. `docs/examples/collection.json` and `collection.yaml` include an `audio_recording` item.
- Add taskbuilder file upload and delete
- Add size limit, scan notice and gate message to file commands
- Create a review batch with taskbuilder batch create (#564)
- Bring consistency to usage comments (kebab-case) (#562)

### Studies

- Add `study list --raw` (also `studies --raw`) to output the full API JSON response, preserving fields unknown to the CLI and pagination metadata. Existing `--json` output is unchanged. (#534)

### Collections

- Read custom_html from a file in collection templates
- Align naming with DCT
- Add --html-dir and limit html_file to its folder
- Move readCustomHMTL to shared helper
- Clarify custom_html gate and stray html_file errors

### Workspaces

- Add a required --description flag to workspace create

### Core

- Identify CLI API requests with client header
- Support audio_recording instruction and responses
- Add raw JSON output for study lists (#560)
- Use prolific-cli client identity
- Move the participant group client code to separate file (#571)
- Move the study client code to the study file (#573)

## 1.3.3

### Task Builder

- Rename `aitaskbuilder` to `taskbuilder` and drop "AI" from the Task Builder help text and output. `prolific aitaskbuilder` keeps working as a hidden alias and prints a notice on stderr pointing to `prolific taskbuilder`. Example files under `docs/examples/` are renamed to match.

## 1.3.2

### Participant Groups

- Provide ability to add participants to a participant group (#549)

## 1.3.1

- Dependency updates
- Add a pull request template

## 1.3.0

### Participant groups and studies

- Rename `participant` to `participant-group`, retaining `participant` as a compatibility alias.

- Add `participant-group search <query>` and `study search <query>` using server-side name search, with workspace scoping, table/CSV output with field selection, and `--json` emitting the CLI-owned envelope (`results`, `count`, `limit`, `offset`). The API's `meta` block and `_links` relations, including live API URLs, no longer appear in CLI output. Group search supports `--limit`/`--offset`; study search supports `--page`.

### Audience

- Preserve nested AND/OR `selected_filters` in JSON flags and JSON/YAML templates for audience counts and breakdowns.

- `audience count` and `audience breakdown` gain `--table`/`-t` and `--csv`/`-c`
  alongside the existing `--json`, with `--fields`/`-f` to choose columns. A
  breakdown is now one row per value, so its CSV opens in a spreadsheet as it
  stands, with numeric buckets in numeric order and `N/A` last. `count` is a
  one-row table, the same whether it is read on screen or piped.

- `--template-path` uses `-p` rather than `-t` on the audience commands, so `-t`
  means `--table` as it does CLI-wide. The long form is unchanged. Other commands
  that take a template, such as `study create` and `filtersets create`, still use
  `-t` for now.

- `--json` output is now defined by the CLI rather than mirrored from the API
  response, so a server-side change cannot alter it.

- `eligibility-count` is deprecated in favour of `audience count`, and keeps
  working: the same `-t/--template-path` and `-w/--workspace` flags, the same
  messages, and the same line on stdout. It runs on the audience
  implementation now, so nested and/or filter groups work there too. Migrate
  with `prolific eligibility-count -t filters.json -w <id>` → `prolific
  audience count -p filters.json -w <id>`, which also accepts `--filters` (a
  raw JSON array, for scripting without a temp file) and `--json`, `--csv` and
  `--table` output. Note `-t` means `--table` on `audience count`; the
  template path is `-p` there.

### Filters

- Add `filters rule-tree` to retrieve workspace-specific composite filter rules.

- `prolific filters` is now a parent command, and still lists the catalogue
  when called without a subcommand. `prolific filters -n` still prints a
  detailed block per filter; the flag is hidden so the help points at
  `prolific filters list` instead. Piping `prolific filters` used to fail
  because it could not open a TTY, and now prints a table.

  New work should use `prolific filters list`, where `-n` is the hidden alias
  for `--table` as it is everywhere else in the CLI, and `--json` is the
  stable output for anything parsing it.
- Add `prolific filters search <query>` to search the filter catalogue by
  keyword, with matched text highlighted and a preview of matching choices.
  `--json`, `--table` and `--csv` output are available, with `--fields` to
  choose columns. `--limit` is the number of results you want and `--all`
  (or `--limit 0`) fetches every match; pages are requested from the API
  automatically and streamed as they arrive. In a terminal, long output opens
  in your pager (`PROLIFIC_PAGER`, `PAGER`, or `less`).
- `filters list` gains the standard output flags: `--json`, `--table`, `--csv`
  and `--fields`/`-f` to choose columns, plus `--workspace`/`-w` to ask the API
  for a workspace's catalogue, which is smaller and cheaper to fetch than the
  unscoped one. The catalogue endpoint does not paginate, so there are no
  `--limit`/`--offset` flags. Its `--json` output uses the CLI-owned envelope
  (`results`, `count`, `limit`, `offset`) rather than the API's own.
- `filters search` gains `--offset`/`-o` to skip matches you have already seen,
  and `-f` as the shorthand for `--fields`.
- When `filters search` cannot preview all of a filter's choices, the result now
  names the command that lists the rest.
- Every table and CSV column is one field of the JSON, so nothing is joined or
  derived: `filters search` reports `Category` and `Subcategory` separately and
  the choices block as `ChoicesTotal`, `ChoicesMatched` and `ChoicesTruncated`,
  and the `Rank` and `MatchedOn` columns are gone. `filters list` renames
  `Choices` to `ChoicesTotal`.
- Tables and CSVs have separate default columns: a table shows what identifies a
  record, a CSV carries every column worth having. `--fields` overrides both.
  `Description` and `DataType` remain available on `filters search` through
  `--fields`.
- Filter search results no longer carry an `_links` block.
- Add `filters choices <filter-id>` and `filters choices search <filter-id>
  <query>` to list and search the choices belonging to a filter. Choice IDs are
  what a filter selection is built from, and previously anything past the three
  choices `filters search` previews was unreachable — for a filter like job
  title, that left over four thousand choices with no route to them. Both
  commands take `--limit`/`--offset`/`--all`, `--workspace`/`-w`,
  `--fields`/`-f` and `--json`/`--table`/`--csv`, and default to 200 records.
  Output is flat, with raw parent and child-count columns; the endpoints expose
  no way to fetch one node's children, so no tree is reconstructed. Neither
  endpoint supports ordering, so there are no sort flags.
- Piping `filters list` or `filters search` without a format flag produces a
  table. Run in a terminal both are unchanged — `filters list` opens the
  interactive browser and `filters search` renders the reading view through your
  pager.
- `filters search` defaults to 200 results, the CLI-wide default, rather than the
  API's page size of 25.
- `filters search --json` emits the CLI-owned envelope (`results`, `count`,
  `limit`, `offset`) rather than a bare array, matching every other filters
  command.
- `filters rule-tree` always emits indented JSON. `--json` is accepted for
  consistency with other commands but has nothing to select, since a tree has no
  table or CSV form; it no longer means "compact".

### AI Task Builder

- Support export slicing: `aitaskbuilder batch export` and `collection export` accept `--study-id`, `--from`, and `--to` to narrow an export to a subset of responses
- Add `aitaskbuilder batch export list`/`delete`/`download` and `collection export list`/`delete`/`download` subcommands to list, remove, and (re-)download export jobs without starting a new export

### Core

- Add a global `--no-pager` flag to print long output directly instead of
  piping it into a pager.

## 1.2.5

- Maintenance and dependency updates

## 1.2.4

### Core

- Correct three help-text drift issues from customer report

## 1.2.3

### Feedback

- Add `feedback list` and `feedback ratings` commands to retrieve participant feedback and aggregate clarity, difficulty, and fairness ratings for studies

## 1.2.2

### Core

- Tighten contract testing against the Prolific API spec
- Add eligibility-count command
- Truncate oversized API error details in CLI output
- Migrate all client methods to the ExecuteBuilder fluent interface
- Guard GetParticipantGroups request shape directly

## 1.2.1

### Core

- Releases now automatically bump the version in the [prolific-oss/homebrew-tap](https://github.com/prolific-oss/homebrew-tap) formula, opening a PR there

## 1.2.0

### Reward Recommendations

- Add reward-recommendations command

### AI Task Builder

- Document display_position for aitaskbuilder batches

### Core

- Add execute builder following fluent interface pattern
- Use http statusOK instead of magic number 200
- Refactor client execute to ensure no double wrapping errors

## 1.1.0

### AI Task Builder

- Map audio fields and add a batch preview command
- Map video fields on AITB Dataset
- Send User-Agent on dataset upload requests
- Send User-Agent on batch export downloads
- Stop sending skill/agent User-Agent on presigned URL requests

### Collections

- Send User-Agent on collection export downloads

### Core

- Add `--skill` root flag to identify the AI skill/workflow invoking a command; folded into the `User-Agent` header sent with API requests
- Add AI detection to include the agent or model using the cli
- Fix claude code env var bug

## 1.0.3

### AI Task Builder

- Add schema to dataset create
- Add batch sync command
- Add --auto-sync flag to batch create command
- Add --auto-sync flag to batch update command
- Update dataset upload command to account for new dataset schemas
- Add auto sync enabled to batch create and update response
- Use git cli idiomatic approach to auto sync flaggs with no-auto-sync instead of disable or false flags

### Core

- Rename auto_sync request field to auto_sync_enabled

## 1.0.2

### AI Task Builder

- Add batch_items support to batch create and update commands

### Core

- Add instructions endpoint deprecation message (#438)

## 1.0.1

### Workspaces

- Allow users to utilise active workspace on balance command

## 1.0.0

### AI Task Builder

- Add aitaskbuilder batch export command
- Add aitaskbuilder batch update command

### Collections

- Update collection rendering
- Ensure that workspace options default to viper config
- Move collection renderers to /cmd

### Core

- Add submissions TUI list view
- Add invitations support
- Add interactive drill-down to submission-counts command
- Make workspace required on hook create
- Add participant group create command
- Add researcher create-participant command

### Filters

- Move filter view to ./cmd/filters
- Add filter-set create command
- Use dedicated request model and fix selected_range serialization

### Participant Groups

- Add participant group remove command with bulk and file support
- Address code review feedback

### Hooks

- Add hook create command
- Add create-secret command
- Add hook subscription delete command

### Study

- Unified output format flags
- Move study ui renderer to ./cmd
- Add study submission-counts command
- Add demographic-export and test-study CLI commands
- Add status code check and improve error handling for study commands
- Align demographic-export and test-study with API docs

### Submissions

- Update submission rendering
- Add submission transition and bulk-approve commands
- Add --file flag to submission bulk-approve command

### Survey

- Add survey list command
- Add survey view command
- Add survey create command
- Add survey delete command
- Add interactive and JSON output modes to survey list

### Workspaces

- Add workspace balance command

## 0.0.66

### Templates

- Add template list and view commands for browsing embedded study and collection examples

## 0.0.65

### Filters

- Add non-interactive mode to filters command
- Split renderList into interactive and non-interactive functions

### Core

- Add missing fields to study and filter models
- Align weightings keys with selected_values in example
- Handle unknown currency code in RenderMoney without panic
- Remove the `requirements` command which is no longer supported

## 0.0.64

### Collections

- Add collection export command

## 0.0.63

- Maintenance and dependency updates

## 0.0.62

### Core

- Add submission request-return command
- Add min/max validation for free_text and free_text_with_unit instructions

## 0.0.61

### Study

- Add study update command with JSON template support

### Collections

- Add exclusive option field to multiple choice instructions
- Extract shared exclusive options validation logic
- Remove exclusive options validation from CLI

## 0.0.60

- Maintenance and dependency updates

## 0.0.59

### AI Task Builder

- **Add `content_format` field for rich text:**
  - Support `content_format` on collection rich text content blocks (e.g. `html`, `markdown`)
  - Add typed `ContentFormat` constant and constants matching API (html/markdown)
  - Collection create/update and examples (JSON/YAML) support the new field
- **Create Collection study as draft:**
  - Add `--draft` / `-d` flag to `aitaskbuilder collection publish` to create studies in draft/unpublished status without immediately publishing
  - Reassign `-d` shorthand from `--description` to `--draft`; `--description` remains long-form only

### Study Creation

- **Fix filter serialization (DCP-2449):**
  - Add `omitempty` to `Filter` struct fields so unused fields (title, description, question, type, data_type) are not sent as empty strings
  - Enables direct filter configuration (e.g. custom_allowlist) in study creation requests without API rejection

### Developer Experience

- Bump Go version to 1.26 across the project (go.mod, CI, Docker)
- Bump `slackapi/slack-github-action` from 2.0.0 to 2.1.1
- Configure gosec in `.golangci.yml` for taint analysis false positives (G702–G705); add targeted nolint where needed

## 0.0.58

### AI Task Builder

- **Add `file_upload` instruction type support:**
  - Create file upload instructions with configurable file types, size limits, and count constraints
  - Validate file extensions (must start with dot), positive file sizes, and min/max file counts
  - Render file upload responses with file metadata (name, size, content type, file key)
  - Full validation ensures `max_file_count >= min_file_count` and both must be >= 1
- **Add `free_text_with_unit` instruction type:**
  - Supersedes deprecated `multiple_choice_with_unit` instruction type
  - Support unit selection with customizable unit options (e.g., kg/lbs, °C/°F, USD/EUR)
  - Configure unit position (prefix/suffix) and optional default unit
  - Properly typed `UnitPosition` enum with `prefix` and `suffix` constants
- **Add `completion_codes` support:**
  - Support completion codes in batch and collection configurations
  - Fix `omitempty` handling for completion_code field
- **Improve response rendering:**
  - Correctly handle all response types using unified Answer array structure
  - Display explanations for `multiple_choice_with_free_text` responses
  - Support empty/nil responses gracefully with fallback display
  - Update response model to match API schemas exactly (Zod schema compliance)
- **Add collection commands:**
  - `aitaskbuilder collection create` - Create collections from JSON/YAML templates
  - `aitaskbuilder collection update` - Update existing collections
  - `aitaskbuilder collection list` - List all collections in a workspace
  - `aitaskbuilder collection get` - View collection details
  - `aitaskbuilder collection preview` - Open collection preview in browser
  - `aitaskbuilder collection publish` - Publish collections with study configuration
- **Improve collection support:**
  - Add `task_details` validation for collections
  - Support content block types (rich_text, image) in collections
  - Correctly map collection schema with `collection_items` and `page_items`
  - Add comprehensive collection examples (JSON/YAML)
- **Breaking changes:**
  - Removed `multiple_choice_with_unit` instruction type (superseded by `free_text_with_unit`)
  - Removed duplicate `PageItemType` constants (use `InstructionType` from collection.go)
  - Updated `CollectionPageItem` to reference `InstructionType` enum

### Participant Management

- Fix participant group list command to use `workspace_id` query parameter

### Bonus Payments

- **Add `bonus` commands:**
  - `bonus create` - Create bonus payments from CSV file or command-line arguments
  - `bonus pay` - Pay pending bonus payments
  - Validate bonus amounts (reject NaN and Inf values)
  - Support CSV file format with participant IDs and amounts
  - Document minor currency units in response fields
  - Add comprehensive CSV format examples to help output

### Messaging

- **Add group messaging commands:**
  - `message bulk-send` - Send messages to multiple participants
  - `message send-group` - Send messages to participant groups
- Fix message API conformance (sender vs sender_id, datetime_created fields)
- Add required flag validation to all message send commands

### Developer Experience

- Add `CLAUDE.md` with project guidelines for AI-assisted development
- Rename `CRUSH.md` to `DEVELOPMENT.md` for clarity
- Convert CLI command template to Claude Code skill
- Add CLI command plan template

### Bug Fixes

- Fix `goconst` lint for shared test error string
- Correct Go workflow badge on README
- Improve feature access error detection and messaging
- Fix collection item_count display in detail view

## 0.0.57

- Add `study credentials-report` command to download CSV report of credential usage for a study:
  - Returns participant IDs, submission IDs, usernames, and credential status (USED/UNUSED)
  - Available only for studies with credentials configured
  - Usage: `prolific study credentials-report <study-id> > report.csv`
- Add `credentials` command to manage credential pools:
  - `credentials create` - Create new credential pools with comma-separated credentials or from a file
  - `credentials update` - Update existing credential pools with new credentials
  - `credentials list` - List all credential pools in a workspace
- Add `study set-credential-pool` command to set or update the credential pool on a draft study:
  - Allows attaching a credential pool to a study created without one
  - Allows changing the credential pool on an existing draft study
  - Usage: `prolific study set-credential-pool <study-id> -c <credential-pool-id>`
- Restructure `aitaskbuilder` dataset commands under `dataset` entity:
  - `aitaskbuilder dataset create` - Create new datasets (previously `aitaskbuilder create-dataset`)
  - `aitaskbuilder dataset check` - Check dataset status (previously `aitaskbuilder getdatasetstatus`)
  - `aitaskbuilder dataset upload` - Upload CSV files to datasets
- Restructure `aitaskbuilder` batch commands under `batch` entity:
  - `aitaskbuilder batch create` - Create new batches with task details
  - `aitaskbuilder batch instructions` - Add instructions to batches
  - `aitaskbuilder batch setup` - Configure batches with dataset and task groups
  - `aitaskbuilder batch view` - View batch details (previously `aitaskbuilder getbatch`)
  - `aitaskbuilder batch list` - List batches in a workspace (previously `aitaskbuilder getbatches`)
  - `aitaskbuilder batch check` - Check batch status (previously `aitaskbuilder getbatchstatus`)
  - `aitaskbuilder batch responses` - List batch task responses (previously `aitaskbuilder getresponses`)
  - `aitaskbuilder batch tasks` - Retrieve all task IDs for a batch
- Fix `aitaskbuilder dataset create` command:
  - Corrected API endpoint from `/api/v1/data-collection/workspaces/{id}/datasets/` to `/api/v1/data-collection/datasets`
  - Added `workspace_id` field to request payload
  - Updated response handling to match API structure (fields at top level)
  - Enhanced output to display all dataset details (ID, name, status, created_at, etc.)
- Fix `aitaskbuilder batch instructions` command:
  - Corrected response handling to expect array of instruction objects
  - Enhanced output to display created instruction IDs and metadata
- Fix `aitaskbuilder batch setup` command:
  - Fixed handling of empty response body (202 Accepted)
  - Improved error message parsing for AI Task Builder endpoints
  - Added support for flat error format `{message, detail}`
- Add JSON tags to `CreateBatchParams` struct for proper API serialization
- Use type-safe enums for AI Task Builder types:
  - `AITaskBuilderBatchStatusEnum` for batch statuses
  - `DatasetStatus` for dataset statuses
  - `InstructionType` for instruction types
- Use `ErrWorkspaceIDRequired` constant for consistent error handling
- Make it clear if a study is underpaying in the `study view` command.
- Provide an `--underpaying` flag for the `study list` command to filter down to only underpaying studies.
- Add support for `go install github.com/prolific-oss/cli/cmd/prolific@latest`.
- Add `owner` and `description` fields to `project create` command.
- Fix study list filtering to allow project and status filters to be used together.

## 0.0.56

- Add Apache 2 License.
- Add `aitaskbuilder` command to the root of the application.
- Bump the project to Go 1.25.
- Remove the naivety distribution rate, which has been deprecated by Prolific.
- General maintenance and dependency updates.

## 0.0.55

- Provide more context for the filter view command
- Support project field in study creation templates
- Dependency updates
- Provide examples for all API doc examples
- Rebrand from `benmatselby/prolificli` back to `prolific-oss/cli`

## 0.0.54

- Bump the project to Go 1.24.
- Some formatting fixes for the Docker image (Updated linter).
- Define the Copilot instructions for the project.

## 0.0.53

- Dependency management

## 0.0.52

- Provide the ability to transition a study `study transition 65ecbe2cba93fe76699213f5 -a START`.
  - Actions include: `START`, `PAUSE`, `STOP`, `PUBLISH`.

## 0.0.51

- Consistently use Go 1.23 in the project.

## 0.0.50

- Allow the user to create a study with the `filters` attribute.
- Remove the description from the interactive study list view.

## 0.0.49

- Allow the user to define the default `workspace` value in the config file `$HOME/.config/benmatselby/prolific.yaml`.
  - This will be the default value for all commands that take a `--workspace` argument.

## 0.0.48

- Display the screeners/filters applied to study. `prolific study view [study-id]`
  - This will now render a "Filters" section.
  - Documented [here](https://docs.prolific.com/docs/api-docs/public/#tag/Studies/operation/GetStudy)

## 0.0.47

- Show selected ranges for the filter set view command `filter-sets view 65ecbe2cba93fe76699213f5`.
- Better error handling if you encounter a permission error.
- Project maintenance, removed deprecated go linters.

## 0.0.46

- Provide the ability to list your campaigns (Bring your own participants) `campaign list -w [workspace_id]`.
- Bump go version in the Docker image to 1.22.3.

## 0.0.45

- Provide a filter set view command `filter-sets view 65ecbe2cba93fe76699213f5`.
  - This includes the ability to open the filter set in the web application using your system browser.
  - Just add the `-W` flag.

## 0.0.44

- Provide the ability to open some resources in a browser with the `-W flag`.
  - `project view [id] -W`
  - `study view [id] -W`
  - This will open the resource in the Prolific web application with your system browser.

## 0.0.43

- Capture the fact a project may not exist when trying to view it.
- Render Workspace on the `project view [id]` command.
- Render the application link to the project view.
- Standardise the way we render the application link.

## 0.0.42

- Update the go runtime to 1.22.

## 0.0.41

- Provide a project detail view `project view [id]`.

## 0.0.38

- Update dependencies.
- Minor tidyings.

## 0.0.37

- Update dependencies.

## 0.0.36

- Move to `.com` in the configuration and docs.

## 0.0.35

- Remove the balance data from `whoami`.

## 0.0.34

- Update the go runtime to 1.21

## 0.0.33

- Validation on zero results for list views.

## 0.0.32

- Update the README with the summary output of the application.
- Document the licenses used for our dependencies.
- Update the go.mod file to Go 1.20.

## 0.0.31

- Add paging to the `participant list` command.

## 0.0.30

- Provide `filter-sets list` command that allows you to pull back a list of your Filter Sets.

## 0.0.29

- Make sure all commands have both a long description and also usage examples.

## 0.0.28

- Provide an easy access link to the message centre in the `message list` command.
- Show the submissions configuration data when rendering a study.
- Provide the ability to create studies with eligibility requirements.
- Provide more details in the `requirements` view so you can construct the `eligibility_requirements` payload in create study.

## 0.0.27

- Provide `message list` command that allows you to pull back messages from the Prolific Platform.
- Provide `message send` command that allows you to send messages on the Prolific Platform.
- Add the researcher ID to the `whoami` command.

## 0.0.26

- Provide paging options for the `project list` command.

## 0.0.25

- Provide the ability to specify a different workspace on the `hook list` command.
- Add paging to the `hook list` command.
- Add a long description for the `hook event_types` command.

## 0.0.24

- Rename app/binary to `prolific` rather than `prolificli` for branding.

## 0.0.23

- Provide the ability to increase places on your study via the `study increase-places` command.

## 0.0.22

- Provide paging options for the following commands:
  - `submission list` command.
  - `workspace list` command.
  - This means you can now specify the following options:
  - `-l, --limit int           Limit the number of events returned (default 1)`
  - `-o, --offset int          The number of events to offset`

## 0.0.21

- Lint the Dockerfile.
- Define a `pre-commit` hook for the repo, so we can get a quicker feedback loop.
- Fix some `gosec` warnings.
- Provide paging options for the `hook events` command.
  - You can now specify the following options:
  - `-l, --limit int           Limit the number of events returned (default 1)`
  - `-o, --offset int          The number of events to offset`

## 0.0.20

- No longer build binaries for Solaris.

## 0.0.19

- Move this over to the [prolific-oss](https://github.com/prolific-oss) namespace.

## 0.0.18

- Add the ability to list participant groups via `participant list -p [project_id]`.
- Add the ability to view a participant group via `participant view [group_id]`.

## 0.0.17

- Add the ability to view hook events for a given subscription `hook events -s [subscription_id]`.

## 0.0.16

- Add the description to the `hook event-types` view.

## 0.0.15

- Ability to list studies in a different project.
  - This was nearly released from Prolific, so now you can specify a `-p` flag to `study list`.
- Ability to duplicate a study via `study duplicate [id]`.
- Provide an error message if `PROLIFIC_TOKEN` is not set.

## 0.0.14

- Partial fix for the currency display issue.
  - The study model now can handle the `presentment_currency_code` and `currency_code` fields and figure out what to display.
  - It will still default to `GBP` if required.

## 0.0.13

- Ability to list your hook secrets via `hook secrets`.
- Add the ID and WorkspaceID to the secret output.
- Ability to create a workspace via `workspace create`.
- Ability to create a project in a workspace via `project create`.

## 0.0.12

- Ability to list workspaces and projects.
  - `workspace list`
  - `project list -w [workspace-id]`

## 0.0.11

- Ability to get the event-types you can register for via `hook event-types`.
  - Will just render a list of strings.

## 0.0.10

- Set a default value for `PROLIFIC_URL`. It will default to `https://api.prolific.co`.
- Ability to get your hook subscriptions via `hook list`.

## 0.0.9

- Bumped docker image to Go 1.19 runtime.

## 0.0.8

- Ability to render a list of studies with `--csv` - essentially an export.
- Ability to render a list of submissions.
  - Includes the ability to use `--csv` for a CSV format.

## 0.0.7

- Addition of the version number in the binaries.

## 0.0.6

- The releases will now include the built binaries for different platforms/architectures.

## 0.0.5

- Ability to render a list of studies with `--non-interactive` which displays the the records in a table.
- Ability to select which fields to render for the `study list --non-interactive` command. Add a comma separated list like `--fields=ID,Status,Reward,Name` to the end of the command. Default: `ID, Name, Status`. For more information check out the [wiki](https://github.com/prolific-oss/cli/wiki/Fields-you-can-use-in-the-non-interactive-list-study-command).

## 0.0.4

- Ability to silently create a study. This is helpful if you want to script creating many studies.

## 0.0.3

- Ability to publish a study whilst creating it (if you have sufficient funds).

## 0.0.2

- Ability to create a Study via a YAML/JSON configuration file.

## 0.0.1

Initial release of the `prolific` application.

- Ability to get your user account details.
- Ability to list and filter studies.
- Ability to render details about a study, and the submissions.
