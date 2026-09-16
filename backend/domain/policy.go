package domain

import (
	"fmt"
	"sort"
	"strings"
)

// The five dimensions of the policy space.
//
// A policy is one value of each. The catalogue in the database holds the values
// of each dimension that this app will consider, so retiring a value there
// shrinks the space every later run searches.
const (
	DimMode     = "mode"
	DimQuantum  = "quantum"
	DimStage    = "stage"
	DimOrder    = "order"
	DimAlloc    = "allocation"
	dimensionsN = 5
)

// Dimensions in the order every report prints them.
var Dimensions = []string{DimMode, DimQuantum, DimStage, DimOrder, DimAlloc}

// DimensionLabel is the dimension in words, for a heading.
func DimensionLabel(dim string) string {
	switch dim {
	case DimMode:
		return "rounding mode"
	case DimQuantum:
		return "rounding quantum"
	case DimStage:
		return "quantisation stage"
	case DimOrder:
		return "operand order"
	case DimAlloc:
		return "residual allocation"
	}
	return dim
}

// DimensionLabelPlural is the dimension in words, in the plural. It is written
// out rather than made by adding an s, because "rounding quantums" is not a
// phrase and a report that prints it reads as though nobody looked at it.
func DimensionLabelPlural(dim string) string {
	switch dim {
	case DimMode:
		return "rounding modes"
	case DimQuantum:
		return "rounding quanta"
	case DimStage:
		return "quantisation stages"
	case DimOrder:
		return "operand orders"
	case DimAlloc:
		return "residual allocations"
	}
	return dim
}

// The five quantisation stages: where in the arithmetic the rounding happens.
//
// This is the dimension that carries the whole point of the app. A rounding mode
// and a quantum can be guessed at with eight columns of a spreadsheet; where in
// the pipeline the rounding lands cannot, because each answer is a different
// model and you would have to build all five.
const (
	// StagePerLine rounds each line's net and each line's gross once, from the
	// exact product, and adds the rounded lines up.
	StagePerLine = "per_line"
	// StageAfterDiscount rounds the discounted net first and then applies the tax
	// to the ROUNDED net, rounding again.
	StageAfterDiscount = "after_discount"
	// StagePerTaxComponent rounds the tax amount on its own, from the exact
	// taxable base, and adds it to the separately rounded net.
	StagePerTaxComponent = "per_tax_component"
	// StageAtTotal rounds nothing per line: each document figure is rounded once
	// from its own exact sum, and the line figures are whatever allocating those
	// document figures back over the lines produces.
	StageAtTotal = "at_total"
	// StageNoneUntilEnd rounds one figure per document, the grand total, and
	// derives the net total and the tax total by allocating it between them.
	StageNoneUntilEnd = "none_until_end"
)

// The two operand orders.
const (
	// OrderDiscountFirst applies the discount to the base and the tax to the
	// result.
	OrderDiscountFirst = "discount_then_tax"
	// OrderTaxFirst applies the tax to the base and the discount to the result.
	OrderTaxFirst = "tax_then_discount"
)

// The four residual allocations: where the quanta go that a rounded total has
// and the rounded parts do not.
const (
	// AllocLargestRemainder gives the spare quanta to the parts with the most
	// left over, ties broken by position.
	AllocLargestRemainder = "largest_remainder"
	// AllocFirstRow puts the whole residual on the first part.
	AllocFirstRow = "first_row"
	// AllocLastRow puts the whole residual on the last part.
	AllocLastRow = "last_row"
	// AllocRoundRobin hands out one quantum at a time from the first part
	// onwards, going round again if it has to.
	AllocRoundRobin = "round_robin"
)

// Inert is the value a dimension takes in a canonical policy when that
// dimension cannot change anything for that policy's stage.
//
// It is a value, not a missing field, on purpose. A report that leaves the
// operand order blank invites the reader to supply their own idea of what it was;
// a report that says "inert" has said something, and the proof of why is printed
// beside it.
const Inert = "inert"

// InertDisplay is how a report renders an inert dimension in a column.
const InertDisplay = "—"

// Policy is one candidate: one value of each of the five dimensions. A dimension
// that is inert for the policy's stage carries [Inert].
type Policy struct {
	Mode    string
	Quantum Micros
	Stage   string
	Order   string
	Alloc   string
}

// Value returns this policy's value on one dimension.
func (p Policy) Value(dim string) string {
	switch dim {
	case DimMode:
		return p.Mode
	case DimQuantum:
		return p.Quantum.Plain()
	case DimStage:
		return p.Stage
	case DimOrder:
		return p.Order
	case DimAlloc:
		return p.Alloc
	}
	return ""
}

// String is the policy as one line, in dimension order.
func (p Policy) String() string {
	parts := make([]string, 0, dimensionsN)
	for _, dim := range Dimensions {
		v := p.Value(dim)
		if v == Inert {
			v = InertDisplay
		}
		parts = append(parts, v)
	}
	return strings.Join(parts, " / ")
}

// OrderIsLive reports whether the operand order can change what a stage
// produces.
//
// This is the first half of the inertness proof, and it is a fact about the
// arithmetic rather than about any particular file. The discount and the tax are
// both multiplications by a scalar. Multiplication commutes, so applying them in
// either order to the same starting value gives the same result -- UNLESS
// something rounds in between, because rounding does not commute with
// multiplication. Only the two stages that put a rounding between the two
// multiplications can therefore tell the two orders apart.
func OrderIsLive(stage string) bool {
	return stage == StageAfterDiscount || stage == StagePerTaxComponent
}

// AllocIsLive reports whether the residual allocation can change what a stage
// produces.
//
// This is the second half. A residual is what is left when a rounded total does
// not equal the sum of the rounded parts. Under the three stages that round
// every line, the document figures ARE the sums of the rounded lines, so the two
// can never differ and there is nothing to allocate. Only the two stages that
// round a document figure on its own can produce a residual at all.
func AllocIsLive(stage string) bool {
	return stage == StageAtTotal || stage == StageNoneUntilEnd
}

// InertDimensions names the dimensions that cannot change anything for a stage.
func InertDimensions(stage string) []string {
	out := []string{}
	if !OrderIsLive(stage) {
		out = append(out, DimOrder)
	}
	if !AllocIsLive(stage) {
		out = append(out, DimAlloc)
	}
	return out
}

// InertProof is the argument, in words, for why a dimension cannot matter under
// a stage. It is printed with the finding, because "this cannot be determined"
// and "this cannot be determined and it does not matter" are different answers
// and only one of them lets a reader stop worrying.
func InertProof(stage, dim string) string {
	switch dim {
	case DimOrder:
		return "the discount and the tax are both multiplications by a scalar, and this stage rounds nothing between them, so the two orders multiply the same numbers together and cannot give different answers"
	case DimAlloc:
		return "this stage rounds every line, so each document figure is the sum of figures that are already whole numbers of the quantum; a rounded total and the sum of the rounded parts cannot differ, so no residual exists to allocate"
	}
	return ""
}

// Canonicalise replaces every dimension that is inert for the stage with
// [Inert], so that two tuples that are the same function become the same value.
func (p Policy) Canonicalise() Policy {
	if !OrderIsLive(p.Stage) {
		p.Order = Inert
	}
	if !AllocIsLive(p.Stage) {
		p.Alloc = Inert
	}
	return p
}

// --- the catalogue ---------------------------------------------------------

// CatalogueValue is one row of the policy catalogue: one value of one dimension,
// with the words the interface shows and whether it is still in use.
type CatalogueValue struct {
	ID         int64
	Dimension  string
	Code       string
	Label      string
	Ordinal    int
	Definition string
	Active     bool
	Source     Source
}

// Catalogue is the policy space as the replay uses it: the active values of each
// dimension, in catalogue order.
//
// The catalogue is the product. The replay can enumerate anything, but it
// enumerates only what this holds, so switching a rounding mode off in the
// interface takes it out of every later run with no code change -- and the
// report says the space was narrowed, because an answer found in a narrowed
// space is an answer conditional on the narrowing.
type Catalogue struct {
	values  []CatalogueValue
	byDim   map[string][]CatalogueValue
	retired map[string]int
}

// NewCatalogue indexes the catalogue rows. Rows of an unknown dimension are
// kept, so that the interface can still show them, but nothing enumerates them.
func NewCatalogue(values []CatalogueValue) Catalogue {
	c := Catalogue{
		values:  append([]CatalogueValue(nil), values...),
		byDim:   map[string][]CatalogueValue{},
		retired: map[string]int{},
	}
	sort.SliceStable(c.values, func(i, j int) bool {
		if c.values[i].Dimension != c.values[j].Dimension {
			return c.values[i].Dimension < c.values[j].Dimension
		}
		if c.values[i].Ordinal != c.values[j].Ordinal {
			return c.values[i].Ordinal < c.values[j].Ordinal
		}
		return c.values[i].Code < c.values[j].Code
	})
	for _, v := range c.values {
		if v.Active {
			c.byDim[v.Dimension] = append(c.byDim[v.Dimension], v)
		} else {
			c.retired[v.Dimension]++
		}
	}
	return c
}

// Active lists the values of one dimension that are in use, in catalogue order.
func (c Catalogue) Active(dim string) []CatalogueValue { return c.byDim[dim] }

// Codes lists the codes of one dimension that are in use.
func (c Catalogue) Codes(dim string) []string {
	out := make([]string, 0, len(c.byDim[dim]))
	for _, v := range c.byDim[dim] {
		out = append(out, v.Code)
	}
	return out
}

// Retired is how many values of one dimension have been switched off.
func (c Catalogue) Retired(dim string) int { return c.retired[dim] }

// Label is the words the catalogue gives a code, or the code itself when the
// catalogue does not carry it.
func (c Catalogue) Label(dim, code string) string {
	for _, v := range c.byDim[dim] {
		if v.Code == code {
			return v.Label
		}
	}
	for _, v := range c.values {
		if v.Dimension == dim && v.Code == code {
			return v.Label
		}
	}
	return code
}

// Definition is the catalogue's own definition of a value, which is what the
// report quotes when it names one.
func (c Catalogue) Definition(dim, code string) string {
	for _, v := range c.values {
		if v.Dimension == dim && v.Code == code {
			return v.Definition
		}
	}
	return ""
}

// Complete reports whether every dimension has at least one value in use. A
// dimension with none makes the space empty, and an empty space cannot be
// reported as "nothing matched your figures" -- it matched nothing because there
// was nothing to match.
func (c Catalogue) Complete() (bool, []string) {
	missing := []string{}
	for _, dim := range Dimensions {
		if len(c.byDim[dim]) == 0 {
			missing = append(missing, dim)
		}
	}
	return len(missing) == 0, missing
}

// TupleCount is the size of the raw cross product: every value of every
// dimension against every other, inert dimensions included.
func (c Catalogue) TupleCount() int {
	n := 1
	for _, dim := range Dimensions {
		n *= len(c.byDim[dim])
	}
	return n
}

// Enumerate is every canonical policy the catalogue allows: the cross product
// with the inert dimensions collapsed, so each member is a distinct function and
// no two of them can ever produce different answers under the same figures.
//
// The order is fixed -- stage, then quantum, then mode, then order, then
// allocation, each in catalogue order -- so two runs over the same catalogue
// enumerate the same list in the same sequence, and a report can be compared
// against a previous one line for line.
func (c Catalogue) Enumerate() []Policy {
	stages := c.Codes(DimStage)
	quanta := c.Codes(DimQuantum)
	modes := c.Codes(DimMode)
	orders := c.Codes(DimOrder)
	allocs := c.Codes(DimAlloc)

	out := []Policy{}
	for _, stage := range stages {
		liveOrders := orders
		if !OrderIsLive(stage) {
			liveOrders = []string{Inert}
		}
		liveAllocs := allocs
		if !AllocIsLive(stage) {
			liveAllocs = []string{Inert}
		}
		for _, q := range quanta {
			quantum, err := ParseMicros(q)
			if err != nil || quantum <= 0 {
				continue
			}
			for _, mode := range modes {
				for _, order := range liveOrders {
					for _, alloc := range liveAllocs {
						out = append(out, Policy{
							Mode: mode, Quantum: quantum, Stage: stage,
							Order: order, Alloc: alloc,
						})
					}
				}
			}
		}
	}
	return out
}

// InertSummary is one line of the proof table: a stage, and the dimensions that
// cannot matter under it, with how many tuples that collapses.
type InertSummary struct {
	Stage      string
	Inert      []string
	Tuples     int
	Behaviours int
}

// InertSummaries is the proof, per stage, that the report prints before it
// reports anything else: which dimensions this stage cannot speak to, why, and
// how many of the tuples in the raw cross product are therefore the same
// function wearing different labels.
func (c Catalogue) InertSummaries() []InertSummary {
	orders := len(c.Codes(DimOrder))
	allocs := len(c.Codes(DimAlloc))
	perStage := len(c.Codes(DimQuantum)) * len(c.Codes(DimMode))

	out := []InertSummary{}
	for _, stage := range c.Codes(DimStage) {
		o, a := orders, allocs
		liveO, liveA := orders, allocs
		if !OrderIsLive(stage) {
			liveO = 1
		}
		if !AllocIsLive(stage) {
			liveA = 1
		}
		out = append(out, InertSummary{
			Stage:      stage,
			Inert:      InertDimensions(stage),
			Tuples:     perStage * o * a,
			Behaviours: perStage * liveO * liveA,
		})
	}
	return out
}

// BehaviourCount is how many distinct functions the catalogue describes, which
// is what [Catalogue.Enumerate] returns.
func (c Catalogue) BehaviourCount() int {
	n := 0
	for _, s := range c.InertSummaries() {
		n += s.Behaviours
	}
	return n
}

// DescribeSpace is the one-line summary of the space a run searched.
func (c Catalogue) DescribeSpace() string {
	parts := make([]string, 0, dimensionsN)
	for _, dim := range Dimensions {
		n := len(c.Codes(dim))
		label := DimensionLabel(dim)
		if n != 1 {
			label = DimensionLabelPlural(dim)
		}
		s := fmt.Sprintf("%d %s", n, label)
		if retired := c.Retired(dim); retired > 0 {
			s += fmt.Sprintf(" (%d retired)", retired)
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ", ")
}
