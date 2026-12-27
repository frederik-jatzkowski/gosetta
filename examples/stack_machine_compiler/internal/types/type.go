package types

// Type classifies a source expression.
type Type uint8

const (
	U8   Type = 1
	Bool Type = 2
)

//golean:export
func IsBool(t Type) bool { return t == Bool }
