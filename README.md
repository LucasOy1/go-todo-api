# go-todo-api

API REST para gerenciamento de tarefas desenvolvida em Go com PostgreSQL.

## Tecnologias

- Go 1.22
- PostgreSQL
- chi

## Como rodar

### Pré-requisitos
- Go 1.22+
- PostgreSQL

### Passos

```bash
# Clone o repositório
git clone https://github.com/LucasOy1/go-todo-api.git
cd go-todo-api

# Instale as dependências
go mod tidy

# Configure o banco no main.go
# Troque o dsn pela sua conexão

# Rode a aplicação
go run cmd/api/main.go
```

## Endpoints

| Método | Rota | Descrição |
|--------|------|-----------|
| POST | /tasks | Cria uma tarefa |
| GET | /tasks | Lista todas as tarefas |
| GET | /tasks/{id} | Busca tarefa por ID |
| PUT | /tasks/{id} | Atualiza uma tarefa |
| DELETE | /tasks/{id} | Remove uma tarefa |