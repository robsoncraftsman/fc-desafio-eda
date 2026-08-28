package get_balance

import (
	"testing"
	
	"github.com/stretchr/testify/assert"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/entity"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/gateway/mocks"
)

func TestGetBalanceUseCase_Execute(t *testing.T) {
	balance := entity.NewBalance("00706b68-01f8-4738-b368-9a332ba30fc2", 350);
	balanceMock := &mocks.BalanceGatewayMock{}
	balanceMock.On("Get", balance.AccountID).Return(balance, nil)
	
	uc := NewGetBalanceUseCase(balanceMock)
	inputDto := GetBalanceInputDTO{
		AccountID: balance.AccountID,
	}
	output, err := uc.Execute(inputDto)
	assert.Nil(t, err)
	assert.Equal(t, "00706b68-01f8-4738-b368-9a332ba30fc2", output.AccountID)
	assert.Equal(t, 350.0, output.Amount)
	
	balanceMock.AssertExpectations(t)
	balanceMock.AssertNumberOfCalls(t, "Get", 1)
}


