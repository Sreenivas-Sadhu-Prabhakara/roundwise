// Throwaway generator for db/seed/demo.sql. Not part of the app; deleted after.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Sreenivas-Sadhu-Prabhakara/roundwise/backend/domain"
)

var catalogueCodes = map[string][]string{
	domain.DimMode: {
		domain.ModeHalfUp, domain.ModeHalfDown, domain.ModeHalfEven, domain.ModeHalfOdd,
		domain.ModeCeiling, domain.ModeFloor, domain.ModeAwayFromZero, domain.ModeTowardZero,
	},
	domain.DimQuantum: {"0.0001", "0.001", "0.01", "0.1", "1"},
	domain.DimStage: {
		domain.StagePerLine, domain.StageAfterDiscount, domain.StagePerTaxComponent,
		domain.StageAtTotal, domain.StageNoneUntilEnd,
	},
	domain.DimOrder: {domain.OrderDiscountFirst, domain.OrderTaxFirst},
	domain.DimAlloc: {
		domain.AllocLargestRemainder, domain.AllocFirstRow,
		domain.AllocLastRow, domain.AllocRoundRobin,
	},
}

var ruleTiers = map[string]domain.Tier{
	domain.RuleNoHeader: 2, domain.RuleColumnUnknown: 2, domain.RuleColumnMissing: 2,
	domain.RuleColumnRepeated: 2, domain.RuleFieldCount: 2, domain.RuleUnterminatedQuote: 2,
	domain.RuleNotANumber: 2, domain.RuleTooManyPlaces: 2, domain.RuleRatioRange: 2,
	domain.RuleLineLabel: 2, domain.RuleLineRepeated: 2, domain.RuleTotalRepeated: 2,
	domain.RuleTotalHasInputs: 2, domain.RuleLineMissingInput: 2, domain.RuleDocMissing: 2,
	domain.RuleNoLines: 2, domain.RuleNoFigures: 2,
	domain.RuleSpaceEmpty: 1, domain.RuleNoExactMatch: 1,
	domain.RuleResidualFingerprint: 1, domain.RuleQuantumOutside: 1, domain.RuleOverflow: 1,
	domain.RuleUndetermined: 3, domain.RuleNoWitnessFound: 3,
	domain.RuleThinEvidence: 3, domain.RuleNoDiscrimination: 3,
	domain.RuleSpaceNarrowed: 4, domain.RuleInertDimension: 4,
	domain.RuleRefuted: 4, domain.RuleDetermined: 4, domain.RuleWitness: 4,
}

func catalogue() domain.Catalogue {
	out := []domain.CatalogueValue{}
	id := int64(0)
	for _, dim := range domain.Dimensions {
		for i, code := range catalogueCodes[dim] {
			id++
			out = append(out, domain.CatalogueValue{
				ID: id, Dimension: dim, Code: code, Label: code, Ordinal: i + 1,
				Definition: code, Active: true, Source: domain.SourceSeed,
			})
		}
	}
	return domain.NewCatalogue(out)
}

func rules() domain.RuleSet {
	rs := []domain.Rule{}
	for i, code := range domain.AllRuleCodes {
		rs = append(rs, domain.Rule{
			ID: int64(i + 1), Code: code, Title: code, Tier: ruleTiers[code],
			Explanation: code, LeavesOpen: code, Active: true, Source: domain.SourceSeed,
		})
	}
	return domain.NewRuleSet(rs)
}

func settings() domain.ReplaySettings { return domain.ReplaySettingsFrom(nil) }

func probe(lines [][4]string) []domain.Line {
	out := []domain.Line{}
	for i, l := range lines {
		qty, _ := domain.ParseMicros(l[0])
		price, _ := domain.ParseMicros(l[1])
		d, _ := domain.ParseMicros(l[2])
		t, _ := domain.ParseMicros(l[3])
		out = append(out, domain.Line{Number: i + 1, Quantity: qty, UnitPrice: price,
			DiscountRatio: d, TaxRatio: t})
	}
	return out
}

func doc(ref string, lines ...[4]string) domain.Document {
	return domain.Document{Ref: ref, Lines: probe(lines)}
}

// generate writes a file whose their_ columns are what one policy says.
func generate(p domain.Policy, docs []domain.Document) string {
	rows := []string{domain.HeaderLine}
	for _, d := range docs {
		f := domain.Replay(p, d)
		for i, l := range d.Lines {
			rows = append(rows, strings.Join([]string{
				d.Ref, fmt.Sprintf("%d", l.Number),
				l.Quantity.Format(0), l.UnitPrice.Format(2),
				l.DiscountRatio.Format(0), l.TaxRatio.Format(0),
				f.LineNet[i].Format(2), f.LineTax[i].Format(2), f.LineGross[i].Format(2),
			}, ","))
		}
		rows = append(rows, strings.Join([]string{
			d.Ref, domain.TotalLineLabel, "", "", "", "",
			f.Net.Format(2), f.Tax.Format(2), f.Gross.Format(2),
		}, ","))
	}
	return strings.Join(rows, "\n") + "\n"
}

func q(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// sqlText writes the file as its rows joined with char(13)||char(10), so the
// line endings are in the data and cannot be rewritten by an editor tidying the
// seed file up.
func sqlText(src string) string {
	rows := strings.Split(strings.TrimSuffix(src, "\n"), "\n")
	parts := []string{}
	for _, r := range rows {
		parts = append(parts, q(r))
	}
	return strings.Join(parts, " || char(13) || char(10) ||\n       ") + " || char(13) || char(10)"
}

type demo struct {
	Ref, Title, Filename, Date, Src string
}

func main() {
	cat, rls, set := catalogue(), rules(), settings()

	one := generate(
		domain.Policy{Mode: domain.ModeHalfUp, Quantum: domain.QuantumHundredth,
			Stage: domain.StageAfterDiscount, Order: domain.OrderDiscountFirst, Alloc: domain.Inert},
		[]domain.Document{
			doc("SAMPLE-4417", [4]string{"3", "19.99", "0.125", "0.0825"}, [4]string{"7", "4.255", "0.05", "0.0825"}),
			doc("SAMPLE-4418", [4]string{"2", "12.345", "0.05", "0.19"}, [4]string{"5", "0.335", "0.125", "0.19"}),
		})

	two := domain.HeaderLine + "\n" +
		"SAMPLE-0002,1,1,10,0,0,10.00,0.00,10.00\n" +
		"SAMPLE-0002,total,,,,,10.00,0.00,10.00\n"

	three := generate(
		domain.Policy{Mode: domain.ModeHalfUp, Quantum: domain.Micros(50_000),
			Stage: domain.StagePerLine, Order: domain.Inert, Alloc: domain.Inert},
		[]domain.Document{
			doc("SAMPLE-9001", [4]string{"3", "19.99", "0.1", "0.0825"}, [4]string{"7", "4.255", "0", "0.0825"}),
			doc("SAMPLE-9002", [4]string{"2", "12.345", "0.05", "0.19"}, [4]string{"5", "0.335", "0.125", "0.19"}),
		})

	demos := []demo{
		{"DEMO-0001", "Sample: a made-up settlement file whose figures nearly settle it",
			"sample-settlement.csv", "2026-02-09", one},
		{"DEMO-0002", "Sample: three figures, which is not enough to name anything",
			"sample-thin.csv", "2026-02-09", two},
		{"DEMO-0003", "Sample: a counterparty rounding to a step outside the catalogue",
			"sample-five-cent.csv", "2026-02-10", three},
	}

	var b strings.Builder
	b.WriteString(header)
	for _, d := range demos {
		report := domain.Evaluate(d.Src, d.Filename, rls, cat, set)
		fmt.Fprintf(&b, "\nINSERT INTO replay_run (profile_id, reference, title, filename, run_date, source_text,\n"+
			"                        row_count, finding_count, source)\nVALUES (1, %s, %s, %s,\n        %s,\n        %s,\n        %d, %d, 'user')\nON CONFLICT (profile_id, reference) DO NOTHING;\n",
			q(d.Ref), q(d.Title), q(d.Filename), q(d.Date), sqlText(d.Src),
			report.RowCount, report.Count())
		for _, f := range report.Findings {
			fmt.Fprintf(&b, `
INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, %d, %s, %d, %s,
       %s, %s, %d,
       %s,
       %s,
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = %s
   AND rr.profile_id = 1 AND rr.code = %s
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;
`, f.FindingNo, q(f.RuleCode), f.Row, q(f.Doc), q(f.Line), q(f.Field), int(f.Tier),
				q(f.Excerpt), q(f.Detail), q(d.Ref), q(f.RuleCode))
		}
		fmt.Fprintf(os.Stderr, "%s: %d rows, %d findings\n", d.Ref, report.RowCount, report.Count())
	}
	if err := os.WriteFile("db/seed/demo.sql", []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, "wrote db/seed/demo.sql")
}

const header = `-- Demo seed: three made-up settlement files and the reports this app produced
-- for them, so a first run, a screenshot and the explainer's worked example have
-- something to show.
--
-- Applied ONLY when the server is started with --seed=demo, after the reference
-- seed. With no --seed=demo these tables stay empty.
--
-- Every row is self-evidently fictional: the references start with DEMO-, the
-- documents inside them are called SAMPLE-, the titles say so, and the interface
-- shows a SAMPLE marker while any of these rows are present. A demo row
-- presented as real is a false claim.
--
-- These rows are source = 'user'. They stand for somebody's own files, not for
-- shipped defaults, so the reference seed never treats them as its own.
--
-- The findings below are not typed out by hand. They are what backend/domain's
-- replay produces for the file stored beside them, and TestDemoSeed in
-- backend/store re-derives them from the stored bytes on every run: if the
-- replay changes and this file does not, the suite goes red rather than the
-- sample quietly becoming a fiction about what the app does.
--
-- Each finding's wording, its explanation and the sentence saying what it leaves
-- open are SELECTed out of replay_rule in this same transaction rather than
-- copied in here, so the sample can never disagree with the rule book it was
-- produced under.
--
-- The file text is written as its rows joined with char(13) || char(10), so that
-- the line endings are in the data and cannot be rewritten by an editor tidying
-- this file up.
`
