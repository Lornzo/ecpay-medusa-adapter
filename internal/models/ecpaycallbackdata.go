package models

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

type EcpayCallbackData struct {
	MerchantID           string `json:"MerchantID,omitempty"`
	MerchantTradeNo      string `json:"MerchantTradeNo,omitempty"`
	StoreID              string `json:"StoreID,omitempty"`
	RtnCode              string `json:"RtnCode,omitempty"`
	RtnMsg               string `json:"RtnMsg,omitempty"`
	TradeNo              string `json:"TradeNo,omitempty"`
	TradeAmt             string `json:"TradeAmt,omitempty"`
	PaymentDate          string `json:"PaymentDate,omitempty"`
	PaymentType          string `json:"PaymentType,omitempty"`
	PaymentTypeChargeFee string `json:"PaymentTypeChargeFee,omitempty"`
	TradeDate            string `json:"TradeDate,omitempty"`
	PlatformID           string `json:"PlatformID,omitempty"`
	SimulatePaid         string `json:"SimulatePaid,omitempty"`
	CustomField1         string `json:"CustomField1,omitempty"`
	CustomField2         string `json:"CustomField2,omitempty"`
	CustomField3         string `json:"CustomField3,omitempty"`
	CustomField4         string `json:"CustomField4,omitempty"`
	CheckMacValue        string `json:"CheckMacValue,omitempty"`
}

func (e *EcpayCallbackData) FromGinFormData(ctx *gin.Context) {

	if ctx == nil {
		return
	}

	if v := ctx.PostForm("MerchantID"); v != "" {
		e.MerchantID = v
	}
	if v := ctx.PostForm("MerchantTradeNo"); v != "" {
		e.MerchantTradeNo = v
	}
	if v := ctx.PostForm("StoreID"); v != "" {
		e.StoreID = v
	}
	if v := ctx.PostForm("RtnCode"); v != "" {
		e.RtnCode = v
	}
	if v := ctx.PostForm("RtnMsg"); v != "" {
		e.RtnMsg = v
	}
	if v := ctx.PostForm("TradeNo"); v != "" {
		e.TradeNo = v
	}
	if v := ctx.PostForm("TradeAmt"); v != "" {
		e.TradeAmt = v
	}
	if v := ctx.PostForm("PaymentDate"); v != "" {
		e.PaymentDate = v
	}
	if v := ctx.PostForm("PaymentType"); v != "" {
		e.PaymentType = v
	}
	if v := ctx.PostForm("PaymentTypeChargeFee"); v != "" {
		e.PaymentTypeChargeFee = v
	}
	if v := ctx.PostForm("TradeDate"); v != "" {
		e.TradeDate = v
	}
	if v := ctx.PostForm("PlatformID"); v != "" {
		e.PlatformID = v
	}
	if v := ctx.PostForm("SimulatePaid"); v != "" {
		e.SimulatePaid = v
	}
	if v := ctx.PostForm("CustomField1"); v != "" {
		e.CustomField1 = v
	}
	if v := ctx.PostForm("CustomField2"); v != "" {
		e.CustomField2 = v
	}
	if v := ctx.PostForm("CustomField3"); v != "" {
		e.CustomField3 = v
	}
	if v := ctx.PostForm("CustomField4"); v != "" {
		e.CustomField4 = v
	}
	if v := ctx.PostForm("CheckMacValue"); v != "" {
		e.CheckMacValue = v
	}
}

func (e *EcpayCallbackData) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

func (e *EcpayCallbackData) ToMap() (map[string]interface{}, error) {

	var (
		dstMap    map[string]interface{}
		jsonBytes []byte
		err       error
	)

	if jsonBytes, err = e.ToJSON(); err != nil {
		return nil, err
	}

	if err = json.Unmarshal(jsonBytes, &dstMap); err != nil {
		return nil, err
	}

	return dstMap, nil

}
