//go:build gosetta

package gosetta

import "testing"

func TestMeasureRecursion(t *testing.T) {
	const source = `package p
func Run(program A) int { return walkA(program) }
func walkA(input A) int { return walkB(input.B) }
func walkB(input B) int { return walkA(input.A) + walkC(input.C) }
func walkC(input C) int { return FoldList(input.Items, 0, stepC) }
func stepC(value C, acc int) int { return walkC(value) }
//golean:termination:by input.toNat
func loop(input int) int { return loop(input) }
func leaf(input int) int { return input }
`
	const want = `package p
func Run(program A) int { return walkA(program) }
//golean:termination:by sizeOf input
func walkA(input A) int { return walkB(input.B) }
//golean:termination:by sizeOf input
func walkB(input B) int { return walkA(input.A) + walkC(input.C) }
//golean:termination:by 2 * sizeOf input
func walkC(input C) int { return FoldList(input.Items, 0, stepC) }
//golean:termination:by 2 * sizeOf value + 1
func stepC(value C, acc int) int { return walkC(value) }
//golean:termination:by input.toNat
func loop(input int) int { return loop(input) }
func leaf(input int) int { return input }
`
	if got := measureRecursion(source); got != want {
		t.Fatalf("got:\n%s", got)
	}
}
