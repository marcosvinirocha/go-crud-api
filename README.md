# API CRUD em Go com MongoDB - Clean Architecture

API de CRUD desenvolvida em Go com MongoDB como banco de dados, seguindo os princípios da Clean Architecture para garantir baixo acoplamento, alta coesão e independência de frameworks, bancos de dados e interfaces externas.

## Descrição do Projeto

Esta é uma API RESTful de CRUD (Create, Read, Update e Delete) desenvolvida em Go, utilizando MongoDB como banco de dados e seguindo os princípios da Clean Architecture. A aplicação permite gerenciar tarefas com operações completas de CRUD.

A arquitetura limpa garante que a lógica de negócios esteja isolada de detalhes técnicos, permitindo fácil manutenção, testes e substituição de componentes sem impactar o núcleo da aplicação.

## Princípios da Clean Architecture

A Clean Architecture organiza o código em camadas com as seguintes características:

- **Independência de frameworks**: A arquitetura não depende de frameworks de software, permitindo que eles sejam utilizados como ferramentas, não como partes essenciais.
- **Testabilidade**: A lógica de negócios pode ser testada sem interfaces de usuário, frameworks ou bancos de dados.
- **Independência de UI**: A UI pode mudar sem alterar a lógica de negócios.
- **Independência de Banco de Dados**: A lógica de negócios não está acoplada ao ORM ou banco de dados específico.
- **Independência de qualquer agente externo**: A lógica de negócios não sabe nada sobre o mundo externo.

## Camadas da Arquitetura

### 1. Entities (Regras de Negócio)
Localizado em `internal/entities/`
- Contém entidades de negócios com objetos e regras de negócio que são independentes de qualquer framework externo.
- Representa os objetos principais do negócio com comportamentos e regras de domínio.

### 2. Use Cases (Regras de Negócio de Aplicação)
Localizado em `internal/useCases/`
- Contém a lógica de negócios específica da aplicação.
- Orquestra o fluxo de dados entre as entidades e os componentes externos.
- Implementa casos de uso específicos da aplicação.
- Não depende de frameworks, UI ou bancos de dados.

### 3. Interfaces (Adapters de Entrada)
Localizado em `internal/interfaces/handlers/`
- Contém adaptadores que convertem dados do mundo externo para o formato necessário aos Use Cases.
- Recebe requisições externas (HTTP, CLI, etc.) e as converte para chamadas dos Use Cases.
- Converte os resultados dos Use Cases para o formato esperado pelo mundo externo.

### 4. Repositories (Adapters de Saída)
Localizado em `internal/repositories/`
- Define interfaces que representam os dados externos (normalmente persistência).
- Implementa interfaces definidas na camada de Use Cases.
- Converte dados entre o formato externo e as entidades.

### 5. Infrastructure (Frameworks e Drivers)
Localizado em `internal/infra/`
- Contém implementações concretas de frameworks, drivers de banco de dados e serviços externos.
- Implementa interfaces definidas nas camadas internas.

### 6. Delivery (Apresentação)
Localizado em `internal/delivery/`
- Camada mais externa que lida com apresentação e configuração da aplicação.
- Contém a inicialização do servidor e injeção de dependências.

## Tecnologias Utilizadas

- **Go (Golang)** - Linguagem de programação
- **MongoDB** - Banco de dados NoSQL
- **Gin** - Framework web para Go
- **go.mongodb.org/mongo-driver** - Driver do MongoDB para Go
- **go.uber.org/dig** - Injeção de dependências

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
go run cmd/main.go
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



## Estrutura do Projeto

```
├── cmd/                    # Ponto de entrada da aplicação (main.go)
├── internal/              # Código interno da aplicação
│   ├── entities/          # Entidades de domínio (entities layer)
│   │   └── task.go        # Definição da entidade Task
│   ├── useCases/          # Lógica de negócios (use cases layer)
│   │   └── task_usecase.go # Implementação dos casos de uso
│   ├── repositories/      # Interface de persistência (repository layer)
│   │   └── task_repository.go # Implementação do repositório
│   ├── interfaces/        # Adaptadores de entrada (interface adapters layer)
│   │   └── handlers/      # Handlers de requisições HTTP
│   │       └── task_handler.go
│   ├── infra/             # Infraestrutura externa (frameworks & drivers layer)
│   │   └── mongodb.go     # Configuração do banco de dados
│   └── delivery/          # Apresentação e inicialização (delivery layer)
│       ├── web.app.go     # Inicialização do servidor web
│       └── dependencies/  # Configuração de injeção de dependências
│           └── dependencies.go
├── go.mod                 # Arquivo com as dependências do projeto
└── go.sum                 # Arquivo com os checksums das dependências
```

## Fluxo de Dados e Injeção de Dependências

A arquitetura utiliza injeção de dependências para desacoplar as camadas:

1. **Delivery Layer** inicializa e configura o container de injeção de dependências
2. **Dependencies Setup** registra os componentes na ordem inversa à dependência
3. **Handlers** recebem os Use Cases injetados
4. **Use Cases** recebem os Repositories injetados
5. **Repositories** recebem a conexão com o banco de dados injetada

As dependências fluem para dentro do círculo de regras de negócio, garantindo que:
- As camadas internas não dependem das externas
- A lógica de negócios permanece independente
- A aplicação é facilmente testável

## Estrutura da Tarefa (Task)

A entidade Task contém os seguintes campos:

- `id` (string): ID único gerado automaticamente
- `title` (string): Título da tarefa
- `description` (string): Descrição detalhada da tarefa
- `completed` (boolean): Indica se a tarefa foi concluída
- `due_date` (time.Time): Data limite para conclusão
- `create_at` (time.Time): Data de criação da tarefa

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