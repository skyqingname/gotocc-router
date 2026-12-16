# Contributing to Sub2API Plus

Thank you for contributing. Repository-wide mandatory rules are in
[`AGENTS.md`](AGENTS.md); this guide provides the working commands and review
flow.

## Toolchain

Use the versions declared by the repository:

- Go: `backend/go.mod`
- Node.js and pnpm: `frontend/package.json`
- Application release: `backend/cmd/server/VERSION`
- Build and CI parameters: `gotocc-build.json`

Install frontend dependencies with pnpm only and synchronize
`frontend/pnpm-lock.yaml` when they change. Go dependency changes synchronize
`backend/go.mod` and `backend/go.sum`.

## Requirement-based Test Design

The owner's execution policy in `AGENTS.md` takes precedence: do not add or run
test suites in this workspace. The following is the retained contract for
existing upstream test sources, not a command to create or execute them. Preserve
their meaning and keep stubs/mocks compiling when interfaces change. Use actual
behavior, builds, type/static checks and existing read-only generator checks for
task verification.

For existing unit, integration, UI, and tooling tests, derive scenarios and expected results independently from
actual business requirements, acceptance criteria, and authoritative contracts.
Reading implementation code to find entrypoints, dependencies, and test setup
is allowed; treating its current output or branches as the definition of correct
behavior is not.

For each changed behavior:

1. Identify the requirement and its source before choosing assertions. Record
   the relevant requirement, documented rule, or official protocol/source
   reference in the test or fixture so reviewers can check the expectation
   independently. Resolve unclear requirements instead of silently declaring
   current behavior correct.
2. Use independent expected values or invariants. Do not call the code under
   test, reuse its generated output, or copy its algorithm to calculate the
   expected result. Protocol fixtures must have an authoritative source;
   snapshots require review against that source or the business requirement.
3. Cover applicable success, failure, boundary, and required/forbidden side
   effects. Verify observable behavior at the boundary where the requirement
   matters: for example, capture actual outbound requests for header privacy,
   or check that a rejected payment leaves balances and orders unchanged.
   Helper return values or mock call counts alone cannot prove those outcomes.
   Mocks may isolate external dependencies but must not replace the behavior
   the test claims to verify.
4. When implementation conflicts with the requirement, fix the implementation.
   Never weaken assertions, remove cases, or update expected values/snapshots
   merely to make tests pass. A legitimate requirement change must update its
   owning documentation and tests together.
5. Defect regressions must detect the original incorrect behavior and pass with
   the fix. Where feasible, demonstrate this against the pre-fix implementation
   or by restoring the specific defect in isolation; otherwise document the
   limitation and the evidence used. A failure caused only by a missing symbol
   or broken setup does not demonstrate detection of the business defect.

Passing tests and coverage percentages alone do not establish business
correctness. Review the requirement-to-assertion mapping and any untested
outcomes. The AGENTS.md validator protects this rule against removal or
weakening; it cannot determine whether a test's expected behavior is correct.
Provider identity tests additionally follow the
[requirement-based outbound regressions](docs/OUTBOUND_IDENTITY.md#requirement-based-regression-coverage).

## Development Checks

Selection dropdowns use `frontend/src/components/common/Select.vue` and the shared
panel in `SearchableSelect.vue` for both closed and expanded appearance. Do not
introduce native HTML `select` controls or use `.input` for dropdowns: native
expanded menus cannot reliably share the system's theme and option styling.
Use typed option values, disabled options, and `kind: 'group'` headers. The default
`searchable: 'auto'` preserves local search above five options; explicit
`searchable: false` hides only the search input. Clearable and custom
`selected`/`option` slot controls preserve integrated selected content and rich options.
Keep existing search-result popovers and their styling for user, account, model,
and proxy selectors. Search remains inside the dropdown; do not expose a
separate search input above or alongside a second selection field.
Checkbox/multi-selection and other composite controls retain their existing
dropdown layouts and interactions. Keep checkboxes inside the dropdown and
allow repeated selection without reopening it. Keep combined auto-refresh
enable/interval actions in their original menu. Live requests are the explicit
exception: show a temporary auto-refresh switch directly, with the interval
choices retained in the integrated refresh menu. User usage history uses its
existing manual Refresh and Reset buttons without a second refresh row or
background polling. Do not replace composite
controls with plain selectors or split them into separate visible fields.
The shared dropdown owns keyboard navigation and focus, including disabled/group
skipping, selection, Escape, and Tab. Keep trigger styles in `frontend/src/style.css`
and expanded-menu styles in `SearchableSelect.vue`, including light/dark surfaces,
borders, typography, hover, focus, selected, error and disabled states. Keep spacing
shared, and do not add local appearance replacements. Use `triggerClass` only for
compact height, text sizing or font; layout classes belong on the wrapper.
Individual pages may adjust layout and compact width, height or text size, leaving
enough space for the longest supported translation and the dropdown arrow.
Verify the expanded panel itself in both themes and narrow viewports, including
menus inside dialogs and scrollable cards; checking only the closed trigger is insufficient.

The product build entry compiles the frontend and server with the embedded
frontend. Its parameters are in `gotocc-build.json`; CI uses this entry.
Oracle's final dual-architecture packages use the separate maintenance
workspace entry described in [RELEASING.md](docs/RELEASING.md). Neither entry
automatically regenerates release-channel constants:

```bash
python3 tools/gotocc_build.py --output backend/bin/sub2api
```

GitHub runs `.github/workflows/ci.yml` (GoToCC Build) on pull requests and on
manual dispatch. It runs only the same real build entry point; it does not
type-check test files.

There is no full test matrix or promotion gate. Do not run test suites; use
focused checks and actual behavior evidence. Preserved upstream test sources are
not compiled by the build or by CI.

The [seven-provider matrix](docs/SEVEN_PROVIDER_TEST_MATRIX.md) maps the critical
provider scenarios to their observable assertions. The full validation profile
also runs its unit, integration and frontend gates. These execute the required tests and
reject missing, skipped, failed or unfinished cases, including all fourteen
seven-provider failover scenarios and forty-two Chat proxy-binding scenarios;
they do not replace the complete suites.
The integration gate uses the same disposable PostgreSQL/Redis environment as
the repository integration suite. Keep the matrix and gate manifest synchronized
when adding sending entrypoints or changing the owning business contracts.

The separate S3 storage gate requires disposable PostgreSQL, Redis and MinIO
reachable from the validation container. Set `SUB2API_TEST_POSTGRES_DSN`,
`SUB2API_TEST_REDIS_ADDR`, an explicit nonzero `SUB2API_TEST_REDIS_DB`, and
`SUB2API_ASYNC_TEST_S3_ENDPOINT` for those temporary services. MinIO must use the
fixture credentials `minio` / `minio-test-secret`. Inside the validation container,
use the same database for the migration smoke and the storage workflow:

```bash
export SUB2API_ASYNC_TEST_DATABASE_URL="$SUB2API_TEST_POSTGRES_DSN"
python3 tools/check_seven_provider_coverage.py --profile storage
```

This gate runs the existing migration/idempotency smoke before the real
asynchronous-image MinIO workflow, with the integration build tag and uncached
execution. Missing configuration, missing tests and skipped/failed tests reject
the gate; migration failure stops the workflow. Ordinary `unit`/`integration`
coverage profiles and the shared full/CI profile do not provision MinIO or run
this separate storage gate. Set the two `SUB2API_ASYNC_TEST_*` variables inside
the validation container; the launcher does not forward them. Remove all
temporary service containers and their writable state after validation.

The separate [real Chromium management suite](frontend/e2e/README.md) runs
`python3 tools/run_seven_provider_browser.py` as root inside a disposable
validation container with explicit disposable PostgreSQL/Redis settings and
`SUB2API_E2E_ISOLATED=1`. Its runner requires all fourteen browser scenarios to
execute successfully; missing/skipped cases fail. The ordinary frontend gate
checks Vue/API lifecycle regressions and does not claim browser execution.
For shared styling, dialog and dropdown changes, run
`pnpm --dir frontend run test:layout` in the validation container as well. This
independent [component layout suite](frontend/layout-tests/README.md) uses real
Chromium geometry and hit testing without backend accounts or services; it does
not replace the management business suite.
Authorization regressions must use redacted account DTOs and the initiating
`oauth_credential_owner`, include both owner-replacement isolation and unchanged
owner success controls, and retain pending grants across unrelated observation
updates. A late HTTP response test proves UI isolation; an already-issued OAuth
apply needs separate server owner/CAS and persistence assertions. Keep these
layers explicit in the [supported business inventory](docs/SEVEN_PROVIDER_SUPPORTED_BUSINESS.md)
and matrix rather than inferring provider authorization or billing from browser
proxy-management cases.

Provider/account changes, outbound paths, client versions, dependency upgrades
and upstream merges must preserve the trusted identity triple. Follow the
[mandatory outbound identity maintenance contract](docs/OUTBOUND_IDENTITY.md#mandatory-maintenance-contract)
and provide its applicable regression evidence before merging. Do not weaken
identity checks to accept upstream behavior. The repository AGENTS.md validator
protects these rules as well as the existing Codex and audit rules:

```bash
python3 skills/compress-cli/scripts/compress_cli.py check AGENTS.md
```

Backend `unit` tests stay in-process (mocks, memory SQLite, miniredis,
httptest). `integration` tests require Docker Postgres/Redis or an explicit
external DSN.

## Console controls and tables

Data-table query rows read one control width everywhere. `.filter-bar` is the row
and `.filter-field` wraps exactly one control; both live in
`frontend/src/styles/workspace.css` and take their sizes from
`--filter-control-width` (160px, shared by search boxes and selects; the
search token is an alias, not a wider size), `--filter-date-width` (200px,
`.filter-field--date`, for date and date-range pickers only) and
`--filter-gap`. Action buttons stay outside `.filter-field` so they keep their
natural width, and labels belong inside the field they name. Controls fill their
field (`width: 100%`), so a select wrapper can never size itself to its longest
option label. Below 1024px fields stack at full width instead of squeezing.
Expanded select menus stay content-sized (`w-max`), floored at 200px (never
narrower than `--filter-control-width`) and capped at 480px so one long label cannot stretch the
panel across the viewport. `src/styles/__tests__/filterWidths.spec.ts` owns the
stylesheet contract and the `SearchableSelect` floor; the component layout suite
measures the rendered rows. The 480px ceiling also constrains the menu minimum
when its trigger is wider; a smaller visible viewport relaxes the normal floor.
Do not add ad-hoc per-page control widths to a query
row. Dense monitor toolbars that cannot fit the unified width without breaking
their workspace layout (currently the live requests bar and the channel status
matrix toolbar) keep their own compact widths.

Keep fields and `.filter-actions` in one wrapping `.filter-bar`; use
`.filter-bar--inline` only on intermediate component wrappers whose parent is
already a `.filter-bar`, so they do not reserve a separate lane. Standalone
expanded filter rows must use `.filter-bar` themselves. Actions follow the final
field, align to the control bottoms, and use their natural widths with the group
aligned right. A label displayed beside its control stays with it in
`.filter-pair`. Embedded `WorkspaceTabs`
use `.workspace-tabs--embedded` so the owning card supplies the only frame and
padding.

Console shapes and control sizes come from one set of tokens in
`frontend/src/styles/console.css`. Every rounded element takes exactly one step
of the radius ladder by role: container `--surface-radius` (16px: shell chrome,
page zones, dialogs, toasts) > card/panel (12px: business cards, floating menus,
popovers) > control/item (8px: buttons, fields, select and date triggers, tabs,
menu items, table rows) > tag (6px: badges, chips, segmented options, compact
buttons) > xs (4px: checkboxes, inline code). No breakpoint enlarges a step.
Tailwind `rounded-*` utilities resolve to these tokens (`sm`/default xs, `md`
tag, `lg` control, `xl` card, `2xl` container) and pages use `rounded-md`,
`rounded-lg` or `rounded-xl`; the container radius belongs to the shared
container classes. Square icon tiles up to 40px take the control radius.
`rounded-full` is reserved for avatars, status dots, switches, progress tracks
and spinners and never wraps text. Stylesheets declare radii only through the
ladder tokens. The one exception is the recharge console (`styles/keycap.css`,
`AmountInput.vue`, `PaymentMethodSelector.vue` and the recharge stage and pay
keys in `PaymentView.vue`): it is drawn as a physical tray of sculpted keycaps,
so its tray, screen, field and keys scale a ladder token (for example
`calc(var(--surface-radius) * 2.25)` or
`calc(var(--surface-radius-card) * var(--keycap-round))`) instead of taking a
step as is, and the key heights there follow the keycaps, not `--control-height`.
Buttons, fields, select and date triggers and tabs share
`--control-height` (36px), with `-sm` 32px, `-xs` 26px and `-lg` 44px variants;
button labels break only between words, never inside one. Status labels
use `.badge` (20px tag). Dialogs, menus and popovers use `--surface-panel`,
which stays near-opaque, and the dialog scrim dims by a fixed amount; only
in-page surfaces follow the card transparency setting.
`src/styles/__tests__/radiusLadder.spec.ts` and `controls.spec.ts` own this
contract.

Every record table uses `.record-table` from `frontend/src/styles/tables.css`:
every record is its own card (soft fill, hairline outline, item-radius corners,
a small gap to its neighbours); hover and selection deepen the fill and tint
the outline, and a frozen actions column carries a leading hairline. In
hierarchical tables every row is still a separate card: mark summary rows
`.record-row-parent` (stronger fill) and their expanded rows `.record-row-leaf`
(lighter fill, indented). Keep `.record-group` for one business record that
spans several rows through `rowspan`.
Row actions show at most two everyday actions as `.table-action` buttons
followed by one "more" menu; use `components/common/ActionMenu.vue` for a new
menu, with `mutates` set on actions that read-only assistance must lock. Every
list pages through `components/common/Pagination.vue` with numbered pages; do
not hand-build previous/next pagers. Use `embedded` inside a card or dialog,
`disabled` while loading, and `:total="null"` with `has-more` for cursor lists.
Two-to-four way view switches use `.segmented-control`/`.segmented-option` with
`aria-pressed`.

## Generated Code

Parameter and version generation follows
[Generated artifacts](docs/GENERATED_ARTIFACTS.md). Identify the generator,
review every affected output and run supported read-only checks before fixing
the package source. Upstream baseline metadata is independent of owned version
assignment. Do not assume a successful build proves generated values are current.

After changing `backend/ent/schema`, regenerate Ent and Wire:

```bash
cd backend
go generate ./ent
go generate ./cmd/server
```

Commit the generated output. Do not edit generated Ent or Wire files directly.

## Database Changes

Read [`backend/migrations/README.md`](backend/migrations/README.md) before
adding a migration. Existing migrations are immutable. Use the next unique
numeric prefix and create a forward-only migration.

## Documentation and Localization

- Update English and Chinese frontend locales together.
- Run `pnpm --dir frontend run check:i18n` in the build image for locale
  schemas, static keys, dynamic API enum labels, message compilation, and matching
  interpolation parameters. The frontend build runs this check automatically.
- Keep the three README core section IDs aligned.
- Put detailed operational content in `docs/` or `deploy/`.
- Add user-visible changes to the release notes.
- New configurable parameters belong in root JSON with explicit values, not
  new environment injection. Preserve existing upstream configuration formats.
  Configuration changes need matching consumers, generated outputs, actual
  behavior evidence and owning documentation. Update
  `deploy/` examples when deployment configuration changes.
- Prefer maintained repository scripts and Make targets when documenting
  workflows. Verify native tool syntax, supported versions, and execution
  environments before documenting additional commands.

## Specifications

Use a local OpenSpec change to plan cross-cutting features or changes to public
APIs, persistent data, security boundaries, or multi-module behavior. The
`openspec/changes/` directory is intentionally untracked and must not be
included in pull requests. Start from the tracked example under
`openspec/examples/` when useful.

Record durable behavior in the owning documentation; preserve applicable
existing test contracts without adding or running suites. Use
pull request descriptions and commit history for change rationale. Small fixes
and documentation-only changes do not require an OpenSpec plan.

## Pull Requests

Keep changes focused and use the existing commit style, such as `feat:`,
`fix:`, `test:`, `docs:`, and `chore:`. Complete the pull request checklist
and include:

- The problem and intended behavior
- Important implementation or compatibility decisions
- Verification actually performed and its unverified scope
- Migration, configuration, documentation, and release-note impact

Release publication is a separate maintainer action. A pull request must not
create or move release tags.

Never push `main` directly. Publication merges the accepted candidate branch
into `main` through a pull request, as described in `docs/RELEASING.md`.

## Documentation and Skill Maintenance

This contract applies to documentation, repository rules and skills used or
affected by the current task, including their supporting references, scripts
and tests. Check the relevant scope as you work; it does not require a complete
repository audit on every task.

For descriptive documentation and implementation conventions only:

> When a repository’s documentation and its existing code disagree, follow the conventions used in the existing code, and in your final reply point out each inconsistency you found between the documentation and the code.

Explicit current requirements, security boundaries and authoritative protocol
and test contracts take precedence over existing implementation. Existing code
is evidence of an implementation convention, not proof of business correctness.
When code violates a governing requirement, fix the code and its regressions;
do not rewrite requirements or weaken tests to legitimize the defect.

During implementation or skill use:

1. Compare the affected instructions and examples with the relevant code,
   maintained entrypoints and governing requirements. Follow the established
   code convention when descriptive guidance is stale, and verify commands in
   the prescribed environment before documenting or using them.
2. Correct discovered errors and synchronize every source affected by a behavior
   change in the same change. Include owning documentation, repository rules,
   skills, their references, executable helpers and applicable tests. Remove
   superseded instructions instead of leaving conflicting guidance in place.
3. Maintain each source in its owning location. Update authorized writable
   external skills there; do not create a competing repository copy. If an
   external or read-only source cannot be updated, record its location, the
   remaining change and the reason in the final reply.
4. Treat "current" as the verified implementation, approved requirements and
   applicable authoritative sources. Keep version references tied to the
   repository's maintained declarations rather than duplicating version pins.
5. In the final reply, list each discovered documentation/code inconsistency
   with both locations, the difference, its resolution and any outstanding
   update with its reason. Apply the same reporting to rule and skill issues.
   If none were found, state that for the inspected scope; do not imply an
   unperformed repository-wide audit.

Changes to the AGENTS.md maintenance contract also update the `compress-cli`
skill, its reference, validator and requirement-based regression tests. Under the Owner Execution Policy, run the existing read-only validator; preserve
upstream regression sources without adding or executing test suites.
