# Database Migrations

Migration `370_shared_group_balance_codes.sql` replaces the unique index from
352 with uniqueness per source code and recipient. It leaves all existing
balances, usage records and single-use limits unchanged. After multiple users
claim a code, preserve every grant and apply forward fixes. Restoring the old
unique index would conflict with those grants.

Migration `367_annual_reports.sql` adds annual report snapshots and one reward claim
per user and year. The claim and personal balance credit commit together. Preserve
both tables on rollback to retain viewing history and prevent duplicate credits.

Migration `361_welfare_packs.sql` adds non-overlapping welfare periods
(`welfare_packs`), one claim per period and user (`welfare_claims`), and
links to one or two single-use `welfare_balance` codes per claim
(`welfare_claim_codes`). Issued codes retain their original value. Keep the
three tables and all linked codes on rollback. See [welfare packs](../../docs/SERVICE_STATUS_AND_CHECKIN.md#福利包).

Migration `358_ops_upstream_error_rate_alert.sql` seeds the default high
upstream-error-rate Ops alert rule.

Migration `360_group_image_price_8k.sql` (Plus `328_group_image_price_8k.sql`)
adds nullable `groups.image_price_8k` for explicit 8K image pricing. The older
GoToCC migration `328_group_image_count_billing.sql` remains unchanged.

Migration `327_channel_monitor_daily_window.sql` adds `channel_monitors.daily_window`.
The empty default retains all-day checking. A nonempty value specifies one
daily `HH:mm-HH:mm` window with distinct endpoints, including overnight ranges.

GoToCC maps Plus 321–326 to 352–357 in order. Migration 357 enables Ollama Cloud
monitors. Migration 354 adds order principal and refund fields and keeps the
per-order, per-recipient uniqueness from 268 for three-generation rebates.

Migration `356_affiliate_order_available_quota.sql` tracks the available
portion of each order rebate so a pending refund holds only that order's
unpaid quota. On deployments that already used migration 354, the backfill
attributes the existing aggregate to the newest remaining credits first.
It preserves the user's aggregate quota and original ledger amounts.
Migration `355_group_balance_online_hold_recovery.sql` indexes idle online
holds for recovery. Batch image holds are managed by their job lifecycle.

Migration `352_group_balance_redeem_codes.sql` adds group-scoped balance grants
and their per-request holds: `group_balance_grants` (issuing code, target group,
granted/remaining/reserved amounts, optional expiry, one grant per redeemed code)
and `group_balance_reservations` (per-request, per-batch holds that survive
settlement for replay). `source_redeem_code_id` is intentionally not a foreign
key, and grants are never deleted with their code or group, so history stays
reconcilable. Balances and holds are non-negative with `reserved <= remaining`.
Migration `353_batch_image_job_billing_group.sql` records the resolved billing
group on new async image jobs; jobs created before the upgrade keep `NULL` and
retain the original general-balance hold semantics. See
[group balance redeem codes](../../docs/ADMIN_PAYMENT_INTEGRATION_API.md#group-balance-codes-typegroup_balance).

Migration `351_gateway_ingress_domains.sql` (Plus `320_gateway_ingress_domains.sql`)
adds nullable `inbound_domain VARCHAR(253)` to `usage_logs` and `batch_image_jobs`.
It records the normalized public DNS name that received a gateway request; older
rows stay `NULL`. Adding a nullable column without a default does not rewrite
either table. See [gateway ingress domain timeouts](../../docs/GATEWAY_INGRESS_TIMEOUTS.md).

Migration `349_easter_egg_finds.sql` adds `easter_egg_finds`, one row per user
and site-local calendar day when the console easter egg is found, with the
reward credited at that time. The `(user_id, found_date)` pair is unique, so a
user finds at most one a day; `found_date` is indexed for the site-wide daily
count. Only a new table is created; no existing table is locked or rewritten.
See [check-in and service status](../../docs/SERVICE_STATUS_AND_CHECKIN.md).

Migration `348_async_image_task_thumbnails.sql` (Plus `319_async_image_task_thumbnails.sql`)
adds the durable console thumbnail queue to `async_image_tasks`: `thumbnails`,
`thumbnail_retry_at` and `thumbnail_attempts`, plus a partial index over completed
archived tasks still waiting for previews. See
[ASYNC_IMAGE_TASKS.md](../../docs/ASYNC_IMAGE_TASKS.md).

Migration `347_quality_inspection.sql` (Plus `318_quality_inspection.sql`) adds the model quality inspection tables:
plans (single group + single model, `unique(group_id, model)`), per-plan question
snapshots, runs (one per schedule slot, `unique(plan_id, trigger, slot)`), per-question
results, and account-level quarantine records (`unique(account_id)`). Artifacts live in
the async-image object bucket, so only `artifact_key` is stored. See
[MODEL_QUALITY_INSPECTION.md](../../docs/MODEL_QUALITY_INSPECTION.md).

Migration `346_daily_checkins.sql` adds `daily_checkins`, one row per user and
site-local calendar day with the daily and monthly-milestone rewards. The
`(user_id, checkin_date)` pair is unique, so a repeated check-in on the same day
inserts nothing. Only a new table is created; no existing table is locked or
rewritten. See [check-in and service status](../../docs/SERVICE_STATUS_AND_CHECKIN.md).

Migration `344_channel_pricing_ultrafast_multiplier.sql` adds an optional
channel-level multiplier for the OpenAI ultrafast service tier. `NULL` keeps the
model-owned default, including the GPT-6.2 introductory rate; a positive value
overrides it for that channel only and leaves the Fast/priority and Flex
multipliers untouched. Official migration 252 is renumbered to Plus 316 and
imported here as 344. See
[channel pricing](../../docs/CHANNEL_PRICING.md) for the date-based rate.

Migration `342_group_force_openai_ultrafast.sql` adds the non-null,
false-default group Ultrafast preference. Existing groups retain their tier
policy until an administrator enables it. See
[OpenAI group tier policy](../../docs/protocols/OPENAI_RESPONSES.md#compatibility-and-per-turn-billing).

Migration `343_group_usage_rollup_nonblocking_build.sql` adds the retention
floor and active-build dirty-date tracking to the group usage rollup state.
Rebuild computation permits usage writes, and publication stops at the earliest
dirty date so changed days remain in the raw-log tail. Summary reads use one
read-only repeatable-read snapshot for state, published buckets and raw rows.
Cleanup advances the retention floor and invalidates affected retained days.
The two official migration files numbered 251 become Plus 314 and 315, imported here as 342 and 343.
Historical migration filenames and checksums remain immutable.

SQL migrations are embedded in the application and applied automatically at
startup. The runner records each filename and SHA256 checksum in
`schema_migrations`.

Migration `338_async_image_task_user_history.sql` adds the platform of an
asynchronous image task and the user-scoped indexes used by the console. The
console lists every API key of one user, while gateway endpoints keep their
existing `(user_id, api_key_id)` ownership and index. Migration
`339_async_image_task_history_retry.sql` adds the durable retry queue for
failed terminal history writes. Migration
`340_async_image_task_legacy_platform.sql` clears the prefix-based platform
inference for records predating 338: model aliases can cross platforms, so these
rows remain unknown. New submissions preserve their explicitly resolved platform.
Plus 311/312/313 are imported as GoToCC 338/339/340; all historical migration
filenames/checksums remain immutable. See
[async image tasks](../../docs/ASYNC_IMAGE_TASKS.md).

Migration `341_openai_video_tasks_actor_created_index_notx.sql` adds the
concurrent `(actor_user_id, created_at DESC, id DESC)` index on
`openai_video_tasks`. The GoToCC task center lists one user's video tasks across
every API key, newest first; gateway video endpoints keep their existing lookups.

Migration `334_team_request_limits.sql` adds independent team concurrency and
RPM, initially copied once from the current owner. Wallets and personal settings
are unchanged. Drain old gateway instances before enabling independent scopes;
old binaries continue enforcing owner-based limits. See
[team request limits](../../docs/TEAM_REQUEST_LIMITS.md).

Migration `336_usage_log_api_key_cost_index_notx.sql` adds the concurrent
API-key/time usage index with `actual_cost` included. A retry drops a leftover
invalid index before recreating it; only this new nontransactional migration
uses the invalid-index recovery hook.
Migration `337_openai_cache_write_ttl.sql` adds non-null zero-default 30m/12h
usage counters and nullable 12h prices in channel/group/account-statistics cards
and intervals. Zero historical counters mean no observed split, not proof that
the writes used either duration. NULL 12h price preserves the generic rate;
explicit zero means free. New official 249/250 files are imported as GoToCC 336/337 (Plus 309/310);
all historical migration filenames/checksums remain immutable.

Migration `335_aggregate_api_keys.sql` adds explicit single/all/custom group
bindings and atomic custom membership. Existing keys retain single-group or
ungrouped behavior, including Composite conversion preferences. See
[aggregate API keys](../../docs/AGGREGATE_API_KEYS.md).

Migration `331_api_key_native_access_preferences.sql` adds empty-default client
and endpoint presentation preferences. They grant no endpoint access and change
no routing; omitted updates preserve values. See [native Composite access](../../docs/COMPOSITE_GROUPS.md#optional-unified-endpoint-and-native-access).

Migration `330_usage_outbound_metadata.sql` adds nullable administrator dispatch
evidence. Historical rows stay NULL; the existing usage accuracy CHECK and
atomic billing transaction remain unchanged. See [Codex CLI evidence](../../docs/CODEX_CLI.md#usage-accuracy-and-outbound-evidence).

Migration `327_scoped_admin_api_keys.sql` adds revocable, scope-limited
administrator keys with hashed secrets, IP restrictions, expiry and retained
revocation/deletion metadata. See [administrator keys](../../docs/admin-api-keys.md).
Migration `328_group_image_count_billing.sql` adds an opt-in group flag, default
`false`, for dedicated image request billing. See
[image-count billing](../../docs/CHANNEL_PRICING.md#image-count-billing).
These new upstream migrations were numbered 247/248; only the newly imported
files are renumbered, and historical Plus SQL remains unchanged.

Migration `325_gateway_unfinished_tasks.sql` adds the SQL-owned cross-key and
cross-provider per-user unfinished task ledger. Active Batch and async-image
history rows are backfilled; unknown creates never expire automatically. No
prompt or credential data is stored. See [task admission and reconciliation](../../docs/GATEWAY_TASK_LIMITS.md).

Migration `326_release_completed_batch_task_capacity.sql` releases existing
Batch reservations with matching user, API key and task identities when durable
`indexing`, `settling`, `completed` or `output_deleted` state proves provider
completion. Admission recovers before workers resume; output and billing retries
continue independently. Unknown, locally failed or cancelled work remains
reserved. Migration 300 and its historical checksum remain unchanged.

Migration `319_outbound_identity_ids.sql` stores official-client random IDs by
semantic namespace and irreversible scope digest. PostgreSQL atomically chooses
the first value across replicas. Records have no scheduling-cache TTL, so an
application restart or cache eviction cannot rotate an active conversation ID.
They contain no prompts or credentials; backing up/restoring the database also
preserves these installation and session identities. This operational table is
owned by the SQL repository, like `openai_session_routes`, rather than Ent.
See [outbound identity](../../docs/OUTBOUND_IDENTITY.md).

Migration `320_channel_monitor_v2_model_visibility.sql` supplies explicit display
mode and empty exclusion defaults in V2 platform JSON while retaining operator
lists, custom fields and raw history. It advances the configuration version once
when needed; exclusions are applied on reads without rebuilding stored rollups.
See [V2 model visibility](../../docs/CHANNEL_MONITOR_V2.md).

Migration `322_provider_files.sql` stores gateway file IDs, caller ACL scope,
credential epochs, metadata, isolated upload reservations and deletion-recovery
state. Original file bytes and plaintext credentials are not stored. The SQL
repository owns this operational table; Ent does not generate it. Existing
external native references acquire no mapping automatically. See
[Provider Files](../../docs/providers/FILES.md).

Migration `323_zhipu_offpeak_tickets.sql` stores off-peak ticket generations,
fenced control leases, per-request leases and durable settlement intent. The
minimal original-owner cleanup snapshot is encrypted with an external keyring;
the table does not contain model inputs/outputs. The feature defaults off;
applying the schema alone does not enable restart recovery. Tables retain
pending cleanup evidence after account deletion rather than cascading it away.
See [Zhipu recovery](../../docs/providers/ZHIPU.md).

Migration `324_composite_billing_rate_policy.sql` adds per-platform/model selling
factors and monotonically increasing group pricing revisions. Empty policies
preserve existing charges. Usage and payment orders store public rule evidence;
historical records keep version zero and NULL evidence rather than fabricating
past prices. Batch-image jobs retain their submitted rate evidence for deferred
settlement. See [Composite groups](../../docs/COMPOSITE_GROUPS.md).

Migration `329_openai_image_edits_account_format.sql` moves the known Sourcesdata
JSON-edit compatibility into `accounts.extra.image_edits_multipart` for active
OpenAI API Key accounts. Explicit boolean choices, other extra keys, credentials,
groups and billing data are preserved. This is a data-only migration; there are
no new columns or Ent schema changes. The frozen host snapshot lives in
`upstream-request-adaptations.json` under `image_edits_multipart.migration_329_hosts`
and is rendered by its existing generator. Keep that migration input immutable
after publication; later migrations use a new number. Future address changes
retain the account capability. Older binaries ignore this setting and can lose
compatibility after an address change, so replacing the binary alone is not a
protocol rollback. See [image edits](../../docs/protocols/OPENAI_IMAGES.md).

Migration `333_mcp_oauth.sql` imports official migration 249 as GoToCC migration 333 after the existing immutable history.
It stores OAuth grants, one-use authorization-code digests and rotating credential
digests for the opt-in management MCP. Existing users receive no grant during
upgrade; schema installation alone does not enable MCP. See [management MCP](../../docs/mcp.md).

Migration `362_shop_orders.sql` stores native card-shop orders, their payment/delivery progress, and manually redeemable card codes. Each card is credited through the existing redeem transaction. Only the buyer can retrieve the cards. See [payment behavior](../../docs/PAYMENT_CN.md#小铺自动充值).

Migration `363_shop_order_bonus_and_card_claims.sql` records the bonus terms at checkout and the bonus actually credited. `shop_order_redeem_cards` links each redeem record ID to a single order and position. The order status, bonus ledger entry and balance change commit together when fulfillment completes.

## Mandatory Rules

- Existing migration files are immutable: never modify, delete, or rename them.
- Create a new forward-only migration for every database change.
- Revert behavior with a new compensating migration; there are no Down blocks.
- Use the next unique, increasing numeric prefix.
- Keep each migration focused and idempotent where practical.

The repository contains historical duplicate numeric prefixes. They remain
unchanged because filenames and checksums are already deployed. Do not add new
duplicates.

Migration `300_drop_platform_check_constraints.sql` transfers the quota-platform
and composite-route-platform whitelist to the shared application catalog. It
runs after Plus migration 277, which registered StepFun in those CHECKs, so new
installations and upgraded databases reach the same state. Application API,
service, repository and Ent validation still reject unregistered platforms.
Channel-monitor provider CHECKs continue to enforce implemented probe capability.

Migration `302_redeem_order_snapshots.sql` adds opt-in redeem-code order snapshots
and payment-order source, currency, plan-name and unique redeem-code linkage.
Existing codes default to no order; existing orders keep the `payment` source
and their established provider-snapshot currency resolution. Historical orders
remain valid after a code or plan is deleted. See [payments](../../docs/PAYMENT.md).

Migration `303_channel_monitor_v3_probe_sources.sql` extends V3 fact, state and
incident keys with source and scope. Existing rows become `request` observations
with their original group ID as scope, preserving history and incident IDs.
Probe scopes use monitor IDs and nullable group IDs; extra probes default off.
See [channel monitoring](../../docs/CHANNEL_MONITOR.md).

Migration `304_usage_service_tier_snapshots.sql` adds independent nullable
outbound-request and upstream-response service-tier diagnostics. Historical
rows stay unrecorded; billing tiers and prices are unchanged. These fields are
administrator-only. See [Responses diagnostics](../../docs/protocols/OPENAI_RESPONSES.md#administrator-usage-service-tier-diagnostics).

Migration `305_first_byte_timing.sql` adds independent nullable body-first-data
timing to usage and V1 histories and independent successful-probe rollup sums
and counts. Existing rows stay NULL/zero-sample; no token clock is backfilled.
See [usage timing](../../docs/USAGE_TIMING.md).

Migration `306_group_i18n.sql` adds a non-null JSONB translation map to groups,
defaulting to `{}` for existing and new groups. Original names/descriptions,
Plus five-hour limits, reset sources and custom prices remain intact. The
official source names this new migration `242_group_i18n.sql`; Plus already
uses prefix 242, so GoToCC imports Plus 286 as 306 after its existing Canvas-card migration 301. Existing
filenames and checksums remain immutable.

Migrations `307_gemini_cached_contents.sql`,
`308_gemini_cached_contents_channel_usage.sql`, and
`309_gemini_cached_contents_mutation_lease.sql` add Gemini explicit-cache
tables, channel-usage snapshots, and mutation leases. Official numbered these
243–245 and Plus imports them as 287–289; GoToCC already uses 287–289, so they
land at 307–309 after `306_group_i18n.sql`. Historical SQL is unchanged.

Migration `310_usage_service_host.sql` adds a nullable usage-log column with the
public entry host that received the request (for example `gotocc.xyz` or
`api.gotocc.xyz`). Historical rows stay NULL; billing is unchanged.

Migration `311_shared_redeem_codes.sql` lets an administrator give a redeem code
a redemption limit like promo codes. Existing codes keep `max_uses = 1` and the
original single-use `used_by` record; shared codes (`max_uses` 0 for unlimited or
greater than 1) record each user once in `redeem_code_usages`.

Migration `312_enable_gemini_image_generation_groups.sql` enables image
permissions for existing Gemini and Antigravity groups. Composite and other
platforms retain their saved value. Official migration 246 uses a prefix
already occupied by Plus, so main imported it as 295 before this synchronization.


## GoToCC 2026-10-26 import numbering

Existing migrations through 312 stay byte-for-byte unchanged. Newly imported Plus migrations use the next unique prefixes; the source SQL bodies remain unchanged.

| Plus filename | GoToCC filename |
| --- | --- |
| `287_channel_monitor_stream_probe.sql` | `313_channel_monitor_stream_probe.sql` |
| `288_openai_session_routes.sql` | `314_openai_session_routes.sql` |
| `290_codex_native_identity_and_manual_versions.sql` | `315_codex_native_identity_and_manual_versions.sql` |
| `291_pin_grok_native_agent.sql` | `316_pin_grok_native_agent.sql` |
| `292_deepseek_harness_anonymous_user.sql` | `317_deepseek_harness_anonymous_user.sql` |
| `293_zcode_project_tokens_memory_only.sql` | `318_zcode_project_tokens_memory_only.sql` |
| `294_outbound_identity_ids.sql` | `319_outbound_identity_ids.sql` |
| `295_channel_monitor_v2_model_visibility.sql` | `320_channel_monitor_v2_model_visibility.sql` |
| `296_codex_observation_owner_generation.sql` | `321_codex_observation_owner_generation.sql` |
| `297_provider_files.sql` | `322_provider_files.sql` |
| `298_zhipu_offpeak_tickets.sql` | `323_zhipu_offpeak_tickets.sql` |

## File Naming

Regular migration:

```text
NNN_description_in_snake_case.sql
```

Non-transactional concurrent-index migration:

```text
NNN_description_in_snake_case_notx.sql
```

The full filename is the migration identity. Files execute in lexicographic
filename order.

## Execution Model

Regular `*.sql` files execute as a single transaction. Do not add executable
Down SQL or transaction-control sections; the runner executes the complete file
as-is.

Example:

```sql
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS example_column VARCHAR(100);
```

`*_notx.sql` exists only for concurrent index operations. It may contain:

- `CREATE INDEX CONCURRENTLY IF NOT EXISTS ...`
- `DROP INDEX CONCURRENTLY IF EXISTS ...`

It must not contain other DDL/DML or explicit `BEGIN`, `COMMIT`, or `ROLLBACK`.

## Creating a Migration

1. Find the largest existing numeric prefix.
2. Create one file using the next unused number.
3. Write a forward-only change.
4. Add tests for schema, data, compatibility, or migration behavior.
5. Run:

   ```bash
   cd backend
   go test ./migrations ./internal/repository/...
   go test ./...
   ```

6. Verify startup against both a new database and a representative upgraded
   database when the change is operationally significant.

## Checksum Failures

A checksum mismatch means a previously applied migration differs from the
tracked file. The correct recovery is:

1. Restore the exact released migration content.
2. Create a new migration for the intended change.
3. Re-run the migration and repository tests.

Do not update the database checksum manually. The compatibility allowlist in
`internal/repository/migrations_runner.go` is only for explicitly audited
historical incidents and must not be used for routine development.

## Operational Notes

- PostgreSQL advisory locking serializes migrations across application
  instances.
- Applied files with matching checksums are skipped.
- New migrations run before the application begins normal service.
- A failed regular migration rolls back its transaction.
- A failed non-transactional migration requires operator review before retry.

## Domestic identity environment

Migration 276 deletes the superseded Kimi/ZCode OS, kernel and architecture
overrides from global and account identities. They now use the pinned Ubuntu
24.04 environment. Device name/UUID, locale, timezone and unrelated configuration
are preserved. See [outbound identity](../../docs/OUTBOUND_IDENTITY.md).

## Native client family selection

Migration 278 removes retired default mappings and whole foreign identity
candidates from native provider/cloud accounts. Compatible supplier mappings,
correct-family candidates, global profiles/runtime declarations, credentials,
model restrictions and billing settings remain intact. The cleanup is tested
against isolated PostgreSQL, including repeated execution and empty settings.
See [outbound identity](../../docs/OUTBOUND_IDENTITY.md#selection-and-persistence).

## Upgrade Prerequisites

Back up PostgreSQL before upgrading. Replacing the application binary alone
cannot reverse renamed columns or data cleanup; recovery requires the matching
pre-upgrade backup or a reviewed forward compensation. Applied migration files
and checksums remain immutable.

- **Model policies (259–262):** `models_list_config` becomes `model_allowlist`
  in storage and management JSON. Update management clients to the new field.
  Migration 262 trims entries, removes case-insensitive duplicates in order,
  and disables legacy enabled empty/blank lists. It never replaces them with
  `*`. Malformed JSON, non-string entries and non-trailing wildcard patterns
  stop this historical migration; repair the indicated group before retrying.
  Diagnostics contain group IDs, without model names or credentials. Current
  runtime policies support `*` at any position; that does not change migration
  262's one-time validation. See [model admission](../../docs/protocols/OPENAI_RESPONSES.md).
- **Access logs (263):** an installation with pre-existing user rows preserves
  explicit `persist_access_logs` and receives `true` only when that field is
  missing. Fresh databases keep the application default `false`. Unrelated
  runtime-log fields are preserved; malformed configuration needs repair.
  This switch does not disable required security-audit exception logs.
- **Platforms and quotas (261, 266, 267, 273, 277):** platform constraints retain the
  full Plus platform set, including MiniMax, OpenCode and TypeSafe. Migration
  267 removes quota rows whose daily, weekly and monthly limits are all NULL;
  those rows are unlimited. Migration 273 expands both quota and composite
  target constraints without removing existing platforms. Migration 277 adds
  StepFun to those constraints and the legacy probe-provider constraints.
- **Usage and payments (269, 270, 274):** rollout budget units remain a reserved
  usage dimension; affiliate `operation_id` supports idempotent ledger writes.
  Historical payment orders receive `bonus_amount=0`. See [payment behavior](../../docs/PAYMENT.md).
- **Authentication caches:** password-reset links stored in the previous
  plaintext form are rejected; users request new links. Verification codes
  carry forward legacy attempt counters: four attempts permit at most one
  more comparison; five or more permit none. See [authentication](../../docs/AUTHENTICATION.md).

For explicit upstream URL allowlists, add `api.minimax.io` for the international
MiniMax site (`api.minimaxi.com` for China); new defaults do not merge into
existing explicit lists. The system-log cleanup fallback
`ops.cleanup.system_log_retention_days` is 30 and must be positive when cleanup
is enabled; runtime ops settings can override it. See the maintained
[deployment configuration](../../deploy/config.example.yaml).

Runner implementation:
`backend/internal/repository/migrations_runner.go`.

## Local security audit error attribution

Migration 279 corrects reliably identifiable historical local 403 refusals to
request/client attribution with their exact policy or prompt-guard code.
Malformed, ambiguous and provider records remain unchanged. It preserves
bodies, timestamps, business-limit flags and unknown timing and is safe to repeat.
The runtime uses trusted decisions for new records. See
[error diagnostics](../../docs/ERROR_REQUEST_DIAGNOSTICS.md).

## Retired Grok cache control

Migration 280 removes `grok_client_tool_cache_enabled` only from Grok account
extra objects. Credentials, unrelated extras, foreign-platform rows and
non-object historical values are preserved. The retired switch no longer grants
hosted search tools or changes cache routing. See [Grok](../../docs/providers/GROK.md#cache-and-tool-declarations).

## Codex native API-key identity and manual versions

Migration `315_codex_native_identity_and_manual_versions.sql` removes the retired
Codex synchronization settings and the `openai:apikey` default-family mapping.
Foreign account identity candidates are discarded atomically; credential-owner
UA, explicit version pins, valid Codex selections, upstream supplier mappings
and every unrelated provider setting remain intact. Runtime ignores stale
synchronization values and rejects foreign API-key families before cleanup.

Migrations 291–293 align the [official agent baselines](../../docs/OFFICIAL_AGENT_BASELINES.md):
Grok API-key native identity, DeepSeek anonymous Harness owner UUIDs, and removal
of linked ZCode copied project secrets in favor of memory-only PAT issuance.
Manual API keys and valid native identity pins are preserved.

Migration `319_outbound_identity_ids.sql` persists official-agent request-state
identifiers by namespace and irreversible owner-scope digest. Both independently
deployed 295 migrations retain their original identities as described above;
neither existing SQL file is renamed to resolve the historical prefix collision.

### Codex observation ownership (296)

Weekly reset observations retain a principal/proxy baseline generation and the
exact credential generation for pending corroboration. Queued follow-reset
events retain their verified principal/proxy generation (or the exact grant
when the principal is unknown) and are skipped
when that upstream principal or proxy no longer owns the source account. Legacy empty generations
cannot authorize a reset. Ordinary token rotation preserves a known principal's
baseline, while pending samples cannot corroborate across rotating grants.

### Provider capability records (297–298)

`322_provider_files.sql` adds operational metadata, authorization scope,
idempotency and cleanup leases for the supported DeepSeek/MiniMax Files
profiles. It does not store original bytes or plaintext provider credentials.
See [Files](../../docs/providers/FILES.md) for the supported lifecycle and
explicitly unsupported combinations.

`323_zhipu_offpeak_tickets.sql` stores admission generations, fenced operation
leases, per-request leases and durable settlement intent/ACK. Minimal owner
snapshots are AEAD-encrypted with a dedicated external keyring when persistence
is enabled. Account deletion cannot cascade away outstanding settlement intent.
The rows contain no prompt or model response. See
[ZCode recovery](../../docs/providers/ZHIPU.md#durable-off-peak-recovery) for
configuration, key rotation, retention and the default process-local mode.

### Optional Composite conversion (306)

`332_api_key_composite_conversion.sql` adds `api_keys.conversion_enabled`,
defaulting to false for both existing and new keys. Previously saved client and
endpoint preferences remain native access until the owner explicitly enables
conversion. See [Composite groups](../../docs/COMPOSITE_GROUPS.md).

### Ollama Cloud channel monitors (326)

Migration 326 extends the provider checks for channel monitors and templates
to permit `ollama_cloud` while retaining existing platforms including StepFun.
Apply it before saving Ollama Cloud monitors. No account rewrite is required.

### Invoice center (364)

`364_invoice_center.sql` adds `invoice_titles`, `invoice_requests`, and `invoice_request_items` to support user electronic ordinary invoice titles, partial and merged invoicing across `payment_orders` and `shop_orders`, and administrator review and delivery records.

### Session 429 exclusions and account inspection (365–366)

Migration 365 adds the rejected account IDs to each existing OpenAI session route.
Migration 366 preserves earlier plan history and pauses old group-based plans.
Select an account and review the questions before re-enabling a plan. Back up the
entire database and invoice attachments before upgrading.

### Batch image dispatch evidence (368)

`368_batch_image_outbound_metadata.sql` adds a nullable
`batch_image_jobs.outbound_metadata` JSONB column with no default and no
backfill. It accepts SQL NULL or a `native/gateway_send` object, matching the
`usage_logs.outbound_metadata` whitelist. The snapshot is written only when the
final batch creation request is dispatched and is copied into settlement usage
rows; legacy jobs and auxiliary upload/status requests keep NULL.

### 8K image usage constraint (369)

`369_allow_8k_image_usage.sql` (renumbered from upstream `254`) replaces the
`usage_logs_image_billing_size_check` constraint so `image_size` accepts `8K`
alongside `1K`, `2K`, `4K` and `mixed`, while preserving the existing video
exemptions. The constraint is added `NOT VALID`; existing rows are not rewritten
and new writes are validated. Apply it with the 8K pricing release before
recording 8K image usage.

The immutable SQL comment in migration 369 refers to upstream pricing migration
`253`; its Plus counterpart is `360_group_image_price_8k.sql`. It is not a
reference to Plus migration 253.
