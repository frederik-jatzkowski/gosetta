//go:build gosetta

package gosetta

// IRSpec describes the sorts of an intermediate representation.
type IRSpec struct{}

func (*IRSpec) treeSpec()        {}
func (*IRSpec) compilerBinding() {}

type IRSortRef struct{}

type irDefinition struct{}
type irPayload struct{}
type irField struct{}
type irFactory struct{}

// Factory creates a factory for target IR schemas.
func (IRFactories) Factory(compiler compilerBinding) irFactory { panic(notRun) }

func (irFactory) Sort(name string) IRSortRef { panic(notRun) }

func (irFactory) Spec(root IRSortRef, definitions ...*irDefinition) *IRSpec { panic(notRun) }

func (irFactory) Record(sort IRSortRef, fields ...irField) *irDefinition { panic(notRun) }

func (irFactory) Enum(sort IRSortRef, variants ...*irPayload) *irDefinition { panic(notRun) }

func (irFactory) Variant(name string, fields ...irField) *irPayload { panic(notRun) }

func (irFactory) Field[T any](name string) irField { panic(notRun) }

// Span declares the field Span with the node's optional source range.
func (irFactory) Span() irField { panic(notRun) }

func (irFactory) SortField(name string, sort IRSortRef) irField { panic(notRun) }

func (irFactory) ListField(name string, sort IRSortRef) irField { panic(notRun) }

// OptionalField declares a child that may be absent as a lean.Option.
func (irFactory) OptionalField(name string, sort IRSortRef) irField { panic(notRun) }
