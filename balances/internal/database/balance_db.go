package database

import (
	"database/sql"
	"errors"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/entity"
)

type BalanceDB struct {
    DB *sql.DB
}

func NewBalanceDB(db *sql.DB) *BalanceDB {
    return &BalanceDB{
        DB: db,
    }
}

func (c *BalanceDB) Get(id string) (*entity.Balance, error) {
    Balance := &entity.Balance{}
    stmt, err := c.DB.Prepare("SELECT account_id, amount, updated_at FROM balances WHERE account_id = ?")
    if err != nil {
        return nil, err
    }
    defer stmt.Close()
    row := stmt.QueryRow(id)
    err = row.Scan(&Balance.AccountID, &Balance.Amount, &Balance.UpdatedAt);
    if (err != nil) {
        if (errors.Is(err, sql.ErrNoRows)) {
            return nil, nil
        }
        return nil, err
    }
    return Balance, nil
}

func (c *BalanceDB) Save(Balance *entity.Balance) error {
    stmt, err := c.DB.Prepare("UPDATE balances set amount = ?, updated_at = ? WHERE account_id = ?")
    if err != nil {
        return err
    }
    defer stmt.Close()
    result, err := stmt.Exec(Balance.Amount, Balance.UpdatedAt, Balance.AccountID)
    if err != nil {
        return err
    }
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if (rowsAffected == 0) {
		stmtInsert, err := c.DB.Prepare("INSERT INTO balances (account_id, amount, updated_at) VALUES (?, ?, ?)")
		if err != nil {
			return err
		}
		defer stmtInsert.Close()
		_, err = stmtInsert.Exec(Balance.AccountID, Balance.Amount, Balance.UpdatedAt)
		if err != nil {
			return err
		}
	}
    return nil
}
