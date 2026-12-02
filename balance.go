package agilisads

import (
	"context"
	"net/http"
)

// TestFundsResult is the response of Balance.AddTestFunds: the free test
// funds added and the new Test balances.
type TestFundsResult struct {
	Response
	ReturnCode string `json:"return_code"`

	// AmountAdded is the amount of free test funds added, in Currency.
	AmountAdded float64 `json:"amount_added"`

	// Currency is the organisation's billing currency.
	Currency string `json:"currency"`

	// Balance is your Test balance after the funds were added.
	Balance float64 `json:"balance"`

	// OrganisationBalance is the organisation's Test balance after the funds
	// were added: the total of everyone's Test balances.
	OrganisationBalance float64 `json:"organisation_balance"`

	Message string `json:"message"`
}

// BalanceService works with your balance.
type BalanceService struct{ client *Client }

// AddTestFunds adds free test funds to your Test balance
// (POST /balance/test-funds). Test keys only: nothing is charged and a Live
// balance never changes. A Live key gets a *PermissionError (HTTP 403,
// return_code E1).
func (s *BalanceService) AddTestFunds(ctx context.Context) (*TestFundsResult, error) {
	out := &TestFundsResult{}
	if err := s.client.do(ctx, &request{method: http.MethodPost, path: "/balance/test-funds"}, out); err != nil {
		return nil, err
	}
	return out, nil
}
