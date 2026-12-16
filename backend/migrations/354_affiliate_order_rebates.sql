ALTER TABLE payment_orders
    ADD COLUMN affiliate_principal numeric(20,8),
    ADD COLUMN affiliate_fee numeric(20,8),
    ADD COLUMN affiliate_currency varchar(3) NOT NULL DEFAULT '';

ALTER TABLE redeem_codes
    ADD COLUMN affiliate_principal numeric(20,8),
    ADD COLUMN affiliate_currency varchar(3) NOT NULL DEFAULT '',
    ADD COLUMN affiliate_confirmed_by bigint;

ALTER TABLE user_affiliates
    ADD COLUMN aff_rebate_debt numeric(20,8) NOT NULL DEFAULT 0;

ALTER TABLE user_affiliate_ledger
    ADD COLUMN strict_order_rebate boolean NOT NULL DEFAULT false,
    ADD COLUMN reversed_amount numeric(20,8) NOT NULL DEFAULT 0;

-- Migration 268 already enforces uniqueness per order and recipient for all three levels.
