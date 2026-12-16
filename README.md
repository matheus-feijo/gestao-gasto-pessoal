# Gestão de Gasto Pessoal

API em Go para controle de gastos pessoais. Projeto de estudo da linguagem.

**Stack:** Go, gorilla/mux, GORM, PostgreSQL.

## Estrutura de pastas

```
cmd/api/main.go            -> monta tudo e sobe o servidor
config/db.go               -> conexão com o banco
model/gasto.go             -> a entidade (tabela)
internal/health/routes.go  -> rota de health check
internal/gasto/
    dto.go                 -> o que entra e sai da API
    repository.go          -> fala com o banco (GORM)
    handler.go             -> fala HTTP
    routes.go              -> registra as rotas
```

### Regra de ouro

Cada camada conhece só o seu mundo:

- o **handler** não conhece o GORM;
- o **repositório** não conhece HTTP;
- só o **`main`** conhece todas as peças e as conecta.

### Cadeia de dependências

```
db -> repository -> handler -> rotas
```

Cada elo recebe o que precisa do anterior por parâmetro (injeção de dependência), sem variáveis globais.

### `internal`

Pasta com regra do compilador: pacotes dentro dela só podem ser importados por código deste mesmo módulo.

## Rotas

| Operação | Método | Rota | Sucesso |
|---|---|---|---|
| Criar | POST | `/gastos` | 201 |
| Listar | GET | `/gastos` | 200 |
| Buscar um | GET | `/gastos/{id}` | 200 |
| Atualizar | PUT | `/gastos/{id}` | 200 |
| Deletar | DELETE | `/gastos/{id}` | 204 |
| Health | GET | `/health` | 200 |

## Boas práticas adotadas

- DTO separado do model, para o cliente não conseguir gravar `id` ou `created_at`.
- `context.Context` como primeiro parâmetro do repositório.
- Repositório traduz erros do GORM para erros do domínio (ex.: `ErrNaoEncontrado`).
- Erro interno vai para o log; o cliente recebe mensagem genérica.
- Erro de entrada responde 4xx; erro do servidor responde 5xx.

## Material de estudo

- [Arquitetura hexagonal em Go](https://claude.ai/artifact/Hgs2RV2d6yAzJJoEMZoFAa): guia com diagrama, código por camada, testes, pegadinhas e quiz.

## Como rodar

1. Crie um `.env` na raiz com `DATABASE_URL` apontando para o Postgres.
2. Rode `go run ./cmd/api` (ou `air`, que já está como tool no `go.mod`).
3. O servidor sobe na porta `9191`.

A tabela é criada pelo `AutoMigrate` do GORM ao iniciar.
