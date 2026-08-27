package database

import (
	"database/sql"
	"testing"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/entity"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/suite"
)

type BalanceDBTestSuite struct {
	suite.Suite
	db        *sql.DB
	balanceDB *BalanceDB
}

func (s *BalanceDBTestSuite) SetupSuite() {
	db, err := sql.Open("sqlite3", ":memory:")
	s.Nil(err)
	s.db = db
	db.Exec("CREATE TABLE Balances (account_id varchar(255), amount int, updated_at date)")
	s.balanceDB = NewBalanceDB(db)
}

func (s *BalanceDBTestSuite) TearDownSuite() {
	defer s.db.Close()
	s.db.Exec("DROP TABLE Balances")
}

func TestBalanceDBTestSuite(t *testing.T) {
	suite.Run(t, new(BalanceDBTestSuite))
}

func (s *BalanceDBTestSuite) TestSave() {
	balance := entity.NewBalance("35eb043a-ab88-4deb-98fb-b280d156c5c2", 50)
	err := s.balanceDB.Save(balance)
	s.Nil(err)

	balanceDB, err := s.balanceDB.Get(balance.AccountID)
	s.Nil(err)
	s.Equal("35eb043a-ab88-4deb-98fb-b280d156c5c2", balanceDB.AccountID)
	s.Equal(50.0, balanceDB.Amount)
}

func (s *BalanceDBTestSuite) TestUpdate() {
	balance1 := entity.NewBalance("35eb043a-ab88-4deb-98fb-b280d156c5c2", 100)
	err := s.balanceDB.Save(balance1)
	s.Nil(err)

	balance2 := entity.NewBalance("35eb043a-ab88-4deb-98fb-b280d156c5c2", 200)
	err = s.balanceDB.Save(balance2)
	s.Nil(err)

	balanceDB, err := s.balanceDB.Get(balance1.AccountID)
	s.Nil(err)
	s.Equal("35eb043a-ab88-4deb-98fb-b280d156c5c2", balanceDB.AccountID)
	s.Equal(200.0, balanceDB.Amount)
}

func (s *BalanceDBTestSuite) TestGet() {
	balance := entity.NewBalance("35eb043a-ab88-4deb-98fb-b280d156c5c2", 300)
	s.balanceDB.Save(balance)

	balanceDB, err := s.balanceDB.Get(balance.AccountID)
	s.Nil(err)
	s.Equal("35eb043a-ab88-4deb-98fb-b280d156c5c2", balanceDB.AccountID)
	s.Equal(300.0, balanceDB.Amount)
}
