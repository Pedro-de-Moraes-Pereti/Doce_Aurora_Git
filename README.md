# Doce Aurora — Confeitaria Online

Projeto acadêmico de uma loja virtual de cupcakes e doces artesanais, reformulado visualmente com uma identidade própria em tons de ameixa, lavanda e creme.

## Autoria desta reformulação

**Pedro Moraes** — reformulação de identidade visual, textos de interface, organização de marca e personalização do projeto.

> Observação de atribuição: esta versão foi adaptada a partir de uma base técnica preexistente do projeto Cupcake Store. A personalização não altera eventuais direitos/licenças da base original e de bibliotecas de terceiros, como AdminLTE, Bootstrap, Go Fiber e GORM.

## Tecnologias

- Back-end: Go (Fiber)
- Front-end: HTML, CSS, JavaScript e AdminLTE/Bootstrap
- Banco de dados: SQLite ou PostgreSQL, conforme `.env`
- SQLite configurado com driver **Pure Go**, sem necessidade de GCC/CGO no Windows
- ORM: GORM

## Como executar

Pré-requisito: [Go 1.23 ou superior](https://go.dev/dl/) e conexão com a internet na primeira execução (para baixar as dependências).

1. Clone o repositório:

```bash
git clone https://github.com/Pedro-de-Moraes-Pereti/Doce_Aurora_Git.git
cd Doce_Aurora_Git
```

2. Crie o arquivo de configuração a partir do exemplo:

```bash
# Windows (cmd)
copy .env.example .env
# Linux / macOS
cp .env.example .env
```

3. Execute a aplicação:

```bash
# Windows (cmd)
set CGO_ENABLED=0
# Linux / macOS
export CGO_ENABLED=0

go mod tidy
go run .
```

4. Abra no navegador: http://localhost:8080

O banco SQLite (`doce_aurora.db`) é criado automaticamente na primeira execução, já com produtos, configurações da loja e as contas de demonstração abaixo.

No Windows, também é possível dar dois cliques em `INICIAR_DOCE_AURORA.bat`, que faz os passos 2 a 4 automaticamente.

## Testes automatizados

O projeto possui testes unitários e de integração (com banco SQLite temporário) para as principais regras de negócio: cadastro de usuário, senha, carrinho, estoque, pedidos, paginação e configuração da loja.

```bash
go test ./... -v
```

Para ver a cobertura dos testes:

```bash
go test ./models/... ./helpers/... -cover
```

## Identidade visual

A marca desta versão é **Doce Aurora**. O tema utiliza tons de ameixa e lavanda, botões arredondados, cartões com sombras suaves e uma interface mais acolhedora para a vitrine, autenticação e painel administrativo.

## Acesso administrativo inicial

- E-mail: `admin@doceaurora.local`
- Senha: `Aurora@2026`

## Conta de cliente para demonstração

- E-mail: `cliente@doceaurora.local`
- Senha: `Cliente@2026`
- Perfil: **Marina Silva**
- Tipo: cliente comum (`IsStaff = false`)

Essa conta já é criada automaticamente na inicialização do banco e possui perfil completo para testar login, carrinho, encomendas e edição de dados pessoais. Novos clientes também podem criar suas próprias contas pela página **Criar conta**.

No Windows, você também pode usar `INICIAR_DOCE_AURORA.bat` depois de instalar o Go.


## Correção para Windows

Esta versão substitui o driver SQLite baseado em CGO por um driver Pure Go. Isso corrige o erro `Binary was compiled with CGO_ENABLED=0, go-sqlite3 requires cgo to work`.
