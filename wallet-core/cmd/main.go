package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com.br/devfullcycle/fc-ms-wallet/internal/database"
	"github.com.br/devfullcycle/fc-ms-wallet/internal/event"
	"github.com.br/devfullcycle/fc-ms-wallet/internal/event/handler"
	createaccount "github.com.br/devfullcycle/fc-ms-wallet/internal/usecase/create_account"
	"github.com.br/devfullcycle/fc-ms-wallet/internal/usecase/create_client"
	"github.com.br/devfullcycle/fc-ms-wallet/internal/usecase/create_transaction"
	"github.com.br/devfullcycle/fc-ms-wallet/internal/web"
	"github.com.br/devfullcycle/fc-ms-wallet/internal/web/webserver"
	"github.com.br/devfullcycle/fc-ms-wallet/pkg/events"
	"github.com.br/devfullcycle/fc-ms-wallet/pkg/kafka"
	"github.com.br/devfullcycle/fc-ms-wallet/pkg/uow"
	ckafka "github.com/confluentinc/confluent-kafka-go/kafka"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", "root", "root", "mysql-wallet-core", "3306", "wallet"))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	exec("DROP TABLE IF EXISTS clients", db)
    exec("CREATE TABLE clients (id varchar(255), name varchar(255), email varchar(255), created_at date)", db)
	exec("INSERT INTO clients (id, name, email, created_at) values ('0671e82b-aaa7-4728-895d-22bc50419993', 'Maria','maria@email.com', now())", db)
	exec("INSERT INTO clients (id, name, email, created_at) values ('abd18b6b-7f45-4d9f-85d9-35c6bfd420b2', 'Paulo','paulo@email.com', now())", db)

	exec("DROP TABLE IF EXISTS accounts", db)
	exec("CREATE TABLE accounts (id varchar(255), client_id varchar(255), balance int, created_at date)", db)
	exec("INSERT INTO accounts (id, client_id, balance, created_at) values ('11b76b4b-8e93-4e81-96e7-d50823d1d776','0671e82b-aaa7-4728-895d-22bc50419993', 1000, now())", db)
	exec("INSERT INTO accounts (id, client_id, balance, created_at) values ('2e22726b-cb0c-4047-adec-f4e5343e7246','abd18b6b-7f45-4d9f-85d9-35c6bfd420b2', 1000, now())", db)

	exec("DROP TABLE IF EXISTS transactions", db)
	exec("CREATE TABLE transactions (id varchar(255), account_id_from varchar(255), account_id_to varchar(255), amount int, created_at date)", db)

	configMap := ckafka.ConfigMap{
		"bootstrap.servers": "kafka:29092",
		"group.id":          "wallet",
	}
	kafkaProducer := kafka.NewKafkaProducer(&configMap)

	eventDispatcher := events.NewEventDispatcher()
	eventDispatcher.Register("TransactionCreated", handler.NewTransactionCreatedKafkaHandler(kafkaProducer))
	eventDispatcher.Register("BalanceUpdated", handler.NewUpdateBalanceKafkaHandler(kafkaProducer))
	transactionCreatedEvent := event.NewTransactionCreated()
	balanceUpdatedEvent := event.NewBalanceUpdated()

	clientDb := database.NewClientDB(db)
	accountDb := database.NewAccountDB(db)

	ctx := context.Background()
	uow := uow.NewUow(ctx, db)

	uow.Register("AccountDB", func(tx *sql.Tx) interface{} {
		return database.NewAccountDB(db)
	})

	uow.Register("TransactionDB", func(tx *sql.Tx) interface{} {
		return database.NewTransactionDB(db)
	})
	createTransactionUseCase := create_transaction.NewCreateTransactionUseCase(uow, eventDispatcher, transactionCreatedEvent, balanceUpdatedEvent)
	createClientUseCase := create_client.NewCreateClientUseCase(clientDb)
	createAccountUseCase := createaccount.NewCreateAccountUseCase(accountDb, clientDb)

	webserver := webserver.NewWebServer(":8080")

	clientHandler := web.NewWebClientHandler(*createClientUseCase)
	accountHandler := web.NewWebAccountHandler(*createAccountUseCase)
	transactionHandler := web.NewWebTransactionHandler(*createTransactionUseCase)

	webserver.AddHandler("/clients", clientHandler.CreateClient)
	webserver.AddHandler("/accounts", accountHandler.CreateAccount)
	webserver.AddHandler("/transactions", transactionHandler.CreateTransaction)

	fmt.Println("Server is running")
	webserver.Start()
}

func exec(sql string, db * sql.DB) {
	_, err := db.Exec(sql)
	if err != nil {
		panic(err)
	}
}
