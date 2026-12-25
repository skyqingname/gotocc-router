package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/httpclient"
)

var shopURLPattern = regexp.MustCompile(`^` + regexp.QuoteMeta(shopOrigin) + `/shop/([A-Za-z0-9_-]{1,128})/?$`)

func shopToken(raw string) string {
	match := shopURLPattern.FindStringSubmatch(raw)
	if match == nil {
		return ""
	}
	return match[1]
}

type shopVisitor struct {
	shop      *CardShopService
	token, id string
}

func (s *CardShopService) newVisitor(token string) shopVisitor {
	var id [12]byte
	rand.Read(id[:])
	return shopVisitor{s, token, hex.EncodeToString(id[:])}
}

// 每次请求按当前设置选择出口，订单只固定店铺和访客。共享连接池，单独禁用重定向。
func (s *CardShopService) client(ctx context.Context) (*http.Client, error) {
	raw, err := s.settings.GetValue(ctx, SettingPaymentRedeemPurchaseProxyID)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return nil, errShopUpstream
	}
	var proxyURL string
	if raw != "" && raw != "0" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, errShopUpstream
		}
		proxy, err := s.proxies.GetByID(ctx, id)
		if err != nil {
			return nil, errShopUpstream
		}
		proxyURL = proxy.URL()
	}
	shared, err := httpclient.GetClient(httpclient.Options{ProxyURL: proxyURL, Timeout: shopRequestTimeout})
	if err != nil {
		return nil, errShopUpstream
	}
	client := *shared
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client, nil
}

var errShopUnpaid = errors.New("shop order unpaid")

// 请求只拼接固定接口路径，店铺地址和付款链接均不作为 HTTP 目标。错误不携带响应正文。
func (v shopVisitor) post(ctx context.Context, path string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return errShopUpstream
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, shopOrigin+"/shopApi/"+path, bytes.NewReader(payload))
	if err != nil {
		return errShopUpstream
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", shopOrigin+"/shop/"+v.token)
	req.Header.Set("Origin", shopOrigin)
	req.Header.Set("Visitorid", v.id)
	client, err := v.shop.client(ctx)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return errShopUpstream
	}
	defer resp.Body.Close()
	var envelope struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&envelope) != nil || envelope.Code == nil {
		return errShopUpstream
	}
	if *envelope.Code != 1 {
		if path == "Pay/order" {
			return errShopProduct
		}
		if path == "Pay/query" && *envelope.Code == 0 {
			return errShopUnpaid
		}
		return errShopUpstream
	}
	if out != nil && json.Unmarshal(envelope.Data, out) != nil {
		return errShopUpstream
	}
	return nil
}

type ShopProduct struct {
	Key         string  `json:"key"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	MinQuantity int     `json:"min_quantity"`
	MaxQuantity int     `json:"max_quantity"`
}

func (v shopVisitor) products(ctx context.Context) ([]ShopProduct, error) {
	var data struct {
		List []struct {
			Key      string      `json:"goods_key"`
			Name     string      `json:"name"`
			Price    json.Number `json:"price"`
			Category struct {
				Name string `json:"name"`
			} `json:"category"`
			Extend struct {
				Stock   int `json:"stock_count"`
				Minimum int `json:"limit_count"`
			} `json:"extend"`
		} `json:"list"`
	}
	err := v.post(ctx, "Shop/goodsList", map[string]any{"token": v.token, "goods_type": "card", "category_id": 0, "keywords": "", "current": 1, "pageSize": 1000}, &data)
	if err != nil || data.List == nil {
		return nil, errShopUpstream
	}
	products := make([]ShopProduct, 0, len(data.List))
	for _, g := range data.List {
		if g.Category.Name != shopRechargeCategory {
			continue
		}
		price, err := g.Price.Float64()
		if err != nil {
			return nil, errShopUpstream
		}
		minimum := max(1, g.Extend.Minimum)
		maximum := min(shopMaxQuantity, g.Extend.Stock)
		if maximum < minimum {
			maximum = 0
		}
		products = append(products, ShopProduct{g.Key, g.Name, price, minimum, maximum})
	}
	sort.Slice(products, func(i, j int) bool { return products[i].Price < products[j].Price })
	return products, nil
}

func (v shopVisitor) alipay(ctx context.Context) (int, error) {
	var channels []struct {
		ID           int    `json:"id"`
		Code         string `json:"code"`
		Status       int    `json:"status"`
		CustomStatus int    `json:"custom_status"`
	}
	if err := v.post(ctx, "Shop/getUserChannel", map[string]string{"token": v.token}, &channels); err != nil {
		return 0, err
	}
	for _, ch := range channels {
		if ch.Status == 1 && ch.CustomStatus == 1 && strings.HasPrefix(strings.ToLower(ch.Code), "alipay") {
			return ch.ID, nil
		}
	}
	return 0, errShopUpstream
}

func (v shopVisitor) place(ctx context.Context, order *ShopOrder, channel int) error {
	var result struct {
		TradeNo string      `json:"trade_no"`
		PayURL  string      `json:"payurl"`
		QRCode  string      `json:"qrcode"`
		Amount  json.Number `json:"total_amount"`
	}
	err := v.post(ctx, "Pay/order", map[string]any{
		"goods_key": order.ProductKey, "quantity": order.Quantity, "coupon_code": "", "channel_id": channel,
		"contact": fmt.Sprintf("GoToCC-%d", order.UserID), "query_password": "", "select_cards_ids": []int{}, "extend": struct{}{},
	}, &result)
	if err != nil {
		return err
	}
	amount, err := result.Amount.Float64()
	if err != nil || result.TradeNo == "" || (result.PayURL == "" && result.QRCode == "") {
		return errShopUpstream
	}
	if result.PayURL != "" {
		payURL, urlErr := url.Parse(result.PayURL)
		if urlErr != nil || payURL.Hostname() == "" || (payURL.Scheme != "http" && payURL.Scheme != "https") {
			return errShopUpstream
		}
	}
	order.TradeNo, order.Amount, order.PayURL, order.QRCode = result.TradeNo, amount, result.PayURL, result.QRCode
	return nil
}

func (v shopVisitor) paid(ctx context.Context, tradeNo string) (bool, error) {
	err := v.post(ctx, "Pay/query", map[string]string{"trade_no": tradeNo}, nil)
	if errors.Is(err, errShopUnpaid) {
		return false, nil
	}
	return err == nil, err
}

type shopDelivery struct {
	Status  int    `json:"status"`
	TradeNo string `json:"trade_no"`
	Goods   struct {
		Key string `json:"goods_key"`
	} `json:"goods"`
	Response struct {
		Cards []string `json:"cards"`
	} `json:"response"`
}

func (v shopVisitor) delivery(ctx context.Context, tradeNo string) (*shopDelivery, error) {
	var data shopDelivery
	err := v.post(ctx, "Order/info", map[string]any{"trade_no": tradeNo, "dump": 1}, &data)
	return &data, err
}
