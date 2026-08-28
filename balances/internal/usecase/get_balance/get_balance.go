package get_balance

import (
	"time"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/gateway"
)

type GetBalanceInputDTO struct {
	AccountID string
}

type GetBalanceOutputDTO struct {
	AccountID string    `json:"account_id"`
	Amount    float64   `json:"amount"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type GetBalanceUseCase struct {
	BalanceGateway gateway.BalanceGateway
}

func NewGetBalanceUseCase(b gateway.BalanceGateway) *GetBalanceUseCase {
	return &GetBalanceUseCase{
		BalanceGateway: b,
	}
}

func (uc *GetBalanceUseCase) Execute(input GetBalanceInputDTO) (*GetBalanceOutputDTO, error) {
	balance, err := uc.BalanceGateway.Get(input.AccountID)
	if err != nil {
		return nil, err
	}
	if (balance == nil) {
		return nil, nil
	}
	output := &GetBalanceOutputDTO{
		AccountID: balance.AccountID,
		Amount:    balance.Amount,
		UpdatedAt: balance.UpdatedAt,
	}
	return output, nil
}
