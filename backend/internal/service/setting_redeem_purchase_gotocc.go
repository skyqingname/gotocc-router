package service

import "strings"

// publicRedeemPurchase 读出兑换码购买（充值与订阅的「小铺充值」选项卡）：只看它自己的开关，不看在线支付开关；
// 地址或打开方式不合规时按关闭处理，与 GetPaymentConfig 用同一个校验。
func publicRedeemPurchase(settings map[string]string) (bool, string, string) {
	rawURL := strings.TrimSpace(settings[SettingPaymentRedeemPurchaseURL])
	mode := settings[SettingPaymentRedeemPurchaseMode]
	enabled := settings[SettingPaymentRedeemPurchaseEnabled] == "true" && ValidateRedeemPurchase(true, rawURL, mode) == nil
	return enabled, rawURL, mode
}
