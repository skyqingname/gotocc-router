# Upstream Mapping

This file is the authoritative mapping of Plus tags to official baselines and
publication status. Release naming and procedures live in
[RELEASING.md](docs/RELEASING.md).

## Integrated Baseline

GoToCC `0.2.33+custom.003` (2026-12-31) builds on owned main
`c09ccd35c50563c392dc3de52e6df46e658cb34f` and retains `LuckyKuang/sub2api-plus v0.2.33+custom.001`
at `1132185c8e42f7745871f738ff15c591dfb98caf`. Group balance codes share a single
deadline for redemption and spending. Legacy codes retain their existing rules
until an administrator edits the deadline. No migration was added.

GoToCC `0.2.33+custom.002` (2026-12-31) builds on owned main
`7e75fec2f1d34c579001335ff0fdd1928da6f90b` and retains `LuckyKuang/sub2api-plus v0.2.33+custom.001`
at `1132185c8e42f7745871f738ff15c591dfb98caf`. Migration 370 supports group balance
codes shared by multiple recipients, with one grant per code and user.

GoToCC `0.2.33+custom.001` (2026-12-29) builds on owned main `e04fb888dbe443d7068adc61ae1931a948131ad4`
(PRs #91 and #109) and integrates `LuckyKuang/sub2api-plus v0.2.33+custom.001`
at `1132185c8e42f7745871f738ff15c591dfb98caf`. The Vue console, owned release workflow, group and team
accounting, request replay restrictions and account-specific transport policies
remain in effect. The optional React client and upstream release workflows are
excluded. Migration 367 adds annual reports. Plus 329 and 330 are incorporated
as 368 and 369 for batch image dispatch metadata and 8K usage respectively.

GoToCC `0.2.32+custom.003` (2026-12-26, branch `codex/release-0.2.32-custom.003-invoice-review`)
builds on owned main `4bc06d2037c23748dfccfd6d48b837e3bbd252ca` (PRs #105 and #106)
and integrates `LuckyKuang/sub2api-plus v0.2.32+custom.003` at
`6433da57813ed392954878cc17a9ecf5b1779983`. Group balance admission and fixed charges, the Codex
0.180.0 baseline and per-turn WebSocket metadata are integrated. GoToCC retains
its Vue console and release tooling. The alternative React console, flavor switch,
frontend migration inventory and upstream validation workflows are excluded.
Migrations 364–366 add invoices, session rate-limit exclusions and single-account
inspection. Legacy inspection plans are paused until an account is selected.

GoToCC `0.2.32+custom.002` (2026-12-25, branch `codex/release-0.2.32-custom.002-welfare`)
builds on owned main `9b1633d6e280786d90648ae322fa30a81404f9de` (`v0.2.32+custom.001`)
and retains `LuckyKuang/sub2api-plus v0.2.32+custom.001` at
`4c61310307a534e63b3b5c3bfe96aca6665ee117`. Migrations 361 through 363 store
welfare claims, shop orders, bonus snapshots and card assignments. The console
adds team usage reports, guided API key setup and a unified recharge page.

GoToCC `0.2.32+custom.001` (2026-12-24, branch `codex/release-0.2.32-custom.001-plaza`)
builds on owned main `b6375057a9fc3825c784d77ded50b551af91f804` (`v0.2.30+custom.005`)
and integrates `LuckyKuang/sub2api-plus v0.2.32+custom.001` at
`4c61310307a534e63b3b5c3bfe96aca6665ee117`. Upstream migration 328 is applied
as 360 for explicit 8K image pricing. This release refreshes the model plaza
and the offline Dubias reference bank, connects Gemini Interactions to smart
routing, and protects image accounting and asynchronous task completion.

GoToCC `0.2.30+custom.005` (2026-12-21, branch `codex/release-0.2.30-custom.005-window`)
builds on owned main `f6818a7bad2c2097e133bcfe06c8e0c65140bb07` (`v0.2.30+custom.004`)
and retains `LuckyKuang/sub2api-plus v0.2.30+custom.002` at
`943bd3e2e5ffc3f86e2369164b5c1a739df498f0`. Migration 359 adds opt-in
per-key throttling when a spending window is exhausted. Lifetime quotas remain
hard limits. The console fixes currency fields and adds Codex installer links.

GoToCC `0.2.30+custom.004` (2026-12-21, branch `codex/release-0.2.30-custom.004`)
builds on owned main `022d8c5baafd88eaca172ef5ef40e72c552c41fd` (`v0.2.30+custom.003`)
and keeps `LuckyKuang/sub2api-plus v0.2.30+custom.002` at
`943bd3e2e5ffc3f86e2369164b5c1a739df498f0`. It rotates the Dubias model
fingerprint Worker asset hash so browsers and CDN edge caches never reuse
pre-`wasm-unsafe-eval` immutable Worker CSP headers. No database migration is
included.

GoToCC `0.2.30+custom.003` (2026-12-20, branch `codex/stage1-0.2.30-custom.003`)
builds on owned main `86069a9520196a6ddbf1809173df80c0d3064004` (`v0.2.29+custom.004`)
and integrates `LuckyKuang/sub2api-plus v0.2.30+custom.002` at
`943bd3e2e5ffc3f86e2369164b5c1a739df498f0` with merge commit
`d813eee96b9a558eaddc4a5c84d5b4c779248032`. It adds the release version-floor
guard, Dubias WASM CSP allowance (`'wasm-unsafe-eval'`), zero-config audio
normalization across Chat Completions and Responses, and the MuxSense media
video understanding gateway routes (`/v1/media/videos*`), inline-video bridge,
account capability flag, and Codex MCP configuration toggle. No new database
migration is introduced over `0.2.29+custom.004`.

GoToCC `0.2.29+custom.003` (2026-12-19, branch `codex/release-0.2.29-custom.003`)
builds on owned main `f8504b73be498f8566bc3897d7ffc8f2db6516cf` and integrates
`LuckyKuang/sub2api-plus v0.2.30+custom.001` at `e48bb7965738708200a38650a148d7fb5f27e956`
with merge commit `35af69f199e36f37918be0c764f248f0052e6be3`. The signed-in task owner can fetch a completed video directly from the
configured storage origin using a short-lived file URL. API downloads retain the gateway stream.
This candidate also excludes incompatible account capabilities for file input, returns a clear MP3
message before upstream selection, and refreshes the models.dev catalog and Dubias fingerprint bank.
No database migration is included.

GoToCC `0.2.29+custom.002` (2026-12-16, branch `codex/release-0.2.29-custom.002`)
builds on owned main `e210562bc64d843a95a5e8f12f6e832c4d015438` and keeps
`LuckyKuang/sub2api-plus v0.2.29+custom.001` at `05d85bbf6280aa9a7a3eb1f7e84f345e5cc098ab`.
Completed video downloads can resume after an upstream interruption. Incomplete
transfers fail explicitly. This release adds no database migration.

GoToCC `0.2.29+custom.001` (2026-12-16, branch `codex/release-0.2.29-custom.001`)
includes owned main `b77701c517b1c77d463a18a6491064179b868332` and recharge PR #95.
Its second parent is `LuckyKuang/sub2api-plus v0.2.29+custom.001`
(`05d85bbf6280aa9a7a3eb1f7e84f345e5cc098ab`). The two repositories have separate tags.
Upstream migrations 321–326 map to owned 352–357. Migration 354 retains
the per-order, per-recipient uniqueness from 268 for three-level rebates.
Back up the database before upgrading and restore that backup on rollback.
The models.dev snapshot and the Ikaleio/dubias fingerprint bank
(`720dadf3589b2db2ca4f3646f688915349631bfb`, 83 identities) are refreshed.

GoToCC `0.2.27+custom.006` (2026-12-13, branch `codex/lite-wallet-20261213`)
keeps the `LuckyKuang/sub2api-plus v0.2.27+custom.001` baseline and builds on
owned main `424c5a334` from `v0.2.27+custom.005`. It aligns Chat to Responses
Lite fields, handles unavailable files for completed videos, and lets the
wallet balance scroll with the embedded shop. No migration is required.

GoToCC `0.2.27+custom.005` (2026-12-12, branch `claude/plaza-refresh`) keeps
the same upstream baseline and adds owned changes on top of
`v0.2.27+custom.004` (owned main `634c4e6c5`): refreshed model plaza price
cards and the 286-model official catalog, the model fingerprint library on
Ikaleio/dubias `dbd87fd` with 84 identities, the CC Switch download guide on the
getting-started page, the keys page, key details, the import dialog and the
create-success page, the recovery generation in the scheduler snapshot, and the
gateway fixes from the GPT-6.3 Astra review. It has no migration.

GoToCC `0.2.27+custom.004` (2026-12-09, branch `claude/gateway-hotpath`) keeps
the same upstream baseline and adds owned gateway changes on top of
`v0.2.27+custom.003` (owned main `09c684284`): gzip request bodies for API-key
accounts except the official OpenAI hosts, HTTP/1.1 uploads for OpenAI relay
accounts, the session owner as a preference instead of a takeover lease, the
cooldown yield for the last account, gateway-side image `response_format`,
account model mapping on the Images endpoints and the off-path record-only
Responses audit. It has no migration.

The 2026-12-05 work on branch `claude/upstream-0.2.27` was published as
`v0.2.27+custom.003` and carries application version `0.2.27+custom.003`. Besides the upstream release it
turns the user sidebar's wallet entry into an expandable group of the wallet
tabs and shows service-status groups without requests as normal. It merges the complete
`LuckyKuang/sub2api-plus@v0.2.27+custom.001` release, commit
`2c4db73c777121a8cb8dec5b68891f7633f90a34` (official baseline `Wei-Shaw/sub2api@v0.2.27` /
`4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`), on top of owned main `a0c3e0de3`
with pull requests #87 (Gemini compatible-stream keepalive and failover), #88
(admin usage filter layout) and #89 (Codex session-identity conflict retry).
Plus migration 320 is imported as **351** (`351_gateway_ingress_domains.sql`).
The backend takes the release in full: per-domain gateway ingress timeouts
(empty by default), the per-account OpenAI image-generation switch, opt-in Chat
session IDs, Codex WS string-input normalization, bounded WS HTTP bridge replay
history, the default-off pre-output connection-reset replay, capped
`Retry-After` on explicit 429, safety-review detail redaction, StepFun step-5,
Grok imagine 2.0 and Gemini Argon/Carbon/Cyber fallback prices. GoToCC keeps no
Codex request compression, its OpenAI upstream WebSocket fallback, team group
rates and the `service_host` column next to the new `inbound_domain`. The user
console stays on GoToCC's design apart from the stale error-list fix in usage
records and the Codex config template corrections; the administrator dashboard
distribution redesign is not applied.

GoToCC `skyqingname/gotocc-router@v0.2.27+custom.002` starts from owned main
`64847ad83` (`v0.2.25+custom.001` plus the unreleased `0.2.25+custom.007` work)
and the `0.2.25+custom.008` candidate `323200729a80da75de080c50a2aa305bb5fdd3d6`.
Publication was authorized on 2026-11-30; the owned GitHub Release is the
authority for completed publication. The same work was first published as
`v0.2.27` (commit `4f7de073c`); the installed updater only accepts owned
release tags of the form `vX.Y.Z+custom.NNN`, so it was republished as
`v0.2.27+custom.001`. `v0.2.27+custom.002` adds independent team group rates
(migration 350) and Gemini 4 Argon's 2026-12-01 rates. It incorporates the complete
`LuckyKuang/sub2api-plus@v0.2.26+custom.002` release, peeled commit
`98903da82afdb748bc108cb34475a67e7082e92b` (official baseline `Wei-Shaw/sub2api@v0.2.26` /
`9494105c7e350937a61bd78b3f913a5a10867f58`, including `v0.2.26+custom.001` /
`8a5e517cbba920ff1db5ef8debfb06bed763c00b`).
Plus migrations 318 and 319 are imported as **347** (`347_quality_inspection.sql`)
and **348** (`348_async_image_task_thumbnails.sql`); existing SQL files through 346
stay byte-for-byte unchanged. The backend takes the release in full: the Codex
0.172.0 identity and runtime pin, OpenAI session-route cancellation handling and
named additional context, Responses tool-argument and streaming tool-call
fixes, Anthropic URL images, cross-platform and group-scoped plugin role
prompts without a per-instruction size limit, admin model quality inspection,
stored console image thumbnails, StepFun usage, opt-in promo codes, configurable
V1 channel-monitor probe timeouts and the catalog layout settings. GoToCC keeps
its OpenAI upstream WebSocket fallback, session overflow/takeover routing,
account fingerprint probes on the new prompt-aware account tests, editable
Antigravity mixed scheduling and its administrator settings response builder.
The user console, public pages, global styles and shared console components stay
on GoToCC's design; the upstream density, sidebar and card-hierarchy redesign is
not applied there, while upstream administrator pages are imported (the
administrator dashboard and usage records keep GoToCC's layout). The task center
reads the new console thumbnails, the key test supports image-only models, and
the Model Plaza remains GoToCC's own card view, so `model_plaza_layout` has no
console control. macOS deployment documentation follows the upstream move from
Apple Container to Colima.

The `0.2.25+custom.008` candidate, released in `0.2.27+custom.001` and `.002`, sits on top of owned main
`64847ad83` (which carries `0.2.25+custom.007`). It applies the 2026-11-29
review: one user-console page definition and a single reseller-customer
boundary shared by the sidebar, search, user menu and dashboard shortcuts,
with matching backend refusals for affiliate endpoints; built-in payment flow
fixes; service status and dashboard counting each request once on the same
definitions; check-in row locking and positive credits; request-ID search
across stored forms; and the OpenAI upstream WebSocket "no serving account"
fallback for HTTP requests after submission, with rate limits, unsupported
transports and capacity shedding kept on their own paths. A second round
lists check-in on its own, splits the promotion group into the reseller center
and a standalone agent rebates page, makes the redeem-code shop (no longer tied
to online payment, exposed in public settings) the first wallet tab, and adds
an admin check-in center whose rules live in the settings table, seeded once
from `daily-checkin.json`. A third round makes the console background drift
across the screen like clouds (the `aurora` section of `console-guide.json`),
aligns the guest home and auth pages with the console look, joins home, auth and console route changes with view transitions (`home-login-motion.json`),
reworks the home hero, feature art and stat cards, adds `supported_models` to the public homepage stats, and
adds a user-console pixel mascot easter egg with a site-wide daily limit and
one find per person a day, configured in the admin check-in center and seeded
once from `easter-egg.json`. A fourth round refreshes the models.dev catalog,
shows plaza descriptions in Chinese (`model-plaza-descriptions.json`), bills
Gemini 4 Carbon at Google's rates from 2026-12-01 and adds a team group-rates
entry that edits the team owner's group configuration. A fifth round keeps
the ribbon inside the page, shows the stat cards as rolling digits
(`stat_roll`) and removes per-element main-thread animations (dashboard
heatmap cells, bar widths, reveal blur, skeleton shimmer, off-screen plaza
cards). Root parameters
`dashboard-focus.json`, `easter-egg.json`, `home-login-motion.json` and
`model-plaza-descriptions.json` are new. Upstream-owned frontend files removed are listed in
`upstream-removed-paths.json`. Migration 349 adds the `easter_egg_finds` table.

GoToCC `0.2.25+custom.007` is a local candidate on top of owned main
`598962887` (which carries `0.2.25+custom.004`) and includes the
`0.2.25+custom.005` and `0.2.25+custom.006` candidates. It regroups the user
console navigation, adds a daily check-in center and a passive per-group
service status built from real user requests, merges the billing pages into
one wallet entry, folds the affiliate center into the reseller center,
refocuses the personal dashboard, and removes the console creative studio and
web image pages. Upstream-owned frontend files removed for that are listed in
`upstream-removed-paths.json`. Migration 346 adds the `daily_checkins` table;
image and video APIs are unchanged.

GoToCC `0.2.25+custom.006` is a local candidate on top of owned main
`598962887` (which carries `0.2.25+custom.004`). It gives the console shell solid
framed panels over a continuously flowing background, a unified hover tooltip
and pointer-following hover responses, in the frontend only. No backend or
database schema changes. `0.2.25+custom.005` is reserved for a separate candidate.

GoToCC `0.2.25+custom.005` is a local candidate based on owned main
`598962887` and retains the Plus `v0.2.25+custom.001` baseline below.
Direct platform users gain default reseller access with on-demand profile
creation. Existing reseller and customer records keep their stored ownership
and billing relationships.

GoToCC `0.2.25+custom.004` is a local candidate on top of the `0.2.25+custom.003`
candidate (owned main `bd8fc6b19`, which also carries `0.2.25+custom.002`). It adds console onboarding, request-ID lookup with
plain-language failure causes, and an in-console low-balance reminder; the
backend only gains a `request_id` filter on the user usage and error lists.
No database schema changes.

GoToCC `0.2.25+custom.003` is a local candidate based on owned main
`3618610ad424df4d995cc0e18e449aacc7747b6b` and retains the Plus
`v0.2.25+custom.001` baseline below. It reworks the user console shell and
the API key page in the frontend only, without backend or database schema
changes; it does not include the separate `0.2.25+custom.002` candidate.

GoToCC `skyqingname/gotocc-router@v0.2.25+custom.001` starts from owned main
`880dcfeeae459753e33272e0d6af7b925eb6160a` (`skyqingname/gotocc-router@v0.2.22+custom.001`,
fixed package commit `f6cceec5cd81f1353d8a38ed782a65f4b755a11b`) and incorporates the complete
`LuckyKuang/sub2api-plus@v0.2.25+custom.001` release, peeled commit
`95efe37e1e4eba9393b040a3886636a3afbb018d` (official baseline `Wei-Shaw/sub2api@v0.2.25` /
`348997267d756eab5729bb6b78a275a15d18796a`, including `v0.2.24+custom.002`,
`v0.2.24+custom.001` / `01321e120fe3a46fd5055c4494f1bd920a11be93`, and
`v0.2.23+custom.001` / `af401db0512a2473b703d5f5c56208352abf5a4d`).
Publication was authorized on 2026-11-26; the owned GitHub Release is the authority for
completed publication.
Plus migrations 316 and 317 are imported as **344** (`344_channel_pricing_ultrafast_multiplier.sql`)
and **345** (`345_plugin_bindings_transport_exclusive.sql`);
existing SQL files through 343 stay byte-for-byte unchanged. GoToCC retains its
session overflow/takeover routing, team/reseller funding snapshots, Claude
advisor usage/billing, response token-detail presence, configurable async image
edit limits, peak DeepSeek and explicit model price cards, and owned release
channel.

GoToCC `skyqingname/gotocc-router@v0.2.22+custom.001` integrates the complete fixed Plus release
`LuckyKuang/sub2api-plus@v0.2.22+custom.001`, peeled commit
`1476c0f43dc35ce023e265e9e947bde1ee107a35`. Its official baseline is
`Wei-Shaw/sub2api@v0.2.22`, commit `b0fa9f3e6eeab1968a53e1289b69daa4bb40ca2b`.
The owned base is `skyqingname/gotocc-router@v0.2.21+custom.003`
(`80bd982ec66f2a80d6928b775d0fc7680e625da7` on owned main). Publication was
authorized on 2026-11-19; the owned GitHub Release is the authority for
completed publication.
Plus migrations 314/315 are imported as 342/343. The auth snapshot moves to 36.
The header-wait heartbeat ends when upstream headers arrive. The upstream
pre-output heartbeat path then forwards keepalives without accepting a session
takeover. GoToCC keeps its live request collection and full-page usage views,
funding snapshots, peak DeepSeek base prices, and owned release channel.

The Plus `v0.2.21+custom.002` import adds the user-level image task center
(`/image-tasks`, history filters, archive/read states, per-image proxy reads and
the admin Image Tasks settings panel with backup-S3 reuse), plan-aware
subscription adjustments, group model lists limited to models their accounts
serve, and `/v1/models` cache invalidation on account changes. Plus migrations
311/312/313 become GoToCC 338/339/340; deployed SQL is unchanged. GoToCC keeps
`/async-image` as its creative studio, explicit local image writes with existing
S3 reads behind the new settings panel, permanent image objects and their
ownership-checked URL renewal.

The v0.2.21 import adds disjoint OpenAI 30-minute/12-hour cache-write meters and
optional 12-hour prices, atomic console refresh-token consumption, prompt-audit
worker wakeups, account-slot cleanup on hydration failure, memory-aware ingress
budget defaults, EasyPay refund success-code configuration and console fixes.
Official migrations 249/250 are Plus 309/310 and become GoToCC 336/337;
Plus aggregate-key migration 308 becomes GoToCC 335. Deployed SQL is unchanged.
Claude Code's compiled version advances to `2.1.321` with its source priority,
client family and SDK/runtime fingerprint preserved. Fable/Mythos 5.2 receive
separate catalog, conversion and billing support; account access remains subject
to provider eligibility. See [Claude](docs/providers/CLAUDE.md).
The independently fixed Claude acceptance floor remains `2.1.258`, preserving
existing explicit pins. OpenAI cache-duration counters survive converted HTTP
streams/buffered responses and native WS turn/session accounting, with one
shared validator and the existing aggregate fallback for unknown durations.

Upstream semantic/visible TTFT settings and its injectable WS classifier are
excluded: Plus removed that setting and retains strict nonempty token deltas,
independent first-output/first-byte clocks and per-response WS timing windows.
The Codex pin remains `0.167.0`, with no automatic version synchronization.
Call-less page snapshots share the wire validator with canonical audit extraction;
raw ingress audit still precedes account selection, pricing and forwarding.
Plus Release-manifest pricing trust, atomic validated cache bundles, frozen
billing, aggregate keys, owner snapshots, strict proxies, error policies, UI
controls and container validation/release workflows remain authoritative.

The integration retains GoToCC team/reseller funding, unified invitation and
commission rules, original-currency pricing, content audit, owned update channel,
retired automatic canvas transfers, and the affiliate/dashboard scroll
and native-dialog menu fixes. Upstream bounded gateway resources, MCP OAuth,
registration-email blacklist, image capability controls and catalog layout
settings are imported. MCP stays opt-in and disabled without its configured URL.

Upstream `307_mcp_oauth.sql` is imported as **333_mcp_oauth.sql**; every existing
GoToCC SQL migration remains unchanged. Authentication snapshot version 35
retains team/routing fields and includes aggregate bindings and Composite/privacy fields.
The compiled release-channel baseline is regenerated independently of an owned
release assignment. Source integration, candidate acceptance, publication and
production installation remain separate states.

## GoToCC CI fixture compatibility (2026-11-02)

Owned `.004` keeps the same production code and frontend as the verified `.003`
package. It adapts existing upstream test fixtures to the GoToCC model-plaza
constructor and reseller payment router, exercises the supported on-demand WS
acquisition after a bridge switch instead of the retired idle-prewarm helper,
and removes an unused test import. Existing assertions and the no-prewarm
contract remain intact. Both unit- and integration-tagged `go vet` checks
compile the fixtures without running test suites. Published `.003` artifacts
and tags are retained unchanged.

## GoToCC password reset and Plus integration (2026-11-02)

This integration includes Plus releases `.002` through `.004`: the optional
pinned Codex CLI runtime and bridges, channel-bound model catalogs, explicit
OpenAI billing-model selection, pricing fallbacks, administrator outbound
metadata, responsive layout corrections and frontend dependency updates.
CLI execution remains opt-in and requires a separately installed and verified
runtime; publication does not enable it on existing accounts.

The existing GoToCC team/reseller funding, original-currency credit pricing,
DeepSeek all-day peak pricing, image-edit account capability, owned release
channel, content audit and retired bridge behavior remain intact. Administrator
usage retains the GoToCC layout and service-endpoint column while exposing the
new outbound details. New upstream migration 304 is imported as **330**;
existing SQL files through 329 stay byte-for-byte unchanged. The new nullable
outbound metadata column does not backfill historical records.

Password-reset settings reject enabled configurations with no effective front-end
URL, and the editor preserves invalid input for correction instead of clearing
it silently. Database settings keep priority over the existing configuration-file
URL. Reset mail, token expiry, single-use semantics and password changes are
verified in the isolated local preview, independently of production mail delivery.

## GoToCC image edit account protocol (2026-10-31)

Owned `0.2.19+custom.002` keeps the same fixed Plus baseline. JSON-to-multipart
image editing is now an explicit OpenAI API Key account capability, shared by
all image models on that account and independent of its API address. The account
editor controls `extra.image_edits_multipart`; omitted values preserve the input
format. Migration 329 transfers known Sourcesdata compatibility to stored account
settings without overwriting an explicit operator choice. Hostnames appear only
in that frozen upgrade migration, not in request dispatch.

The change retains ingress auditing, credential-owner identity, image bytes,
async ownership and billing. It does not add a provider retry or claim to resolve
upstream 524 errors. See [image protocol](docs/protocols/OPENAI_IMAGES.md).

## GoToCC source integration (2026-10-29)

This integration retains the active GoToCC customizations and retired features
from owned `0.2.18+custom.007`, and includes PR #55 (client cancellation before
session-route errors) and PR #56 (native Opus 5.5 legacy thinking adaptation).
Sourcesdata multipart edits, Grok reasoning adaptation, timing/route metadata,
local image storage, owned release channels and the existing brand remain.

The Plus update adds frozen pricing generations and composite rate policies,
user/account/unfinished-task admission, scoped administrator keys, opt-in
image-count billing, Gemini retry/discovery improvements and GPT-6.1 Terra
pricing. The inherited pinned Codex identity is 0.165.0; credential-owner and
global-setting precedence remain unchanged. This is a fixed-release import,
not automatic identity-version synchronization.

Team wallets retain their own balance namespace, actor and payer identities.
Reseller credits and platform cost retain separate reservations and settlement;
selected-account repricing updates both reservations. Reseller retail rates
remain explicit and frozen, and team key quotes use the team's authorized
pricing owner. Automatic routing retains its group/key/funding owner and
per-turn validation. GoToCC credit pricing uses original-currency numeric
values and DeepSeek all-day peak prices. DeepSeek Pro now retains its own
price family as specified by the fixed upstream; historical accepted task
prices and ledger rows are not recalculated.

Only incoming SQL files are numbered **324–328**; existing migrations through
323 and prior duplicate historical prefixes remain immutable. The authenticated group projection also loads both billing-policy fields;
authentication snapshot version 31 invalidates incomplete prior projections.
Ent and Wire outputs are regenerated from the merged inputs. The release-channel generator
compiles the actual Plus baseline `v0.2.19+custom.001`, independently of the
owned repository/tag identity. Publication and production activation remain
separate operations; this source document does not assert deployment.

## Removed Upstream Paths

GoToCC builds through `tools/gotocc_build.py`, checks pull requests with
`.github/workflows/ci.yml`, and publishes from the operations workflow. The
upstream CI, release and validation tooling listed in
`upstream-removed-paths.json` is not part of this tree; the operations
`prepare` step removes those paths again after every upstream merge.

## Plus Baseline Version

These identifiers describe the current planned source revision. Its tag and
image are not published; the mapping status below governs publication.

```text
Git/GitHub: v0.2.27+custom.001
Application: 0.2.27+custom.001
GHCR: ghcr.io/luckykuang/sub2api-plus:v0.2.27-custom.001
```

## Release Mapping

| Custom Release | Official Release | Official Commit | Status |
| --- | --- | --- | --- |
| `v0.1.164+custom.001` | `v0.1.164` | `cd8bb98c44303b2c8f04c0da340447c992f0cb7d` | historical |
| `v0.1.164+custom.003` | `v0.1.164` | `cd8bb98c44303b2c8f04c0da340447c992f0cb7d` | historical |
| `v0.1.164+custom.004` | `v0.1.164` | `cd8bb98c44303b2c8f04c0da340447c992f0cb7d` | historical |
| `v0.1.164+custom.005` | `v0.1.164` | `cd8bb98c44303b2c8f04c0da340447c992f0cb7d` | historical |
| `v0.1.165+custom.001` | `v0.1.165` | `e9a58c1cb8b5ef626a75c93b4d953fde5e67aa29` | published |
| `v0.1.165+custom.002` | `v0.1.165` | `e9a58c1cb8b5ef626a75c93b4d953fde5e67aa29` | published |
| `v0.1.165+custom.003` | `v0.1.165` | `e9a58c1cb8b5ef626a75c93b4d953fde5e67aa29` | published |
| `v0.1.165+custom.004` | `v0.1.165` | `e9a58c1cb8b5ef626a75c93b4d953fde5e67aa29` | published |
| `v0.1.166+custom.001` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.002` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.003` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.004` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.005` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.006` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.007` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | invalid |
| `v0.1.166+custom.008` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.009` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.166+custom.010` | `v0.1.166` | `dc893dd0b8eab41df5be595ae9fcd1aa74a062b8` | published |
| `v0.1.168+custom.001` | `v0.1.168` | `99c8e4bf7564823bafbab369acab6539e734c1bb` | published |
| `v0.1.169+custom.001` | `v0.1.169` | `26d894ef4f50645a4bf1030e378ac892f17d0223` | published |
| `v0.1.169+custom.002` | `v0.1.169` | `26d894ef4f50645a4bf1030e378ac892f17d0223` | published |
| `v0.1.170+custom.001` | `v0.1.170` | `c043c24774228ba891ddf90d783aa6dc7d0855b5` | published |
| `v0.1.170+custom.002` | `v0.1.170` | `c043c24774228ba891ddf90d783aa6dc7d0855b5` | published |
| `v0.1.171+custom.001` | `v0.1.171` | `f0e7a9c7a23a7d02fb159b62fa809621eb0475a6` | published |
| `v0.1.172+custom.001` | `v0.1.172` | `155c494964c3ea6ecc31f52679525c1034bf0f16` | published |
| `v0.1.173+custom.002` | `v0.1.173` | `29009f0b2ea14edf3b11ae2564fb617ff91a03b4` | published |
| `v0.1.173+custom.003` | `v0.1.173` | `29009f0b2ea14edf3b11ae2564fb617ff91a03b4` | published |
| `v0.1.173+custom.004` | `v0.1.173` | `29009f0b2ea14edf3b11ae2564fb617ff91a03b4` | published |
| `v0.1.176+custom.001` | `v0.1.176` | `e803e3851c0a7e222cfadeafad7b8636ab959d11` | published |
| `v0.1.176+custom.002` | `v0.1.176` | `e803e3851c0a7e222cfadeafad7b8636ab959d11` | published |
| `v0.1.177+custom.001` | `v0.1.177` | `073e92d17178a1ccdb0a27017f572f10c9c7ab62` | published |
| `v0.1.177+custom.002` | `v0.1.177` | `073e92d17178a1ccdb0a27017f572f10c9c7ab62` | published |
| `v0.1.177+custom.003` | `v0.1.177` | `073e92d17178a1ccdb0a27017f572f10c9c7ab62` | published |
| `v0.1.178+custom.001` | `v0.1.178` | `e0c48a19ed794a565e3858662520afe0a1f9f0ba` | published |
| `v0.1.178+custom.002` | `v0.1.178` | `e0c48a19ed794a565e3858662520afe0a1f9f0ba` | published |
| `v0.1.178+custom.003` | `v0.1.178` | `e0c48a19ed794a565e3858662520afe0a1f9f0ba` | published |
| `v0.1.178+custom.004` | `v0.1.178` | `e0c48a19ed794a565e3858662520afe0a1f9f0ba` | published |
| `v0.1.178+custom.005` | `v0.1.178` | `e0c48a19ed794a565e3858662520afe0a1f9f0ba` | published |
| `v0.1.183+custom.001` | `v0.1.183` | `e8cb019fabf8b55199436229044cbf9aa7a82564` | published |
| `v0.1.183+custom.002` | `v0.1.183` | `e8cb019fabf8b55199436229044cbf9aa7a82564` | published |
| `v0.1.183+custom.003` | `v0.1.183` | `e8cb019fabf8b55199436229044cbf9aa7a82564` | published |
| `v0.1.183+custom.004` | `v0.1.183` | `e8cb019fabf8b55199436229044cbf9aa7a82564` | published |
| `v0.2.0+custom.001` | `v0.2.0` | `aa236488351eb71e120fc2b6fb32e36b0374c918` | published |
| `v0.2.0+custom.002` | `v0.2.0` | `aa236488351eb71e120fc2b6fb32e36b0374c918` | published |
| `v0.2.0+custom.003` | `v0.2.0` | `aa236488351eb71e120fc2b6fb32e36b0374c918` | published |
| `v0.2.1+custom.001` | `v0.2.1` | `578785ee7fb35030b094b69624efe25670a36f5f` | published |
| `v0.2.1+custom.002` | `v0.2.1` | `578785ee7fb35030b094b69624efe25670a36f5f` | published |
| `v0.2.1+custom.003` | `v0.2.1` | `578785ee7fb35030b094b69624efe25670a36f5f` | published |
| `v0.2.4+custom.001` | `v0.2.4` | `5de5e2bed035d43591a2e10e51f420ef6a84eb98` | published |
| `v0.2.4+custom.002` | `v0.2.4` | `5de5e2bed035d43591a2e10e51f420ef6a84eb98` | published |
| `v0.2.4+custom.003` | `v0.2.4` | `5de5e2bed035d43591a2e10e51f420ef6a84eb98` | published |
| `v0.2.4+custom.004` | `v0.2.4` | `5de5e2bed035d43591a2e10e51f420ef6a84eb98` | published |
| `v0.2.4+custom.005` | `v0.2.4` | `5de5e2bed035d43591a2e10e51f420ef6a84eb98` | published |
| `v0.2.4+custom.006` | `v0.2.4` | `badfad8b7248b8aac0e6b503a06e392aa31cb294` | withdrawn |
| `v0.2.5+custom.001` | `v0.2.5` | `86f93c28ee34cc74b629dafb748bd5ac5ca8c5ea` | published |
| `v0.2.7+custom.001` | `v0.2.7` | `aea725f2ea644d5592d0bbb1d63b607efa7e200a` | published |
| `v0.2.8+custom.001` | `v0.2.8` | `fd80b08c90b55edcad5b00171b53f08721d30da1` | published |
| `v0.2.8+custom.002` | `v0.2.8` | `fd80b08c90b55edcad5b00171b53f08721d30da1` | published |
| `v0.2.9+custom.001` | `v0.2.9` | `4c00df2e0183e2c70b7fa8ba45914205e36aad0c` | published |
| `v0.2.10+custom.001` | `v0.2.10` | `2f3fed2fdb0787141294cec81487a5df30426f7f` | published |
| `v0.2.11+custom.001` | `v0.2.11` | `96f4c115c9749078f90cbf210a01d39baf3f53b6` | published |
| `v0.2.11+custom.002` | `v0.2.11` | `96f4c115c9749078f90cbf210a01d39baf3f53b6` | published |
| `v0.2.13+custom.001` | `v0.2.13` | `3040209f205472038c1ba745a1bedd2edd9053b1` | published |
| `v0.2.14+custom.001` | `v0.2.14` | `0363b8cdba8cec3e2ba4b2dbd49c4481143fa55d` | published |
| `v0.2.14+custom.002` | `v0.2.14` | `0363b8cdba8cec3e2ba4b2dbd49c4481143fa55d` | published |
| `v0.2.14+custom.003` | `v0.2.14` | `0363b8cdba8cec3e2ba4b2dbd49c4481143fa55d` | published |
| `v0.2.14+custom.004` | `v0.2.14` | `0363b8cdba8cec3e2ba4b2dbd49c4481143fa55d` | published |
| `v0.2.15+custom.001` | `v0.2.15` | `f2669c8cf62555cd92389b3f55920e9e6e7c6ff2` | published |
| `v0.2.15+custom.002` | `v0.2.15` | `f2669c8cf62555cd92389b3f55920e9e6e7c6ff2` | published |
| `v0.2.15+custom.003` | `v0.2.15` | `ab80abc6d1f929a6864c8804fd077b509d21fda2` | published |
| `v0.2.17+custom.001` | `v0.2.17` | `060d0160417782cd962a0c7f460f6cd4565d4916` | published |
| `v0.2.18+custom.001` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | upstream published |
| `v0.2.18+custom.002` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | owned GoToCC release; see GitHub Release |
| `LuckyKuang/sub2api-plus@v0.2.18+custom.003` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | upstream published |
| `skyqingname/gotocc-router@v0.2.18+custom.003` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | owned GoToCC release; integrates Plus `.003`; see GitHub Release |
| `skyqingname/gotocc-router@v0.2.18+custom.004` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | owned GoToCC release; retains Plus `.003`; response metadata and admin usage layout |
| `skyqingname/gotocc-router@v0.2.18+custom.005` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | owned GoToCC release; retains Plus `.003`; separate gateway and upstream-reported response timing |
| `skyqingname/gotocc-router@v0.2.18+custom.006` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | owned GoToCC release; retains Plus `.003`; actual gateway route metadata and version-panel positioning |
| `skyqingname/gotocc-router@v0.2.18+custom.007` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | owned release; image edits and Grok compatibility |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.001` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | upstream published |
| `skyqingname/gotocc-router@v0.2.19+custom.001` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | owned integration; publication status is authoritative in the owned GitHub Release |
| `skyqingname/gotocc-router@v0.2.19+custom.002` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | account image-edit protocol; publication status is authoritative in the owned GitHub Release |
| `LuckyKuang/sub2api-plus@v0.2.18+custom.001` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | published |
| `LuckyKuang/sub2api-plus@v0.2.18+custom.002` | `v0.2.18` | `ac1b8f1271be0d674fa6f074403c1410f30a3a81` | withdrawn |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.002` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | published |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.003` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | published |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.004` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | published |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.005` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | published |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.006` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | published |
| `LuckyKuang/sub2api-plus@v0.2.20+custom.001` | `v0.2.20` | `dab829a4e9b7d1cc307189aea8b0319eb29e29d0` | published |
| `LuckyKuang/sub2api-plus@v0.2.21+custom.001` | `v0.2.21` | `10ba8f9b4dc2e6023d4a9879ab77b21841babd10` | upstream published; adopted by GoToCC 0.2.21+custom.001 |
| `LuckyKuang/sub2api-plus@v0.2.21+custom.002` | `v0.2.21` | `10ba8f9b4dc2e6023d4a9879ab77b21841babd10` | upstream published; adopted by GoToCC 0.2.21+custom.002 and 0.2.21+custom.003 |
| `LuckyKuang/sub2api-plus@v0.2.22+custom.001` | `v0.2.22` | `b0fa9f3e6eeab1968a53e1289b69daa4bb40ca2b` | upstream published; adopted by GoToCC 0.2.22+custom.001 |
| `LuckyKuang/sub2api-plus@v0.2.23+custom.001` | `v0.2.23` | `5af9afb588c4b014b3df9db7d4073af1f8ae01b6` | upstream published; included in 2026-11-25 candidate |
| `LuckyKuang/sub2api-plus@v0.2.24+custom.001` | `v0.2.24` | `5c2982a81b46e2142d0143d2f83c1ce9c4da1d24` | upstream published; adopted by 2026-11-25 candidate |
| `LuckyKuang/sub2api-plus@v0.2.26+custom.001` | `v0.2.26` | `9494105c7e350937a61bd78b3f913a5a10867f58` | upstream published; included in 2026-11-30 candidate |
| `LuckyKuang/sub2api-plus@v0.2.26+custom.002` | `v0.2.26` | `9494105c7e350937a61bd78b3f913a5a10867f58` | upstream published; adopted by 2026-11-30 candidate (`98903da82`) |
| `LuckyKuang/sub2api-plus@v0.2.27+custom.001` | `v0.2.27` | `4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5` | upstream published; adopted by 2026-12-05 candidate (`2c4db73c7`) |

`v0.2.15+custom.003` records the integrated official main snapshot in the
Official Commit column. Its tagged official baseline remains
`v0.2.15` / `f2669c8cf62555cd92389b3f55920e9e6e7c6ff2`.

`v0.2.17+custom.001` records official tag `v0.2.17` / peeled
`060d0160417782cd962a0c7f460f6cd4565d4916`. Official tag VERSION is `0.2.16`;
Plus writes `0.2.17+custom.001`.

`v0.2.18+custom.001` records official tag `v0.2.18` / peeled
`ac1b8f1271be0d674fa6f074403c1410f30a3a81`. Official tag VERSION is `0.2.17`;
Plus and the owned GoToCC artifact both use `0.2.18+custom.001`; repositories
and their release assets remain separate.

`LuckyKuang/sub2api-plus@v0.2.18+custom.002` added the seven-provider gateway work, but is withdrawn after
its post-publication audit found that binary archives placed fallback pricing at
the wrong path and the installer omitted resources. Its immutable tag and assets
are preserved. Docker's separate resource-copy path is outside this archive defect.

`LuckyKuang/sub2api-plus@v0.2.18+custom.003` publishes the binary archive and
installer correction on the same official baseline. It was published on
2026-10-26; GoToCC imports its fixed tag above. The upstream
withdrawal does not apply to the separate owned GoToCC `.002` release.

`v0.2.19+custom.001` records official tag `v0.2.19` / peeled
`dece26153621959ccd7635814f4b2d08304e681a`. Official tag VERSION is `0.2.18`;
Plus writes `0.2.19+custom.001`. Official migrations 247/248 already entered
Plus as immutable 302/303 during the preceding snapshot import; this tag adds
no duplicate migrations. Seven-provider agent identities, audit boundaries,
strict proxy ownership, frozen billing and the Plus UI remain authoritative.

`v0.2.19+custom.002` retains the same official baseline and prepares the
Codex CLI bridge, pricing and console updates accumulated since `.001`,
including consistent administrator usage-record table surfaces. Its mapping
was published after immutable artifact verification.

`v0.2.19+custom.003` retains the same official baseline and prepares the desktop
and mobile console layout corrections accumulated since `.002`, including
readable verification dialogs, responsive record cards, themed key instructions
and administrator live-request pagination. It also aligns available-channel
catalog membership with current channel pricing, invalidates catalog caches after
channel edits, preserves explicitly selected OpenAI billing models, refreshes
default fallback pricing models and updates frontend dependency security floors.
Its mapping was published after immutable artifact verification.

`v0.2.19+custom.004` retains the same official baseline and adds available-channel
binding corrections, Codex usage-record source tracking and persisted outbound
metadata accumulated since `.003`. Its mapping was published after immutable
artifact verification.

`v0.2.19+custom.005` retains the same official baseline for the Composite access,
tier-pricing and console update. Its mapping was published after immutable
artifact verification.

`v0.2.19+custom.006` retains the same official baseline for the live Codex
safety buffering notice suppression and normalized OpenAI session error wording.
Its mapping was published after immutable artifact verification.

`v0.2.4+custom.006` is marked withdrawn because official `v0.2.5` was imported before that snapshot overlay was published. Do not reuse or retag `.006`.

`v0.1.166+custom.007` is marked invalid because its tag contains embedded and
documented version `0.1.166+custom.006`. Remote Release and OCI artifact status
still require a maintainer audit. Do not reuse or retag `.007`.

## Repository Roles

- `origin`: [GoToCC](https://github.com/skyqingname/gotocc-router), the owned
  installation, update, rollback and release source.
- [Sub2API Plus](https://github.com/LuckyKuang/sub2api-plus) supplies the fixed
  Plus baseline; [official Sub2API](https://github.com/Wei-Shaw/sub2api) supplies
  its underlying official baseline.

Update this mapping in the same change as an upstream integration. Keep tag,
embedded version and OCI naming synchronized through the release workflow;
published tags and artifacts are immutable.
| `LuckyKuang/sub2api-plus@v0.2.19+custom.002` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | upstream published |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.003` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | upstream published |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.004` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | upstream published |
| `skyqingname/gotocc-router@v0.2.19+custom.003` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | password-reset settings and Plus `.004` integration; see owned GitHub Release |
| `skyqingname/gotocc-router@v0.2.19+custom.004` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | same runtime behavior as owned `.003`; fixture compilation corrected; see owned GitHub Release |

| `LuckyKuang/sub2api-plus@v0.2.19+custom.005` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | upstream published |
| `LuckyKuang/sub2api-plus@v0.2.19+custom.006` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | upstream published; owned local adaptation pending acceptance |

| `skyqingname/gotocc-router@v0.2.19+custom.005` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | integrates Plus `.006`, Antigravity scheduling control and creative studio header correction; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.19+custom.006` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | `.005` plus the video protocol switch template correction; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.19+custom.007` | `v0.2.19` | `dece26153621959ccd7635814f4b2d08304e681a` | `.006` plus Grok image support for xAI Zero Data Retention teams; see owned GitHub Release |

| `LuckyKuang/sub2api-plus@v0.2.20+custom.001` | `v0.2.20` | `dab829a4e9b7d1cc307189aea8b0319eb29e29d0` | fixed upstream integrated into the owned v0.2.20+custom.001 release |

| `skyqingname/gotocc-router@v0.2.20+custom.001` | `v0.2.20` | `dab829a4e9b7d1cc307189aea8b0319eb29e29d0` | fixed Plus `c54cae378` with retained GoToCC contracts and UI scrolling/dialog fixes; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.20+custom.002` | `v0.2.20` | `dab829a4e9b7d1cc307189aea8b0319eb29e29d0` | fixed Plus `c54cae378`; team limits and model reference refresh, published 2026-11-11; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.20+custom.003` | `v0.2.20` | `dab829a4e9b7d1cc307189aea8b0319eb29e29d0` | fixed Plus `c54cae378`; bounded Responses compression and native Claude advisor usage/billing; published 2026-11-12; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.20+custom.004` | `v0.2.20` | `dab829a4e9b7d1cc307189aea8b0319eb29e29d0` | fixed Plus `c54cae378`; remove Codex request Zstd across native/plugin/CLI paths; publication authorized 2026-11-13; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.21+custom.001` | `v0.2.21` | `10ba8f9b4dc2e6023d4a9879ab77b21841babd10` | fixed Plus `0ccd631490`; aggregate keys retain team/reseller funding, 301 catalog entries and 70 fingerprint identities; publication authorized 2026-11-15; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.21+custom.002` | `v0.2.21` | `10ba8f9b4dc2e6023d4a9879ab77b21841babd10` | fixed Plus `b5b13fd907`; task center for a user's own video and image tasks, first interface polish batch; publication authorized 2026-11-16; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.21+custom.003` | `v0.2.21` | `10ba8f9b4dc2e6023d4a9879ab77b21841babd10` | fixed Plus `b5b13fd907`; stream keepalive before the first upstream byte, second interface batch, GPT-6.2 Sol/Astra prices and 72 fingerprint identities, user usage page scrolling, #70 and #65; publication authorized 2026-11-18; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.22+custom.001` | `v0.2.22` | `b0fa9f3e6eeab1968a53e1289b69daa4bb40ca2b` | fixed Plus `1476c0f43`; overflow to lower-priority accounts, immediate switch on account-level 429, progress-aware session takeover, usage chart tables, header icon entries and latest models per vendor in search; publication authorized 2026-11-19; see owned GitHub Release |

| `skyqingname/gotocc-router@v0.2.25+custom.001` | `v0.2.25` | `348997267d756eab5729bb6b78a275a15d18796a` | fixed Plus `95efe37e1` (with `v0.2.23+custom.001` and `v0.2.24+custom.001/.002`); migrations 344 and 345, session-takeover JSON null-error fix, deterministic 404 for unsupported group models, client-disconnect keepalive fix, encrypted tool-output recovery, team actor header scope, auto-key native test catalog, three-way admin ops error diagnostics, and multi-viewport usage table layout; publication authorized 2026-11-26; see owned GitHub Release |
