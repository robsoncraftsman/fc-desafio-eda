package handler

import "fmt"

type BalanceUpdatedEventHandler struct {
}

func NewBalanceUpdatedEventHandler() *BalanceUpdatedEventHandler {
	return &BalanceUpdatedEventHandler{}
}

func (e BalanceUpdatedEventHandler) Handle(msg string) {
	fmt.Println("Mensagem recebida pelo BalanceUpdatedEventHandler: " + msg)
}
