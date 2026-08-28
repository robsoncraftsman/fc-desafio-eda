package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/entity"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/gateway/mocks"
)

func TestBalanceUpdatedEventHandler_Handle(t *testing.T) {
	balanceFromMatcher := mock.MatchedBy(func(b *entity.Balance) bool {
    	return b.AccountID == "73b88b57-bed9-493f-b2b2-cbe90b53170d" && b.Amount == 50.0
	})
	balanceToMatcher := mock.MatchedBy(func(b *entity.Balance) bool {
    	return b.AccountID == "1294aeac-04ca-4900-800b-5e81ccb1115a" && b.Amount == 10.0
	})
	balanceGatewayMock := &mocks.BalanceGatewayMock{}
	balanceGatewayMock.On("Save", mock.Anything).Return(nil)
	uc := NewBalanceUpdatedEventHandler(balanceGatewayMock)

	msg := `{"Name":"BalanceUpdated","Payload":{
		"account_id_from": "73b88b57-bed9-493f-b2b2-cbe90b53170d",
		"account_id_to": "1294aeac-04ca-4900-800b-5e81ccb1115a",
		"balance_account_id_from": 50,
		"balance_account_id_to": 10
	}}`

	err := uc.Handle(msg)
	
	assert.Nil(t, err)
	balanceGatewayMock.AssertExpectations(t)
	balanceGatewayMock.AssertNumberOfCalls(t, "Save", 2)
	balanceGatewayMock.AssertCalled(t, "Save", balanceFromMatcher)
	balanceGatewayMock.AssertCalled(t, "Save", balanceToMatcher)
}
