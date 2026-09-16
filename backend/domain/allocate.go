package domain

import (
	"math/big"
	"sort"
)

// allocate splits a rounded total over parts whose exact values are known.
//
// It is the arithmetic behind the residual-allocation dimension. Every part
// first takes the whole quanta that fit inside its own exact value; what is left
// of the total after that -- the residual -- is a whole number of quanta that
// belongs to nobody in particular, and the four rules below are four answers to
// where it goes. The answers differ, they differ in ways a counterparty's file
// can show, and no amount of staring at a rounded total tells you which one was
// used.
//
//   - totalSteps is the rounded total, as a count of quanta.
//   - weights are the parts' exact values, as numerators over the same
//     denominator the divisor is expressed in.
//   - divisor is one quantum in those same units.
//
// It returns one count of quanta per part, and those counts always add up to
// totalSteps exactly. That is the property the whole dimension exists to keep:
// a document whose lines do not add up to its own total is a document somebody
// has to reconcile by hand.
func allocate(totalSteps *big.Int, weights []*big.Int, divisor *big.Int, rule string) []*big.Int {
	n := len(weights)
	out := make([]*big.Int, n)
	if n == 0 {
		return out
	}

	remainders := make([]*big.Int, n)
	sum := new(big.Int)
	for i, w := range weights {
		steps, rem := floorSteps(w, divisor)
		out[i] = steps
		remainders[i] = rem
		sum.Add(sum, steps)
	}

	residual := new(big.Int).Sub(totalSteps, sum)
	if residual.Sign() == 0 {
		return out
	}

	// A residual larger than the number of parts can only arise when parts carry
	// opposite signs, which a credit note inside an invoice does. Everybody
	// takes the same whole share first, and the rules below then place what is
	// left, which is smaller than the number of parts. Euclidean division keeps
	// `extra` in [0, n) whichever way the residual points, so the four rules
	// always place a non-negative number of quanta and never have to be written
	// twice.
	parts := big.NewInt(int64(n))
	base, extra := new(big.Int), new(big.Int)
	base.DivMod(residual, parts, extra)
	if base.Sign() != 0 {
		for i := range out {
			out[i].Add(out[i], base)
		}
	}
	spare := int(extra.Int64())
	if spare == 0 {
		return out
	}

	switch rule {
	case AllocFirstRow:
		out[0].Add(out[0], big.NewInt(int64(spare)))
	case AllocLastRow:
		out[n-1].Add(out[n-1], big.NewInt(int64(spare)))
	case AllocRoundRobin:
		for i := 0; i < spare; i++ {
			out[i%n].Add(out[i%n], one)
		}
	default: // AllocLargestRemainder
		order := make([]int, n)
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool {
			cmp := remainders[order[a]].Cmp(remainders[order[b]])
			if cmp != 0 {
				return cmp > 0
			}
			return order[a] < order[b]
		})
		for i := 0; i < spare; i++ {
			out[order[i]].Add(out[order[i]], one)
		}
	}
	return out
}

var one = big.NewInt(1)
