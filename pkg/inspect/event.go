// Package inspect shows what each step of a generated compiler did.
//
// The spec Pipelines().InspectorFactory(types).Inspect(pipeline) generates an
// entry point that takes an Observer. Record collects its events, which can be
// written as text or served as a web page.
package inspect

import "reflect"

// EventKind says what happened to a step.
type EventKind int

const (
	Started EventKind = iota
	Finished
	Failed  // the step returned diagnostics
	Skipped // the innermost started step will not run its body
)

// Stage describes a step of a pipeline. Generated code creates it.
type Stage struct {
	Package string // import path of the pass or pipeline
	Kind    string // for example "lowering" or "round"
	Value   string // field of the result that holds the value, or empty for the result itself
	Index   string // field of the result that holds an index, or empty
}

// Event reports the progress of a step. Steps are nested, so the events of a
// pipeline enclose those of its passes.
type Event struct {
	Kind        EventKind
	Stage       Stage
	Input       any // primary input, if the step started
	Value       any // result, if it finished
	Index       any // index of an attribute pass that publishes one
	Diagnostics any // list of diagnostics, if it failed
}

// Observer receives the events of a compilation in order. The compiler waits
// until it returns.
type Observer func(Event)

// Observe runs a step and reports it. Generated code calls it.
func Observe[T any](observe Observer, stage Stage, input any, run func() T) T {
	if observe == nil {
		return run()
	}
	observe(Event{Kind: Started, Stage: stage, Input: input})
	result := run()
	event := Event{Kind: Finished, Stage: stage}
	value := reflect.ValueOf(result)
	if leanType(value.Type()) == "Result" {
		if call(value, "IsErr").Bool() {
			event.Kind = Failed
			event.Diagnostics = call(call(value, "Error"), "Get").Interface()
			observe(event)
			return result
		}
		value = call(call(value, "Value"), "Get")
	}
	if stage.Index != "" {
		event.Index = value.FieldByName(stage.Index).Interface()
	}
	if stage.Value != "" {
		value = value.FieldByName(stage.Value)
	}
	event.Value = value.Interface()
	observe(event)
	return result
}

// Skip reports that an optional pipeline is disabled. Generated code calls it.
func Skip(observe Observer) {
	if observe != nil {
		observe(Event{Kind: Skipped})
	}
}

// call calls a method without arguments. Constant names let the linker drop
// other methods.
func call(value reflect.Value, method string) reflect.Value {
	switch method {
	case "IsErr":
		return value.MethodByName("IsErr").Call(nil)[0]
	case "Error":
		return value.MethodByName("Error").Call(nil)[0]
	case "Value":
		return value.MethodByName("Value").Call(nil)[0]
	case "Get":
		return value.MethodByName("Get").Call(nil)[0]
	case "IsSome":
		return value.MethodByName("IsSome").Call(nil)[0]
	case "ToSlice":
		return value.MethodByName("ToSlice").Call(nil)[0]
	case "ToMap":
		return value.MethodByName("ToMap").Call(nil)[0]
	}
	panic("inspect: unknown method " + method)
}
