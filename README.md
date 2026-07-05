# tutorial_api_go

Projeto de exemplo em Go para criar uma API REST simples.

## Descrição

Este repositório contém um tutorial de API em Go. Ele mostra como estruturar um projeto, criar endpoints básicos e rodar uma aplicação HTTP usando o padrão `net/http`.

## Pré-requisitos

- Go 1.20+
- PostgreSQL
- Docker
- Git

## Instalação

1. Clone o repositório:

   ```bash
   git clone https://github.com/herlonrl/tutorial_api_go.git
   cd tutorial_api_go
   ```

2. Instale dependências (se houver):

   ```bash
   go mod download
   ```

## Uso

Execute a aplicação:

```bash
go run .
```

A API estará disponível em `http://localhost:8080`.

## Endpoints

- `GET /` - Retorna uma mensagem de boas-vindas.
- `GET /health` - Retorna o status da API.

## Contribuição

Pull requests são bem-vindos.

## Licença

Este projeto está sob a licença MIT.
