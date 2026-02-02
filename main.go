package main

import (
	"log"

	"github.com/allesoares95/quiz-go/game"
	"github.com/allesoares95/quiz-go/quiz"
)

func main() {
	g := game.New()

	questions, err := quiz.LoadFromCSV("quiz-go.csv")
	if err != nil {
		log.Fatal("Erro ao carregar o quiz: ", err)
	}

	g.SetQuestions(questions)
	g.Init()
	g.Run()
	g.ShowResult()
}
