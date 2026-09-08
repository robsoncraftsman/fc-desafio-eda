package main

import (
	"database/sql"
	"fmt"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/database"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/event/handler"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/usecase/get_balance"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/web"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/web/webserver"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/pkg/kafka"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", "root", "root", "mysql-balances", "3307", "balances"))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	exec("DROP TABLE IF EXISTS balances", db)
	exec("CREATE TABLE balances (account_id varchar(255), amount int, updated_at date)", db)

	balanceDb := database.NewBalanceDB(db)

	getBalanceUseCase := get_balance.NewGetBalanceUseCase(balanceDb)

	webserver := webserver.NewWebServer(":3003")

	balanceHandler := web.NewWebBalanceHandler(*getBalanceUseCase)

	webserver.Get("/balances/{accountID}", balanceHandler.GetBalance)

	configMap := ckafka.ConfigMap{
		"bootstrap.servers": "kafka:29092",
		"group.id":          "wallet",
	}

	balanceUpdatedEventHandler := handler.NewBalanceUpdatedEventHandler(balanceDb)

	balancesConsumer := kafka.NewKafkaConsumer(&configMap, []string{"balances"}, *balanceUpdatedEventHandler)
	go balancesConsumer.Listen()

	fmt.Println("Balances Server is running")
	webserver.Start()
}

func exec(sql string, db * sql.DB) {
	_, err := db.Exec(sql)
	if err != nil {
		panic(err)
	}
}
