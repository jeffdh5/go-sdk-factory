//go:build mixcheck

package main

import (
	"google.golang.org/genai"
	ix "google.golang.org/genai/interactions/models/interactions"
)

func main() {
	_ = ix.NewInteractionsInput(genai.Text("hi"))                 // classic content into interactions?
	_ = ix.NewTool(genai.Tool{})                                   // classic tool into interactions?
	_ = ix.Function{Name: "x"}                                     // required field as plain string?
}
