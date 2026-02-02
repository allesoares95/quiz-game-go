package game

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/allesoares95/quiz-go/models"
	"github.com/allesoares95/quiz-go/utils"
)

type State struct {
	Nome      string
	Points    int
	Questions []models.Question
}

func New() *State {
	return &State{Points: 0}
}

func (g *State) Init() {
	fmt.Println("Seja bem vindo(a) ao quiz")
	fmt.Println("Escreva seu nome: ")

	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')

	if err != nil {
		panic("Erro ao ler a string")
	}

	g.Nome = name
	fmt.Printf("Vamos ao jogo %s", g.Nome)
}

func (g *State) SetQuestions(questions []models.Question) {
	g.Questions = questions
}

func (g *State) Run() {
	for index, question := range g.Questions {
		fmt.Printf("\033[32m %d. %s \033[0m\n", index+1, question.Text)

		for j, option := range question.Options {
			fmt.Printf("[%d]. %s\n", j+1, option)
		}

		fmt.Println("Digite uma alternativa (você tem 15 segundos):")

		answerChan := make(chan int, 1)

		go func() {
			for {
				reader := bufio.NewReader(os.Stdin)
				read, _ := reader.ReadString('\n')

				answer, err := utils.ToInt(read[:len(read)-1])
				if err != nil {
					fmt.Println(err.Error())
					continue
				}

				answerChan <- answer
				return
			}
		}()

		select {
		case answer := <-answerChan:
			if answer == question.Answer {
				fmt.Println("\033[32m Você acertou! \033[0m")
				g.Points += 10
			} else {
				fmt.Println("\033[31m Você errou! \033[0m")
			}
			fmt.Println("-----------------------------")

		case <-time.After(15 * time.Second):
			fmt.Println("\n\033[31m ⏰ Tempo esgotado! O jogo acabou. \033[0m")
			return
		}
	}
}

func (g *State) ShowResult() {
	if g.Points >= 70 {
		fmt.Printf("Parabéns %s, você passou de fase com %d pontos!\n", g.Nome, g.Points)
	} else {
		fmt.Printf("Que pena %s, você não passou de fase, mas fez %d pontos. Tente novamente!\n", g.Nome, g.Points)
	}
}
