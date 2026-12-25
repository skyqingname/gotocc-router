-- 发票中心：电子普通发票抬头、开票申请与关联订单分摊明细。
-- 仅在原表基础上新增独立业务表，不修改 payment_orders 与 shop_orders 结构。

CREATE TABLE IF NOT EXISTS invoice_titles (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    title_type VARCHAR(20) NOT NULL CHECK (title_type IN ('personal', 'enterprise')),
    title_name VARCHAR(200) NOT NULL,
    tax_id VARCHAR(64) NOT NULL DEFAULT '',
    email VARCHAR(255) NOT NULL DEFAULT '',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invoice_titles_user
    ON invoice_titles (user_id, is_default DESC, updated_at DESC);

CREATE TABLE IF NOT EXISTS invoice_requests (
    id BIGSERIAL PRIMARY KEY,
    request_no VARCHAR(64) NOT NULL UNIQUE,
    user_id BIGINT NOT NULL REFERENCES users(id),
    user_email VARCHAR(255) NOT NULL DEFAULT '',
    user_name VARCHAR(100) NOT NULL DEFAULT '',
    title_id BIGINT REFERENCES invoice_titles(id) ON DELETE SET NULL,
    title_type VARCHAR(20) NOT NULL CHECK (title_type IN ('personal', 'enterprise')),
    title_name VARCHAR(200) NOT NULL,
    tax_id VARCHAR(64) NOT NULL DEFAULT '',
    recipient_email VARCHAR(255) NOT NULL DEFAULT '',
    currency VARCHAR(8) NOT NULL DEFAULT 'CNY',
    total_amount NUMERIC(20,2) NOT NULL CHECK (total_amount > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'issued', 'rejected', 'cancelled')),
    user_remark TEXT NOT NULL DEFAULT '',
    invoice_no VARCHAR(128) NOT NULL DEFAULT '',
    file_path VARCHAR(512) NOT NULL DEFAULT '',
    file_name VARCHAR(255) NOT NULL DEFAULT '',
    file_content_type VARCHAR(128) NOT NULL DEFAULT '',
    file_size BIGINT NOT NULL DEFAULT 0,
    download_url TEXT NOT NULL DEFAULT '',
    admin_remark TEXT NOT NULL DEFAULT '',
    reject_reason TEXT NOT NULL DEFAULT '',
    reviewed_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    email_sent_at TIMESTAMPTZ,
    email_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invoice_requests_user_created
    ON invoice_requests (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_invoice_requests_status_created
    ON invoice_requests (status, created_at DESC);

CREATE TABLE IF NOT EXISTS invoice_request_items (
    id BIGSERIAL PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES invoice_requests(id) ON DELETE CASCADE,
    order_kind VARCHAR(20) NOT NULL CHECK (order_kind IN ('payment', 'shop')),
    payment_order_id BIGINT REFERENCES payment_orders(id),
    shop_trade_no TEXT REFERENCES shop_orders(trade_no),
    order_no VARCHAR(128) NOT NULL,
    currency VARCHAR(8) NOT NULL DEFAULT 'CNY',
    amount NUMERIC(20,2) NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (
        (order_kind = 'payment' AND payment_order_id IS NOT NULL AND shop_trade_no IS NULL)
        OR (order_kind = 'shop' AND shop_trade_no IS NOT NULL AND payment_order_id IS NULL)
    ),
    UNIQUE (request_id, order_kind, order_no)
);

CREATE INDEX IF NOT EXISTS idx_invoice_items_payment
    ON invoice_request_items (payment_order_id) WHERE payment_order_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoice_items_shop
    ON invoice_request_items (shop_trade_no) WHERE shop_trade_no IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoice_items_request
    ON invoice_request_items (request_id);
