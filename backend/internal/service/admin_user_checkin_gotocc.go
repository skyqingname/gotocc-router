package service

import (
	"context"
	"fmt"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/pagination"
)

// RedeemTypeDailyCheckin 是管理员看用户余额记录时签到奖励这一类：每天一行，金额是当天奖励加里程碑奖励，
// 取自 daily_checkins，与返利转入同样并进余额记录。
const RedeemTypeDailyCheckin = "daily_checkin"

func (s *adminServiceImpl) listCheckinBalanceHistory(ctx context.Context, userID int64, params pagination.PaginationParams) ([]RedeemCode, int64, error) {
	return s.queryCheckinBalanceHistory(ctx, userID, params.Offset(), params.Limit())
}

// listCheckinBalanceHistoryForMerge 取最新的 needed 条，与兑换和返利记录合并后再分页。
func (s *adminServiceImpl) listCheckinBalanceHistoryForMerge(ctx context.Context, userID int64, needed int) ([]RedeemCode, int64, error) {
	return s.queryCheckinBalanceHistory(ctx, userID, 0, needed)
}

func (s *adminServiceImpl) queryCheckinBalanceHistory(ctx context.Context, userID int64, offset, limit int) ([]RedeemCode, int64, error) {
	rows, err := s.entClient.QueryContext(ctx, `
SELECT id, to_char(checkin_date, 'YYYY-MM-DD'), (daily_reward + milestone_reward)::double precision, created_at
FROM daily_checkins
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
			Code:      fmt.Sprintf("CHECKIN-%s", date),
			Type:      RedeemTypeDailyCheckin,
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
	countRows, err := s.entClient.QueryContext(ctx, `SELECT COUNT(*) FROM daily_checkins WHERE user_id = $1`, userID)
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
