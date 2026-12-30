package surface

type Expr struct{ Payload any }
type UnusedNode struct{}
type Literal struct{ Text string }
type Group struct{ Inner Expr }
type Unless struct{ Condition, Body Expr }

func (e Expr) Case() any {
	if e.Payload == nil {
		return Literal{}
	}
	return e.Payload
}
func (n Literal) UseText() string   { return n.Text }
func (n Group) UseInner() Expr      { return n.Inner }
func (n Unless) UseCondition() Expr { return n.Condition }
func (n Unless) UseBody() Expr      { return n.Body }

type Block struct{ Items Items }
type Items struct{ Payload any }
type Item struct{ Text string }
type Pair struct{ Left, Right Items }

func (n Block) UseItems() Items { return n.Items }
func (n Item) UseText() string  { return n.Text }
func (n Pair) UseLeft() Items   { return n.Left }
func (n Pair) UseRight() Items  { return n.Right }

func (items Items) Case() any {
	if items.Payload == nil {
		return Item{}
	}
	return items.Payload
}
