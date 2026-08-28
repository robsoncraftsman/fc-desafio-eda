# Repositório com o desafio do módulo EDA - Event Driven Architecture do curso Full Cycle

https://plataforma.fullcycle.com.br/

## Referências

> Este repositório foi criado como fork do repositório https://github.com/devfullcycle/fc-eda

## Para rodar o projeto

> docker compose up -d

## Para executar as requisições

> Utilize o arquivo "api.http"

## Para acessar o MySQL do Wallet Core

> docker container exec -it fc-eda-mysql-wallet-core bash -c 'mysql -u root -p wallet'

Senha "root"

## Para acessar o MySQL do Balances

> docker container exec -it fc-eda-mysql-balances bash -c 'mysql -u root -p balances'

Senha "root"