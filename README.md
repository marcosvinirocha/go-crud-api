# API CRUD em Go com MongoDB

Api de CRUD desenvolvida em Go com MongoDB como banco de dados.

## Descrição do Projeto

Esta é uma API RESTful de CRUD (Create, Read, Update e Delete) desenvolvida em Go, utilizando MongoDB como banco de dados. A aplicação permite gerenciar tarefas com operações completas de CRUD e inclui documentação interativa via Swagger.

## Tecnologias Utilizadas

- **Go (Golang)** - Linguagem de programação
- **MongoDB** - Banco de dados NoSQL
- **Gin** - Framework web para Go
- **Swaggo** - Geração de documentação Swagger
- **go.mongodb.org/mongo-driver** - Driver do MongoDB para Go

## Pré-requisitos

Antes de executar este projeto, você precisa ter instalado:

- Go (versão 1.19 ou superior)
- MongoDB (executando localmente ou em outro servidor)
- Git

## Instalação e Configuração

### 1. Clonar o repositório

```bash
git clone https://github.com/marcosvinirocha/gocrudapi.git
cd gocrudapi
```

### 2. Instalar as dependências

```bash
go mod tidy
```

### 3. Configurar o MongoDB

Certifique-se de que o MongoDB está instalado e em execução na sua máquina:

#### Instalação no Ubuntu/Debian:
```bash
sudo apt-get install mongodb
sudo systemctl start mongodb
sudo systemctl enable mongodb
```

#### Instalação no CentOS/RHEL:
```bash
sudo yum install mongodb-server
sudo systemctl start mongod
sudo systemctl enable mongod
```

#### Instalação no macOS com Homebrew:
```bash
brew tap mongodb/brew
brew install mongodb-community
brew services start mongodb/brew/mongodb-community
```

#### Instalação com Docker:
```bash
docker run -d -p 27017:27017 --name mongodb mongo:latest
```

### 4. Executar a aplicação

```bash
go run main.go
```

A aplicação estará disponível em `http://localhost:8080`

## Endpoints da API

A API fornece os seguintes endpoints para gerenciamento de tarefas:

### Criar uma nova tarefa
- **POST** `/tasks`
- **Descrição**: Cria uma nova tarefa com os dados fornecidos
- **Corpo da Requisição**:
  ```json
  {
    "title": "Título da Tarefa",
    "description": "Descrição da tarefa",
    "completed": false,
    "due_date": "2023-12-31T23:59:59Z"
  }
  ```

### Listar todas as tarefas
- **GET** `/tasks`
- **Descrição**: Retorna uma lista de todas as tarefas cadastradas
- **Resposta**:
  ```json
  [
    {
      "id": "60d5e5b7e4b0a1c2d3e4f5a6",
      "title": "Título da Tarefa",
      "description": "Descrição da tarefa",
      "completed": false,
      "due_date": "2023-12-31T23:59:59Z",
      "create_at": "2023-10-01T10:00:00Z"
    }
  ]
  ```

### Atualizar uma tarefa
- **PUT** `/tasks/{id}`
- **Descrição**: Atualiza uma tarefa existente pelo ID
- **Parâmetros**:
  - `id` (path): ID da tarefa a ser atualizada
- **Corpo da Requisição**:
  ```json
  {
    "title": "Novo título",
    "description": "Nova descrição",
    "completed": true,
    "due_date": "2023-12-31T23:59:59Z"
  }
  ```

### Deletar uma tarefa
- **DELETE** `/tasks/{id}`
- **Descrição**: Remove uma tarefa pelo ID
- **Parâmetros**:
  - `id` (path): ID da tarefa a ser excluída

## Acessando a Documentação da API

O projeto inclui documentação interativa da API gerada com Swagger. Após iniciar a aplicação, acesse:

```
http://localhost:8080/swagger/index.html
```

A documentação permite testar os endpoints da API diretamente do navegador.

## Estrutura do Projeto

```
├── main.go              # Arquivo principal com as rotas e conexão com o banco
├── models/
│   └── task.go         # Define a estrutura da tarefa
├── docs/
│   ├── docs.go         # Documentação gerada automaticamente
│   ├── swagger.json    # Documentação no formato JSON
│   └── swagger.yaml    # Documentação no formato YAML
├── go.mod              # Arquivo com as dependências do projeto
└── go.sum              # Arquivo com os checksums das dependências
```

## Estrutura da Tarefa (Task)

A entidade Task contém os seguintes campos:

- `id` (string): ID único gerado automaticamente
- `title` (string): Título da tarefa
- `description` (string): Descrição detalhada da tarefa
- `completed` (boolean): Indica se a tarefa foi concluída
- `due_date` (string): Data limite para conclusão no formato ISO 8601
- `create_at` (string): Data de criação da tarefa no formato ISO 8601

## Contribuição

1. Faça um fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Faça commit das suas alterações (`git commit -m 'Adiciona nova feature'`)
4. Faça push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## Autor

**Marcos Vinicius Rocha**

## Licença

Este projeto está licenciado sob a Licença MIT - veja o arquivo [LICENSE](LICENSE) para detalhes.