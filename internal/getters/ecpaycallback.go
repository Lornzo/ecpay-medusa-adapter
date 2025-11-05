package getters

import "github.com/gin-gonic/gin"

type EcpayCallback struct {
	Ctx *gin.Context
}

// 取得特店編號
func (e *EcpayCallback) GetMerchantID() string {
	return e.Ctx.PostForm("MerchantID")
}

// 取得特店訂單編號
func (e *EcpayCallback) GetMerchantTradeNo() string {
	return e.Ctx.PostForm("MerchantTradeNo")
}

// 取得特店交易時間
func (e *EcpayCallback) GetMerchantTradeDate() string {
	return e.Ctx.PostForm("MerchantTradeDate")
}

// 取得交易類型
func (e *EcpayCallback) GetPaymentType() string {
	return e.Ctx.PostForm("PaymentType")
}

// 取得交易金額
func (e *EcpayCallback) GetTotalAmount() string {
	return e.Ctx.PostForm("TotalAmount")
}

// 取得交易描述
func (e *EcpayCallback) GetTradeDesc() string {
	return e.Ctx.PostForm("TradeDesc")
}

// 取得商品名稱
func (e *EcpayCallback) GetItemName() string {
	return e.Ctx.PostForm("ItemName")
}

// 取得
