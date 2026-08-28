package handler

import (
	"encoding/json"
	"fmt"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/entity"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/gateway"
)

type BalanceUpdatedEventHandler struct {
	BalanceGateway gateway.BalanceGateway
}

func NewBalanceUpdatedEventHandler(b gateway.BalanceGateway) *BalanceUpdatedEventHandler {
	return &BalanceUpdatedEventHandler{
		BalanceGateway: b,	
	}
}

type BalanceMessageDTO struct {
	Name string
	Payload *BalanceMessagePayloadDTO
}

type BalanceMessagePayloadDTO struct {
	AccountIdFrom string  `json:"account_id_from"`
	AccountIdTo	  string  `json:"account_id_to"`
	BalanceFrom   float64 `json:"balance_account_id_from"`
	BalanceTo     float64 `json:"balance_account_id_to"`
}

func (e BalanceUpdatedEventHandler) Handle(msg string) (error) {
	fmt.Println("Mensagem recebida pelo BalanceUpdatedEventHandler: " + msg)

	var balanceMessageDTO BalanceMessageDTO
	err := json.Unmarshal([]byte(msg), &balanceMessageDTO)
	if err != nil {
		fmt.Printf("Error parsing JSON: %v \n", err)
		return err
	}
	var balanceMessagePayloadDTO = balanceMessageDTO.Payload;

	balanceFrom := entity.NewBalance(balanceMessagePayloadDTO.AccountIdFrom, float64(balanceMessagePayloadDTO.BalanceFrom))	
	err = e.BalanceGateway.Save(balanceFrom);
	if (err != nil) {
		return err
	}

	balanceTo := entity.NewBalance(balanceMessagePayloadDTO.AccountIdTo, float64(balanceMessagePayloadDTO.BalanceTo))	
	err = e.BalanceGateway.Save(balanceTo);
	if (err != nil) {
		return err
	}

	return nil
}
