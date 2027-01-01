package inspect

import (
	"cmp"
	"fmt"
	"hash/maphash"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

var leanPackage = reflect.TypeFor[lean.ByteArray]().PkgPath()

// leanType returns the name of a type from pkg/lean without its arguments.
func leanType(typ reflect.Type) string {
	if typ.PkgPath() != leanPackage {
		return ""
	}
	name, _, _ := strings.Cut(typ.Name(), "[")
	return name
}

type nodeKind int

const (
	scalar nodeKind = iota
	record          // children are fields
	list
	table // children are the entries of a map
)

type span struct{ start, end uint }

// node is a printable copy of a compiler value.
type node struct {
	kind     nodeKind
	label    string // field name, position or key
	named    bool   // a field next to one of the same type
	typ      string // name of a struct or enum variant
	text     string // value of a scalar
	span     *span
	children []*node
	hash     uint64 // of the contents without label and span
	size     int    // number of nodes
}

var hashSeed = maphash.MakeSeed()

func newNode(label string, value any) *node {
	if value == nil {
		return finish(&node{label: label, text: "nil"})
	}
	return builder{}.node(label, reflect.ValueOf(value))
}

// finish sets the fields that depend on the children.
func finish(n *node) *node {
	var hash maphash.Hash
	hash.SetSeed(hashSeed)
	fmt.Fprintf(&hash, "%d %q %q", n.kind, n.typ, n.text)
	n.size = 1
	for _, child := range n.children {
		n.size += child.size
		if n.kind != list {
			fmt.Fprintf(&hash, "%q", child.label)
		}
		maphash.WriteComparable(&hash, child.hash)
	}
	n.hash = hash.Sum64()
	return n
}

// builder holds the pointers that enclose the current value.
type builder struct{ pointers []uintptr }

func (b builder) node(label string, value reflect.Value) *node {
	leaf := func(text string) *node { return finish(&node{label: label, text: text}) }
	for value.Kind() == reflect.Interface {
		if value.IsNil() {
			return leaf("nil")
		}
		value = value.Elem()
	}
	typ := value.Type()
	switch leanType(typ) {
	case "Option", "Box":
		if !call(value, "IsSome").Bool() {
			return leaf("none")
		}
		return b.node(label, call(value, "Get"))
	case "Result":
		if call(value, "IsErr").Bool() {
			return finish(&node{label: label, kind: record, typ: "Err", children: []*node{b.node("Error", call(call(value, "Error"), "Get"))}})
		}
		return finish(&node{label: label, kind: record, typ: "Ok", children: []*node{b.node("Value", call(call(value, "Value"), "Get"))}})
	case "List", "Array", "OrderedSet":
		return b.list(label, call(value, "ToSlice"))
	case "OrderedMap":
		return b.table(label, call(value, "ToMap"))
	case "ByteArray":
		return leaf(quoteBytes(value.Interface().(lean.ByteArray).ToBytes()))
	case "BitVec":
		bits := value.Interface().(lean.BitVec)
		return leaf(fmt.Sprintf("%d (%d bits)", bits.ToUint64(), bits.Width()))
	}
	if enum, ok := value.Interface().(interface{ Case() any }); ok && typ.Kind() == reflect.Struct {
		if payload := enum.Case(); payload != nil {
			return b.node(label, reflect.ValueOf(payload))
		}
	}
	switch value.Kind() {
	case reflect.Struct:
		return b.record(label, value)
	case reflect.Slice:
		if typ.Elem().Kind() == reflect.Uint8 {
			return leaf(quoteBytes(value.Bytes()))
		}
		return b.list(label, value)
	case reflect.Array:
		return b.list(label, value)
	case reflect.Map:
		return b.table(label, value)
	case reflect.Pointer:
		if value.IsNil() {
			return leaf("nil")
		}
		if slices.Contains(b.pointers, value.Pointer()) {
			return leaf("(cycle)")
		}
		return builder{append(slices.Clone(b.pointers), value.Pointer())}.node(label, value.Elem())
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return leaf(typ.String())
	}
	return leaf(scalarText(value))
}

func (b builder) record(label string, value reflect.Value) *node {
	typ := value.Type()
	n := &node{kind: record, label: label, typ: typ.Name()}
	var previous reflect.Type
	for i := range typ.NumField() {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		if field.Name == "Span" {
			if found, ok := spanOf(value.Field(i)); ok {
				n.span = found
				continue
			}
		}
		child := b.node(field.Name, value.Field(i))
		if field.Type == previous {
			n.children[len(n.children)-1].named = true
			child.named = true
		}
		previous = field.Type
		n.children = append(n.children, child)
	}
	return finish(n)
}

func (b builder) list(label string, values reflect.Value) *node {
	n := &node{kind: list, label: label}
	for i := range values.Len() {
		n.children = append(n.children, b.node(strconv.Itoa(i), values.Index(i)))
	}
	return finish(n)
}

func (b builder) table(label string, values reflect.Value) *node {
	n := &node{kind: table, label: label}
	keys := values.MapKeys()
	slices.SortFunc(keys, func(a, b reflect.Value) int {
		switch {
		case a.CanInt() && b.CanInt():
			return cmp.Compare(a.Int(), b.Int())
		case a.CanUint() && b.CanUint():
			return cmp.Compare(a.Uint(), b.Uint())
		}
		return cmp.Compare(scalarText(a), scalarText(b))
	})
	for _, key := range keys {
		n.children = append(n.children, b.node(scalarText(key), values.MapIndex(key)))
	}
	return finish(n)
}

// spanOf reads an optional struct with the fields Start and End.
func spanOf(value reflect.Value) (*span, bool) {
	if leanType(value.Type()) != "Option" {
		return nil, false
	}
	content := call(value, "Get")
	if content.Kind() != reflect.Struct {
		return nil, false
	}
	start, end := content.FieldByName("Start"), content.FieldByName("End")
	if !start.IsValid() || !end.IsValid() || !start.CanUint() || !end.CanUint() {
		return nil, false
	}
	if !call(value, "IsSome").Bool() {
		return nil, true
	}
	return &span{uint(start.Uint()), uint(end.Uint())}, true
}

func scalarText(value reflect.Value) string {
	text := fmt.Sprint(value.Interface())
	if value.Kind() == reflect.String {
		return strconv.Quote(text)
	}
	return text
}

func quoteBytes(bytes []byte) string {
	if utf8.Valid(bytes) {
		return strconv.Quote(string(bytes))
	}
	return fmt.Sprintf("% x", bytes)
}
