package service

import (
	"context"
	"fmt"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/pagination"
)

// RedeemTypeEasterEgg 是管理员看用户余额记录时彩蛋这一类：每次发现一行，金额是当时送的额度，
// 取自 easter_egg_finds，与签到奖励同样并进余额记录。
const RedeemTypeEasterEgg = "easter_egg"

func (s *adminServiceImpl) listEasterEggBalanceHistory(ctx context.Context, userID int64, params pagination.PaginationParams) ([]RedeemCode, int64, error) {
	return s.queryEasterEggBalanceHistory(ctx, userID, params.Offset(), params.Limit())
}

// listEasterEggBalanceHistoryForMerge 取最新的 needed 条，与兑换、返利和签到记录合并后再分页。
func (s *adminServiceImpl) listEasterEggBalanceHistoryForMerge(ctx context.Context, userID int64, needed int) ([]RedeemCode, int64, error) {
	return s.queryEasterEggBalanceHistory(ctx, userID, 0, needed)
}

func (s *adminServiceImpl) queryEasterEggBalanceHistory(ctx context.Context, userID int64, offset, limit int) ([]RedeemCode, int64, error) {
	rows, err := s.entClient.QueryContext(ctx, `
SELECT id, to_char(found_date, 'YYYY-MM-DD'), reward::double precision, created_at
FROM easter_egg_finds
WHERE user_id = $1
ORDER BY created_at DESC, id DESC
OFFSET $2
LIMIT $3`, userID, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	codes := make([]RedeemCode, 0, limit)
	for rows.Next() {
		var id int64
		var date string
		var amount float64
		var createdAt time.Time
		if err := rows.Scan(&id, &date, &amount, &createdAt); err != nil {
			return nil, 0, err
		}
		usedBy := userID
		usedAt := createdAt
		codes = append(codes, RedeemCode{
			ID:        -id,
			Code:      fmt.Sprintf("EGG-%s", date),
			Type:      RedeemTypeEasterEgg,
			Value:     amount,
			Status:    StatusUsed,
			UsedBy:    &usedBy,
			UsedAt:    &usedAt,
			CreatedAt: createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	countRows, err := s.entClient.QueryContext(ctx, `SELECT COUNT(*) FROM easter_egg_finds WHERE user_id = $1`, userID)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = countRows.Close() }()
	var total int64
	countRows.Next()
	if err := countRows.Scan(&total); err != nil {
		return nil, 0, err
	}
	return codes, total, countRows.Err()
}
