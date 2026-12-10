package flow

import (
	"context"
	"time"
)

// SettlementService covers Flow's settlements ("liquidaciones"): what Flow
// transferred and billed you.
type SettlementService struct{ c *Client }

// Settlement is a settlement in Flow's original format.
type Settlement struct {
	ID             int64  `json:"id"`
	Date           string `json:"date"`
	RUT            string `json:"rut"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	InitialBalance Amount `json:"initialBalance"`
	Transferred    Amount `json:"transferred"`
	Billed         Amount `json:"billed"`
	// FinalBalance below zero is money you owe Flow.
	FinalBalance             Amount              `json:"finalBalance"`
	Enterprise               string              `json:"enterprise"` // R regulated, N not
	TransferredSummary       []SettlementSummary `json:"transferredSummary"`
	BilledSummary            []SettlementSummary `json:"billedSummary"`
	TransfersDetail          []TransferDetail    `json:"transfersDetail"`
	PaymentsDetail           []PaymentDetail     `json:"paymentsDetail"`
	GeneralReturnsDetail     []GeneralDetail     `json:"generalReturnsDetail"`
	RefundReturnsDetail      []RefundDetail      `json:"refundReturnsDetail"`
	RefundWithholdingDetail  []RefundDetail      `json:"refundWithholdingDetail"`
	GeneralWithholdingDetail []GeneralDetail     `json:"generalWithholdingDetail"`
	RefundBilledDetail       []RefundDetail      `json:"refundBilledDetail"`
}

// SettlementSummary is a line of a settlement summary.
type SettlementSummary struct {
	Item   string `json:"item"`
	Amount Amount `json:"amount"`
	Taxes  Amount `json:"taxes"`
}

// TransferDetail is a bank transfer of a settlement.
type TransferDetail struct {
	Date    string `json:"date"`
	Name    string `json:"name"`
	Bank    string `json:"bank"`
	Account string `json:"account"`
	Type    string `json:"type"`
	RUT     string `json:"rut"`
	Email   string `json:"email"`
	Amount  Amount `json:"amount"`
	Status  string `json:"status"`
}

// PaymentDetail is a payment included in a settlement.
type PaymentDetail struct {
	ID      int64  `json:"id"`
	Date    string `json:"date"`
	Subject string `json:"subject"`
	Media   string `json:"media"`
	Amount  Amount `json:"amount"`
	Rate    Amount `json:"rate"`
	Fee     Amount `json:"fee"`
}

// GeneralDetail is a return or withholding in a settlement.
type GeneralDetail struct {
	ID      int64  `json:"id"`
	Date    string `json:"date"`
	Subject string `json:"subject"`
	Amount  Amount `json:"amount"`
}

// RefundDetail is a refund in a settlement.
type RefundDetail struct {
	ID            int64  `json:"id"`
	Date          string `json:"date"`
	ReceiverEmail string `json:"receiverEmail"`
	PaymentID     int64  `json:"paymentId"`
	Amount        Amount `json:"amount"`
	Fee           Amount `json:"fee"`
}

// SettlementHeader is a settlement in Flow's current format, without
// detail, as [SettlementService.Search] returns it.
type SettlementHeader struct {
	ID             int64  `json:"id"`
	Date           string `json:"date"`
	TaxID          string `json:"taxId"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Currency       string `json:"currency"`
	InitialBalance Amount `json:"initial_balance"`
	FinalBalance   Amount `json:"final_balance"`
	Transferred    Amount `json:"transferred"`
	Billed         Amount `json:"billed"`
	Enterprise     string `json:"enterprise"`
}

// SettlementV2 is a settlement in Flow's current format.
type SettlementV2 struct {
	SettlementHeader
	Summary struct {
		Transferred []SettlementSummary        `json:"transferred"`
		Commission  []SettlementCommission     `json:"commission"`
		Payment     []SettlementPaymentSummary `json:"payment"`
		Credit      []SettlementMovement       `json:"credit"`
		Debit       []SettlementMovement       `json:"debit"`
		Billed      []SettlementBilled         `json:"billed"`
	} `json:"summary"`
	Detail struct {
		Payment []SettlementPayment `json:"payment"`
		Debit   []SettlementEntry   `json:"debit"`
		Credit  []SettlementEntry   `json:"credit"`
	} `json:"detail"`
}

// SettlementCommission is a commission line of a settlement.
type SettlementCommission struct {
	Type   string `json:"type"`
	Amount Amount `json:"amount"`
	Taxes  Amount `json:"taxes"`
	Total  Amount `json:"total"`
}

// SettlementPaymentSummary groups a settlement's payments by method.
type SettlementPaymentSummary struct {
	PaymentMethod string `json:"paymentMethod"`
	Brand         string `json:"brand"`
	Operations    int    `json:"operations"`
	Amount        Amount `json:"amount"`
	Rate          Amount `json:"rate"`
	Fixed         Amount `json:"fixed"`
	Commission    Amount `json:"commission"`
	Taxes         Amount `json:"taxes"`
	Balance       Amount `json:"balance"`
}

// SettlementMovement is a credit or debit summary of a settlement.
type SettlementMovement struct {
	Type       string `json:"type"`
	Operations int    `json:"operations"`
	Amount     Amount `json:"amount"`
	Commission Amount `json:"commission"`
	Taxes      Amount `json:"taxes"`
	Balance    Amount `json:"balance"`
}

// SettlementBilled is a billed line of a settlement.
type SettlementBilled struct {
	Type    string `json:"type"`
	Amount  Amount `json:"amount"`
	Taxes   Amount `json:"taxes"`
	Balance Amount `json:"balance"`
}

// SettlementPayment is a payment in a settlement's detail.
type SettlementPayment struct {
	TrxID         int64  `json:"trxId"`
	Date          string `json:"date"`
	Concept       string `json:"concept"`
	PaymentMethod string `json:"paymentMethod"`
	Amount        Amount `json:"amount"`
	Rate          Amount `json:"rate"`
	Commission    Amount `json:"commission"`
	Taxes         Amount `json:"taxes"`
	Balance       Amount `json:"balance"`
}

// SettlementEntry is a credit or debit in a settlement's detail.
type SettlementEntry struct {
	ID         int64  `json:"id"`
	Date       string `json:"date"`
	Concept    string `json:"concept"`
	TrxID      Amount `json:"trxId"`
	Amount     Amount `json:"amount"`
	Commission Amount `json:"commission"`
	Taxes      Amount `json:"taxes"`
	Balance    Amount `json:"balance"`
}

// SettlementSearch selects settlements by date range.
type SettlementSearch struct {
	StartDate time.Time `form:"startDate,required"`
	EndDate   time.Time `form:"endDate,required"`
	Currency  string    `form:"currency"`
	// Enterprise is "R" (regulated) or "N" (not regulated).
	Enterprise string `form:"enterprise"`
}

// ByDate returns the settlements of a day, in the original format.
func (s *SettlementService) ByDate(ctx context.Context, date time.Time) ([]Settlement, error) {
	res, err := get[[]Settlement](ctx, s.c, "/settlement/getByDate", struct {
		Date time.Time `form:"date,required"`
	}{date})
	if err != nil {
		return nil, err
	}
	return *res, nil
}

// Get returns a settlement in the original format.
func (s *SettlementService) Get(ctx context.Context, id string) (*Settlement, error) {
	return get[Settlement](ctx, s.c, "/settlement/getById", param{"id", id})
}

// Search returns the settlements in a date range, in the current format
// without detail.
func (s *SettlementService) Search(ctx context.Context, req SettlementSearch) ([]SettlementHeader, error) {
	res, err := get[[]SettlementHeader](ctx, s.c, "/settlement/search", req)
	if err != nil {
		return nil, err
	}
	return *res, nil
}

// GetV2 returns a settlement in the current format, with detail.
func (s *SettlementService) GetV2(ctx context.Context, id string) (*SettlementV2, error) {
	return get[SettlementV2](ctx, s.c, "/settlement/getByIdv2", param{"id", id})
}
