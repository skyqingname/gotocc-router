ALTER TABLE shop_orders
    ADD COLUMN bonus_amount NUMERIC(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN bonus_mode_snapshot TEXT NOT NULL DEFAULT 'bonus',
    ADD COLUMN bonus_base_amount_snapshot NUMERIC(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN bonus_tier_min_amount_snapshot NUMERIC(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN bonus_percent_snapshot NUMERIC(10,4) NOT NULL DEFAULT 0,
    ADD COLUMN bonus_amount_snapshot NUMERIC(20,8) NOT NULL DEFAULT 0;

-- 只留余额码的记录编号。限制同一张卡不能用于不同订单，同一订单位置不能换卡多次核销。
CREATE TABLE shop_order_redeem_cards (
    redeem_code_id BIGINT PRIMARY KEY,
    trade_no TEXT NOT NULL REFERENCES shop_orders(trade_no),
    position INTEGER NOT NULL,
    UNIQUE (trade_no, position)
);
