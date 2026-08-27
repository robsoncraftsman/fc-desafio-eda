package main

import (
	"database/sql"
	"fmt"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/database"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/event/consumer"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/usecase/get_balance"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/web"
	"github.com.br/devfullcycle/fc-desafio-eda-balances/internal/web/webserver"
	
	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", "root", "root", "mysql-balances", "3316", "balances"))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	db.Exec("DROP TABLE IF EXISTS balances")
	db.Exec("CREATE TABLE balances (account_id varchar(255), amount int, updated_at date)")

	configMap := ckafka.ConfigMap{
		"bootstrap.servers": "kafka:29092",
		"group.id":          "wallet",
	}

	updateBalanceKafkaConsumer := consumer.NewUpdateBalanceKafkaConsumer(&configMap, []string{"balances"})
	go updateBalanceKafkaConsumer.Listen()

	balanceDb := database.NewBalanceDB(db)

	getBalanceUseCase := get_balance.NewGetBalanceUseCase(balanceDb)

	webserver := webserver.NewWebServer(":3003")

	balanceHandler := web.NewWebBalanceHandler(*getBalanceUseCase)

	webserver.AddHandler("/balances", balanceHandler.GetBalance)

	fmt.Println("Balances Server is running")
	webserver.Start()
}
