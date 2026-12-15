package surface

type Expr struct{ Payload any }
type UnusedNode struct{}
type CompileError struct{ Stage, Message string }
type Literal struct{ Value int64 }
type Group struct{ Inner Expr }
type Unless struct{ Condition, Body Expr }

func (e Expr) Case() any {
	if e.Payload == nil {
		return Literal{}
	}
	return e.Payload
}
func (n Literal) UseValue() int64   { return n.Value }
func (n Group) UseInner() Expr      { return n.Inner }
func (n Unless) UseCondition() Expr { return n.Condition }
func (n Unless) UseBody() Expr      { return n.Body }
