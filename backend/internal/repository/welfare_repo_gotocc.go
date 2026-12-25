package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	dbent "github.com/LuckyKuang/sub2api-plus/ent"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/lib/pq"
)

type welfareRepository struct{ client *dbent.Client }

func NewWelfareRepository(client *dbent.Client) service.WelfareRepository {
	return &welfareRepository{client: client}
}

func welfareError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrWelfareNotFound
	}
	var dbErr *pq.Error
	if errors.As(err, &dbErr) {
		switch dbErr.Code {
		case "23P01":
			return service.ErrWelfareOverlap
		case "23503":
			return service.ErrWelfareHasClaims
		}
	}
	return err
}

func (r *welfareRepository) Stats(ctx context.Context, now time.Time) (service.AdminWelfareStats, int64, error) {
	var stats service.AdminWelfareStats
	var total int64
	err := scanSingleRow(ctx, r.client, `
 SELECT (SELECT COUNT(*) FROM welfare_packs), (SELECT COUNT(*) FROM welfare_packs WHERE opens_at <= $1),
        (SELECT COUNT(*) FROM welfare_claims), (SELECT COUNT(DISTINCT user_id) FROM welfare_claims),
        COALESCE(SUM(c.value),0),COALESCE(SUM(c.value) FILTER(WHERE c.used_at IS NOT NULL),0)
 FROM welfare_claim_codes wc JOIN redeem_codes c ON c.id=wc.redeem_code_id`, []any{now},
		&total, &stats.OpenedCount, &stats.ClaimedCount, &stats.UserCount, &stats.TotalAmount, &stats.RedeemedAmount)
	return stats, total, err
}

// 先分页，再关联本人的记录和兑换码。翻倍码不增加领取份数。
func (r *welfareRepository) UserPacks(ctx context.Context, userID int64, now time.Time, history bool, offset, limit int) ([]service.WelfarePack, int64, error) {
	var total int64
	order := `ORDER BY closes_at <= $1, CASE WHEN closes_at > $1 THEN opens_at END, closes_at DESC`
	if history {
		if err := scanSingleRow(ctx, r.client, `SELECT COUNT(*) FROM welfare_packs WHERE closes_at <= $1`, []any{now}, &total); err != nil {
			return nil, 0, err
		}
		order = `WHERE closes_at <= $1 ORDER BY closes_at DESC`
	}
	rows, err := r.client.QueryContext(ctx, `
 WITH page AS (SELECT * FROM welfare_packs `+order+` LIMIT $2 OFFSET $3)
 SELECT p.id,p.issue_no,p.title,p.amount,p.total_count,p.opens_at,p.closes_at,p.double_chance>0,p.require_recharge,
        p.total_count-(SELECT COUNT(*) FROM welfare_claims WHERE pack_id=p.id),
        w.claimed_at,w.doubled,c.code,c.value,c.used_at
 FROM page p LEFT JOIN welfare_claims w ON w.pack_id=p.id AND w.user_id=$4
 LEFT JOIN welfare_claim_codes wc ON wc.claim_id=w.id LEFT JOIN redeem_codes c ON c.id=wc.redeem_code_id
 ORDER BY p.closes_at DESC,c.id`, now, limit, offset, userID)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := []service.WelfarePack{}
	for rows.Next() {
		var p service.WelfarePack
		var at, usedAt *time.Time
		var doubled *bool
		var code *string
		var amount *float64
		if err := rows.Scan(&p.ID, &p.IssueNo, &p.Title, &p.Amount, &p.TotalCount, &p.OpensAt, &p.ClosesAt, &p.DoubleEnabled, &p.RequireRecharge, &p.RemainingCount, &at, &doubled, &code, &amount, &usedAt); err != nil {
			return nil, 0, err
		}
		if len(items) == 0 || items[len(items)-1].ID != p.ID {
			p.Status = p.StatusAt(now)
			if at != nil {
				p.Claim = &service.WelfareClaim{ClaimedAt: *at, Doubled: *doubled}
			}
			items = append(items, p)
		}
		if code != nil {
			claim := items[len(items)-1].Claim
			claim.Codes = append(claim.Codes, service.WelfareCode{Code: *code, Amount: *amount, Used: usedAt != nil, UsedAt: usedAt})
			claim.TotalAmount = service.QuantizeUsageBillingAmount(claim.TotalAmount + *amount)
		}
	}
	return items, total, rows.Err()
}

func (r *welfareRepository) AdminPacks(ctx context.Context, id int64, now time.Time, offset, limit int) ([]service.AdminWelfarePack, error) {
	rows, err := clientFromContext(ctx, r.client).QueryContext(ctx, `
 SELECT p.id,p.issue_no,p.title,p.amount,p.total_count,p.opens_at,p.closes_at,p.double_chance,p.require_recharge,p.created_at,p.updated_at,
        s.claimed,s.doubled,s.sent,s.redeemed
 FROM (SELECT * FROM welfare_packs WHERE $1::bigint=0 OR id=$1 ORDER BY issue_no DESC LIMIT $2 OFFSET $3) p
 CROSS JOIN LATERAL (
   SELECT COUNT(DISTINCT w.id) claimed, COUNT(DISTINCT w.id) FILTER(WHERE w.doubled) doubled,
          COALESCE(SUM(c.value),0) sent,COALESCE(SUM(c.value) FILTER(WHERE c.used_at IS NOT NULL),0) redeemed
   FROM welfare_claims w JOIN welfare_claim_codes wc ON wc.claim_id=w.id JOIN redeem_codes c ON c.id=wc.redeem_code_id
   WHERE w.pack_id=p.id
 ) s ORDER BY p.issue_no DESC`, id, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []service.AdminWelfarePack{}
	for rows.Next() {
		var p service.AdminWelfarePack
		if err := rows.Scan(&p.ID, &p.IssueNo, &p.Title, &p.Amount, &p.TotalCount, &p.OpensAt, &p.ClosesAt, &p.DoubleChance, &p.RequireRecharge, &p.CreatedAt, &p.UpdatedAt, &p.ClaimedCount, &p.DoubledCount, &p.SentAmount, &p.RedeemedAmount); err != nil {
			return nil, err
		}
		p.Status = p.StatusAt(now)
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *welfareRepository) Claims(ctx context.Context, packID int64, offset, limit int) ([]service.AdminWelfareClaim, int64, error) {
	var total int64
	if err := scanSingleRow(ctx, r.client, `SELECT (SELECT COUNT(*) FROM welfare_claims WHERE pack_id=p.id) FROM welfare_packs p WHERE p.id=$1`, []any{packID}, &total); err != nil {
		return nil, 0, welfareError(err)
	}
	rows, err := r.client.QueryContext(ctx, `
 WITH page AS (SELECT * FROM welfare_claims WHERE pack_id=$1 ORDER BY id DESC LIMIT $2 OFFSET $3)
 SELECT w.id,w.user_id,u.email,u.username,w.claimed_at,w.doubled,c.code,c.value,c.used_at,c.used_by
 FROM page w JOIN users u ON u.id=w.user_id JOIN welfare_claim_codes wc ON wc.claim_id=w.id
 JOIN redeem_codes c ON c.id=wc.redeem_code_id ORDER BY w.id DESC,c.id`, packID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := []service.AdminWelfareClaim{}
	for rows.Next() {
		var w service.AdminWelfareClaim
		var c service.AdminWelfareCode
		if err := rows.Scan(&w.ID, &w.UserID, &w.UserEmail, &w.Username, &w.ClaimedAt, &w.Doubled, &c.Code, &c.Amount, &c.UsedAt, &c.UsedBy); err != nil {
			return nil, 0, err
		}
		if len(items) == 0 || items[len(items)-1].ID != w.ID {
			items = append(items, w)
		}
		claim := &items[len(items)-1]
		c.Used = c.UsedAt != nil
		claim.Codes = append(claim.Codes, c)
		claim.TotalAmount = service.QuantizeUsageBillingAmount(claim.TotalAmount + c.Amount)
		if c.Used {
			claim.UsedAmount = service.QuantizeUsageBillingAmount(claim.UsedAmount + c.Amount)
		}
	}
	return items, total, rows.Err()
}

func (r *welfareRepository) Save(ctx context.Context, id int64, in service.WelfareInput) (int64, error) {
	client := clientFromContext(ctx, r.client)
	args := []any{in.Title, in.Amount, in.TotalCount, in.DoubleChance, in.RequireRecharge, in.OpensAt, in.ClosesAt}
	if id == 0 {
		// 串行分配期号。时段交集由数据库的排斥约束统一判定。
		if _, err := client.ExecContext(ctx, `LOCK TABLE welfare_packs IN SHARE ROW EXCLUSIVE MODE`); err != nil {
			return 0, err
		}
		err := scanSingleRow(ctx, client, `INSERT INTO welfare_packs(issue_no,title,amount,total_count,double_chance,require_recharge,opens_at,closes_at)
   SELECT COALESCE(MAX(issue_no),0)+1,$1,$2,$3,$4,$5,$6,$7 FROM welfare_packs RETURNING id`, args, &id)
		return id, welfareError(err)
	}
	p, err := r.LockPack(ctx, id)
	if err != nil {
		return 0, err
	}
	if in.TotalCount < p.ClaimedCount {
		return 0, service.ErrWelfareCountBelowClaimed
	}
	_, err = client.ExecContext(ctx, `UPDATE welfare_packs SET title=$1,amount=$2,total_count=$3,double_chance=$4,require_recharge=$5,opens_at=$6,closes_at=$7,updated_at=NOW() WHERE id=$8`, append(args, id)...)
	return id, welfareError(err)
}

func (r *welfareRepository) Delete(ctx context.Context, id int64) error {
	return welfareError(scanSingleRow(ctx, r.client, `DELETE FROM welfare_packs WHERE id=$1 RETURNING id`, []any{id}, &id))
}

func (r *welfareRepository) LockPack(ctx context.Context, id int64) (*service.AdminWelfarePack, error) {
	client := clientFromContext(ctx, r.client)
	var p service.AdminWelfarePack
	err := scanSingleRow(ctx, client, `SELECT id,issue_no,title,amount,total_count,opens_at,closes_at,double_chance,require_recharge FROM welfare_packs WHERE id=$1 FOR UPDATE`, []any{id}, &p.ID, &p.IssueNo, &p.Title, &p.Amount, &p.TotalCount, &p.OpensAt, &p.ClosesAt, &p.DoubleChance, &p.RequireRecharge)
	if err != nil {
		return nil, welfareError(err)
	}
	// 独立语句取得锁等待期间已经提交的记录。
	err = scanSingleRow(ctx, client, `SELECT COUNT(*) FROM welfare_claims WHERE pack_id=$1`, []any{id}, &p.ClaimedCount)
	return &p, err
}

func (r *welfareRepository) Claimed(ctx context.Context, packID, userID int64) (bool, error) {
	var claimed bool
	err := scanSingleRow(ctx, clientFromContext(ctx, r.client), `SELECT EXISTS(SELECT 1 FROM welfare_claims WHERE pack_id=$1 AND user_id=$2)`, []any{packID, userID}, &claimed)
	return claimed, err
}

func (r *welfareRepository) InsertClaim(ctx context.Context, packID, userID int64, claim service.WelfareClaim) error {
	client := clientFromContext(ctx, r.client)
	var id int64
	if err := scanSingleRow(ctx, client, `INSERT INTO welfare_claims(pack_id,user_id,doubled,claimed_at) VALUES($1,$2,$3,$4) RETURNING id`, []any{packID, userID, claim.Doubled, claim.ClaimedAt}, &id); err != nil {
		return err
	}
	for _, code := range claim.Codes {
		if _, err := client.ExecContext(ctx, `WITH issued AS (
     INSERT INTO redeem_codes(code,type,value,created_at) VALUES($1,$2,$3,$4) RETURNING id
    ) INSERT INTO welfare_claim_codes(claim_id,redeem_code_id) SELECT $5,id FROM issued`, code.Code, service.RedeemTypeWelfareBalance, code.Amount, claim.ClaimedAt, id); err != nil {
			return err
		}
	}
	return nil
}
