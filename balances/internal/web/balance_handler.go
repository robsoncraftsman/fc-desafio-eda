package web

import (
	"encoding/json"
	"net/http"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/usecase/get_balance"
)

type WebBalanceHandler struct {
    GetBalanceUseCase get_balance.GetBalanceUseCase
}

func NewWebBalanceHandler(getBalanceUseCase get_balance.GetBalanceUseCase) *WebBalanceHandler {
    return &WebBalanceHandler{
        GetBalanceUseCase: getBalanceUseCase,
    }
}

func (h *WebBalanceHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
    var dto get_balance.GetBalanceInputDTO
    err := json.NewDecoder(r.Body).Decode(&dto)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    output, err := h.GetBalanceUseCase.Execute(dto)
    if err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    err = json.NewEncoder(w).Encode(output)
    if err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
}