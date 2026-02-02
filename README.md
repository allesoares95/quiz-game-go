# 🎮 Quiz Game Go

Um jogo de quiz interativo desenvolvido em Go, com perguntas carregadas de um arquivo CSV e limite de tempo para cada resposta.

## 📋 Funcionalidades

- ✅ Perguntas carregadas de arquivo CSV
- ⏰ Limite de 15 segundos por pergunta
- 🎯 Sistema de pontuação (10 pontos por acerto)
- 🏆 Resultado final com feedback personalizado
- 🎨 Interface colorida no terminal

## 📁 Estrutura do Projeto

```
quiz-game-go/
├── main.go              # Ponto de entrada da aplicação
├── quiz-go              # Executável compilado
├── go.mod               # Definição do módulo Go
├── quiz-go.csv          # Arquivo com as perguntas
├── game/
│   └── game.go          # Lógica do jogo (estado, fluxo, resultado)
├── models/
│   └── question.go      # Estruturas de dados (Question)
├── quiz/
│   └── loader.go        # Carregamento do CSV
└── utils/
    └── converter.go     # Funções utilitárias
```

## 🚀 Como Executar

### Executar o jogo

```bash
# Clone o repositório
git clone https://github.com/allesoares95/quiz-game-go.git

# Entre na pasta do projeto
cd quiz-game-go

# Execute o jogo
./quiz-go
```

### Alternativa: Executar com Go

Se preferir executar sem usar o binário compilado:

```bash
go run main.go
```

## 📝 Formato do CSV

O arquivo `quiz-go.csv` deve seguir o formato:

```csv
Pergunta,Opção 1,Opção 2,Opção 3,Opção 4,Resposta Correta
Qual a capital do Brasil?,Brasília,Rio de Janeiro,São Paulo,Salvador,1
```

- **Colunas 1**: Texto da pergunta
- **Colunas 2-5**: Opções de resposta
- **Coluna 6**: Número da opção correta (1 a 4)

## 🎯 Regras do Jogo

1. Cada pergunta vale **10 pontos**
2. Você tem **15 segundos** para responder cada pergunta
3. Se o tempo acabar, o jogo é encerrado
4. Para passar de fase, você precisa de **70 pontos ou mais**

## 🛠️ Tecnologias Utilizadas

- **Go** - Linguagem de programação
- **Goroutines** - Para controle de timeout
- **Channels** - Para comunicação entre goroutines

## 📦 Packages

| Package | Descrição |
|---------|-----------|
| `main` | Ponto de entrada da aplicação |
| `game` | Gerencia o estado e fluxo do jogo |
| `models` | Define as estruturas de dados |
| `quiz` | Responsável por carregar as perguntas |
| `utils` | Funções auxiliares reutilizáveis |
