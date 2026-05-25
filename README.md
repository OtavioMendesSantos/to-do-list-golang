# To-Do List API (Go + Postgres)

API RESTful para gerenciamento de tarefas com autenticação JWT.

## Tecnologias

- **Linguagem:** [Go (Golang)](https://go.dev/) (v1.26+)
- **Framework Web:** [Gin Gonic](https://gin-gonic.com/) - Framework HTTP de alta performance.
- **ORM:** [GORM](https://gorm.io/) - ORM amigável para Go.
- **Banco de Dados:** [PostgreSQL](https://www.postgresql.org/) (v18) - Banco de dados relacional.
- **Autenticação:** [JWT (JSON Web Token)](https://jwt.io/) via `golang-jwt`.
- **Segurança:** [Bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) para hashing de senhas.
- **Configuração:** [godotenv](https://github.com/joho/godotenv) para leitura de arquivos `.env`.
- **Containerização:** [Docker](https://www.docker.com/) & [Docker Compose](https://docs.docker.com/compose/).
- **API Client:** [Bruno](https://usebruno.com/) para testes e documentação de endpoints.

## Estrutura do Projeto

O projeto segue uma estrutura modular em Go:

```bash
todo-list-go/
├─ bruno/               // Coleção de requisições para o [Bruno API Client](https://usebruno.com/).
├─ cmd/                 // Ponto de entrada da aplicação (`main.go`).
│  └─ server/
│     └─ main.go
├─ internal/            // Código privado da aplicação (não importável por outros módulos).
│  ├─ auth/             // Handlers e lógica de autenticação.  
│  │  └─ handler.go
│  ├─ config/           // Centralização e carregamento de configurações (.env).
│  │  └─ config.go
│  ├─ database/         // Conexão e inicialização do banco de dados.
│  │  └─ db.go
│  ├─ middleware/       // Middlewares da aplicação (ex: autenticação JWT).
│  │  └─ auth.go
│  ├─ models/           // Definições das entidades (User, Task).
│  │  ├─ task.go
│  │  └─ user.go
│  └─ tasks/            // Handlers e lógica de gerenciamento de tarefas.
│     └─ handler.go
├─ .env                 // Variáveis de ambiente.   
└─ docker-compose.yml   // Orquestração do banco de dados e da API.
```

## Pré-requisitos

- Docker e Docker Compose instalados.

## Configuração

1. Copie o arquivo de exemplo:

   ```bash
   cp .env.example .env
   ```

2. Ajuste as variáveis no `.env` se necessário.

## Como Rodar

Na raiz do projeto, execute:

```bash
docker compose up --build
```

A API estará disponível em `http://localhost:8080`.

## Endpoints Principais

### Autenticação

- `POST /auth/register`: Registro de usuário.
- `POST /auth/login`: Login para receber o token.

### Tarefas (Requer Header `Authorization: Bearer <token>`)

- `GET /tasks`: Lista todas as tarefas do usuário logado.
- `POST /tasks`: Cria uma nova tarefa.
- `PATCH /tasks/:id/complete`: Alterna o status de conclusão de uma tarefa.
- `DELETE /tasks/:id`: Remove uma tarefa.

## Coleção de API

A pasta `bruno/` contém uma coleção que pode ser importada no Bruno para testar os endpoints facilmente.
