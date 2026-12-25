-- 小铺订单只跟踪付款和发卡，余额与返佣仍由兑换码事务入账。
CREATE TABLE IF NOT EXISTS shop_orders (
    trade_no TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    shop_token TEXT NOT NULL,
    product_key TEXT NOT NULL,
    product_name TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    amount NUMERIC(20,8) NOT NULL,
    visitor_id TEXT NOT NULL,
    pay_url TEXT NOT NULL,
    qr_code TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    credited_amount NUMERIC(20,8) NOT NULL DEFAULT 0,
    manual_cards TEXT[] NOT NULL DEFAULT '{}',
    last_checked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS shop_orders_user_created_idx ON shop_orders (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS shop_orders_check_idx ON shop_orders (last_checked_at NULLS FIRST, created_at)
    WHERE status IN ('pending', 'paid');
