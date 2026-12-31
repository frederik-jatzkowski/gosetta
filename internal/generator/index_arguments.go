package generator

import (
	"fmt"
	"slices"
)

type indexProducer interface {
	indexInfo() (attrIndex, *Type, string, error)
	producerKey() string
}

// indexInput names a fact index dependency.
type indexInput struct {
	stage string
	spec  indexProducer
}

func indexFrom(spec indexProducer) indexInput {
	if spec == nil {
		return indexInput{}
	}
	return indexInput{stage: spec.producerKey(), spec: spec}
}

// helperCall is a call of a helper that takes a node and then its indexes.
type helperCall struct {
	name    string
	indexes string // the arguments after the node, each with a leading comma
}

func (c helperCall) render(node string) string { return c.name + "(" + node + c.indexes + ")" }

// indexArguments collects the indexes that the helpers of a pass read. The
// generated functions take them in the order in which the rules first use them.
type indexArguments struct {
	names  []string
	types  []*Type
	stages []string
}

// call checks the index parameters of a helper, which follow the node.
func (a *indexArguments) call(r *attrRender, helper *Func, indexes []indexProducer) (helperCall, error) {
	name, fn, err := r.helper(helper)
	if err != nil {
		return helperCall{}, err
	}
	call := helperCall{name: name}
	if fn.IsVariadic() || fn.NumIn() != 1+len(indexes) {
		return call, fmt.Errorf("helper %s must take a node and %d indexes", helper.qualifiedName(), len(indexes))
	}
	for i, index := range indexes {
		pkg, typ, err := r.indexType(index)
		if err != nil {
			return call, err
		}
		param := fn.In(i + 1)
		if param.PkgPath() != pkg || param.Name() != typ {
			return call, fmt.Errorf("helper %s index argument %d must be %s.%s", helper.qualifiedName(), i+1, pkg, typ)
		}
		position := slices.Index(a.stages, index.producerKey())
		if position < 0 {
			position = len(a.names)
			a.names = append(a.names, fmt.Sprintf("index%d", position))
			a.types = append(a.types, param)
			a.stages = append(a.stages, index.producerKey())
		}
		call.indexes += ", " + a.names[position]
	}
	return call, nil
}

func (a indexArguments) goArgs(r *attrRender) (params, args string) {
	for i, name := range a.names {
		params += ", " + name + " " + r.typeName(a.types[i])
		args += ", " + name
	}
	return params, args
}

// stateFields returns what a list step needs to pass the indexes on: the fields
// of its state, their values in the next state and at the start, and the
// arguments for the walker.
func (a indexArguments) stateFields(r *attrRender) (fields, next, initial, args string) {
	for i, name := range a.names {
		field := fmt.Sprintf("Index%d", i)
		fields += field + " " + r.typeName(a.types[i]) + "\n"
		next += ", " + field + ": state." + field
		initial += ", " + field + ": " + name
		args += ", state." + field
	}
	return fields, next, initial, args
}

// indexType resolves the generated index type of a producer.
func (r *attrRender) indexType(producer indexProducer) (pkg, typ string, err error) {
	if producer == nil {
		return "", "", fmt.Errorf("missing index producer")
	}
	info, _, typ, err := producer.indexInfo()
	if err != nil {
		return "", "", err
	}
	if info.key == nil {
		return "", "", fmt.Errorf("%s does not publish an index", producer.producerKey())
	}
	pkg, err = r.indexOwner(producer.producerKey(), producer)
	return pkg, typ, err
}

func indexDependencies(indexes []indexProducer) []specDependency {
	var dependencies []specDependency
	for _, index := range indexes {
		if owned, ok := index.(ownedSpec); ok {
			dependencies = append(dependencies, specDependency{spec: owned})
		}
	}
	return dependencies
}
