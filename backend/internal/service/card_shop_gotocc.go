package service

import (
	"context"
	"errors"
	"log/slog"
	"sort"
	"sync"
	"time"

	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/resellersite"
	"github.com/shopspring/decimal"
	"golang.org/x/sync/singleflight"
)

var (
	errShopUnavailable    = infraerrors.Forbidden("SHOP_UNAVAILABLE", "小铺充值未开放")
	errShopProduct        = infraerrors.Conflict("SHOP_PRODUCT_UNAVAILABLE", "商品已下架或数量超出可购范围")
	ErrShopTooManyPending = infraerrors.TooManyRequests("SHOP_TOO_MANY_PENDING", "待付款订单过多，请先完成付款")
	errShopUpstream       = infraerrors.ServiceUnavailable("SHOP_UPSTREAM_FAILED", "暂时无法连接小铺，请稍后再试")
	ErrShopOrderNotFound  = infraerrors.NotFound("SHOP_ORDER_NOT_FOUND", "找不到小铺订单")
)

type ShopOrder struct {
	TradeNo                 string     `json:"trade_no"`
	ProductName             string     `json:"product_name"`
	Quantity                int        `json:"quantity"`
	Amount                  float64    `json:"amount"`
	Status                  string     `json:"status"`
	CreditedAmount          float64    `json:"credited_amount"`
	BonusAmount             float64    `json:"bonus_amount"`
	PayURL                  string     `json:"pay_url"`
	QRCode                  string     `json:"qr_code"`
	Cards                   []string   `json:"cards"`
	CreatedAt               time.Time  `json:"created_at"`
	CompletedAt             *time.Time `json:"completed_at"`
	UserID                  int64      `json:"-"`
	ShopToken               string     `json:"-"`
	ProductKey              string     `json:"-"`
	VisitorID               string     `json:"-"`
	LastCheckedAt           *time.Time `json:"-"`
	BonusModeSnapshot       string     `json:"-"`
	BonusBaseAmountSnapshot float64    `json:"-"`
	BonusTierMinSnapshot    float64    `json:"-"`
	BonusPercentSnapshot    float64    `json:"-"`
	BonusAmountSnapshot     float64    `json:"-"`
}

type ShopRecharge struct {
	Products            []ShopProduct       `json:"products"`
	Orders              []*ShopOrder        `json:"orders"`
	RechargeBonusTiers  []RechargeBonusTier `json:"recharge_bonus_tiers"`
	RechargeBonusMode   string              `json:"recharge_bonus_mode"`
	RechargeBonusNotice string              `json:"recharge_bonus_notice"`
}

type ShopOrderRepository interface {
	Create(ctx context.Context, order *ShopOrder, since time.Time, limit int, place func() error) error
	Get(ctx context.Context, userID int64, tradeNo string) (*ShopOrder, error)
	Recent(ctx context.Context, userID int64) ([]*ShopOrder, error)
	Due(ctx context.Context, pendingSince, paidSince, fastBefore, slowBefore, expiredBefore time.Time) ([]*ShopOrder, error)
	Claim(ctx context.Context, order *ShopOrder, before time.Time) (bool, error)
	Advance(ctx context.Context, order *ShopOrder, status string, credit float64, cards []string) error
	ClaimCard(ctx context.Context, tradeNo string, position int, cardID int64) (bool, error)
	Finalize(ctx context.Context, order *ShopOrder, status string, principal, cashback float64, cards []string) error
	RedeemedBy(ctx context.Context, userID, cardID int64, createdAt time.Time) (*RedeemCode, error)
}

type shopCatalog struct {
	products  []ShopProduct
	channel   int
	refreshed time.Time
}

type CardShopService struct {
	proxies  ProxyRepository
	orders   ShopOrderRepository
	settings SettingRepository
	redeem   *RedeemService
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	mu       sync.Mutex
	token    string
	cached   *shopCatalog
	refresh  singleflight.Group
}

func NewCardShopService(orders ShopOrderRepository, settings SettingRepository, proxies ProxyRepository, redeem *RedeemService) *CardShopService {
	ctx, cancel := context.WithCancel(context.Background())
	s := &CardShopService{orders: orders, settings: settings, proxies: proxies, redeem: redeem, ctx: ctx, cancel: cancel, done: make(chan struct{})}
	go s.run()
	return s
}

func (s *CardShopService) Stop() {
	s.cancel()
	<-s.done
}

func (s *CardShopService) activeToken(ctx context.Context) (string, error) {
	values, err := s.settings.GetMultiple(ctx, []string{SettingPaymentRedeemPurchaseEnabled, SettingPaymentRedeemPurchaseURL, SettingPaymentRedeemPurchaseMode})
	if err != nil {
		return "", err
	}
	enabled, raw, mode := publicRedeemPurchase(values)
	if !enabled || mode != "native" {
		return "", errShopUnavailable
	}
	return shopToken(raw), nil
}

func (s *CardShopService) authorize(ctx context.Context, userID int64) (string, error) {
	if resellersite.IsCustomer(ctx) {
		return "", errShopUnavailable
	}
	err := s.redeem.requirePlatformFunding(ctx, userID)
	if errors.Is(err, ErrResellerFundingViaOwner) {
		return "", errShopUnavailable
	}
	if err != nil {
		return "", err
	}
	return s.activeToken(ctx)
}

// 同一店铺只刷新一次。已有目录立即可读，切店时旧目录不可见。
func (s *CardShopService) catalog(ctx context.Context, token string) (*shopCatalog, error) {
	s.mu.Lock()
	if s.token != token {
		s.token, s.cached = token, nil
	}
	cached := s.cached
	if cached != nil && time.Since(cached.refreshed) < shopCatalogRefresh {
		s.mu.Unlock()
		return cached, nil
	}
	result := s.refresh.DoChan(token, func() (any, error) {
		visitor := s.newVisitor(token)
		products, err := visitor.products(s.ctx)
		if err != nil {
			return nil, err
		}
		channel, err := visitor.alipay(s.ctx)
		if err != nil {
			return nil, err
		}
		next := &shopCatalog{products, channel, time.Now()}
		s.mu.Lock()
		if s.token == token {
			s.cached = next
		}
		s.mu.Unlock()
		return next, nil
	})
	s.mu.Unlock()
	if cached != nil {
		return cached, nil
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-result:
		if r.Err != nil {
			return nil, r.Err
		}
		return r.Val.(*shopCatalog), nil
	}
}

// 与普通充值读取同一组阶梯、模式和公告，单开小铺也能使用。
func (s *CardShopService) bonusConfig(ctx context.Context) (*PaymentConfig, error) {
	values, err := s.settings.GetMultiple(ctx, []string{SettingRechargeBonusTiers, SettingRechargeBonusMode, SettingRechargeBonusNotice})
	if err != nil {
		return nil, err
	}
	mode, _ := NormalizeRechargeBonusMode(pcEnvStringOverride(SettingRechargeBonusMode, values[SettingRechargeBonusMode]))
	return &PaymentConfig{
		RechargeBonusMode:   mode,
		RechargeBonusTiers:  parseRechargeBonusTiers(pcEnvStringOverride(SettingRechargeBonusTiers, values[SettingRechargeBonusTiers])),
		RechargeBonusNotice: pcEnvStringOverride(SettingRechargeBonusNotice, values[SettingRechargeBonusNotice]),
	}, nil
}

func (s *CardShopService) Recharge(ctx context.Context, userID int64) (*ShopRecharge, error) {
	token, err := s.authorize(ctx, userID)
	if err != nil {
		return nil, err
	}
	catalog, err := s.catalog(ctx, token)
	if err != nil {
		return nil, err
	}
	orders, err := s.orders.Recent(ctx, userID)
	if err != nil {
		return nil, err
	}
	cfg, err := s.bonusConfig(ctx)
	if err != nil {
		return nil, err
	}
	return &ShopRecharge{
		Products: catalog.products, Orders: orders,
		RechargeBonusTiers: cfg.RechargeBonusTiers, RechargeBonusMode: cfg.RechargeBonusMode, RechargeBonusNotice: cfg.RechargeBonusNotice,
	}, nil
}

func (s *CardShopService) Create(ctx context.Context, userID int64, key string, quantity int) (*ShopOrder, error) {
	token, err := s.authorize(ctx, userID)
	if err != nil {
		return nil, err
	}
	if key == "" || quantity < 1 || quantity > shopMaxQuantity {
		return nil, errShopProduct
	}
	// 只接受当前店铺缓存中的商品，点击付款只向小铺提交一次订单。
	cached, err := s.catalog(ctx, token)
	if err != nil {
		return nil, err
	}
	visitor := s.newVisitor(token)
	var name string
	var faceAmount float64
	for _, p := range cached.products {
		if p.Key == key && quantity >= p.MinQuantity && quantity <= p.MaxQuantity {
			name = p.Name
			faceAmount = decimal.NewFromFloat(p.Price).Mul(decimal.NewFromInt(int64(quantity))).InexactFloat64()
			break
		}
	}
	if name == "" {
		return nil, errShopProduct
	}
	cfg, err := s.bonusConfig(ctx)
	if err != nil {
		return nil, err
	}
	// 整单面额来自目录，云猫 total_amount 可能包含手续费。外部收银台不支持本站的现金折扣。
	order := &ShopOrder{
		UserID: userID, ShopToken: token, VisitorID: visitor.id, ProductKey: key, ProductName: name,
		Quantity: quantity, Status: "pending", Cards: []string{}, BonusModeSnapshot: cfg.RechargeBonusMode, BonusBaseAmountSnapshot: faceAmount,
	}
	if tier, ok := matchRechargeBonusTier(cfg.RechargeBonusTiers, faceAmount); ok {
		order.BonusTierMinSnapshot, order.BonusPercentSnapshot = tier.MinAmount, tier.BonusPercent
		if cfg.RechargeBonusMode == RechargeBonusModeBonus {
			order.BonusAmountSnapshot = quoteRechargeBonus(cfg, faceAmount, "USD").Bonus
		}
	}
	err = s.orders.Create(ctx, order, time.Now().Add(-shopPendingFast), shopMaxPending, func() error {
		return visitor.place(ctx, order, cached.channel)
	})
	if errors.Is(err, errShopProduct) {
		s.mu.Lock()
		if s.cached == cached {
			s.cached = nil
		}
		s.mu.Unlock()
	}
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (s *CardShopService) Order(ctx context.Context, userID int64, tradeNo string) (*ShopOrder, error) {
	if _, err := s.authorize(ctx, userID); err != nil {
		return nil, err
	}
	o, err := s.orders.Get(ctx, userID, tradeNo)
	if err != nil {
		return nil, err
	}
	if o.Status != "pending" && o.Status != "paid" {
		return o, nil
	}
	if o.LastCheckedAt != nil && time.Since(*o.LastCheckedAt) < shopOrderPoll {
		return o, nil
	}
	if err = s.check(ctx, o); err != nil {
		return nil, err
	}
	return s.orders.Get(ctx, userID, tradeNo)
}

func (s *CardShopService) check(ctx context.Context, o *ShopOrder) error {
	ok, err := s.orders.Claim(ctx, o, time.Now().Add(-shopOrderPoll))
	if err != nil || !ok {
		return err
	}
	v := shopVisitor{s, o.ShopToken, o.VisitorID}
	if o.Status == "pending" {
		paid, err := v.paid(ctx, o.TradeNo)
		if err != nil {
			return nil
		}
		if !paid {
			if time.Since(o.CreatedAt) >= shopPendingLifetime {
				return s.orders.Advance(ctx, o, "expired", 0, []string{})
			}
			return nil
		}
		if err = s.orders.Advance(ctx, o, "paid", 0, []string{}); err != nil {
			return err
		}
		o.Status = "paid"
	}
	delivery, err := v.delivery(ctx, o.TradeNo)
	if err != nil || delivery.Status != 1 {
		return nil
	}
	cards := delivery.Response.Cards
	unique := make(map[string]bool, len(cards))
	for _, card := range cards {
		if card != "" {
			unique[card] = true
		}
	}
	if delivery.TradeNo != o.TradeNo || delivery.Goods.Key != o.ProductKey || len(cards) != o.Quantity || len(unique) != o.Quantity {
		slog.Warn("小铺发货信息与订单不符，暂缓入账", "trade_no", o.TradeNo, "quantity", o.Quantity, "received", len(cards))
		return nil
	}
	return s.credit(ctx, o, cards)
}

func (s *CardShopService) credit(ctx context.Context, o *ShopOrder, cards []string) error {
	var amount, cashback float64
	var retry bool
	manual := []string{}
	// 重试时固定每张卡在订单中的位置，避免重排或换卡导致重复核销。
	sort.Strings(cards)
	for position, code := range cards {
		candidate, lookupErr := s.redeem.GetByCode(ctx, code)
		if errors.Is(lookupErr, ErrRedeemCodeNotFound) {
			manual = append(manual, code)
			continue
		}
		if lookupErr != nil {
			retry = true
			continue
		}
		if candidate.Type != RedeemTypeBalance || candidate.Value <= 0 || (o.BonusBaseAmountSnapshot > 0 &&
			!decimal.NewFromFloat(candidate.Value).Mul(decimal.NewFromInt(int64(o.Quantity))).Equal(decimal.NewFromFloat(o.BonusBaseAmountSnapshot))) {
			manual = append(manual, code)
			continue
		}
		claimed, err := s.orders.ClaimCard(ctx, o.TradeNo, position, candidate.ID)
		if err != nil {
			retry = true
			continue
		}
		if !claimed {
			manual = append(manual, code)
			continue
		}
		// 小铺订单只核销余额本金，沿用兑换事务但跳过独立卡密的 balance_cashback。
		card, err := s.redeem.redeemForShopFulfillment(ctx, o.UserID, code)
		if errors.Is(err, ErrRedeemCodeUsed) || errors.Is(err, ErrRedeemCodeRedeemed) || errors.Is(err, ErrRedeemCodeExpired) {
			card, err = s.orders.RedeemedBy(ctx, o.UserID, candidate.ID, o.CreatedAt)
		} else if errors.Is(err, ErrRedeemCodeNotFound) || infraerrors.IsBadRequest(err) {
			manual = append(manual, code)
			continue
		}
		if err != nil {
			retry = true
			continue
		}
		if card == nil {
			manual = append(manual, code)
			continue
		}
		amount += card.Value
		cashback += card.CashbackAmount
	}
	// 重试时按整批卡的真实核销结果重算，不在上次统计上累加。
	if retry {
		return s.orders.Advance(ctx, o, "paid", amount, []string{})
	}
	status := "completed"
	if len(manual) > 0 {
		status = "manual"
	}
	if err := s.orders.Finalize(ctx, o, status, amount, cashback, manual); err != nil {
		return err
	}
	if o.BonusAmount > 0 {
		s.redeem.invalidateRedeemCaches(context.WithoutCancel(ctx), o.UserID, &RedeemCode{Type: RedeemTypeBalance})
	}
	return nil
}

func (s *CardShopService) run() {
	defer close(s.done)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		s.sweep()
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *CardShopService) sweep() {
	// 已创建订单按原店铺、原访客继续履约，独立于当前入口配置。
	now := time.Now()
	orders, err := s.orders.Due(s.ctx, now.Add(-shopPendingFast), now.Add(-time.Hour), now.Add(-time.Minute), now.Add(-shopSlowCheck), now.Add(-shopPendingLifetime))
	if err != nil {
		slog.Warn("读取小铺待核对订单失败")
	}
	var workers sync.WaitGroup
	for i := 0; i < min(4, len(orders)); i++ {
		workers.Go(func() {
			for n := i; n < len(orders) && s.ctx.Err() == nil; n += 4 {
				if s.check(s.ctx, orders[n]) != nil {
					slog.Warn("小铺订单核对未完成", "trade_no", orders[n].TradeNo)
				}
			}
		})
	}
	if token, err := s.activeToken(s.ctx); err == nil {
		_, _ = s.catalog(s.ctx, token)
	}
	workers.Wait()
}
