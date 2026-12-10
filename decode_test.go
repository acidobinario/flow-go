package flow

import (
	"encoding/json"
	"testing"
)

// The payloads below are the response samples of Flow's API reference,
// including their quirks (numbers sent as strings, misspelt fields).

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("decode %T: %v", v, err)
	}
	return v
}

func TestDecodePayment(t *testing.T) {
	p := decode[Payment](t, `{
		"flowOrder": 3567899, "commerceOrder": "sf12377", "requestDate": "2017-07-21 12:32:11",
		"status": 1, "subject": "game console", "currency": "CLP", "amount": "12000.00",
		"payer": "pperez@gamil.com", "optional": {"RUT": "7025521-9"},
		"pending_info": {"media": "Multicaja", "date": "2017-07-21 10:30:12"},
		"paymentData": {"date": "2017-07-21 12:32:11", "media": "webpay", "conversionDate": "2017-07-21",
			"conversionRate": 1.1, "amount": 12000, "currency": "CLP", "fee": "551", "balance": 11499,
			"transferDate": "2017-07-24", "mediaType": "Crédito", "cardLast4Numbers": "9876",
			"cardNumber": "457630 **** **** 9876", "taxes": 1, "installments": 3, "autorizationCode": "123456"},
		"merchantId": null,
		"lastError": {"code": "01", "message": "Tarjeta inválida", "medioCode": "005"}
	}`)
	if p.Amount != 12000 || p.Status != PaymentPending || p.Optional["RUT"] != "7025521-9" ||
		p.PendingInfo.Media != "Multicaja" || p.PaymentData.Fee != 551 ||
		p.PaymentData.AuthorizationCode != "123456" || p.LastError.Message != "Tarjeta inválida" {
		t.Errorf("%+v", p)
	}
}

func TestDecodeRefund(t *testing.T) {
	r := decode[Refund](t, `{"token":"C93B4FAD6D63ED9A3F25D21E5D6DD0105FA8CAAQ","flowRefundOrder":"122767",
		"date":"2017-07-21 12:33:15","status":"created","amount":"12000.00","fee":"240.00"}`)
	if r.FlowRefundOrder != "122767" || r.Status != RefundCreated || r.Amount != 12000 || r.Fee != 240 {
		t.Errorf("%+v", r)
	}
}

func TestDecodeCustomerResponses(t *testing.T) {
	c := decode[Customer](t, `{"customerId":"cus_onoolldvec","status":"1","pay_mode":"auto"}`)
	if c.Status != CustomerActive || c.PayMode != "auto" {
		t.Errorf("%+v", c)
	}
	reg := decode[RegisterResult](t, `{"status":"1","customerId":"cus_onoolldvec","issuerBank":null}`)
	if !reg.Status {
		t.Errorf("%+v", reg)
	}
	col := decode[CollectResponse](t, `{"type":"1","commerceOrder":"zc23456","flowOrder":0,"url":"",
		"token":"T","status":1,"paymenResult":{"status":2,"amount":8000}}`)
	if col.Type != CollectAutomatic || col.PaymentResult.Status != PaymentPaid || col.RedirectURL() != "" {
		t.Errorf("%+v", col)
	}
	col.URL = "https://www.flow.cl/app/web/pay.php"
	if col.RedirectURL() != "https://www.flow.cl/app/web/pay.php?token=T" {
		t.Errorf("RedirectURL = %s", col.RedirectURL())
	}
	rev := decode[ReverseChargeResult](t, `{"status":"1","message":"Reverse charge was successful"}`)
	if !rev.Status {
		t.Errorf("%+v", rev)
	}
	batch := decode[BatchCollectResponse](t, `{"token":"T","receivedRows":112,"acceptedRows":111,
		"rejectedRows":[{"customerId":"cus_1","rowNumber":3,"parameter":"commerceOrder","errorCode":104}]}`)
	if batch.RejectedRows[0].ErrorCode != 104 {
		t.Errorf("%+v", batch)
	}
}

func TestDecodeSubscription(t *testing.T) {
	s := decode[Subscription](t, `{"subscriptionId":"sus_azcyjj9ycd","status":"2","cancel_at_period_end":0,
		"morose":1,"discount_balance":"20000.0000","newPlanId":12,
		"discount":{"id":181,"coupon":{"id":166,"percent_off":10.0,"redemtions":21}},
		"invoices":[{"id":1034,"status":0,"attemped":1,"attemp_count":2,"chargeAttemps":[{"id":901,"errorCode":1605}]}],
		"items":[{"s_item_id":3,"item_id":1,"amount":500,"quantity":3,"totalAmount":1500}]}`)
	if s.Status != SubscriptionTrial || s.CancelAtPeriodEnd || !s.Morose || s.DiscountBalance != 20000 ||
		s.NewPlanID != "12" || s.Discount.Coupon.Redemptions != 21 || !s.Invoices[0].Attempted ||
		s.Invoices[0].ChargeAttempts[0].ErrorCode != 1605 || s.Items[0].TotalAmount != 1500 {
		t.Errorf("%+v", s)
	}
	pc := decode[PlanChangePreview](t, `{"balance":{"amount":-5000,"credit_expiration_amount":null},
		"next_invoice_date":"11-11-2024","old_plan":{"amount":"10000","interval":3},"new_plan":{"amount":"5000"}}`)
	if pc.Balance.Amount != -5000 || pc.OldPlan.Amount != 10000 || pc.OldPlan.Interval != Monthly {
		t.Errorf("%+v", pc)
	}
}

func TestDecodeSettlementV2(t *testing.T) {
	s := decode[SettlementV2](t, `{"id":1001,"currency":"CLP","final_balance":0,
		"summary":{"payment":[{"paymentMethod":"Webpay","brand":null,"commission":83.8}]},
		"detail":{"credit":[{"id":100,"trxId":null,"amount":2000}]}}`)
	if s.ID != 1001 || s.Summary.Payment[0].Commission != 83.8 || s.Detail.Credit[0].Amount != 2000 {
		t.Errorf("%+v", s)
	}
}

func TestRedirectURLs(t *testing.T) {
	o := PaymentOrder{URL: "https://www.flow.cl/app/web/pay.php", Token: "A+B"}
	if o.RedirectURL() != "https://www.flow.cl/app/web/pay.php?token=A%2BB" {
		t.Errorf("PaymentOrder: %s", o.RedirectURL())
	}
	r := Registration{URL: "https://www.flow.cl/app/web/register.php", Token: "T"}
	if r.RedirectURL() != "https://www.flow.cl/app/web/register.php?token=T" {
		t.Errorf("Registration: %s", r.RedirectURL())
	}
}

func TestCollectRowJSON(t *testing.T) {
	b, _ := json.Marshal(CollectRow{CustomerID: "c", CommerceOrder: "o", Subject: "s", Amount: 1})
	if string(b) != `{"customerId":"c","commerceOrder":"o","subject":"s","amount":1}` {
		t.Errorf("without optional: %s", b)
	}
}
