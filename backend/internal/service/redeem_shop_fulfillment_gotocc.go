package service

import "context"

type ctxKeySkipRedeemBalanceCashback struct{}

// 小铺沿用余额码的本金、返佣和缓存处理，整单核验后统一送赠金。
func (s *RedeemService) redeemForShopFulfillment(ctx context.Context, userID int64, code string) (*RedeemCode, error) {
	return s.RedeemForAdminFulfillment(context.WithValue(ctx, ctxKeySkipRedeemBalanceCashback{}, true), userID, code)
}
