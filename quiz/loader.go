package quiz

import (
	"encoding/csv"
	"os"

	"github.com/allesoares95/quiz-go/models"
	"github.com/allesoares95/quiz-go/utils"
)

func LoadFromCSV(filename string) ([]models.Question, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var questions []models.Question

	for index, record := range records {
		if index > 0 { // pula o header
			correctAnswer, _ := utils.ToInt(record[5])
			question := models.Question{
				Text:    record[0],
				Options: record[1:5],
				Answer:  correctAnswer,
			}
			questions = append(questions, question)
		}
	}

	return questions, nil
}
