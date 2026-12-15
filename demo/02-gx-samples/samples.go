package main

// samples.go: the same 5 tasks, now on top of gx (the agent-built taste layer).

import (
	"context"
	"errors"
	"fmt"
	"log"

	"google.golang.org/genai"
	"github.com/jeffdh5/go-sdk-factory/examples/gx"
)

// 1. text
func gxText(ctx context.Context, g *gx.Client) {
	it, err := g.Interact(ctx, "gemini-3.8-flash", gx.Text("Why is the sky blue?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	created, _ := it.Created()
	fmt.Printf("  created: %T\n", created)
}

// 2. stream
func gxStream(ctx context.Context, g *gx.Client) {
	for ev, err := range g.InteractStream(ctx, "gemini-3.8-flash", gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(ev.Text())
	}
	fmt.Println()
}

// 3. tools: Go func in, loop runs for you
type Meeting struct {
	Topic string `json:"topic"`
	Date  string `json:"date"`
}

func gxTools(ctx context.Context, g *gx.Client) {
	schedule := gx.NewTool("schedule_meeting", "Schedules a meeting.",
		func(ctx context.Context, m Meeting) (string, error) {
			fmt.Printf("  [tool ran] %s on %s\n", m.Topic, m.Date)
			return "booked", nil
		})
	it, err := g.Interact(ctx, "gemini-3.8-flash", gx.Text("Schedule it"), gx.WithTools(schedule))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
}

// 4. decisions
func gxDecide(ctx context.Context, g *gx.Client) {
	d, err := g.Decide(ctx, "gemini-3.8-flash", gx.Text("I love this product, it changed my life"),
		map[string]gx.Question{
			"sentiment": gx.AskChoice("Classify the sentiment.", map[string]string{"positive": "", "negative": ""}),
		})
	if err != nil {
		log.Fatal(err)
	}
	if c, ok := d.Choice("sentiment"); ok {
		conf, _ := d.Confidence("sentiment")
		fmt.Printf("%s (%.2f)\n", c, conf)
	}
}

// 5. errors: same check as the classic API
func gxErr(ctx context.Context, g *gx.Client) {
	_, err := g.Interact(ctx, "bad-model", gx.Text("hi"))
	var apiErr genai.APIError
	fmt.Println("errors.As(err, &genai.APIError)?", errors.As(err, &apiErr), "->", apiErr.Code, apiErr.Status, apiErr.Message)
}

// 6. bonus: invalid state caught before sending
func gxInvalid(ctx context.Context, g *gx.Client) {
	_, err := g.Decide(ctx, "gemini-3.8-flash", gx.Text("x"),
		map[string]gx.Question{"sentiment": gx.AskChoice("pick", map[string]string{"positive": ""})})
	fmt.Println(err)
}

func main() {
	srv := startFake()
	defer srv.Close()
	ctx := context.Background()
	g := gx.New(newClient(ctx, srv.URL))
	for _, s := range []struct {
		n string
		f func(context.Context, *gx.Client)
	}{{"1 text", gxText}, {"2 stream", gxStream}, {"3 tools", gxTools}, {"4 decide", gxDecide}, {"5 error", gxErr}, {"6 invalid", gxInvalid}} {
		fmt.Println("==", s.n)
		s.f(ctx, g)
	}
}
