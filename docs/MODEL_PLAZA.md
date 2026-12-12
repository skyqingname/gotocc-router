# Model Plaza Visibility

## GoToCC billing credits

Site balances, quotas, price cards and usage costs display the **$** accounting
symbol. The numeric official price is preserved: USD 5 becomes $5 and CNY 2
becomes $2. The symbol denotes the site balance unit, not an exchange to USD. No USD/CNY conversion is applied. Per-token prices are
still scaled by 1,000,000 for the per-million display.

[`billing-credits.json`](../billing-credits.json) owns the internal unit, `display_symbol`, and maintained
CNY face-value cards. `python3 tools/generate_billing_credits.py` regenerates the
Go defaults and distributed pricing catalog. DeepSeek uses all-day peak prices:
2 input / 8 output / 0.04 cached input credits per million tokens. Its existing
Pro-to-Flash routing time remains in effect. Legacy Kimi K2/K2 Thinking and
Doubao embedding-vision cards retain their original CNY figures instead of the
previous converted USD figures. Other official USD cards keep their numeric
values; a provider having a domestic site does not implicitly select a different
regional price card.

Registered face-value defaults are used by billing and official plaza prices;
the models.dev snapshot cannot overwrite them with converted or off-peak prices.
Saved group/channel prices and effective multipliers retain precedence. Existing
balances, quota counters, historical usage and frozen task prices are not scaled
or rewritten. The legacy `*_usd` JSON/database field names remain unchanged,
but site amounts keep their existing numeric values. `/v1/usage` returns
`unit: "$"` for client display. Internal catalog `billing_unit: "credits"` remains
a machine identifier. Shared UI formatters and default notifications read the
symbol from the root parameter; payment receipts keep their actual currency.

Payment-provider charges and upstream-provider balance snapshots retain their
real currency. New recharge principal is 1:1 (USD 1 or CNY 1 adds 1 credit), and
subscription prices use their numeric face value in the selected payment
currency. Recharge multipliers and subscription FX are retired. Promotions and
fees remain separate items. Existing orders retain their frozen credited/pay
amounts and refund ratio; they are never repriced using the new policy.

## Group display translations

Administrators may set a group's `i18n` map with locale keys and optional
`name`/`description` fields. Keys use normalized BCP 47 casing; duplicate
normalized keys and names longer than 100 characters are rejected. Values
are trimmed and empty entries removed. An omitted map on update preserves
translations; an empty object clears them. Duplicating a group copies translated
descriptions but clears translated names so the new name remains distinguishable.

User-facing group, API-key, usage, subscription, redeem, checkout, model-plaza
and available-channel responses localize display text using `Accept-Language`.
Model Plaza appends `Vary: Accept-Language` while preserving CORS variation.
The highest-priority language matches the full locale,
then its primary language. Each missing translated field falls back to the
original field; a missing language does not select a lower-priority language.
User DTOs omit the translation map. Administrator forms retain the original
fields and map. IDs, access, routing, pricing, quotas and log identity are unchanged.

Changing the interface language refreshes localized read data without reloading
the document. Open forms, payment selections and unsaved drafts remain intact;
checkout refresh changes group display names only. Migration 286 supplies an
empty map for existing groups, preserving their current display until configured.

## Availability

Model Plaza is an optional group-and-pricing showcase at
`GET /api/v1/model-plaza`. It is disabled by default. An administrator must
enable it in System Settings before the route and header entry are available.

When enabled, sign-in is required by default. This remains true when
`model_plaza_require_auth` has no stored value. Anonymous visibility requires
an administrator to explicitly save `model_plaza_require_auth=false`; the
administrative UI presents an exposure warning before that setting is used.

## Browsing models and comparing prices

Administrators choose **Display layout** under **System Settings → Features →
Model Plaza**. The `model_plaza_layout` setting applies to the standalone page
and embedded console. `card` (the default) shows cards only, `list` shows
grouped price tables only, and `both` opens in cards and offers a layout switch.
Missing or invalid stored values resolve to `card`. Invalid values in an admin
update return HTTP 400. An omitted or JSON-null field preserves the stored
choice. The public settings API and HTML-injected settings carry the same value.

Each distinct platform and exact model ID has one card. Search matches model
IDs across all visible groups, ignoring case. Choosing a group, group platform
or effective group rate narrows the results. Switching layouts or receiving an
updated layout setting keeps the current search, filters and open model details.

Each card names the group supplying its displayed price. For a model offered
by several matching groups, the first group in effective group-rate order
supplies the quote. Channel base prices and independent media rates can differ
between groups. The card shows the standard-period price, the applicable
billing unit and the first tier when tiered pricing applies. The `video`
billing mode quotes a second of video, while `per_request` quotes one request.
Image and video quotes use their respective independent multiplier when enabled,
with a lower bound of zero as in settlement. Copying uses the exact model ID
required by the client.

Opening a model from either view shows pricing details and the same model’s
offers across groups visible to the visitor, including groups outside the
current filters. The detail view provides official reference prices, applicable
tiers and cache prices, and the group’s pricing rules. Site-wide pricing notes
are available above the results when configured by the administrator.

## Data Exposure

Anonymous visitors see only non-exclusive groups, including their names,
models, pricing, and rate multipliers. A signed-in user may additionally see
exclusive groups listed in that user's `AllowedGroups` relationship. This is a
showcase relation, not authorization to call a model: it does not check an
active subscription or grant gateway access by itself.

An invalid supplied JWT is rejected by optional authentication middleware; it
does not silently fall back to an anonymous request. In backend mode, the
existing backend-mode user guard remains in effect. Global IP access control is
applied before this route and cannot be bypassed through optional JWT handling.

## Official reference refresh

The models.dev snapshot is frozen during preparation, bundled, and read offline.
The provider order in `model-plaza-catalog.json` selects Z.AI before Zhipu AI for
shared GLM IDs, matching the existing official USD billing cards. Zhipu AI's
converted USD prices do not replace the Z.AI native USD figures. Registered CNY
face-value cards continue to take precedence without currency conversion.

The 2026-11-11 snapshot has 300 provider entries (six added, four removed by
the source, ten modified). New first-party entries include Claude Fable 5.2,
Gemini 4 Carbon, GPT-6.1 Terra and Muse Ember. Resold models do not become
first-party prices. Retiring a source entry does not remove configured accounts,
group membership, saved pricing, or historical usage.

`model-plaza-catalog.json` can carry explicitly sourced `model_overrides` for
metadata where the original publisher's specification differs from the registry.
The generator applies these after trimming the registry entry. Carbon's default
synchronous output limit is 65,536, according to Google; optional long decode up
to 1M is not the default. Override sources and review dates stay in the root file.

`model-pricing-defaults.json` maintains exact Fable 5.2, Carbon and Argon billing cards,
including cache and priority prices, and `prefer_bundled_pricing` prevents an
older downloaded catalog from replacing them. Existing group/channel custom
prices retain precedence. Fable 5.2 standard input/output/read/5m-write/1h-write
prices are 8/40/0.20/10/16 per million tokens. Carbon standard input/output/read
prices are 4/20/0.20; it has implicit caching only. Existing thinking-tier aliases
resolve to the matching base card. Other models.dev price changes remain plaza
references and do not automatically replace billing defaults.

Carbon's and Argon's introductory 2/10/0.10 rates ended on 2026-11-30; both carry the same new rates. The card carries
Google's prices from 2026-12-01: 4/20/0.20 for standard and 7.20/36/0.36 for
priority. There is no scheduled switch, so the new price applies from the moment
the release is deployed. `model-plaza-catalog.json` overrides the plaza reference
cost the same way while models.dev still lists the old rates. Details and sources
are recorded in the root `model_pricing_notes` entry.

Sources: [Claude Fable 5.2](https://platform.claude.com/docs/en/models/fable-5-2/overview),
[Gemini pricing](https://aistudio.google.com/docs/pricing#gemini-4-carbon),
[Gemini model limits](https://aistudio.google.com/docs/models/gemini-4-carbon).

The 2026-11-18 snapshot has 303 provider entries: GPT-6.2 Sol and GPT-6.2 Astra
are added, none removed, and six existing entries changed in the source. The
source dropped the `gpt-image-2` price, so an explicitly sourced override keeps
OpenAI's published text input, image output and text cached-input rates
(5/30/1.25) for the plaza reference. The source also switched four Gemini image
models to their text output price; overrides keep Google's image output price
per 1M tokens as their reference output (`gemini-2.5-flash-image` 30,
`gemini-3-pro-image` 120, `gemini-3.1-flash-image` 60,
`gemini-3.1-flash-lite-image` 30). Both GPT-6.2 models join OpenAI default
model discovery and receive exact billing cards with `prefer_bundled_pricing`:
Sol is 2/10/0.10 with a 2.50 30-minute write, Astra 8/40/0.40 with a 10 write;
Fast is twice and Batch half the Standard rate; above 272K input tokens, input
and cache rates double and output is 1.5 times. The cards do not express the
12-hour write price (5 and 20, billed at the 30-minute rate), Ultrafast (3 times
Standard through 2027-02-28, then 6 times; billed at the Fast rate) or the
background completion-window discounts. Requests keep the existing OpenAI
passthrough; GPT-6.2-specific request handling arrives with a later fixed
upstream release. Sources: [OpenAI pricing](https://developers.openai.com/api/docs/pricing),
[GPT-6.2 Sol](https://developers.openai.com/api/docs/models/gpt-6.2-sol),
[GPT-6.2 Astra](https://developers.openai.com/api/docs/models/gpt-6.2-astra).

The 2026-12-12 snapshot has 286 provider entries: 18 added (among them GPT-6.3
Astra, GLM-5.4, MiniMax M4, Muse Ember 1.1 and Qwen4 35B A3B), seven retired by
the source and twelve price changes, none of them on a model with an exact card.
Fourteen new descriptions have Chinese text. Every text model that production
groups offer without a channel price was checked against the publisher's page
on that day. Five exact cards were added, all with `prefer_bundled_pricing`:
GPT-6.3 Astra 8/40/0.40 with a 10 30-minute write, Fast twice and Batch half the
Standard rate, above 272K input tokens input and cache doubled and output 1.5
times (no Ultrafast; 12-hour writes of 20 and 40 billed at the 30-minute rate);
Claude Fable 5 and Fable 5.1 10/50 with 12.50 5-minute and 20 1-hour writes and
cache reads of 1.00 and 0.25; Gemini 4 Neon 3/15/0.15 and priority 5.40/27/0.27;
and Grok 4.7, whose bundled entry lacked the 1.00 cached-input rate at or above
200K prompt tokens (2/0.50/6 below, 4/1/12 above). Sources:
[GPT-6.3 Astra](https://developers.openai.com/api/docs/models/gpt-6.3-astra),
[Claude pricing](https://platform.claude.com/docs/en/about-claude/pricing),
[Gemini pricing](https://aistudio.google.com/docs/pricing#gemini-4-neon),
[xAI models](https://docs.x.ai/docs/models).
