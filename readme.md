# Company CRUD API (Go + MongoDB)

Este repositório contém um CRUD completo para gerenciamento de empresas
utilizando **Golang**, **MongoDB**, arquitetura limpa e camadas bem
definidas.

## 🚀 Funcionalidades

-   Criar empresa\
-   Listar empresas\
-   Buscar por ID\
-   Atualizar\
-   Deletar

## 📁 Estrutura do Projeto

    cmd/server/main.go
    internal/
      models/company.go
      repository/
      service/
      handler/
    pkg/

## ▶️ Executando o Projeto

``` bash
go mod tidy
go run cmd/server/main.go
```

## 🧪 Testes

``` bash
go test ./...
```

## 🛠 Tecnologias

-   Go 1.22+
-   MongoDB
-   Gorilla Mux
-   Clean Architecture
