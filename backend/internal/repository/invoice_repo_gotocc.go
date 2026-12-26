package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

type invoiceRepository struct {
	db *sql.DB
}

func NewInvoiceRepository(db *sql.DB) service.InvoiceRepository {
	return &invoiceRepository{db: db}
}

func (r *invoiceRepository) ListOrders(ctx context.Context, userID int64, params service.InvoiceOrderListParams) ([]*service.InvoiceOrderItem, int64, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	const baseCTE = `
WITH payment_base AS (
	SELECT
		po.id,
		COALESCE(NULLIF(TRIM(po.out_trade_no), ''), '#' || po.id::text) AS order_no,
		COALESCE(NULLIF(TRIM(po.order_source), ''), 'payment') AS order_source,
		po.order_type,
		po.payment_type,
		COALESCE(po.plan_name, '') AS plan_name,
		UPPER(COALESCE(
			NULLIF(TRIM(po.currency), ''),
			NULLIF(TRIM(po.affiliate_currency), ''),
			NULLIF(TRIM(po.provider_snapshot->>'currency'), ''),
			'CNY'
		)) AS currency,
		po.pay_amount,
		po.fee_rate,
		po.amount AS credited_amount,
		po.bonus_amount,
		po.refund_amount,
		po.status AS order_status,
		COALESCE(po.provider_instance_id, '') AS provider_instance_id,
		po.created_at,
		CASE
			WHEN COALESCE(NULLIF(TRIM(po.order_source), ''), 'payment') = 'redeem' THEN 0::numeric(20,2)
			WHEN po.status NOT IN ('COMPLETED', 'PARTIALLY_REFUNDED') THEN 0::numeric(20,2)
			WHEN po.affiliate_principal IS NOT NULL THEN
				ROUND(GREATEST(LEAST(po.affiliate_principal, GREATEST(po.pay_amount - COALESCE(po.affiliate_fee, 0), 0)), 0), 2)
			WHEN po.fee_rate > 0 THEN
				ROUND(GREATEST(po.pay_amount / (1 + po.fee_rate / 100.0), 0), 2)
			ELSE
				ROUND(GREATEST(po.pay_amount, 0), 2)
		END AS gross_principal
	FROM payment_orders po
	WHERE po.user_id = $1
),
payment_orders_calc AS (
	SELECT
		'payment:' || pb.id::text AS order_key,
		'payment'::text AS order_kind,
		pb.id AS payment_order_id,
		''::text AS shop_trade_no,
		pb.order_no,
		pb.order_source,
		pb.order_type,
		pb.payment_type,
		pb.plan_name,
		''::text AS product_name,
		pb.currency,
		pb.pay_amount::numeric(20,2) AS pay_amount,
		pb.fee_rate::numeric(10,4) AS fee_rate,
		pb.credited_amount::numeric(20,2) AS credited_amount,
		pb.bonus_amount::numeric(20,2) AS bonus_amount,
		pb.refund_amount::numeric(20,2) AS refund_amount,
		(CASE
			WHEN pb.gross_principal <= 0 THEN 0::numeric(20,2)
			WHEN pb.refund_amount > 0 AND pb.credited_amount > 0 THEN
				GREATEST(
					pb.gross_principal - ROUND(pb.gross_principal * LEAST(GREATEST(pb.refund_amount / pb.credited_amount, 0), 1), 2),
					0
				)
			ELSE pb.gross_principal
		END)::numeric(20,2) AS principal_amount,
		COALESCE((
			SELECT SUM(iri.amount)
			FROM invoice_request_items iri
			JOIN invoice_requests ir ON ir.id = iri.request_id
			WHERE iri.order_kind = 'payment' AND iri.payment_order_id = pb.id AND ir.status = 'issued'
		), 0)::numeric(20,2) AS invoiced_amount,
		COALESCE((
			SELECT SUM(iri.amount)
			FROM invoice_request_items iri
			JOIN invoice_requests ir ON ir.id = iri.request_id
			WHERE iri.order_kind = 'payment' AND iri.payment_order_id = pb.id AND ir.status = 'pending'
		), 0)::numeric(20,2) AS pending_amount,
		pb.order_status,
		pb.provider_instance_id,
		pb.created_at
	FROM payment_base pb
),
shop_orders_calc AS (
	SELECT
		'shop:' || so.trade_no AS order_key,
		'shop'::text AS order_kind,
		NULL::bigint AS payment_order_id,
		so.trade_no AS shop_trade_no,
		so.trade_no AS order_no,
		'shop'::text AS order_source,
		'balance'::text AS order_type,
		'shop'::text AS payment_type,
		''::text AS plan_name,
		so.product_name,
		'CNY'::text AS currency,
		ROUND(so.amount, 2)::numeric(20,2) AS pay_amount,
		0::numeric(10,4) AS fee_rate,
		ROUND(so.credited_amount, 2)::numeric(20,2) AS credited_amount,
		ROUND(so.bonus_amount, 2)::numeric(20,2) AS bonus_amount,
		0::numeric(20,2) AS refund_amount,
		(CASE
			WHEN so.status = 'completed' THEN ROUND(GREATEST(so.credited_amount - so.bonus_amount, 0), 2)
			ELSE 0::numeric(20,2)
		END)::numeric(20,2) AS principal_amount,
		COALESCE((
			SELECT SUM(iri.amount)
			FROM invoice_request_items iri
			JOIN invoice_requests ir ON ir.id = iri.request_id
			WHERE iri.order_kind = 'shop' AND iri.shop_trade_no = so.trade_no AND ir.status = 'issued'
		), 0)::numeric(20,2) AS invoiced_amount,
		COALESCE((
			SELECT SUM(iri.amount)
			FROM invoice_request_items iri
			JOIN invoice_requests ir ON ir.id = iri.request_id
			WHERE iri.order_kind = 'shop' AND iri.shop_trade_no = so.trade_no AND ir.status = 'pending'
		), 0)::numeric(20,2) AS pending_amount,
		UPPER(so.status) AS order_status,
		''::text AS provider_instance_id,
		so.created_at
	FROM shop_orders so
	WHERE so.user_id = $1
),
combined AS (
	SELECT * FROM payment_orders_calc
	UNION ALL
	SELECT * FROM shop_orders_calc
),
scored AS (
	SELECT
		c.*,
		ROUND(GREATEST(c.principal_amount - c.invoiced_amount - c.pending_amount, 0), 2)::numeric(20,2) AS remaining_amount
	FROM combined c
)
`

	args := []any{userID}
	where := make([]string, 0, 3)

	switch params.Scope {
	case "invoiceable":
		where = append(where, "principal_amount > 0 AND remaining_amount > 0")
	case "invoiced":
		where = append(where, "(invoiced_amount > 0 OR pending_amount > 0)")
	case "pending":
		where = append(where, "order_status IN ('PENDING', 'PAID')")
	case "completed":
		where = append(where, "order_status IN ('COMPLETED', 'PARTIALLY_REFUNDED')")
	case "refunded":
		where = append(where, "order_status IN ('REFUND_REQUESTED', 'REFUND_PENDING', 'REFUNDED', 'PARTIALLY_REFUNDED', 'REFUND_FAILED')")
	case "failed":
		where = append(where, "order_status IN ('FAILED', 'CANCELLED', 'EXPIRED', 'MANUAL')")
	}

	if params.OrderKind != "" {
		args = append(args, params.OrderKind)
		where = append(where, fmt.Sprintf("order_kind = $%d", len(args)))
	}
	if params.Keyword != "" {
		args = append(args, "%"+params.Keyword+"%")
		where = append(where, fmt.Sprintf("(order_no ILIKE $%d OR product_name ILIKE $%d OR plan_name ILIKE $%d)", len(args), len(args), len(args)))
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	countQuery := baseCTE + "SELECT COUNT(*) FROM scored" + whereSQL
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count invoice orders: %w", err)
	}
	if total == 0 {
		return []*service.InvoiceOrderItem{}, 0, nil
	}

	listArgs := append(append([]any{}, args...), pageSize, offset)
	listQuery := baseCTE + fmt.Sprintf(`
SELECT
	order_key, order_kind, payment_order_id, shop_trade_no, order_no,
	order_source, order_type, payment_type, plan_name, product_name,
	currency, pay_amount, fee_rate, credited_amount, bonus_amount, refund_amount,
	principal_amount, invoiced_amount, pending_amount, remaining_amount,
	order_status, provider_instance_id, created_at
FROM scored%s
ORDER BY created_at DESC, order_key DESC
LIMIT $%d OFFSET $%d
`, whereSQL, len(args)+1, len(args)+2)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query invoice orders: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]*service.InvoiceOrderItem, 0, pageSize)
	for rows.Next() {
		item := &service.InvoiceOrderItem{}
		var paymentOrderID sql.NullInt64
		if err := rows.Scan(
			&item.OrderKey,
			&item.OrderKind,
			&paymentOrderID,
			&item.ShopTradeNo,
			&item.OrderNo,
			&item.OrderSource,
			&item.OrderType,
			&item.PaymentType,
			&item.PlanName,
			&item.ProductName,
			&item.Currency,
			&item.PayAmount,
			&item.FeeRate,
			&item.CreditedAmount,
			&item.BonusAmount,
			&item.RefundAmount,
			&item.PrincipalAmount,
			&item.InvoicedAmount,
			&item.PendingAmount,
			&item.RemainingAmount,
			&item.OrderStatus,
			&item.ProviderInstanceID,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan invoice order: %w", err)
		}
		if paymentOrderID.Valid {
			id := paymentOrderID.Int64
			item.PaymentOrderID = &id
		}
		classifyInvoiceOrder(item)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate invoice orders: %w", err)
	}
	return items, total, nil
}

func classifyInvoiceOrder(item *service.InvoiceOrderItem) {
	item.Invoiceable = item.PrincipalAmount > 0 && item.RemainingAmount > 0
	switch {
	case item.PrincipalAmount > 0 && item.RemainingAmount > 0 && item.InvoicedAmount == 0 && item.PendingAmount == 0:
		item.InvoiceStatus = "invoiceable"
	case item.PrincipalAmount > 0 && item.RemainingAmount > 0:
		item.InvoiceStatus = "partial_invoiced"
	case item.PrincipalAmount > 0 && item.PendingAmount > 0:
		item.InvoiceStatus = "pending_review"
	case item.PrincipalAmount > 0 && item.InvoicedAmount > 0:
		item.InvoiceStatus = "invoiced"
	default:
		item.InvoiceStatus = "not_invoiceable"
		switch {
		case item.OrderSource == "redeem":
			item.IneligibleReason = "redeem"
		case item.OrderStatus == "PENDING" || item.OrderStatus == "PAID":
			item.IneligibleReason = "unpaid"
		case item.OrderStatus == "REFUNDED":
			item.IneligibleReason = "refunded"
		case item.OrderStatus == "REFUND_REQUESTED" || item.OrderStatus == "REFUND_PENDING":
			item.IneligibleReason = "refunding"
		case item.OrderKind == "shop" && item.OrderStatus == "MANUAL":
			item.IneligibleReason = "manual_shop"
		case item.OrderStatus == "FAILED" || item.OrderStatus == "CANCELLED" || item.OrderStatus == "EXPIRED" || item.OrderStatus == "REFUND_FAILED":
			item.IneligibleReason = "failed"
		default:
			item.IneligibleReason = "zero_principal"
		}
	}
}

func (r *invoiceRepository) ListTitles(ctx context.Context, userID int64) ([]*service.InvoiceTitle, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, user_id, title_type, title_name, tax_id, email, is_default, created_at, updated_at
FROM invoice_titles
WHERE user_id = $1
ORDER BY is_default DESC, updated_at DESC, id DESC
`, userID)
	if err != nil {
		return nil, fmt.Errorf("list invoice titles: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := []*service.InvoiceTitle{}
	for rows.Next() {
		t := &service.InvoiceTitle{}
		if err := rows.Scan(&t.ID, &t.UserID, &t.TitleType, &t.TitleName, &t.TaxID, &t.Email, &t.IsDefault, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan invoice title: %w", err)
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (r *invoiceRepository) GetTitle(ctx context.Context, userID, id int64) (*service.InvoiceTitle, error) {
	t := &service.InvoiceTitle{}
	err := r.db.QueryRowContext(ctx, `
SELECT id, user_id, title_type, title_name, tax_id, email, is_default, created_at, updated_at
FROM invoice_titles
WHERE id = $1 AND user_id = $2
`, id, userID).Scan(&t.ID, &t.UserID, &t.TitleType, &t.TitleName, &t.TaxID, &t.Email, &t.IsDefault, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrInvoiceTitleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get invoice title: %w", err)
	}
	return t, nil
}

// A user may have no titles yet. Serialize title limits and default selection
// on the owner row, including titles saved from an invoice application.
func lockInvoiceTitleOwner(ctx context.Context, tx *sql.Tx, userID int64) error {
	var id int64
	return tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID).Scan(&id)
}

func (r *invoiceRepository) CreateTitle(ctx context.Context, userID int64, input service.InvoiceTitleInput, maxTitles int) (*service.InvoiceTitle, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockInvoiceTitleOwner(ctx, tx, userID); err != nil {
		return nil, err
	}

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM invoice_titles WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return nil, fmt.Errorf("count invoice titles: %w", err)
	}
	if count >= maxTitles {
		return nil, service.ErrInvoiceTitleLimit
	}
	isDefault := input.IsDefault || count == 0
	if isDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE invoice_titles SET is_default = FALSE, updated_at = NOW() WHERE user_id = $1 AND is_default = TRUE`, userID); err != nil {
			return nil, fmt.Errorf("clear default invoice title: %w", err)
		}
	}
	t := &service.InvoiceTitle{}
	err = tx.QueryRowContext(ctx, `
INSERT INTO invoice_titles (user_id, title_type, title_name, tax_id, email, is_default)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, user_id, title_type, title_name, tax_id, email, is_default, created_at, updated_at
`, userID, input.TitleType, input.TitleName, input.TaxID, input.Email, isDefault).
		Scan(&t.ID, &t.UserID, &t.TitleType, &t.TitleName, &t.TaxID, &t.Email, &t.IsDefault, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert invoice title: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return t, nil
}

func (r *invoiceRepository) UpdateTitle(ctx context.Context, userID, id int64, input service.InvoiceTitleInput) (*service.InvoiceTitle, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockInvoiceTitleOwner(ctx, tx, userID); err != nil {
		return nil, err
	}

	var existingID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM invoice_titles WHERE id = $1 AND user_id = $2 FOR UPDATE`, id, userID).Scan(&existingID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrInvoiceTitleNotFound
		}
		return nil, err
	}
	if input.IsDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE invoice_titles SET is_default = FALSE, updated_at = NOW() WHERE user_id = $1 AND id <> $2 AND is_default = TRUE`, userID, id); err != nil {
			return nil, err
		}
	}
	t := &service.InvoiceTitle{}
	err = tx.QueryRowContext(ctx, `
UPDATE invoice_titles
SET title_type = $3, title_name = $4, tax_id = $5, email = $6, is_default = $7, updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, title_type, title_name, tax_id, email, is_default, created_at, updated_at
`, id, userID, input.TitleType, input.TitleName, input.TaxID, input.Email, input.IsDefault).
		Scan(&t.ID, &t.UserID, &t.TitleType, &t.TitleName, &t.TaxID, &t.Email, &t.IsDefault, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update invoice title: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return t, nil
}

func (r *invoiceRepository) DeleteTitle(ctx context.Context, userID, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM invoice_titles WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete invoice title: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrInvoiceTitleNotFound
	}
	return nil
}

func (r *invoiceRepository) SetDefaultTitle(ctx context.Context, userID, id int64) (*service.InvoiceTitle, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockInvoiceTitleOwner(ctx, tx, userID); err != nil {
		return nil, err
	}

	var exists int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM invoice_titles WHERE id = $1 AND user_id = $2 FOR UPDATE`, id, userID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrInvoiceTitleNotFound
		}
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE invoice_titles SET is_default = FALSE, updated_at = NOW() WHERE user_id = $1 AND id <> $2 AND is_default = TRUE`, userID, id); err != nil {
		return nil, err
	}
	t := &service.InvoiceTitle{}
	err = tx.QueryRowContext(ctx, `
UPDATE invoice_titles SET is_default = TRUE, updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, title_type, title_name, tax_id, email, is_default, created_at, updated_at
`, id, userID).Scan(&t.ID, &t.UserID, &t.TitleType, &t.TitleName, &t.TaxID, &t.Email, &t.IsDefault, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return t, nil
}

type lockedInvoiceOrder struct {
	orderKind      string
	paymentOrderID *int64
	shopTradeNo    string
	orderNo        string
	currency       string
	principal      decimal.Decimal
}

// Lock source orders in a stable order and read reservations after acquiring the locks.
// Both application and issuance must see the latest refund state.
func lockInvoiceOrders(ctx context.Context, tx *sql.Tx, userID int64, items []service.InvoiceRequestOrderInput) (map[string]lockedInvoiceOrder, map[string]decimal.Decimal, error) {
	var paymentIDs []int64
	var shopTradeNos []string
	for _, it := range items {
		if it.OrderKind == service.InvoiceOrderKindPayment {
			paymentIDs = append(paymentIDs, it.PaymentOrderID)
		} else {
			shopTradeNos = append(shopTradeNos, it.ShopTradeNo)
		}
	}
	sort.Slice(paymentIDs, func(i, j int) bool { return paymentIDs[i] < paymentIDs[j] })
	sort.Strings(shopTradeNos)

	locked := make(map[string]lockedInvoiceOrder, len(items))

	if len(paymentIDs) > 0 {
		rows, err := tx.QueryContext(ctx, `
SELECT
	id,
	COALESCE(NULLIF(TRIM(out_trade_no), ''), '#' || id::text),
	COALESCE(NULLIF(TRIM(order_source), ''), 'payment'),
	status,
	amount::text,
	pay_amount::text,
	fee_rate::text,
	refund_amount::text,
	affiliate_principal::text,
	affiliate_fee::text,
	UPPER(COALESCE(
		NULLIF(TRIM(currency), ''),
		NULLIF(TRIM(affiliate_currency), ''),
		NULLIF(TRIM(provider_snapshot->>'currency'), ''),
		'CNY'
	))
FROM payment_orders
WHERE user_id = $1 AND id = ANY($2)
ORDER BY id
FOR UPDATE
`, userID, pq.Array(paymentIDs))
		if err != nil {
			return nil, nil, fmt.Errorf("lock payment orders: %w", err)
		}
		for rows.Next() {
			var (
				id                                                             int64
				orderNo, orderSource, status                                   string
				amountStr, payAmountStr, feeRateStr, refundAmountStr, currency string
				affPrincipalStr, affFeeStr                                     sql.NullString
			)
			if err := rows.Scan(
				&id, &orderNo, &orderSource, &status,
				&amountStr, &payAmountStr, &feeRateStr, &refundAmountStr,
				&affPrincipalStr, &affFeeStr, &currency,
			); err != nil {
				_ = rows.Close()
				return nil, nil, fmt.Errorf("scan locked payment order: %w", err)
			}
			amountDec, _ := decimal.NewFromString(amountStr)
			payAmountDec, _ := decimal.NewFromString(payAmountStr)
			feeRateDec, _ := decimal.NewFromString(feeRateStr)
			refundAmountDec, _ := decimal.NewFromString(refundAmountStr)
			var affPrincipalDec, affFeeDec *decimal.Decimal
			if affPrincipalStr.Valid {
				if d, err := decimal.NewFromString(affPrincipalStr.String); err == nil {
					affPrincipalDec = &d
				}
			}
			if affFeeStr.Valid {
				if d, err := decimal.NewFromString(affFeeStr.String); err == nil {
					affFeeDec = &d
				}
			}
			principal := service.ComputePaymentOrderPrincipal(
				orderSource, status,
				amountDec, payAmountDec, feeRateDec, refundAmountDec,
				affPrincipalDec, affFeeDec,
			)
			pid := id
			locked[fmt.Sprintf("payment:%d", id)] = lockedInvoiceOrder{
				orderKind:      service.InvoiceOrderKindPayment,
				paymentOrderID: &pid,
				orderNo:        orderNo,
				currency:       currency,
				principal:      principal,
			}
		}
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
		if err := rows.Close(); err != nil {
			return nil, nil, err
		}
	}

	if len(shopTradeNos) > 0 {
		rows, err := tx.QueryContext(ctx, `
SELECT trade_no, status, credited_amount::text, bonus_amount::text
FROM shop_orders
WHERE user_id = $1 AND trade_no = ANY($2)
ORDER BY trade_no
FOR UPDATE
`, userID, pq.Array(shopTradeNos))
		if err != nil {
			return nil, nil, fmt.Errorf("lock shop orders: %w", err)
		}
		for rows.Next() {
			var tradeNo, status, creditedStr, bonusStr string
			if err := rows.Scan(&tradeNo, &status, &creditedStr, &bonusStr); err != nil {
				_ = rows.Close()
				return nil, nil, fmt.Errorf("scan locked shop order: %w", err)
			}
			creditedDec, _ := decimal.NewFromString(creditedStr)
			bonusDec, _ := decimal.NewFromString(bonusStr)
			principal := service.ComputeShopOrderPrincipal(status, creditedDec, bonusDec)
			locked["shop:"+tradeNo] = lockedInvoiceOrder{
				orderKind:   service.InvoiceOrderKindShop,
				shopTradeNo: tradeNo,
				orderNo:     tradeNo,
				currency:    "CNY",
				principal:   principal,
			}
		}
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
		if err := rows.Close(); err != nil {
			return nil, nil, err
		}
	}

	usedByKey := make(map[string]decimal.Decimal, len(items))
	if len(paymentIDs) > 0 {
		rows, err := tx.QueryContext(ctx, `
SELECT iri.payment_order_id, COALESCE(SUM(iri.amount), 0)::text
FROM invoice_request_items iri
JOIN invoice_requests ir ON ir.id = iri.request_id
WHERE iri.order_kind = 'payment'
  AND iri.payment_order_id = ANY($1)
  AND ir.status IN ('pending', 'issued')
GROUP BY iri.payment_order_id
`, pq.Array(paymentIDs))
		if err != nil {
			return nil, nil, fmt.Errorf("sum payment invoiced amounts: %w", err)
		}
		for rows.Next() {
			var pid int64
			var sumStr string
			if err := rows.Scan(&pid, &sumStr); err != nil {
				_ = rows.Close()
				return nil, nil, err
			}
			sumDec, _ := decimal.NewFromString(sumStr)
			usedByKey[fmt.Sprintf("payment:%d", pid)] = sumDec.Round(2)
		}
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
		if err := rows.Close(); err != nil {
			return nil, nil, err
		}
	}
	if len(shopTradeNos) > 0 {
		rows, err := tx.QueryContext(ctx, `
SELECT iri.shop_trade_no, COALESCE(SUM(iri.amount), 0)::text
FROM invoice_request_items iri
JOIN invoice_requests ir ON ir.id = iri.request_id
WHERE iri.order_kind = 'shop'
  AND iri.shop_trade_no = ANY($1)
  AND ir.status IN ('pending', 'issued')
GROUP BY iri.shop_trade_no
`, pq.Array(shopTradeNos))
		if err != nil {
			return nil, nil, fmt.Errorf("sum shop invoiced amounts: %w", err)
		}
		for rows.Next() {
			var tradeNo, sumStr string
			if err := rows.Scan(&tradeNo, &sumStr); err != nil {
				_ = rows.Close()
				return nil, nil, err
			}
			sumDec, _ := decimal.NewFromString(sumStr)
			usedByKey["shop:"+tradeNo] = sumDec.Round(2)
		}
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
		if err := rows.Close(); err != nil {
			return nil, nil, err
		}
	}

	return locked, usedByKey, nil
}

func (r *invoiceRepository) CreateRequest(
	ctx context.Context,
	user *service.User,
	requestNo string,
	input service.InvoiceCreateRequestInput,
	minAmount decimal.Decimal,
	maxTitles int,
) (*service.InvoiceRequest, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, usedByKey, err := lockInvoiceOrders(ctx, tx, user.ID, input.Items)
	if err != nil {
		return nil, err
	}

	type resolvedItem struct {
		locked lockedInvoiceOrder
		amount decimal.Decimal
	}
	resolved := make([]resolvedItem, 0, len(input.Items))
	total := decimal.Zero
	currency := ""

	for _, it := range input.Items {
		var key string
		if it.OrderKind == service.InvoiceOrderKindPayment {
			key = fmt.Sprintf("payment:%d", it.PaymentOrderID)
		} else {
			key = "shop:" + it.ShopTradeNo
		}
		ord, ok := locked[key]
		if !ok || !ord.principal.IsPositive() {
			return nil, service.ErrInvoiceOrderUnavailable
		}
		if currency == "" {
			currency = ord.currency
		} else if currency != ord.currency {
			return nil, service.ErrInvoiceCurrencyMismatch
		}
		used := usedByKey[key]
		remaining := ord.principal.Sub(used).Round(2)
		reqAmt := decimal.NewFromFloat(it.Amount).Round(2)
		if !remaining.IsPositive() || reqAmt.GreaterThan(remaining) {
			return nil, service.InvoiceErrWithMessage(service.ErrInvoiceAmountExceeded,
				fmt.Sprintf("订单 %s 剩余可开票金额不足（剩余 %s）", ord.orderNo, remaining.StringFixed(2)),
			)
		}
		total = total.Add(reqAmt)
		resolved = append(resolved, resolvedItem{locked: ord, amount: reqAmt})
	}

	if total.LessThan(minAmount) {
		return nil, service.InvoiceErrWithMessage(service.ErrInvoiceBelowMinAmount,
			fmt.Sprintf("单次开票金额不能低于 %s", minAmount.StringFixed(2)),
		)
	}

	var titleID sql.NullInt64
	if input.TitleID != nil && *input.TitleID > 0 {
		var owned int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM invoice_titles WHERE id = $1 AND user_id = $2 FOR KEY SHARE`, *input.TitleID, user.ID).Scan(&owned)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrInvoiceTitleNotFound
		}
		if err != nil {
			return nil, err
		}
		titleID = sql.NullInt64{Int64: owned, Valid: true}
	} else if input.SaveTitle {
		if err := lockInvoiceTitleOwner(ctx, tx, user.ID); err != nil {
			return nil, err
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM invoice_titles WHERE user_id = $1`, user.ID).Scan(&count); err != nil {
			return nil, err
		}
		if count >= maxTitles {
			return nil, service.ErrInvoiceTitleLimit
		}
		if err := tx.QueryRowContext(ctx, `
INSERT INTO invoice_titles (user_id, title_type, title_name, tax_id, email, is_default)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id
`, user.ID, input.TitleType, input.TitleName, input.TaxID, input.RecipientEmail, count == 0).Scan(&titleID); err != nil {
			return nil, err
		}
	}

	req := &service.InvoiceRequest{}
	var scannedTitleID, scannedReviewedBy sql.NullInt64
	var scannedReviewedAt, scannedEmailSentAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
INSERT INTO invoice_requests (
	request_no, user_id, user_email, user_name, title_id,
	title_type, title_name, tax_id, recipient_email,
	currency, total_amount, status, user_remark
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'pending', $12)
RETURNING
	id, request_no, user_id, user_email, user_name, title_id,
	title_type, title_name, tax_id, recipient_email,
	currency, total_amount, status, user_remark,
	invoice_no, file_path, file_name, file_content_type, file_size,
	download_url, admin_remark, reject_reason,
	reviewed_by, reviewed_at, email_sent_at, email_error, created_at, updated_at
`,
		requestNo, user.ID, user.Email, user.Username, titleID,
		input.TitleType, input.TitleName, input.TaxID, input.RecipientEmail,
		currency, total.StringFixed(2), input.UserRemark,
	).Scan(
		&req.ID, &req.RequestNo, &req.UserID, &req.UserEmail, &req.UserName, &scannedTitleID,
		&req.TitleType, &req.TitleName, &req.TaxID, &req.RecipientEmail,
		&req.Currency, &req.TotalAmount, &req.Status, &req.UserRemark,
		&req.InvoiceNo, &req.FilePath, &req.FileName, &req.FileContentType, &req.FileSize,
		&req.DownloadURL, &req.AdminRemark, &req.RejectReason,
		&scannedReviewedBy, &scannedReviewedAt, &scannedEmailSentAt, &req.EmailError,
		&req.CreatedAt, &req.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert invoice request: %w", err)
	}
	hydrateInvoiceRequestNullables(req, scannedTitleID, scannedReviewedBy, scannedReviewedAt, scannedEmailSentAt)

	req.Items = make([]service.InvoiceRequestItem, 0, len(resolved))
	for _, item := range resolved {
		var pid sql.NullInt64
		var tradeNo sql.NullString
		if item.locked.orderKind == service.InvoiceOrderKindPayment {
			pid = sql.NullInt64{Int64: *item.locked.paymentOrderID, Valid: true}
		} else {
			tradeNo = sql.NullString{String: item.locked.shopTradeNo, Valid: true}
		}
		var inserted service.InvoiceRequestItem
		var outPID sql.NullInt64
		var outTradeNo sql.NullString
		if err := tx.QueryRowContext(ctx, `
INSERT INTO invoice_request_items (request_id, order_kind, payment_order_id, shop_trade_no, order_no, currency, amount)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, request_id, order_kind, payment_order_id, shop_trade_no, order_no, currency, amount, created_at
`, req.ID, item.locked.orderKind, pid, tradeNo, item.locked.orderNo, item.locked.currency, item.amount.StringFixed(2)).
			Scan(&inserted.ID, &inserted.RequestID, &inserted.OrderKind, &outPID, &outTradeNo, &inserted.OrderNo, &inserted.Currency, &inserted.Amount, &inserted.CreatedAt); err != nil {
			return nil, fmt.Errorf("insert invoice request item: %w", err)
		}
		if outPID.Valid {
			v := outPID.Int64
			inserted.PaymentOrderID = &v
		}
		if outTradeNo.Valid {
			inserted.ShopTradeNo = outTradeNo.String
		}
		req.Items = append(req.Items, inserted)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return req, nil
}

func (r *invoiceRepository) ListRequests(ctx context.Context, params service.InvoiceRequestListParams) ([]*service.InvoiceRequest, int64, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	args := make([]any, 0, 5)
	where := make([]string, 0, 3)

	if params.UserID > 0 {
		args = append(args, params.UserID)
		where = append(where, fmt.Sprintf("r.user_id = $%d", len(args)))
	}
	if params.Status != "" {
		args = append(args, params.Status)
		where = append(where, fmt.Sprintf("r.status = $%d", len(args)))
	}
	if params.Keyword != "" {
		args = append(args, "%"+params.Keyword+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf(`(
			r.request_no ILIKE $%d OR
			r.user_email ILIKE $%d OR
			r.user_name ILIKE $%d OR
			r.title_name ILIKE $%d OR
			r.tax_id ILIKE $%d OR
			r.invoice_no ILIKE $%d OR
			EXISTS (SELECT 1 FROM invoice_request_items i WHERE i.request_id = r.id AND i.order_no ILIKE $%d)
		)`, idx, idx, idx, idx, idx, idx, idx))
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM invoice_requests r"+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count invoice requests: %w", err)
	}
	if total == 0 {
		return []*service.InvoiceRequest{}, 0, nil
	}

	listArgs := append(append([]any{}, args...), pageSize, offset)
	query := fmt.Sprintf(`
SELECT
	r.id, r.request_no, r.user_id, r.user_email, r.user_name, r.title_id,
	r.title_type, r.title_name, r.tax_id, r.recipient_email,
	r.currency, r.total_amount, r.status, r.user_remark,
	r.invoice_no, r.file_path, r.file_name, r.file_content_type, r.file_size,
	r.download_url, r.admin_remark, r.reject_reason,
	r.reviewed_by, r.reviewed_at, r.email_sent_at, r.email_error, r.created_at, r.updated_at
FROM invoice_requests r%s
ORDER BY r.created_at DESC, r.id DESC
LIMIT $%d OFFSET $%d
`, whereSQL, len(args)+1, len(args)+2)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list invoice requests: %w", err)
	}
	defer func() { _ = rows.Close() }()

	results := make([]*service.InvoiceRequest, 0, pageSize)
	ids := make([]int64, 0, pageSize)
	byID := make(map[int64]*service.InvoiceRequest, pageSize)

	for rows.Next() {
		req, err := scanInvoiceRequestRow(rows)
		if err != nil {
			return nil, 0, err
		}
		req.Items = []service.InvoiceRequestItem{}
		results = append(results, req)
		ids = append(ids, req.ID)
		byID[req.ID] = req
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if err := loadInvoiceItems(ctx, r.db, ids, byID); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

func (r *invoiceRepository) GetRequest(ctx context.Context, id int64) (*service.InvoiceRequest, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT
	id, request_no, user_id, user_email, user_name, title_id,
	title_type, title_name, tax_id, recipient_email,
	currency, total_amount, status, user_remark,
	invoice_no, file_path, file_name, file_content_type, file_size,
	download_url, admin_remark, reject_reason,
	reviewed_by, reviewed_at, email_sent_at, email_error, created_at, updated_at
FROM invoice_requests
WHERE id = $1
`, id)
	req, err := scanInvoiceRequestRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrInvoiceNotFound
	}
	if err != nil {
		return nil, err
	}
	req.Items = []service.InvoiceRequestItem{}
	if err := loadInvoiceItems(ctx, r.db, []int64{req.ID}, map[int64]*service.InvoiceRequest{req.ID: req}); err != nil {
		return nil, err
	}
	return req, nil
}

func (r *invoiceRepository) CancelRequest(ctx context.Context, userID, id int64) (*service.InvoiceRequest, error) {
	row := r.db.QueryRowContext(ctx, `
UPDATE invoice_requests
SET status = 'cancelled', updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND status = 'pending'
RETURNING
	id, request_no, user_id, user_email, user_name, title_id,
	title_type, title_name, tax_id, recipient_email,
	currency, total_amount, status, user_remark,
	invoice_no, file_path, file_name, file_content_type, file_size,
	download_url, admin_remark, reject_reason,
	reviewed_by, reviewed_at, email_sent_at, email_error, created_at, updated_at
`, id, userID)
	req, err := scanInvoiceRequestRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		var status string
		checkErr := r.db.QueryRowContext(ctx, `SELECT status FROM invoice_requests WHERE id = $1 AND user_id = $2`, id, userID).Scan(&status)
		if errors.Is(checkErr, sql.ErrNoRows) {
			return nil, service.ErrInvoiceNotFound
		}
		if checkErr != nil {
			return nil, checkErr
		}
		return nil, service.InvoiceErrWithMessage(service.ErrInvoiceStatusConflict, "仅待审核的申请可以撤回")
	}
	if err != nil {
		return nil, err
	}
	req.Items = []service.InvoiceRequestItem{}
	if err := loadInvoiceItems(ctx, r.db, []int64{req.ID}, map[int64]*service.InvoiceRequest{req.ID: req}); err != nil {
		return nil, err
	}
	return req, nil
}

func (r *invoiceRepository) AdminStats(ctx context.Context) (service.AdminInvoiceStats, error) {
	stats := service.AdminInvoiceStats{PendingByCurrency: map[string]float64{}, IssuedByCurrency: map[string]float64{}}
	rows, err := r.db.QueryContext(ctx, `SELECT status, currency, COUNT(*), SUM(total_amount)
FROM invoice_requests GROUP BY status, currency`)
	if err != nil {
		return stats, err
	}
	defer rows.Close()
	for rows.Next() {
		var status, currency string
		var count int64
		var amount float64
		if err := rows.Scan(&status, &currency, &count, &amount); err != nil {
			return stats, err
		}
		switch status {
		case service.InvoiceStatusPending:
			stats.PendingCount += count
			stats.PendingByCurrency[currency] = amount
		case service.InvoiceStatusIssued:
			stats.IssuedCount += count
			stats.IssuedByCurrency[currency] = amount
		case service.InvoiceStatusRejected:
			stats.RejectedCount += count
		case service.InvoiceStatusCancelled:
			stats.CancelledCount += count
		}
	}
	return stats, rows.Err()
}

func (r *invoiceRepository) AdminIssue(
	ctx context.Context,
	id, adminID int64,
	invoiceNo, downloadURL, adminRemark string,
	file *service.InvoiceFileMeta,
) (*service.InvoiceRequest, error) {
	var filePath, fileName, contentType string
	var fileSize int64
	if file != nil {
		filePath = file.FilePath
		fileName = file.FileName
		contentType = file.ContentType
		fileSize = file.FileSize
	}
	// Request items are immutable. The conditional UPDATE below arbitrates a
	// concurrent cancellation, rejection or second issuance.
	pending, err := r.GetRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	if pending.Status != service.InvoiceStatusPending {
		return nil, service.ErrInvoiceStatusConflict
	}
	items := make([]service.InvoiceRequestOrderInput, 0, len(pending.Items))
	for _, item := range pending.Items {
		input := service.InvoiceRequestOrderInput{OrderKind: item.OrderKind, ShopTradeNo: item.ShopTradeNo}
		if item.PaymentOrderID != nil {
			input.PaymentOrderID = *item.PaymentOrderID
		}
		items = append(items, input)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	locked, reserved, err := lockInvoiceOrders(ctx, tx, pending.UserID, items)
	if err != nil {
		return nil, err
	}
	if len(locked) == 0 || len(locked) != len(items) {
		return nil, service.ErrInvoiceOrderUnavailable
	}
	for key, order := range locked {
		if order.currency != pending.Currency {
			return nil, service.ErrInvoiceCurrencyMismatch
		}
		// The reservation already includes this pending request.
		if !order.principal.IsPositive() || reserved[key].GreaterThan(order.principal) {
			return nil, service.InvoiceErrWithMessage(service.ErrInvoiceAmountExceeded, "订单状态或可开票金额已变化，请重新核对并驳回超额申请")
		}
	}
	row := tx.QueryRowContext(ctx, `
UPDATE invoice_requests
SET
	status = 'issued',
	invoice_no = $3,
	file_path = $4,
	file_name = $5,
	file_content_type = $6,
	file_size = $7,
	download_url = $8,
	admin_remark = $9,
	reject_reason = '',
	reviewed_by = $2,
	reviewed_at = NOW(),
	updated_at = NOW()
WHERE id = $1 AND status = 'pending'
RETURNING
	id, request_no, user_id, user_email, user_name, title_id,
	title_type, title_name, tax_id, recipient_email,
	currency, total_amount, status, user_remark,
	invoice_no, file_path, file_name, file_content_type, file_size,
	download_url, admin_remark, reject_reason,
	reviewed_by, reviewed_at, email_sent_at, email_error, created_at, updated_at
`, id, adminID, invoiceNo, filePath, fileName, contentType, fileSize, downloadURL, adminRemark)
	req, err := scanInvoiceRequestRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrInvoiceStatusConflict
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	req.Items = pending.Items
	return req, nil
}

func (r *invoiceRepository) AdminUpdateDelivery(
	ctx context.Context,
	id, adminID int64,
	invoiceNo, downloadURL, adminRemark string,
	file *service.InvoiceFileMeta,
	removeFile bool,
) (*service.InvoiceRequest, string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = tx.Rollback() }()

	var status, oldFilePath, oldFileName, oldContentType string
	var oldFileSize int64
	err = tx.QueryRowContext(ctx, `
SELECT status, file_path, file_name, file_content_type, file_size
FROM invoice_requests
WHERE id = $1
FOR UPDATE
`, id).Scan(&status, &oldFilePath, &oldFileName, &oldContentType, &oldFileSize)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", service.ErrInvoiceNotFound
	}
	if err != nil {
		return nil, "", err
	}
	if status != service.InvoiceStatusIssued {
		return nil, "", service.InvoiceErrWithMessage(service.ErrInvoiceStatusConflict, "仅已开票记录支持更新交付信息")
	}

	nextFilePath := oldFilePath
	nextFileName := oldFileName
	nextContentType := oldContentType
	nextFileSize := oldFileSize
	if removeFile {
		nextFilePath, nextFileName, nextContentType, nextFileSize = "", "", "", 0
	}
	if file != nil {
		nextFilePath = file.FilePath
		nextFileName = file.FileName
		nextContentType = file.ContentType
		nextFileSize = file.FileSize
	}

	if nextFilePath == "" && invoiceNo == "" && downloadURL == "" {
		return nil, "", service.ErrInvoiceDeliveryRequired
	}
	row := tx.QueryRowContext(ctx, `
UPDATE invoice_requests
SET
	invoice_no = $3,
	file_path = $4,
	file_name = $5,
	file_content_type = $6,
	file_size = $7,
	download_url = $8,
	admin_remark = $9,
	reviewed_by = $2,
	updated_at = NOW()
WHERE id = $1 AND status = 'issued'
RETURNING
	id, request_no, user_id, user_email, user_name, title_id,
	title_type, title_name, tax_id, recipient_email,
	currency, total_amount, status, user_remark,
	invoice_no, file_path, file_name, file_content_type, file_size,
	download_url, admin_remark, reject_reason,
	reviewed_by, reviewed_at, email_sent_at, email_error, created_at, updated_at
`, id, adminID, invoiceNo, nextFilePath, nextFileName, nextContentType, nextFileSize, downloadURL, adminRemark)
	req, err := scanInvoiceRequestRow(row)
	if err != nil {
		return nil, "", err
	}
	req.Items = []service.InvoiceRequestItem{}
	if err := loadInvoiceItems(ctx, tx, []int64{req.ID}, map[int64]*service.InvoiceRequest{req.ID: req}); err != nil {
		return nil, "", err
	}
	if err := tx.Commit(); err != nil {
		return nil, "", err
	}
	return req, oldFilePath, nil
}

func (r *invoiceRepository) AdminReject(ctx context.Context, id, adminID int64, reason string) (*service.InvoiceRequest, error) {
	row := r.db.QueryRowContext(ctx, `
UPDATE invoice_requests
SET
	status = 'rejected',
	reject_reason = $3,
	reviewed_by = $2,
	reviewed_at = NOW(),
	updated_at = NOW()
WHERE id = $1 AND status = 'pending'
RETURNING
	id, request_no, user_id, user_email, user_name, title_id,
	title_type, title_name, tax_id, recipient_email,
	currency, total_amount, status, user_remark,
	invoice_no, file_path, file_name, file_content_type, file_size,
	download_url, admin_remark, reject_reason,
	reviewed_by, reviewed_at, email_sent_at, email_error, created_at, updated_at
`, id, adminID, reason)
	req, err := scanInvoiceRequestRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		var status string
		checkErr := r.db.QueryRowContext(ctx, `SELECT status FROM invoice_requests WHERE id = $1`, id).Scan(&status)
		if errors.Is(checkErr, sql.ErrNoRows) {
			return nil, service.ErrInvoiceNotFound
		}
		if checkErr != nil {
			return nil, checkErr
		}
		return nil, service.InvoiceErrWithMessage(service.ErrInvoiceStatusConflict, "该申请已被处理，请刷新列表")
	}
	if err != nil {
		return nil, err
	}
	req.Items = []service.InvoiceRequestItem{}
	if err := loadInvoiceItems(ctx, r.db, []int64{req.ID}, map[int64]*service.InvoiceRequest{req.ID: req}); err != nil {
		return nil, err
	}
	return req, nil
}

func (r *invoiceRepository) RecordEmailStatus(ctx context.Context, id int64, sentAt *time.Time, emailErr string) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE invoice_requests
SET email_sent_at = COALESCE($2, email_sent_at), email_error = $3, updated_at = NOW()
WHERE id = $1
`, id, sentAt, emailErr)
	return err
}

func loadInvoiceItems(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, ids []int64, byID map[int64]*service.InvoiceRequest) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.QueryContext(ctx, `
SELECT id, request_id, order_kind, payment_order_id, shop_trade_no, order_no, currency, amount, created_at
FROM invoice_request_items
WHERE request_id = ANY($1)
ORDER BY id ASC
`, pq.Array(ids))
	if err != nil {
		return fmt.Errorf("load invoice request items: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var item service.InvoiceRequestItem
		var pid sql.NullInt64
		var tradeNo sql.NullString
		if err := rows.Scan(&item.ID, &item.RequestID, &item.OrderKind, &pid, &tradeNo, &item.OrderNo, &item.Currency, &item.Amount, &item.CreatedAt); err != nil {
			return fmt.Errorf("scan invoice request item: %w", err)
		}
		if pid.Valid {
			v := pid.Int64
			item.PaymentOrderID = &v
		}
		if tradeNo.Valid {
			item.ShopTradeNo = tradeNo.String
		}
		if parent, ok := byID[item.RequestID]; ok {
			parent.Items = append(parent.Items, item)
		}
	}
	return rows.Err()
}

type invoiceRowScanner interface {
	Scan(dest ...any) error
}

func scanInvoiceRequestRow(scanner invoiceRowScanner) (*service.InvoiceRequest, error) {
	req := &service.InvoiceRequest{}
	var titleID, reviewedBy sql.NullInt64
	var reviewedAt, emailSentAt sql.NullTime
	err := scanner.Scan(
		&req.ID, &req.RequestNo, &req.UserID, &req.UserEmail, &req.UserName, &titleID,
		&req.TitleType, &req.TitleName, &req.TaxID, &req.RecipientEmail,
		&req.Currency, &req.TotalAmount, &req.Status, &req.UserRemark,
		&req.InvoiceNo, &req.FilePath, &req.FileName, &req.FileContentType, &req.FileSize,
		&req.DownloadURL, &req.AdminRemark, &req.RejectReason,
		&reviewedBy, &reviewedAt, &emailSentAt, &req.EmailError,
		&req.CreatedAt, &req.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	hydrateInvoiceRequestNullables(req, titleID, reviewedBy, reviewedAt, emailSentAt)
	return req, nil
}

func hydrateInvoiceRequestNullables(req *service.InvoiceRequest, titleID, reviewedBy sql.NullInt64, reviewedAt, emailSentAt sql.NullTime) {
	if titleID.Valid {
		v := titleID.Int64
		req.TitleID = &v
	}
	if reviewedBy.Valid {
		v := reviewedBy.Int64
		req.ReviewedBy = &v
	}
	if reviewedAt.Valid {
		t := reviewedAt.Time
		req.ReviewedAt = &t
	}
	if emailSentAt.Valid {
		t := emailSentAt.Time
		req.EmailSentAt = &t
	}
	req.HasFile = strings.TrimSpace(req.FilePath) != ""
}
