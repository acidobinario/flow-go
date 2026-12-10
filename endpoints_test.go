package flow

import (
	"maps"
	"net/http"
	"testing"
	"time"
)

// ok adapts a typed result for the endpoint table.
func ok[T any](v T, err error) (any, error) { return v, err }

// TestEndpoints calls every endpoint of the API once and checks the exact
// request the fake Flow server received: method, path and parameters.
func TestEndpoints(t *testing.T) {
	ctx := t.Context()
	day := time.Date(2026, 12, 1, 15, 4, 5, 0, time.UTC)
	zero, three := 0, 3
	active := CustomerActive

	cases := []struct {
		name   string
		method string
		path   string
		params map[string]string
		body   string
		call   func(*Client) (any, error)
	}{
		// payment
		{"payment create", "POST", "/payment/create", map[string]string{
			"commerceOrder": "ORD-1", "subject": "Film", "amount": "11990.5", "email": "a@b.cl",
			"urlConfirmation": "https://s/c", "urlReturn": "https://s/r", "currency": "CLP",
			"paymentMethod": "9", "optional": `{"rut":"1-9"}`, "timeout": "3600",
			"checkout_timeout": "600", "merchantId": "M1", "payment_currency": "USD",
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Payments.Create(ctx, CreatePaymentRequest{
				CommerceOrder: "ORD-1", Subject: "Film", Amount: 11990.5, Email: "a@b.cl",
				URLConfirmation: "https://s/c", URLReturn: "https://s/r", Currency: "CLP",
				PaymentMethod: PaymentMethodAll, Optional: map[string]string{"rut": "1-9"},
				Timeout: time.Hour, CheckoutTimeout: 10 * time.Minute, MerchantID: "M1", PaymentCurrency: "USD",
			}))
		}},
		{"payment createEmail", "POST", "/payment/createEmail", map[string]string{
			"commerceOrder": "ORD-1", "subject": "Film", "amount": "5000", "email": "a@b.cl",
			"urlConfirmation": "https://s/c", "urlReturn": "https://s/r",
			"forward_days_after": "2", "forward_times": "3",
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Payments.CreateEmail(ctx, CreatePaymentEmailRequest{
				CreatePaymentRequest: CreatePaymentRequest{
					CommerceOrder: "ORD-1", Subject: "Film", Amount: 5000, Email: "a@b.cl",
					URLConfirmation: "https://s/c", URLReturn: "https://s/r", PaymentMethod: 9,
				},
				ForwardDaysAfter: 2, ForwardTimes: 3,
			}))
		}},
		{"payment getStatus", "GET", "/payment/getStatus", map[string]string{"token": "T"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Payments.Status(ctx, "T")) }},
		{"payment getStatusExtended", "GET", "/payment/getStatusExtended", map[string]string{"token": "T"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Payments.StatusExtended(ctx, "T")) }},
		{"payment getStatusByCommerceId", "GET", "/payment/getStatusByCommerceId", map[string]string{"commerceId": "ORD-1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Payments.StatusByCommerceOrder(ctx, "ORD-1")) }},
		{"payment getStatusByFlowOrder", "GET", "/payment/getStatusByFlowOrder", map[string]string{"flowOrder": "42"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Payments.StatusByFlowOrder(ctx, 42)) }},
		{"payment getStatusByFlowOrderExtended", "GET", "/payment/getStatusByFlowOrderExtended", map[string]string{"flowOrder": "42"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Payments.StatusByFlowOrderExtended(ctx, 42)) }},
		{"payment getPayments", "GET", "/payment/getPayments", map[string]string{"date": "2026-12-01", "start": "10", "limit": "5"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Payments.List(ctx, PaymentListOptions{Date: day, ListOptions: ListOptions{Start: 10, Limit: 5}}))
			}},
		{"payment getTransactions", "GET", "/payment/getTransactions", map[string]string{"date": "2026-12-01"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Payments.Transactions(ctx, PaymentListOptions{Date: day})) }},

		// refund
		{"refund create", "POST", "/refund/create", map[string]string{
			"refundCommerceOrder": "R-1", "receiverEmail": "a@b.cl", "amount": "100",
			"urlCallBack": "https://s/refund", "commerceTrxId": "ORD-1", "flowTrxId": "42",
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Refunds.Create(ctx, CreateRefundRequest{
				RefundCommerceOrder: "R-1", ReceiverEmail: "a@b.cl", Amount: 100,
				URLCallback: "https://s/refund", CommerceTrxID: "ORD-1", FlowTrxID: "42",
			}))
		}},
		{"refund cancel", "POST", "/refund/cancel", map[string]string{"token": "T"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Refunds.Cancel(ctx, "T")) }},
		{"refund getStatus", "GET", "/refund/getStatus", map[string]string{"token": "T"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Refunds.Status(ctx, "T")) }},

		// customer
		{"customer create", "POST", "/customer/create", map[string]string{"name": "Ana", "email": "a@b.cl", "externalId": "E1"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Customers.Create(ctx, CreateCustomerRequest{Name: "Ana", Email: "a@b.cl", ExternalID: "E1"}))
			}},
		{"customer edit", "POST", "/customer/edit", map[string]string{"customerId": "cus_1", "email": "n@b.cl"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Customers.Edit(ctx, EditCustomerRequest{CustomerID: "cus_1", Email: "n@b.cl"}))
			}},
		{"customer delete", "POST", "/customer/delete", map[string]string{"customerId": "cus_1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Customers.Delete(ctx, "cus_1")) }},
		{"customer get", "GET", "/customer/get", map[string]string{"customerId": "cus_1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Customers.Get(ctx, "cus_1")) }},
		{"customer list", "GET", "/customer/list", map[string]string{"filter": "Ana", "status": "1"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Customers.List(ctx, CustomerListOptions{Filter: "Ana", Status: &active}))
			}},
		{"customer register", "POST", "/customer/register", map[string]string{"customerId": "cus_1", "url_return": "https://s/r"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Customers.Register(ctx, "cus_1", "https://s/r")) }},
		{"customer getRegisterStatus", "GET", "/customer/getRegisterStatus", map[string]string{"token": "T"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Customers.RegisterStatus(ctx, "T")) }},
		{"customer unRegister", "POST", "/customer/unRegister", map[string]string{"customerId": "cus_1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Customers.Unregister(ctx, "cus_1")) }},
		{"customer charge", "POST", "/customer/charge", map[string]string{
			"customerId": "cus_1", "amount": "100", "subject": "S", "commerceOrder": "O", "currency": "CLP", "optionals": `{"a":"b"}`,
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Customers.Charge(ctx, ChargeRequest{
				CustomerID: "cus_1", Amount: 100, Subject: "S", CommerceOrder: "O", Currency: "CLP",
				Optional: map[string]string{"a": "b"},
			}))
		}},
		{"customer collect", "POST", "/customer/collect", map[string]string{
			"customerId": "cus_1", "commerceOrder": "O", "subject": "S", "amount": "100",
			"urlConfirmation": "https://s/c", "urlReturn": "https://s/r", "byEmail": "1",
			"ignore_auto_charging": "1", "forward_days_after": "1", "forward_times": "2", "timeout": "60",
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Customers.Collect(ctx, CollectRequest{
				CustomerID: "cus_1", CommerceOrder: "O", Subject: "S", Amount: 100,
				URLConfirmation: "https://s/c", URLReturn: "https://s/r", ByEmail: true,
				IgnoreAutoCharging: true, ForwardDaysAfter: 1, ForwardTimes: 2, Timeout: time.Minute,
			}))
		}},
		{"customer batchCollect", "POST", "/customer/batchCollect", map[string]string{
			"urlCallBack": "https://s/b", "urlConfirmation": "https://s/c", "urlReturn": "https://s/r",
			"batchRows": `[{"customerId":"cus_1","commerceOrder":"O","subject":"S","amount":100,"optional":"{\"k\":\"v\"}"}]`,
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Customers.BatchCollect(ctx, BatchCollectRequest{
				URLCallback: "https://s/b", URLConfirmation: "https://s/c", URLReturn: "https://s/r",
				Rows: []CollectRow{{CustomerID: "cus_1", CommerceOrder: "O", Subject: "S", Amount: 100, Optional: map[string]string{"k": "v"}}},
			}))
		}},
		{"customer getBatchCollectStatus", "GET", "/customer/getBatchCollectStatus", map[string]string{"token": "T"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Customers.BatchCollectStatus(ctx, "T")) }},
		{"customer reverseCharge", "POST", "/customer/reverseCharge", map[string]string{"flowOrder": "42"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Customers.ReverseCharge(ctx, ReverseChargeRequest{FlowOrder: 42}))
			}},
		{"customer getCharges", "GET", "/customer/getCharges", map[string]string{"customerId": "cus_1", "fromDate": "2026-12-01", "status": "0"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Customers.Charges(ctx, ChargeListOptions{CustomerID: "cus_1", FromDate: day, Status: &zero}))
			}},
		{"customer getChargeAttemps", "GET", "/customer/getChargeAttemps", map[string]string{"customerId": "cus_1", "commerceOrder": "O"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Customers.ChargeAttempts(ctx, ChargeAttemptListOptions{CustomerID: "cus_1", CommerceOrder: "O"}))
			}},
		{"customer getSubscriptions", "GET", "/customer/getSubscriptions", map[string]string{"customerId": "cus_1", "filter": "sus"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Customers.Subscriptions(ctx, CustomerSubscriptionListOptions{CustomerID: "cus_1", Filter: "sus"}))
			}},

		// plans
		{"plans create", "POST", "/plans/create", map[string]string{
			"planId": "P1", "name": "Pro", "amount": "9990", "interval": "3", "interval_count": "1",
			"trial_period_days": "0", "urlCallback": "https://s/p",
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Plans.Create(ctx, PlanRequest{
				PlanID: "P1", Name: "Pro", Amount: 9990, Interval: Monthly, IntervalCount: 1,
				TrialPeriodDays: &zero, URLCallback: "https://s/p",
			}))
		}},
		{"plans get", "GET", "/plans/get", map[string]string{"planId": "P1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Plans.Get(ctx, "P1")) }},
		{"plans edit", "POST", "/plans/edit", map[string]string{"planId": "P1", "trial_period_days": "3"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Plans.Edit(ctx, PlanRequest{PlanID: "P1", TrialPeriodDays: &three}))
			}},
		{"plans delete", "POST", "/plans/delete", map[string]string{"planId": "P1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Plans.Delete(ctx, "P1")) }},
		{"plans list", "GET", "/plans/list", map[string]string{"filter": "Pro"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Plans.List(ctx, PlanListOptions{Filter: "Pro"})) }},

		// subscription
		{"subscription create", "POST", "/subscription/create", map[string]string{
			"planId": "P1", "customerId": "cus_1", "subscription_start": "2026-12-01", "couponId": "7",
			"trial_period_days": "0", "planAdditionalList": "[1,2]", "external_subscription_id": "X",
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Subscriptions.Create(ctx, CreateSubscriptionRequest{
				PlanID: "P1", CustomerID: "cus_1", Start: day, CouponID: 7, TrialPeriodDays: &zero,
				AdditionalItemIDs: []int64{1, 2}, ExternalID: "X",
			}))
		}},
		{"subscription get", "GET", "/subscription/get", map[string]string{"subscriptionId": "sus_1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.Get(ctx, "sus_1")) }},
		{"subscription list", "GET", "/subscription/list", map[string]string{"planId": "P1", "limit": "100"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Subscriptions.List(ctx, SubscriptionListOptions{PlanID: "P1", ListOptions: ListOptions{Limit: 100}}))
			}},
		{"subscription changeTrial", "POST", "/subscription/changeTrial", map[string]string{"subscriptionId": "sus_1", "trial_period_days": "0"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.ChangeTrial(ctx, "sus_1", 0)) }},
		{"subscription update", "POST", "/subscription/update", map[string]string{"subscriptionId": "sus_1", "external_subscription_id": "X"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.Update(ctx, "sus_1", "X")) }},
		{"subscription cancel", "POST", "/subscription/cancel", map[string]string{"subscriptionId": "sus_1", "at_period_end": "0"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.Cancel(ctx, "sus_1", false)) }},
		{"subscription addCoupon", "POST", "/subscription/addCoupon", map[string]string{"subscriptionId": "sus_1", "couponId": "7"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.AddCoupon(ctx, "sus_1", 7)) }},
		{"subscription deleteCoupon", "POST", "/subscription/deleteCoupon", map[string]string{"subscriptionId": "sus_1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.DeleteCoupon(ctx, "sus_1")) }},
		{"subscription addItem", "POST", "/subscription/addItem", map[string]string{"subscriptionId": "sus_1", "itemId": "5", "quantity": "2"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.AddItem(ctx, "sus_1", 5, 2)) }},
		{"subscription addItem default quantity", "POST", "/subscription/addItem", map[string]string{"subscriptionId": "sus_1", "itemId": "5"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.AddItem(ctx, "sus_1", 5, 0)) }},
		{"subscription updateItem", "POST", "/subscription/updateItem", map[string]string{"subscriptionId": "sus_1", "itemId": "5", "quantity": "0"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.UpdateItem(ctx, "sus_1", 5, 0)) }},
		{"subscription deleteItem", "POST", "/subscription/deleteItem", map[string]string{"subscriptionId": "sus_1", "itemId": "5"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.DeleteItem(ctx, "sus_1", 5)) }},
		{"subscription changePlan", "POST", "/subscription/changePlan", map[string]string{"subscriptionId": "sus_1", "newPlanId": "P2", "startDateOfNewPlan": "2026-12-01"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Subscriptions.ChangePlan(ctx, ChangePlanRequest{SubscriptionID: "sus_1", NewPlanID: "P2", StartDate: day}))
			}},
		{"subscription changePlanPreview", "POST", "/subscription/changePlanPreview", map[string]string{"subscriptionId": "sus_1", "newPlanId": "P2"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Subscriptions.ChangePlanPreview(ctx, ChangePlanRequest{SubscriptionID: "sus_1", NewPlanID: "P2"}))
			}},
		{"subscription changePlanCancel", "POST", "/subscription/changePlanCancel", map[string]string{"subscriptionId": "sus_1"}, `{"success":true}`,
			func(c *Client) (any, error) { return ok(c.Subscriptions.ChangePlanCancel(ctx, "sus_1")) }},

		// subscription_item
		{"subscription_item create", "POST", "/subscription_item/create", map[string]string{"name": "Extra", "currency": "CLP", "amount": "-500"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.SubscriptionItems.Create(ctx, CreateSubscriptionItemRequest{Name: "Extra", Currency: "CLP", Amount: -500}))
			}},
		{"subscription_item get", "GET", "/subscription_item/get", map[string]string{"itemId": "5"}, `{}`,
			func(c *Client) (any, error) { return ok(c.SubscriptionItems.Get(ctx, 5)) }},
		{"subscription_item edit", "POST", "/subscription_item/edit", map[string]string{"itemId": "5", "name": "N", "changeType": "all"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.SubscriptionItems.Edit(ctx, EditSubscriptionItemRequest{ItemID: 5, Name: "N", ChangeType: ChangeAll}))
			}},
		{"subscription_item delete", "POST", "/subscription_item/delete", map[string]string{"itemId": "5", "changeType": "to_future"}, `{}`,
			func(c *Client) (any, error) { return ok(c.SubscriptionItems.Delete(ctx, 5, ChangeFutureOnly)) }},
		{"subscription_item list", "GET", "/subscription_item/list", map[string]string{"status": "0"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.SubscriptionItems.List(ctx, SubscriptionItemListOptions{Status: &zero}))
			}},

		// coupon
		{"coupon create", "POST", "/coupon/create", map[string]string{
			"name": "OFF10", "percent_off": "10.5", "duration": "1", "times": "3", "max_redemptions": "50", "expires": "2026-12-01",
		}, `{}`, func(c *Client) (any, error) {
			return ok(c.Coupons.Create(ctx, CreateCouponRequest{
				Name: "OFF10", PercentOff: 10.5, Limited: true, Times: 3, MaxRedemptions: 50, Expires: day,
			}))
		}},
		{"coupon edit", "POST", "/coupon/edit", map[string]string{"couponId": "7", "name": "N"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Coupons.Edit(ctx, 7, "N")) }},
		{"coupon delete", "POST", "/coupon/delete", map[string]string{"couponId": "7"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Coupons.Delete(ctx, 7)) }},
		{"coupon get", "GET", "/coupon/get", map[string]string{"couponId": "7"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Coupons.Get(ctx, 7)) }},
		{"coupon list", "GET", "/coupon/list", map[string]string{}, `{}`,
			func(c *Client) (any, error) { return ok(c.Coupons.List(ctx, CouponListOptions{})) }},

		// invoice
		{"invoice get", "GET", "/invoice/get", map[string]string{"invoiceId": "9"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Invoices.Get(ctx, 9)) }},
		{"invoice cancel", "POST", "/invoice/cancel", map[string]string{"invoiceId": "9"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Invoices.Cancel(ctx, 9)) }},
		{"invoice outsidePayment", "POST", "/invoice/outsidePayment", map[string]string{"invoiceId": "9", "date": "2026-12-01", "comment": "cash"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Invoices.OutsidePayment(ctx, 9, day, "cash")) }},
		{"invoice getOverDue", "GET", "/invoice/getOverDue", map[string]string{"planId": "P1"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Invoices.Overdue(ctx, InvoiceListOptions{PlanID: "P1"})) }},
		{"invoice retryToCollect", "POST", "/invoice/retryToCollect", map[string]string{"invoiceId": "9"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Invoices.RetryToCollect(ctx, 9)) }},

		// settlement
		{"settlement getByDate", "GET", "/settlement/getByDate", map[string]string{"date": "2026-12-01"}, `[]`,
			func(c *Client) (any, error) { return ok(c.Settlements.ByDate(ctx, day)) }},
		{"settlement getById", "GET", "/settlement/getById", map[string]string{"id": "1001"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Settlements.Get(ctx, "1001")) }},
		{"settlement search", "GET", "/settlement/search", map[string]string{"startDate": "2026-12-01", "endDate": "2026-12-01", "currency": "CLP", "enterprise": "N"}, `[]`,
			func(c *Client) (any, error) {
				return ok(c.Settlements.Search(ctx, SettlementSearch{StartDate: day, EndDate: day, Currency: "CLP", Enterprise: "N"}))
			}},
		{"settlement getByIdv2", "GET", "/settlement/getByIdv2", map[string]string{"id": "1001"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Settlements.GetV2(ctx, "1001")) }},

		// merchant
		{"merchant create", "POST", "/merchant/create", map[string]string{"id": "NEG-A", "name": "A", "url": "https://a.cl"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Merchants.Create(ctx, MerchantRequest{ID: "NEG-A", Name: "A", URL: "https://a.cl"}))
			}},
		{"merchant edit", "POST", "/merchant/edit", map[string]string{"id": "NEG-A", "name": "B", "url": "https://b.cl"}, `{}`,
			func(c *Client) (any, error) {
				return ok(c.Merchants.Edit(ctx, MerchantRequest{ID: "NEG-A", Name: "B", URL: "https://b.cl"}))
			}},
		{"merchant delete", "POST", "/merchant/delete", map[string]string{"id": "NEG-A"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Merchants.Delete(ctx, "NEG-A")) }},
		{"merchant get", "GET", "/merchant/get", map[string]string{"id": "NEG-A"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Merchants.Get(ctx, "NEG-A")) }},
		{"merchant list", "GET", "/merchant/list", map[string]string{"filter": "Neg"}, `{}`,
			func(c *Client) (any, error) { return ok(c.Merchants.List(ctx, MerchantListOptions{Filter: "Neg"})) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, got := fakeFlow(t, http.StatusOK, tc.body)
			res, err := tc.call(c)
			if err != nil {
				t.Fatalf("call: %v", err)
			}
			if res == nil {
				t.Fatal("nil result")
			}
			if len(*got) != 1 {
				t.Fatalf("%d requests, want 1", len(*got))
			}
			r := (*got)[0]
			if r.method != tc.method || r.path != tc.path {
				t.Errorf("request %s %s, want %s %s", r.method, r.path, tc.method, tc.path)
			}
			if sent := r.sent(); !maps.Equal(sent, tc.params) {
				t.Errorf("params\n got %v\nwant %v", sent, tc.params)
			}
		})
	}
}

// TestRequiredParameters checks that calls missing a required parameter fail
// before reaching Flow.
func TestRequiredParameters(t *testing.T) {
	ctx := t.Context()
	calls := map[string]func(*Client) error{
		"struct field": func(c *Client) error { _, err := c.Payments.Create(ctx, CreatePaymentRequest{}); return err },
		"empty token":  func(c *Client) error { _, err := c.Payments.Status(ctx, ""); return err },
		"zero id":      func(c *Client) error { _, err := c.Invoices.Get(ctx, 0); return err },
		"reverse charge": func(c *Client) error {
			_, err := c.Customers.ReverseCharge(ctx, ReverseChargeRequest{})
			return err
		},
		"plan create": func(c *Client) error { _, err := c.Plans.Create(ctx, PlanRequest{PlanID: "P"}); return err },
		"list scope":  func(c *Client) error { _, err := c.Subscriptions.List(ctx, SubscriptionListOptions{}); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			c, got := fakeFlow(t, http.StatusOK, `{}`)
			if err := call(c); err == nil {
				t.Fatal("want error")
			}
			if len(*got) != 0 {
				t.Fatalf("sent %d requests", len(*got))
			}
		})
	}
}

// TestCallErrorsPropagate checks that an API error reaches the caller of
// the endpoints that post-process their result.
func TestCallErrorsPropagate(t *testing.T) {
	c, _ := fakeFlow(t, http.StatusUnauthorized, `{"code":401,"message":"nope"}`)
	ctx := t.Context()
	if _, err := c.Subscriptions.ChangePlanCancel(ctx, "sus_1"); err == nil {
		t.Error("ChangePlanCancel: want error")
	}
	if _, err := c.Settlements.ByDate(ctx, time.Now()); err == nil {
		t.Error("ByDate: want error")
	}
	if _, err := c.Settlements.Search(ctx, SettlementSearch{StartDate: time.Now(), EndDate: time.Now()}); err == nil {
		t.Error("Search: want error")
	}
}
