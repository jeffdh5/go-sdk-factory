package main

import (
	"encoding/json"
	"fmt"

	dec "google.golang.org/genai/interactions/models/decisions"
)

func main() {
	q := dec.Question{Type: dec.QuestionTypeChoice, NoulQuestion: &dec.NoulQuestion{Instructions: dec.NewNoulQuestionInstructions("?")}}
	b, err := json.Marshal(q)
	fmt.Println(string(b), err)
	q2 := dec.Question{Type: dec.QuestionTypeChoice, NoulQuestion: &dec.NoulQuestion{Instructions: dec.NewNoulQuestionInstructions("?")}, ChoiceQuestion: &dec.ChoiceQuestion{Criteria: map[string]string{"a": "", "b": ""}, Instructions: dec.NewChoiceQuestionInstructions("pick")}}
	b, err = json.Marshal(q2)
	fmt.Println(string(b), err)
}
