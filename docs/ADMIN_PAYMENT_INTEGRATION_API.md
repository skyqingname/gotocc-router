# ADMIN_PAYMENT_INTEGRATION_API

> 单文件中英双语文档 / Single-file bilingual documentation (Chinese + English)

---

## 中文

### 目标
本文档用于对接外部支付系统（例如旧版外部支付服务）与 Sub2API Plus 的 Admin API，覆盖：
- 支付成功后充值
- 用户查询
- 人工余额修正
- 前端购买页参数透传

### 基础地址
- 生产：`https://<your-domain>`
- Beta：`http://<your-server-ip>:8084`

### 认证
推荐使用：
- `x-api-key: admin-<64hex>`
- `Content-Type: application/json`
- 幂等接口额外传：`Idempotency-Key`

说明：管理员 JWT 也可访问 admin 路由，但服务间调用建议使用 Admin API Key。

### 1) 一步完成创建并兑换
`POST /api/v1/admin/redeem-codes/create-and-redeem`

用途：原子完成“创建兑换码 + 兑换到指定用户”。

请求头：
- `x-api-key`
- `Idempotency-Key`

请求体示例：
```json
{
  "code": "s2p_cm1234567890",
  "type": "balance",
  "value": 100.0,
  "user_id": 123,
  "notes": "external-payment order: cm1234567890"
}
```

幂等语义：
- 同 `code` 且 `used_by` 一致：`200`
- 同 `code` 但 `used_by` 不一致：`409`
- 缺少 `Idempotency-Key`：`400`（`IDEMPOTENCY_KEY_REQUIRED`）

curl 示例：
```bash
curl -X POST "${BASE}/api/v1/admin/redeem-codes/create-and-redeem" \
  -H "x-api-key: ${KEY}" \
  -H "Idempotency-Key: pay-cm1234567890-success" \
  -H "Content-Type: application/json" \
  -d '{
    "code":"s2p_cm1234567890",
    "type":"balance",
    "value":100.00,
    "user_id":123,
    "notes":"external-payment order: cm1234567890"
  }'
```

### 2) 查询用户（可选前置校验）
`GET /api/v1/admin/users/:id`

```bash
curl -s "${BASE}/api/v1/admin/users/123" \
  -H "x-api-key: ${KEY}"
```

### 3) 余额调整（已有接口）
`POST /api/v1/admin/users/:id/balance`

用途：人工补偿 / 扣减，支持 `set` / `add` / `subtract`。

请求体示例（扣减）：
```json
{
  "balance": 100.0,
  "operation": "subtract",
  "notes": "manual correction"
}
```

```bash
curl -X POST "${BASE}/api/v1/admin/users/123/balance" \
  -H "x-api-key: ${KEY}" \
  -H "Idempotency-Key: balance-subtract-cm1234567890" \
  -H "Content-Type: application/json" \
  -d '{
    "balance":100.00,
    "operation":"subtract",
    "notes":"manual correction"
  }'
```

### 4) 购买页 / 自定义页面 URL Query 透传（iframe / 新窗口一致）
当 Sub2API Plus 打开 `purchase_subscription_url` 或用户侧自定义页面 iframe URL 时，会统一追加：
- `user_id`
- `token`
- `theme`（`light` / `dark`）
- `lang`（例如 `zh` / `en`，用于向嵌入页传递当前界面语言）
- `ui_mode`（固定 `embedded`）

示例：
```text
https://pay.example.com/pay?user_id=123&token=<jwt>&theme=light&lang=zh&ui_mode=embedded
```

### 5) 失败处理建议
- 支付成功与充值成功分状态落库
- 回调验签成功后立即标记“支付成功”
- 支付成功但充值失败的订单允许后续重试
- 重试保持相同 `code`，并使用新的 `Idempotency-Key`

### 6) `doc_url` 配置建议
- 查看链接：`https://github.com/skyqingname/gotocc-router/blob/main/docs/ADMIN_PAYMENT_INTEGRATION_API.md`
- 下载链接：`https://raw.githubusercontent.com/skyqingname/gotocc-router/main/docs/ADMIN_PAYMENT_INTEGRATION_API.md`

---

## English

### Purpose
This document describes the minimal Sub2API Plus Admin API surface for external payment integrations (for example, a legacy external payment service), including:
- Recharge after payment success
- User lookup
- Manual balance correction
- Purchase page query parameter forwarding

### Base URL
- Production: `https://<your-domain>`
- Beta: `http://<your-server-ip>:8084`

### Authentication
Recommended headers:
- `x-api-key: admin-<64hex>`
- `Content-Type: application/json`
- `Idempotency-Key` for idempotent endpoints

Note: Admin JWT can also access admin routes, but Admin API Key is recommended for server-to-server integration.

### 1) Create and Redeem in one step
`POST /api/v1/admin/redeem-codes/create-and-redeem`

Use case: atomically create a redeem code and redeem it to a target user.

Headers:
- `x-api-key`
- `Idempotency-Key`

Request body:
```json
{
  "code": "s2p_cm1234567890",
  "type": "balance",
  "value": 100.0,
  "user_id": 123,
  "notes": "external-payment order: cm1234567890"
}
```

Idempotency behavior:
- Same `code` and same `used_by`: `200`
- Same `code` but different `used_by`: `409`
- Missing `Idempotency-Key`: `400` (`IDEMPOTENCY_KEY_REQUIRED`)

Optional redemption-order fields:

| Field | Behavior |
| --- | --- |
| `generate_order` | Defaults to `false`; only `balance` and `subscription` accept `true`. |
| `order_currency` | Balance orders: `CNY` (default) or `USD`. A face value of 100 adds $100 to the site balance and records 100 in the selected order currency; no exchange rate, fee or recharge promotion applies. |
| `order_plan_id` | Required for subscription orders. The server freezes the existing plan's selling `price`, currency, ID/name, entitlement group and duration when creating the code. Off-sale plans are allowed. |

For a subscription with `generate_order=true`, omit `value`, `group_id` and
`validity_days`; the selected plan supplies the price and entitlement. Conflicting
group/duration input is rejected. The code retains its frozen snapshot after a
plan is edited or deleted; an unavailable entitlement group prevents redemption.
For example:

```json
{
  "code": "external-subscription-123",
  "type": "subscription",
  "generate_order": true,
  "order_plan_id": 7,
  "user_id": 123
}
```

Redeeming an opted-in code consumes the code, grants its benefits and writes a
`COMPLETED` order plus audit in the same transaction. A unique code reference
prevents duplicate orders. Retries reuse the original snapshot. Orders have
`order_source=redeem` and retain `order_type=balance|subscription`; ordinary
payments have `order_source=payment`. Omitted fields preserve the original
fulfillment behavior without creating an extra order.

Order-generating codes can optionally set `affiliate_principal` and
`affiliate_currency` together. The principal is confirmed external paid
principal per code, positive with at most two fractional digits. The currency
is `CNY` or `USD`. The service records the authenticated admin as the confirmer
and freezes the values when the code is issued. These fields work with both
`create-and-redeem` and `generate`. A code without them can still count toward
successful invites in completed-order rebate mode. It earns no rebate in that
mode.

`POST /api/v1/admin/redeem-codes/generate` accepts the same optional fields, with
`count` instead of a fixed code and user. The whole batch uses one snapshot and
is created atomically. Admin list and detail responses include the frozen
order fields and the confirmed principal and currency. Redeem-code CSV exports
include the frozen order fields.

The generate API also accepts `max_uses`: omitted or `1` keeps a single-use
code, `0` is unlimited, and a larger value makes a shared code that each user
redeems once until the limit is reached (`REDEEM_CODE_ALREADY_REDEEMED` on a
repeat). Invitation and order codes stay single-use
(`REDEEM_CODE_MAX_USES_UNSUPPORTED`). Admin DTOs include `max_uses` and
`used_count`; `GET /api/v1/admin/redeem-codes/:id/usages` lists the redeemers of
a shared code. Fixed codes created through `create-and-redeem` stay single-use.

User/admin order lists and the payment dashboard accept
`order_source=payment|redeem`; omitting it includes both, and an unknown source
returns `400` (`INVALID_ORDER_SOURCE`). List filters also retain
`order_type=balance|subscription`. Statistics aggregate each currency separately.
All refund entrypoints, including forced refunds, reject redemption orders with
`REDEEM_ORDER_REFUND_DISABLED` before provider calls, deductions or status changes.

### Group balance codes (`type=group_balance`)

`POST /api/v1/admin/redeem-codes/generate` additionally accepts
`type=group_balance`. It issues a balance that can only be spent in one group,
instead of the general balance used by `type=balance`.

```json
{
  "type": "group_balance",
  "group_id": 42,
  "value": 10,
  "count": 1,
  "max_uses": 100,
  "expires_at": "2027-01-31T23:59:59+08:00"
}
```

| Field | Behavior |
| --- | --- |
| `group_id` | Required. The target group must exist, be enabled and use balance billing. Subscription groups and deleted groups are rejected. |
| `value` | Required, strictly positive, at most eight decimals, below `1e12`. |
| `expires_at` | One future RFC 3339 timestamp for both redemption and spending. No deadline means both are permanent. |
| `expires_in_days` | Alternative to `expires_at`. The server fixes the deadline at generation, once for the entire batch. |
| `validity_days` | Legacy clients may supply 1–36500 days from issuance as the only deadline input. Combining deadline inputs is rejected. |
| `count` | Number of distinct codes to generate (1–100). |
| `max_uses` | Recipients per code. Omit or set to `1` for single use, set to `0` for unlimited users. Each user can redeem a given code once for the full `value`. |
| `generate_order` | Rejected for this type. Group balance codes are grants without an order. |

The same request is rejected by `create-and-redeem`, by order and subscription
fulfillment, and by batch update of `group_id` on an existing group balance code.
`POST /api/v1/admin/redeem-codes/batch-update` accepts one or more `ids` and
`fields.expires_at` (a future timestamp or `null` for no deadline). Even after
redemption, this updates all corresponding grants and future redemptions in
one transaction. `:id/expire` ends both windows immediately. Redemption limits,
amounts, holds and used-code status restrictions remain in force.

Old codes with a positive stored `validity_days` keep per-recipient terms until
their deadline is explicitly set or cleared. That operation resets the stored
term to zero. Editing notes leaves the legacy term unchanged.

Redemption (`POST /api/v1/redeem`) grants one balance record for the target
group. A user without access to the group gets `403`
(`GROUP_BALANCE_GROUP_FORBIDDEN`) and no slot is consumed. The response
carries the usual fields plus `group`, `balance_expires_at`
(omitted for a permanent balance) and keeps `expires_at` for the code deadline.
Redeeming a `balance` code that still carries a legacy `group_id` keeps the
original general-balance behavior.

For new and rescheduled codes, `balance_expires_at` matches `expires_at`,
including the admin list and CSV. Permanent timestamps may be omitted in JSON
and are blank in CSV. Legacy shared codes retain per-user `balance_expires_at`
in history and `:id/usages`. CSV preserves the group ID, legacy term and all
eight decimal places of group-balance values.

Spending order inside the billing group is: earliest expiry first, then by
record ID, then permanent batches; any remainder is charged to the general
balance. General-balance debt is never offset by group balance, and group balance
cannot pay for another group, an ungrouped request or a subscription. Deleting a
group stops new redemptions and new spending for that group while keeping the
issued records and settled usage for reconciliation.

User-facing balances are available at `GET /api/v1/redeem/group-balances`,
which returns only the caller's own groups:

```json
[
  {
    "group_id": 42,
    "group_name": "Team A",
    "available_balance": 17.5,
    "grants": [
      { "available_balance": 7.5, "expires_at": "2026-06-08T10:00:00Z" },
      { "available_balance": 10, "expires_at": null }
    ]
  }
]
```

`available_balance` excludes amounts held by in-flight requests, expired batches
and groups that are deleted, disabled or switched to subscription billing. Group
balance grants never change `users.balance`, subscription usage, recharge totals
or affiliate rebates, so order and recharge statistics do not include them.
In simple mode, group balance codes cannot be generated or redeemed.

curl example:
```bash
curl -X POST "${BASE}/api/v1/admin/redeem-codes/create-and-redeem" \
  -H "x-api-key: ${KEY}" \
  -H "Idempotency-Key: pay-cm1234567890-success" \
  -H "Content-Type: application/json" \
  -d '{
    "code":"s2p_cm1234567890",
    "type":"balance",
    "value":100.00,
    "user_id":123,
    "notes":"external-payment order: cm1234567890"
  }'
```

### 2) Query User (optional pre-check)
`GET /api/v1/admin/users/:id`

```bash
curl -s "${BASE}/api/v1/admin/users/123" \
  -H "x-api-key: ${KEY}"
```

### 3) Balance Adjustment (existing API)
`POST /api/v1/admin/users/:id/balance`

Use case: manual correction with `set` / `add` / `subtract`.

Request body example (`subtract`):
```json
{
  "balance": 100.0,
  "operation": "subtract",
  "notes": "manual correction"
}
```

```bash
curl -X POST "${BASE}/api/v1/admin/users/123/balance" \
  -H "x-api-key: ${KEY}" \
  -H "Idempotency-Key: balance-subtract-cm1234567890" \
  -H "Content-Type: application/json" \
  -d '{
    "balance":100.00,
    "operation":"subtract",
    "notes":"manual correction"
  }'
```

### 4) Purchase / Custom Page URL query forwarding (iframe and new tab)
When Sub2API Plus opens `purchase_subscription_url` or a user-facing custom page iframe URL, it appends:
- `user_id`
- `token`
- `theme` (`light` / `dark`)
- `lang` (for example `zh` / `en`, used to pass the current UI language to the embedded page)
- `ui_mode` (fixed: `embedded`)

Example:
```text
https://pay.example.com/pay?user_id=123&token=<jwt>&theme=light&lang=zh&ui_mode=embedded
```

The new third-party **redeem-code purchase** card uses independent settings:
`payment_redeem_purchase_enabled` (default `false`),
`payment_redeem_purchase_url` (default empty), and
`payment_redeem_purchase_mode` (`new_tab`, default, `iframe`, or `native`). The
`new_tab` and `iframe` modes use the saved absolute HTTP(S) URL without appending
a token, API key, user ID or page URL. `native` accepts only the configured
catfk.com shop URL and uses the backend shop API to place and track orders, then
redeem delivered balance codes. The admin-only
`payment_redeem_purchase_proxy_id` selects the proxy for every shop API request,
with 0 meaning direct connection. Shop appears alongside Alipay on the Top up
page and can operate independently of `payment_enabled`. Native purchases use
the same bonus tiers as Alipay on the order face value excluding shop fees.
Reseller customer sites receive no native shop access.

### 5) Failure handling recommendations
- Persist payment success and recharge success as separate states
- Mark payment as successful immediately after verified callback
- Allow retry for orders with payment success but recharge failure
- Keep the same `code` for retry, and use a new `Idempotency-Key`

### 6) Recommended `doc_url`
- View URL: `https://github.com/skyqingname/gotocc-router/blob/main/docs/ADMIN_PAYMENT_INTEGRATION_API.md`
- Download URL: `https://raw.githubusercontent.com/skyqingname/gotocc-router/main/docs/ADMIN_PAYMENT_INTEGRATION_API.md`

共享码一旦有兑换记录，删除及批量修改状态、有效期、订阅分组均按已兑换码处理；备注仍可修改。删除条件在数据库写入时同时判断，批量修改在事务内锁定码记录。`create-and-redeem` 遇到已有共享码返回 `REDEEM_CODE_CONFLICT`，不会把它当作单次订单码消费。省略 `max_uses` 在 HTTP 与内部服务入口均沿用数据库单次默认值。管理员余额历史中的佣金转余额等合成记录不包含 `max_uses`，该字段只描述实际兑换码。
