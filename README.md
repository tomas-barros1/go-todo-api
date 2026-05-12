# Todo API

Uma API RESTful de tarefas (Todo) com autenticação JWT, construída com [Fiber v3](https://docs.gofiber.io/) e [GORM](https://gorm.io/).

## Stack

- **Go** 1.26
- **Fiber v3** — framework HTTP
- **GORM** — ORM
- **MySQL** — banco de dados
- **JWT** — autenticação via tokens
- **go-envvar** — configuração por variáveis de ambiente

## Configuração

Copie o arquivo de exemplo e ajuste as variáveis:

```sh
cp .env.example .env
```

| Variável    | Descrição                    | Obrigatório |
|-------------|------------------------------|-------------|
| `DB_DSN`    | DSN de conexão do MySQL      | Não (tem default) |
| `SECRET_KEY`| Chave secreta para assinar JWTs | Sim       |

## Endpoints

### Autenticação (públicos)

| Método | Rota              | Descrição                |
|--------|-------------------|--------------------------|
| POST   | `/api/auth/register` | Cadastrar novo usuário |
| POST   | `/api/auth/login`    | Login, retorna JWT     |

### Todos (protegidos — requer Bearer token)

| Método | Rota              | Descrição                    |
|--------|-------------------|------------------------------|
| GET    | `/api/todos`      | Listar todos do usuário      |
| GET    | `/api/todos/:id`  | Buscar todo por ID           |
| POST   | `/api/todos`      | Criar novo todo              |
| PUT    | `/api/todos/:id`  | Atualizar todo (só o dono)   |
| DELETE | `/api/todos/:id`  | Deletar todo (só o dono)     |

## Modelos

### User

```json
{
  "ID": 1,
  "CreatedAt": "2026-01-01T00:00:00Z",
  "UpdatedAt": "2026-01-01T00:00:00Z",
  "username": "string",
  "password": "string (hash)"
}
```

### Todo

```json
{
  "ID": 1,
  "CreatedAt": "2026-01-01T00:00:00Z",
  "UpdatedAt": "2026-01-01T00:00:00Z",
  "description": "string",
  "done": false,
  "user_id": 1
}
```

## Como rodar

1. Certifique-se de ter MySQL rodando localmente.

2. Crie o banco de dados:

```sh
mysql -u root -p -e "CREATE DATABASE todo_api_go;"
```

3. Configure o `.env` com sua `SECRET_KEY` e `DB_DSN` se necessário.

4. Execute:

```sh
go run main.go
```

A API estará disponível em `http://localhost:3000`.

## Exemplo de uso

```sh
# Registrar
curl -X POST http://localhost:3000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user","password":"123"}'

# Login
curl -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"user","password":"123"}'

# Criar todo (copie o token do login)
curl -X POST http://localhost:3000/api/todos \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer SEU_TOKEN" \
  -d '{"description":"Estudar Go"}'
```

## Estrutura

```
├── config/       # Configuração via go-envvar
├── db/           # Conexão e migração do banco
├── dtos/         # Data Transfer Objects
├── handlers/     # Handlers HTTP (CRUD + auth)
├── middlewares/  # Middleware de autenticação JWT
├── models/       # Definição dos modelos (Todo, User)
├── routes/       # Registro de rotas
├── utils/        # Utilitários (JWT)
├── main.go       # Entry point
└── go.mod        # Módulo Go
```
