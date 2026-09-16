package domain

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The nine columns of the input file. All nine must be in the header, in any
// order, and nothing else may be.
//
// The format is a plain comma-separated table with a header, because that is
// what comes out of every accounting system in the world and what a person can
// type by hand when they only have three rows to ask about.
const (
	ColDoc        = "doc"
	ColLine       = "line"
	ColQty        = "qty"
	ColUnitPrice  = "unit_price"
	ColDiscount   = "discount"
	ColTax        = "tax"
	ColTheirNet   = "their_net"
	ColTheirTax   = "their_tax"
	ColTheirGross = "their_gross"
)

// RequiredColumns in the order the header is expected to be written, which is
// also the order an error message lists them in.
var RequiredColumns = []string{
	ColDoc, ColLine, ColQty, ColUnitPrice, ColDiscount, ColTax,
	ColTheirNet, ColTheirTax, ColTheirGross,
}

// TotalLineLabel is what the `line` column says on the row that carries the
// figures a document states about itself.
const TotalLineLabel = "total"

// HeaderLine is the header this app writes when it prints a witness row, so that
// what it prints can be pasted straight back in as a file.
var HeaderLine = strings.Join(RequiredColumns, ",")

// MaxDiscountRatio and the tax bound are the ranges a ratio has to be inside to
// be a ratio at all.
//
// A discount of 1 is everything off; more than that is money flowing the other
// way, which is not how a discount column is written. A tax ratio above 2 is more
// than two hundred per cent, which in practice is not a tax rate but a percentage
// somebody wrote where a ratio was expected -- 8.25 rather than 0.0825. Both are
// refused with the field named rather than replayed, because a run built on a
// misread column produces a confident answer about nothing.
//
// The bound on the tax is the one place this app turns a figure away for being
// implausible rather than for being unreadable, and the finding says which
// column and what the ratio form looks like, so the fix is one edit rather than
// a puzzle.
const (
	MaxDiscountRatio Micros = 1_000_000
	MaxTaxRatio      Micros = 2_000_000
)

// rawFinding is a finding before the rule book has been consulted: what was
// found, and where. The evaluator looks each code up, and a code the book does
// not carry, or carries as retired, produces nothing at all.
type rawFinding struct {
	Code    string
	Row     int
	Doc     string
	Line    string
	Field   string
	Excerpt string
	Detail  string
}

// Case is a readable file: the documents it holds and how much of it was read.
type Case struct {
	Documents        []Document
	RowCount         int
	ObservationCount int
}

// ParseCase reads the input file into documents and observations.
//
// It reports what it could not read as findings anchored at the row, and carries
// on: a file with one unreadable row still has an answer in the rest of it, and
// refusing the whole file would throw that away. What it does NOT do is guess --
// a row it could not read takes no part in the replay, and the report says so,
// so the figures behind the answer are always exactly the figures it could read.
func ParseCase(src string, settings ReplaySettings) (Case, []rawFinding) {
	var out Case
	findings := []rawFinding{}

	rows := splitRows(src)
	out.RowCount = len(rows)

	headerRow := -1
	var header map[string]int
	for i, row := range rows {
		if isSkippable(row) {
			continue
		}
		headerRow = i
		fields, quoteErr := splitCSVLine(row)
		if quoteErr {
			findings = append(findings, rawFinding{
				Code: RuleUnterminatedQuote, Row: i + 1, Excerpt: excerptOf(row, settings.ExcerptChars),
				Detail: "a double quote on this row is never closed, so where one column ends and the next starts is not decided by the file",
			})
		}
		var headerFindings []rawFinding
		header, headerFindings = readHeader(fields, i+1, row, settings)
		findings = append(findings, headerFindings...)
		break
	}
	if headerRow < 0 {
		findings = append(findings, rawFinding{
			Code: RuleNoHeader, Row: 0,
			Detail: "this file has no header row, so nothing here says which column is which; the header is " + HeaderLine,
		})
		return out, findings
	}
	if header == nil {
		return out, findings
	}

	docs := map[string]*Document{}
	order := []string{}
	seenLines := map[string]map[int]int{}
	seenTotal := map[string]int{}
	// A document whose total row already said "this states nothing" does not
	// need to be told again at the end of the file. Two findings for one fact
	// read as two problems.
	emptyTotal := map[string]bool{}

	for i := headerRow + 1; i < len(rows); i++ {
		row := rows[i]
		if isSkippable(row) {
			continue
		}
		rowNo := i + 1
		excerpt := excerptOf(row, settings.ExcerptChars)

		fields, quoteErr := splitCSVLine(row)
		if quoteErr {
			findings = append(findings, rawFinding{
				Code: RuleUnterminatedQuote, Row: rowNo, Excerpt: excerpt,
				Detail: "a double quote on this row is never closed, so where one column ends and the next starts is not decided by the file",
			})
			continue
		}
		if len(fields) != len(header) {
			findings = append(findings, rawFinding{
				Code: RuleFieldCount, Row: rowNo, Excerpt: excerpt,
				Detail: fmt.Sprintf("this row has %d columns and the header has %d, so which value belongs to which column is not decided by the file",
					len(fields), len(header)),
			})
			continue
		}
		get := func(name string) string { return strings.TrimSpace(fields[header[name]]) }

		docRef := get(ColDoc)
		if docRef == "" {
			findings = append(findings, rawFinding{
				Code: RuleDocMissing, Row: rowNo, Excerpt: excerpt,
				Detail: "the doc column is empty, so this row belongs to no document and cannot be added up with anything",
			})
			continue
		}

		doc, ok := docs[docRef]
		if !ok {
			doc = &Document{Ref: docRef, RowNo: rowNo}
			docs[docRef] = doc
			order = append(order, docRef)
			seenLines[docRef] = map[int]int{}
		}

		label := strings.ToLower(get(ColLine))
		if label == TotalLineLabel {
			f := readTotalRow(doc, get, rowNo, excerpt, seenTotal, emptyTotal, settings)
			findings = append(findings, f...)
			continue
		}
		f := readLineRow(doc, get, label, rowNo, excerpt, seenLines[docRef], settings)
		findings = append(findings, f...)
	}

	for _, ref := range order {
		doc := docs[ref]
		if len(doc.Lines) == 0 {
			findings = append(findings, rawFinding{
				Code: RuleNoLines, Row: doc.RowNo, Doc: ref, Excerpt: doc.TotalExcerpt,
				Detail: "this document states figures but has no lines, so there is no arithmetic to replay against them",
			})
			continue
		}
		if len(doc.Observations) == 0 {
			if !emptyTotal[ref] {
				findings = append(findings, rawFinding{
					Code: RuleNoFigures, Row: doc.RowNo, Doc: ref,
					Detail: "this document has lines but states none of the counterparty's own figures, so there is nothing for a candidate policy to be right or wrong about",
				})
			}
			continue
		}
		// Line-level observations are recorded against the line's position in
		// the file, which is only known once every line of the document has been
		// read.
		out.Documents = append(out.Documents, *doc)
		out.ObservationCount += len(doc.Observations)
	}
	return out, findings
}

// readLineRow reads one line of a document.
func readLineRow(doc *Document, get func(string) string, label string, rowNo int, excerpt string,
	seen map[int]int, settings ReplaySettings) []rawFinding {
	findings := []rawFinding{}

	number, err := strconv.Atoi(label)
	if err != nil || number < 1 {
		return append(findings, rawFinding{
			Code: RuleLineLabel, Row: rowNo, Doc: doc.Ref, Field: ColLine, Excerpt: excerpt,
			Detail: fmt.Sprintf("the line column says %q, and it has to be a whole number of 1 or more, or the word %q",
				get(ColLine), TotalLineLabel),
		})
	}
	if first, dup := seen[number]; dup {
		return append(findings, rawFinding{
			Code: RuleLineRepeated, Row: rowNo, Doc: doc.Ref, Line: lineLabel(number), Excerpt: excerpt,
			Detail: fmt.Sprintf("line %d of %s was already given on row %d, and two rows claiming the same line cannot both be replayed",
				number, doc.Ref, first),
		})
	}

	line := Line{Number: number, RowNo: rowNo, Excerpt: excerpt}
	fields := []struct {
		col  string
		into *Micros
		req  bool
	}{
		{ColQty, &line.Quantity, true},
		{ColUnitPrice, &line.UnitPrice, true},
		{ColDiscount, &line.DiscountRatio, false},
		{ColTax, &line.TaxRatio, false},
	}
	bad := false
	for _, f := range fields {
		raw := get(f.col)
		if raw == "" {
			if f.req {
				findings = append(findings, rawFinding{
					Code: RuleLineMissingInput, Row: rowNo, Doc: doc.Ref, Line: lineLabel(number),
					Field: f.col, Excerpt: excerpt,
					Detail: "the " + f.col + " column is empty on a line row, and the arithmetic starts from it",
				})
				bad = true
			}
			continue
		}
		v, parseErr := ParseMicros(raw)
		if parseErr != nil {
			findings = append(findings, numberFinding(parseErr, rowNo, doc.Ref, lineLabel(number), f.col, raw, excerpt))
			bad = true
			continue
		}
		*f.into = v
	}
	if bad {
		return findings
	}

	if line.DiscountRatio < 0 || line.DiscountRatio > MaxDiscountRatio {
		findings = append(findings, rawFinding{
			Code: RuleRatioRange, Row: rowNo, Doc: doc.Ref, Line: lineLabel(number), Field: ColDiscount, Excerpt: excerpt,
			Detail: fmt.Sprintf("the discount is %s, and a discount ratio is between 0 and 1; 10%% is written 0.1, not 10",
				line.DiscountRatio.Plain()),
		})
		return findings
	}
	if line.TaxRatio < 0 || line.TaxRatio > MaxTaxRatio {
		findings = append(findings, rawFinding{
			Code: RuleRatioRange, Row: rowNo, Doc: doc.Ref, Line: lineLabel(number), Field: ColTax, Excerpt: excerpt,
			Detail: fmt.Sprintf("the tax is %s, and a tax ratio is between 0 and 2; 8.25%% is written 0.0825, not 8.25",
				line.TaxRatio.Plain()),
		})
		return findings
	}

	seen[number] = rowNo
	doc.Lines = append(doc.Lines, line)
	index := len(doc.Lines) - 1

	for _, o := range []struct {
		col   string
		field string
	}{
		{ColTheirNet, FieldNet}, {ColTheirTax, FieldTax}, {ColTheirGross, FieldGross},
	} {
		raw := get(o.col)
		if raw == "" {
			continue
		}
		v, parseErr := ParseMicros(raw)
		if parseErr != nil {
			findings = append(findings, numberFinding(parseErr, rowNo, doc.Ref, lineLabel(number), o.col, raw, excerpt))
			continue
		}
		doc.Observations = append(doc.Observations, Observation{
			LineIndex: index, Field: o.field, Value: v,
			RowNo: rowNo, Excerpt: excerpt, Label: lineLabel(number),
		})
	}
	return findings
}

// readTotalRow reads the row carrying the figures a document states about
// itself.
func readTotalRow(doc *Document, get func(string) string, rowNo int, excerpt string,
	seenTotal map[string]int, emptyTotal map[string]bool, settings ReplaySettings) []rawFinding {
	findings := []rawFinding{}

	if first, dup := seenTotal[doc.Ref]; dup {
		return append(findings, rawFinding{
			Code: RuleTotalRepeated, Row: rowNo, Doc: doc.Ref, Line: TotalLineLabel, Excerpt: excerpt,
			Detail: fmt.Sprintf("%s already had a total row on row %d, and two of them cannot both be what the document says",
				doc.Ref, first),
		})
	}
	for _, col := range []string{ColQty, ColUnitPrice, ColDiscount, ColTax} {
		if get(col) != "" {
			findings = append(findings, rawFinding{
				Code: RuleTotalHasInputs, Row: rowNo, Doc: doc.Ref, Line: TotalLineLabel, Field: col, Excerpt: excerpt,
				Detail: "a total row carries the figures the counterparty stated, not the ones the arithmetic starts from, and the " + col + " column is filled in",
			})
			return findings
		}
	}

	seenTotal[doc.Ref] = rowNo
	doc.TotalRowNo = rowNo
	doc.TotalExcerpt = excerpt

	stated := 0
	for _, o := range []struct {
		col   string
		field string
	}{
		{ColTheirNet, FieldNet}, {ColTheirTax, FieldTax}, {ColTheirGross, FieldGross},
	} {
		raw := get(o.col)
		if raw == "" {
			continue
		}
		v, parseErr := ParseMicros(raw)
		if parseErr != nil {
			findings = append(findings, numberFinding(parseErr, rowNo, doc.Ref, TotalLineLabel, o.col, raw, excerpt))
			continue
		}
		stated++
		doc.Observations = append(doc.Observations, Observation{
			LineIndex: -1, Field: o.field, Value: v,
			RowNo: rowNo, Excerpt: excerpt, Label: TotalLineLabel,
		})
	}
	if stated == 0 {
		findings = append(findings, rawFinding{
			Code: RuleNoFigures, Row: rowNo, Doc: doc.Ref, Line: TotalLineLabel, Excerpt: excerpt,
			Detail: "this total row states no figure at all, so it says nothing a candidate policy could be tested against",
		})
		emptyTotal[doc.Ref] = true
	}
	return findings
}

func numberFinding(err error, rowNo int, doc, line, col, raw, excerpt string) rawFinding {
	code := RuleNotANumber
	if isTooManyPlaces(err) {
		code = RuleTooManyPlaces
	}
	return rawFinding{
		Code: code, Row: rowNo, Doc: doc, Line: line, Field: col, Excerpt: excerpt,
		Detail: fmt.Sprintf("the %s column says %q: %s", col, raw, err.Error()),
	}
}

func isTooManyPlaces(err error) bool {
	return err != nil && strings.Contains(err.Error(), ErrTooManyPlaces.Error())
}

func lineLabel(n int) string { return "line " + strconv.Itoa(n) }

// readHeader maps each required column to its position, and says what is wrong
// when it cannot.
func readHeader(fields []string, rowNo int, row string, settings ReplaySettings) (map[string]int, []rawFinding) {
	findings := []rawFinding{}
	excerpt := excerptOf(row, settings.ExcerptChars)

	known := map[string]bool{}
	for _, c := range RequiredColumns {
		known[c] = true
	}
	at := map[string]int{}
	for i, name := range fields {
		name = strings.ToLower(strings.TrimSpace(name))
		if !known[name] {
			findings = append(findings, rawFinding{
				Code: RuleColumnUnknown, Row: rowNo, Field: name, Excerpt: excerpt,
				Detail: fmt.Sprintf("the header names a column %q, and this app reads %s", name, HeaderLine),
			})
			continue
		}
		if first, dup := at[name]; dup {
			findings = append(findings, rawFinding{
				Code: RuleColumnRepeated, Row: rowNo, Field: name, Excerpt: excerpt,
				Detail: fmt.Sprintf("the header names %q twice, at column %d and column %d, and nothing says which one a value belongs to",
					name, first+1, i+1),
			})
			continue
		}
		at[name] = i
	}
	missing := []string{}
	for _, c := range RequiredColumns {
		if _, ok := at[c]; !ok {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		findings = append(findings, rawFinding{
			Code: RuleColumnMissing, Row: rowNo, Excerpt: excerpt,
			Detail: fmt.Sprintf("the header has no %s column; this app reads %s",
				strings.Join(missing, ", no "), HeaderLine),
		})
		return nil, findings
	}
	return at, findings
}

// splitRows splits on any of the three line endings a file arrives with, and
// keeps the physical row numbers an editor would show.
func splitRows(src string) []string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	src = strings.TrimSuffix(src, "\n")
	if src == "" {
		return nil
	}
	return strings.Split(src, "\n")
}

func isSkippable(row string) bool {
	t := strings.TrimSpace(row)
	return t == "" || strings.HasPrefix(t, "#")
}

// splitCSVLine splits one row into fields, handling double-quoted fields with a
// doubled quote inside them. It reports whether a quote was left open.
//
// It is written out here rather than taken from a reader that handles a quoted
// field spanning several rows, because this app anchors every finding at a
// physical row and a field that swallows the next three rows makes that anchor a
// guess. A row with an unclosed quote is reported as one, which is a thing a
// reader can go and look at.
func splitCSVLine(row string) ([]string, bool) {
	fields := []string{}
	var b strings.Builder
	inQuotes := false
	unterminated := false

	for i := 0; i < len(row); i++ {
		c := row[i]
		switch {
		case inQuotes && c == '"':
			if i+1 < len(row) && row[i+1] == '"' {
				b.WriteByte('"')
				i++
				continue
			}
			inQuotes = false
		case inQuotes:
			b.WriteByte(c)
		case c == '"' && strings.TrimSpace(b.String()) == "":
			b.Reset()
			inQuotes = true
		case c == ',':
			fields = append(fields, b.String())
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	if inQuotes {
		unterminated = true
	}
	fields = append(fields, b.String())
	return fields, unterminated
}
