package web

import (
    "fmt"
	"encoding/json"
	"net/http"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/usecase/get_balance"

    "github.com/go-chi/chi/v5"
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
    accountID := chi.URLParam(r, "accountID");
    fmt.Printf("Buscando saldo da conta %s \n", accountID)

    var dto = get_balance.GetBalanceInputDTO{
        AccountID: accountID,
    }

    output, err := h.GetBalanceUseCase.Execute(dto)
    if err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        return
    }

    if (output == nil) {
        w.WriteHeader(http.StatusNotFound)    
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