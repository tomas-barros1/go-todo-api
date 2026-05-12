# Todo API

Uma API RESTful de tarefas (Todo) construída com [Fiber v3](https://docs.gofiber.io/) e [GORM](https://gorm.io/).

## Stack

- **Go** 1.26
- **Fiber v3** — framework HTTP
- **GORM** — ORM
- **MySQL** — banco de dados

## Endpoints

| Método | Rota              | Descrição           |
|--------|-------------------|---------------------|
| GET    | `/api/todos`      | Listar todos        |
| GET    | `/api/todos/:id`  | Buscar por ID       |
| POST   | `/api/todos`      | Criar todo          |
| PUT    | `/api/todos/:id`  | Atualizar todo      |
| DELETE | `/api/todos/:id`  | Deletar todo        |

## Modelo

```json
{
  "ID": 1,
  "CreatedAt": "2026-01-01T00:00:00Z",
  "UpdatedAt": "2026-01-01T00:00:00Z",
  "DeletedAt": null,
  "description": "string",
  "done": false
}
```

## Como rodar

1. Certifique-se de ter MySQL rodando localmente.

2. Crie o banco de dados:

```sh
mysql -u root -p -e "CREATE DATABASE todo_api_go;"
```

3. Configure a DSN em `db/db.go` se necessário (padrão: `root:root@tcp(127.0.0.1:3306)/todo_api_go`).

4. Execute:

```sh
go run main.go
```

A API estará disponível em `http://localhost:3000`.

## Estrutura

```
├── db/            # Conexão e migração do banco
├── handlers/      # Handlers HTTP (CRUD)
├── models/        # Definição dos modelos
├── routes/        # Registro de rotas
├── main.go        # Entry point
└── go.mod         # Módulo Go
```
