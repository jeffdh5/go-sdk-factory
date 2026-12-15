package main

import (
	"context"
	"fmt"
)

func main() {
	srv := startFake()
	defer srv.Close()
	ctx := context.Background()
	c := newClient(ctx, srv.URL)
	sections := []struct {
		name string
		f    func()
	}{
		{"1a classic text", func() { classicText(ctx, c) }},
		{"1b interactions text", func() { interactionsText(ctx, c) }},
		{"2a classic stream", func() { classicStream(ctx, c) }},
		{"2b interactions stream", func() { interactionsStream(ctx, c) }},
		{"3a classic tools", func() { classicTools(ctx, c) }},
		{"3b interactions tools", func() { interactionsTools(ctx, c) }},
		{"4  decisions", func() { decisionsSample(ctx, c) }},
		{"5a classic error", func() { classicErr(ctx, c) }},
		{"5b interactions error", func() { interactionsErr(ctx, c) }},
	}
	for _, s := range sections {
		fmt.Printf("== %s\n", s.name)
		s.f()
	}
}
