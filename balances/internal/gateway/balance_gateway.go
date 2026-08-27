package gateway

import (
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/entity"
)

type BalanceGateway interface {
	Get(accountID string) (*entity.Balance, error)
	Save(balance *entity.Balance) error
}