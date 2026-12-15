package gx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"google.golang.org/genai"
	ix "google.golang.org/genai/interactions/models/interactions"
)

// Tool is a function the model may call, backed by a Go func. Build it with
// NewTool and pass it with WithTools; Interact and InteractStream then run
// the call loop for you.
type Tool struct {
	fn   ix.Function
	call func(ctx context.Context, args map[string]any) (any, error)
	err  error
}

// NewTool declares a function tool named name whose parameters are the JSON
// encoding of In (its schema comes from SchemaFor[In]; In must be a struct or
// a map with string keys). When the model calls the tool, the arguments are
// decoded into an In, fn runs, and its result is JSON-encoded and sent back.
// If fn returns an error, its message is sent back as an error result.
//
// Problems with the declaration (empty name, nil fn, unsupported In) are
// reported by the Interact call that uses the tool, before sending.
func NewTool[In, Out any](name, description string, fn func(context.Context, In) (Out, error)) Tool {
	t := Tool{fn: ix.Function{Name: &name}}
	if description != "" {
		t.fn.Description = &description
	}
	switch {
	case name == "":
		t.err = errors.New("tool name is required")
		return t
	case fn == nil:
		t.err = fmt.Errorf("tool %q: fn is nil", name)
		return t
	}
	in := reflect.TypeFor[In]()
	for in.Kind() == reflect.Pointer {
		in = in.Elem()
	}
	if in.Kind() != reflect.Struct && in.Kind() != reflect.Map {
		t.err = fmt.Errorf("tool %q: input type %v must be a struct or a map", name, reflect.TypeFor[In]())
		return t
	}
	schema, err := SchemaFor[In]()
	if err != nil {
		t.err = fmt.Errorf("tool %q: %w", name, err)
		return t
	}
	t.fn.Parameters = schema
	t.call = func(ctx context.Context, args map[string]any) (any, error) {
		b, err := json.Marshal(args)
		if err != nil {
			return nil, err
		}
		var v In
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, fmt.Errorf("decoding arguments: %w", err)
		}
		return fn(ctx, v)
	}
	return t
}

// toolResult runs the tool for one call and converts its outcome to a
// function_result step.
func (t Tool) toolResult(ctx context.Context, call *ix.FunctionCallStep) ix.Step {
	name := call.Name
	res := ix.FunctionResultStep{CallID: call.ID, Name: &name}
	out, err := t.call(ctx, call.Arguments)
	if err != nil {
		res.IsError = genai.Ptr(true)
		res.Result = ix.NewFunctionResultStepResultUnion(err.Error())
		return ix.NewStep(res)
	}
	if s, ok := out.(string); ok {
		res.Result = ix.NewFunctionResultStepResultUnion(s)
		return ix.NewStep(res)
	}
	b, err := json.Marshal(out)
	if err != nil {
		res.IsError = genai.Ptr(true)
		res.Result = ix.NewFunctionResultStepResultUnion(fmt.Sprintf("encoding result: %v", err))
		return ix.NewStep(res)
	}
	// The generated object variant (FunctionResultStepResult) is an empty
	// struct and would drop every field, so send the JSON value verbatim.
	res.Result = ix.NewFunctionResultStepResultUnionUnknown(b)
	return ix.NewStep(res)
}
