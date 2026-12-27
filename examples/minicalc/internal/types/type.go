package types

// Type identifies a MiniCalc type.
type Type = uint8

const Int Type = 1

//golean:export
func IsInt(t Type) bool { return t == Int }
