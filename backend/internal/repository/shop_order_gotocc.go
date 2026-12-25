package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/lib/pq"
)

type shopOrderRepository struct{ db *sql.DB }

func NewShopOrderRepository(db *sql.DB) service.ShopOrderRepository {
	return &shopOrderRepository{db: db}
}

// 仅串行同一用户的下单，防止并发越过未付款上限。第三方支付链接必须在提交后才能交给用户。
func (r *shopOrderRepository) Create(ctx context.Context, o *service.ShopOrder, since time.Time, limit int, place func() error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('shop:create:' || $1::bigint::text,0))`, o.UserID); err != nil {
		return err
	}
	var pending int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM shop_orders WHERE user_id=$1 AND status='pending' AND created_at>$2`, o.UserID, since).Scan(&pending)
	if err != nil {
		return err
	}
	if pending >= limit {
		return service.ErrShopTooManyPending
	}
	if err = place(); err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO shop_orders
        (trade_no,user_id,shop_token,product_key,product_name,quantity,amount,visitor_id,pay_url,qr_code,
         bonus_mode_snapshot,bonus_base_amount_snapshot,bonus_tier_min_amount_snapshot,bonus_percent_snapshot,bonus_amount_snapshot,created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,clock_timestamp()) RETURNING created_at`,
		o.TradeNo, o.UserID, o.ShopToken, o.ProductKey, o.ProductName, o.Quantity, o.Amount, o.VisitorID, o.PayURL, o.QRCode,
		o.BonusModeSnapshot, o.BonusBaseAmountSnapshot, o.BonusTierMinSnapshot, o.BonusPercentSnapshot, o.BonusAmountSnapshot).Scan(&o.CreatedAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

const shopOrderColumns = `trade_no,user_id,shop_token,product_key,product_name,quantity,amount,visitor_id,pay_url,qr_code,
    status,credited_amount,bonus_amount,bonus_mode_snapshot,bonus_base_amount_snapshot,bonus_tier_min_amount_snapshot,
    bonus_percent_snapshot,bonus_amount_snapshot,manual_cards,created_at,completed_at,last_checked_at`

func scanShopOrder(row interface{ Scan(...any) error }) (*service.ShopOrder, error) {
	var o service.ShopOrder
	err := row.Scan(&o.TradeNo, &o.UserID, &o.ShopToken, &o.ProductKey, &o.ProductName, &o.Quantity, &o.Amount, &o.VisitorID,
		&o.PayURL, &o.QRCode, &o.Status, &o.CreditedAmount, &o.BonusAmount, &o.BonusModeSnapshot, &o.BonusBaseAmountSnapshot,
		&o.BonusTierMinSnapshot, &o.BonusPercentSnapshot, &o.BonusAmountSnapshot, pq.Array(&o.Cards), &o.CreatedAt, &o.CompletedAt, &o.LastCheckedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrShopOrderNotFound
	}
	return &o, err
}

func (r *shopOrderRepository) Get(ctx context.Context, userID int64, tradeNo string) (*service.ShopOrder, error) {
	return scanShopOrder(r.db.QueryRowContext(ctx, `SELECT `+shopOrderColumns+` FROM shop_orders WHERE user_id=$1 AND trade_no=$2`, userID, tradeNo))
}

func (r *shopOrderRepository) list(ctx context.Context, filter string, args ...any) ([]*service.ShopOrder, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+shopOrderColumns+` FROM shop_orders `+filter, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := []*service.ShopOrder{}
	for rows.Next() {
		o, err := scanShopOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *shopOrderRepository) Recent(ctx context.Context, userID int64) ([]*service.ShopOrder, error) {
	return r.list(ctx, `WHERE user_id=$1 ORDER BY created_at DESC LIMIT 5`, userID)
}

func (r *shopOrderRepository) Due(ctx context.Context, pendingSince, paidSince, fastBefore, slowBefore, expiredBefore time.Time) ([]*service.ShopOrder, error) {
	return r.list(ctx, `WHERE status IN ('pending','paid') AND (
            (status='pending' AND created_at>$1 AND (last_checked_at IS NULL OR last_checked_at <= $3)) OR
            (status='pending' AND created_at<=$1 AND (last_checked_at IS NULL OR last_checked_at <= $4)) OR
            (status='paid' AND paid_at>$2 AND (last_checked_at IS NULL OR last_checked_at <= $3)) OR
            (status='paid' AND paid_at<=$2 AND (last_checked_at IS NULL OR last_checked_at <= $4)))
        AND (status<>'pending' OR created_at>$5 OR last_checked_at IS NULL OR last_checked_at <= $4)
        ORDER BY last_checked_at NULLS FIRST,created_at LIMIT 50`, pendingSince, paidSince, fastBefore, slowBefore, expiredBefore)
}

// 页面、定时任务和不同进程共用同一个核对时间。只允许一个调用方拿到这一轮。
func (r *shopOrderRepository) Claim(ctx context.Context, o *service.ShopOrder, before time.Time) (bool, error) {
	err := r.db.QueryRowContext(ctx, `UPDATE shop_orders SET last_checked_at=clock_timestamp()
        WHERE trade_no=$1 AND status=$2 AND last_checked_at IS NOT DISTINCT FROM $3
        AND (last_checked_at IS NULL OR last_checked_at <= $4) RETURNING last_checked_at`,
		o.TradeNo, o.Status, o.LastCheckedAt, before).Scan(&o.LastCheckedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *shopOrderRepository) Advance(ctx context.Context, o *service.ShopOrder, status string, credit float64, cards []string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE shop_orders SET status=$3,pay_url='',qr_code='',
        paid_at=CASE WHEN status='pending' AND $3='paid' THEN now() ELSE paid_at END,
        completed_at=CASE WHEN $3 IN ('completed','manual') THEN now() END,
        credited_amount=GREATEST(credited_amount,$4),manual_cards=$5
        WHERE trade_no=$1 AND status=$2`, o.TradeNo, o.Status, status, credit, pq.Array(cards))
	return err
}

// 按记录编号认领，同一笔重试可再次读取，其他订单无法重复使用。
func (r *shopOrderRepository) ClaimCard(ctx context.Context, tradeNo string, position int, cardID int64) (bool, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO shop_order_redeem_cards (trade_no,position,redeem_code_id)
        SELECT trade_no,$2,$3 FROM shop_orders WHERE trade_no=$1 AND status='paid'
        ON CONFLICT DO NOTHING`, tradeNo, position, cardID)
	if err != nil {
		return false, err
	}
	if n, err := result.RowsAffected(); err != nil || n > 0 {
		return n > 0, err
	}
	var owned bool
	err = r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM shop_order_redeem_cards
        WHERE trade_no=$1 AND position=$2 AND redeem_code_id=$3)`, tradeNo, position, cardID).Scan(&owned)
	return owned, err
}

// 状态、赠金和明细在同一事务内提交。手动抢先兑换已得的返现只抵扣应发赠金，不重复赠送。
func (r *shopOrderRepository) Finalize(ctx context.Context, o *service.ShopOrder, status string, principal, cashback float64, cards []string) error {
	if status != "completed" && status != "manual" {
		return errors.New("invalid shop order terminal status")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var bonus float64
	err = tx.QueryRowContext(ctx, `UPDATE shop_orders SET status=$2,completed_at=clock_timestamp(),manual_cards=$3,
        bonus_amount=CASE WHEN $2='completed' THEN GREATEST(bonus_amount_snapshot-$4,0) ELSE 0 END,
        credited_amount=$5::numeric + CASE WHEN $2='completed' THEN GREATEST(bonus_amount_snapshot-$4,0) ELSE 0 END
        WHERE trade_no=$1 AND status='paid' AND user_id=$6 RETURNING bonus_amount`,
		o.TradeNo, status, pq.Array(cards), cashback, principal, o.UserID).Scan(&bonus)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if bonus > 0 {
		code, err := service.GenerateRedeemCode()
		if err != nil {
			return err
		}
		var id int64
		if err = tx.QueryRowContext(ctx, `UPDATE users SET balance=balance+$2,updated_at=now()
            WHERE id=$1 AND deleted_at IS NULL RETURNING id`, o.UserID, bonus).Scan(&id); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO redeem_codes (code,type,value,status,used_by,used_at,validity_days,notes)
            VALUES ($1,'shop_recharge_bonus',$2,'used',$3,now(),0,$4)`, code, bonus, id, "source_trade_no="+o.TradeNo); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	o.BonusAmount = bonus
	return nil
}

// 仅认本人在本单创建后已提交的核销。按独立返现明细中的来源记录编号核对提前手兑所得。
func (r *shopOrderRepository) RedeemedBy(ctx context.Context, userID, cardID int64, createdAt time.Time) (*service.RedeemCode, error) {
	var card service.RedeemCode
	err := r.db.QueryRowContext(ctx, `SELECT c.value, COALESCE((SELECT SUM(b.value) FROM redeem_codes b
        WHERE b.type='balance_cashback' AND b.used_by=$2 AND b.notes LIKE 'source_record_id=' || c.id::text || ';%'),0)
        FROM redeem_codes c WHERE c.id=$1 AND ((c.used_by=$2 AND c.used_at >= $3) OR EXISTS (
            SELECT 1 FROM redeem_code_usages WHERE redeem_code_id=c.id AND user_id=$2 AND used_at >= $3))`,
		cardID, userID, createdAt).Scan(&card.Value, &card.CashbackAmount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &card, err
}
