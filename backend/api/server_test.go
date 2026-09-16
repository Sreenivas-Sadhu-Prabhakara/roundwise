package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Sreenivas-Sadhu-Prabhakara/roundwise/backend/domain"
)

var errStoreDown = errors.New("the database is on fire: table replay_rule, column tier")

// quietLogger keeps the expected-failure tests from printing to the test log.
func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// newTestServer builds a server over a fresh in-memory store.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	return NewServer(newFakeStore(), WithLogger(quietLogger()))
}

// newTestServerWithStore also hands back the store, for the tests that need to
// look at what the handler wrote or to bend the fixture.
func newTestServerWithStore(t *testing.T) (http.Handler, *fakeStore) {
	t.Helper()
	store := newFakeStore()
	return NewServer(store, WithLogger(quietLogger())), store
}

func do(t *testing.T, srv http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return out
}

// fieldErrors reads the {"errors":{...}} body every non-2xx response carries.
func fieldErrors(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	body := decode[struct {
		Errors map[string]string `json:"errors"`
	}](t, rec)
	if len(body.Errors) == 0 {
		t.Fatalf("an error response carried no field errors: %s", rec.Body.String())
	}
	return body.Errors
}

func requireStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status %d, want %d; body %s", rec.Code, want, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content type %q, want JSON", ct)
	}
}

// settlementFile is a file whose figures were produced by a policy this test
// knows: hundredths, ties away from zero, the net rounded before the tax is
// worked out on it.
const settlementFile = "doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross\n" +
	"SETTLE-1,1,3,19.99,0.125,0.0825,52.47,4.33,56.80\n" +
	"SETTLE-1,2,7,4.255,0.05,0.0825,28.30,2.33,30.63\n" +
	"SETTLE-1,total,,,,,80.77,6.66,87.43\n" +
	"SETTLE-2,1,2,12.345,0.05,0.19,23.46,4.46,27.92\n" +
	"SETTLE-2,2,5,0.335,0.125,0.19,1.47,0.28,1.75\n" +
	"SETTLE-2,total,,,,,24.93,4.74,29.67\n"

func replayBody(t *testing.T, filename, source string) string {
	t.Helper()
	body, err := json.Marshal(map[string]string{"filename": filename, "source": source})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(body)
}

// --- health and routing ----------------------------------------------------

func TestHealth(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodGet, "/api/health", "")
	requireStatus(t, rec, http.StatusOK)

	body := decode[struct {
		Status    string `json:"status"`
		Rules     int    `json:"rules"`
		Catalogue int    `json:"catalogue"`
	}](t, rec)
	// Counting the corpus rather than echoing a constant: a server that is
	// listening but has not seeded is not healthy for this app's purposes.
	if body.Status != "ok" {
		t.Errorf("status %q", body.Status)
	}
	if body.Rules != len(domain.AllRuleCodes) {
		t.Errorf("health counts %d rules, want %d", body.Rules, len(domain.AllRuleCodes))
	}
	if body.Catalogue != 24 {
		t.Errorf("health counts %d catalogue values, want 24", body.Catalogue)
	}
}

func TestUnknownAPIPathIs404JSON(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodGet, "/api/nothing-here", "")
	requireStatus(t, rec, http.StatusNotFound)
	fieldErrors(t, rec)
}

func TestWrongMethodIsRejected(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodDelete, "/api/rules/"+domain.RuleRefuted, "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d, want 405; body %s", rec.Code, rec.Body.String())
	}
}

// --- the policy catalogue --------------------------------------------------

// The API exposes provenance because the screen has to show it: a reader must be
// able to tell a value that is in use because this app shipped it that way from
// one somebody decided about.
func TestListCatalogue_ExposesProvenanceAndHidesRetiredValues(t *testing.T) {
	srv := newTestServer(t)

	inUse := decode[struct {
		Values []struct {
			Dimension      string `json:"dimension"`
			DimensionLabel string `json:"dimensionLabel"`
			Code           string `json:"code"`
			Definition     string `json:"definition"`
			Active         bool   `json:"active"`
			Source         string `json:"source"`
			IsDefault      bool   `json:"isDefault"`
		} `json:"values"`
	}](t, do(t, srv, http.MethodGet, "/api/catalogue", ""))

	if len(inUse.Values) != 23 {
		t.Fatalf("%d values are in use, want 23 of the 24 with one retired", len(inUse.Values))
	}
	for _, v := range inUse.Values {
		if !v.Active {
			t.Errorf("%s/%s came back in the list of values in use", v.Dimension, v.Code)
		}
		if v.Code == domain.ModeHalfOdd {
			t.Error("the retired mode came back in the list of values in use")
		}
		if v.DimensionLabel == "" || v.Definition == "" {
			t.Errorf("%s/%s carries no words", v.Dimension, v.Code)
		}
		if v.Source != string(domain.SourceSeed) || !v.IsDefault {
			t.Errorf("%s/%s is %q (isDefault=%v); the screen cannot show what it is",
				v.Dimension, v.Code, v.Source, v.IsDefault)
		}
	}

	all := decode[struct {
		Values []struct {
			Code   string `json:"code"`
			Active bool   `json:"active"`
			Source string `json:"source"`
		} `json:"values"`
	}](t, do(t, srv, http.MethodGet, "/api/catalogue?includeRetired=true", ""))
	if len(all.Values) != 24 {
		t.Fatalf("the full catalogue holds %d values, want 24", len(all.Values))
	}
	found := false
	for _, v := range all.Values {
		if v.Code == domain.ModeHalfOdd {
			found = true
			if v.Active {
				t.Error("the retired mode says it is in use")
			}
			if v.Source != string(domain.SourceUser) {
				t.Errorf("the retired mode is %q, want user: retiring is somebody's decision", v.Source)
			}
		}
	}
	if !found {
		t.Error("the retired mode is missing from the full catalogue")
	}
}

// Retiring a value flips its provenance, permanently, and narrows the next run.
func TestSetCatalogueActive(t *testing.T) {
	srv, store := newTestServerWithStore(t)

	rec := do(t, srv, http.MethodPut,
		"/api/catalogue/"+domain.DimStage+"/"+domain.StageAtTotal+"/active", `{"active":false}`)
	requireStatus(t, rec, http.StatusOK)

	got := store.catalogue[catalogueKey(domain.DimStage, domain.StageAtTotal)]
	if got.Active {
		t.Fatal("the value is still in use")
	}
	if got.Source != domain.SourceUser {
		t.Fatalf("retiring left the row at %q", got.Source)
	}

	// And the next replay searches a smaller space and says so.
	rec = do(t, srv, http.MethodPost, "/api/replays", replayBody(t, "settlement.csv", settlementFile))
	requireStatus(t, rec, http.StatusOK)
	body := decode[struct {
		Report struct {
			Verdict struct {
				Narrowed   bool `json:"narrowed"`
				Behaviours int  `json:"behaviours"`
			} `json:"verdict"`
		} `json:"report"`
	}](t, rec)
	if !body.Report.Verdict.Narrowed {
		t.Error("a run against a narrowed catalogue did not say it was narrowed")
	}
	if body.Report.Verdict.Behaviours >= 455 {
		t.Errorf("the narrowed space still holds %d candidates", body.Report.Verdict.Behaviours)
	}
}

func TestSetCatalogueActive_RejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	path := "/api/catalogue/" + domain.DimStage + "/" + domain.StageAtTotal + "/active"

	requireStatus(t, do(t, srv, http.MethodPut, path, `{}`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut, path, `{"enabled":false}`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut, path, `not json`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/catalogue/mode/no_such_mode/active", `{"active":false}`), http.StatusNotFound)
}

// --- the rule book ---------------------------------------------------------

func TestListRules_ExposesProvenanceAndHidesRetiredRules(t *testing.T) {
	srv := newTestServer(t)

	inUse := decode[struct {
		Rules []struct {
			Code       string `json:"code"`
			Tier       int    `json:"tier"`
			TierLabel  string `json:"tierLabel"`
			TierKnown  bool   `json:"tierKnown"`
			LeavesOpen string `json:"leavesOpen"`
			Active     bool   `json:"active"`
			IsDefault  bool   `json:"isDefault"`
		} `json:"rules"`
	}](t, do(t, srv, http.MethodGet, "/api/rules", ""))

	if len(inUse.Rules) != len(domain.AllRuleCodes)-1 {
		t.Fatalf("%d rules are in use, want %d", len(inUse.Rules), len(domain.AllRuleCodes)-1)
	}
	for _, r := range inUse.Rules {
		if r.Code == domain.RuleNoWitnessFound {
			t.Error("the retired rule came back in the list of rules in use")
		}
		if !r.TierKnown || r.TierLabel == "" {
			t.Errorf("%s carries tier %d with no words", r.Code, r.Tier)
		}
		// The sentence saying what a finding does not settle is on the wire,
		// because a screen that showed the finding without it would be showing
		// half the answer.
		if r.LeavesOpen == "" {
			t.Errorf("%s does not say what it leaves open", r.Code)
		}
		if !r.IsDefault {
			t.Errorf("%s is not marked as shipped", r.Code)
		}
	}

	all := decode[struct {
		Rules []struct {
			Code string `json:"code"`
		} `json:"rules"`
	}](t, do(t, srv, http.MethodGet, "/api/rules?includeRetired=true", ""))
	if len(all.Rules) != len(domain.AllRuleCodes) {
		t.Fatalf("the full book holds %d rules, want %d", len(all.Rules), len(domain.AllRuleCodes))
	}
}

func TestGetRule(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodGet, "/api/rules/"+domain.RuleUndetermined, "")
	requireStatus(t, rec, http.StatusOK)

	body := decode[struct {
		Rule struct {
			Code       string `json:"code"`
			LeavesOpen string `json:"leavesOpen"`
		} `json:"rule"`
	}](t, rec)
	if body.Rule.Code != domain.RuleUndetermined {
		t.Fatalf("got %q", body.Rule.Code)
	}
	if body.Rule.LeavesOpen == "" {
		t.Error("the rule carries no sentence about what it leaves open")
	}

	requireStatus(t, do(t, srv, http.MethodGet, "/api/rules/RW-NO-SUCH-RULE", ""), http.StatusNotFound)
}

func TestUpdateRule_HappyPathFlipsProvenance(t *testing.T) {
	srv, store := newTestServerWithStore(t)
	body := `{"title":"my wording","tier":3,"explanation":"mine","leavesOpen":"what is still open"}`

	rec := do(t, srv, http.MethodPut, "/api/rules/"+domain.RuleRefuted, body)
	requireStatus(t, rec, http.StatusOK)

	got := store.rules[domain.RuleRefuted]
	if got.Title != "my wording" || got.Tier != domain.TierOpen ||
		got.Explanation != "mine" || got.LeavesOpen != "what is still open" {
		t.Fatalf("the write produced %+v", got)
	}
	if got.Source != domain.SourceUser {
		t.Fatalf("a write through the app left the row at %q", got.Source)
	}

	out := decode[struct {
		Rule struct {
			IsDefault bool `json:"isDefault"`
		} `json:"rule"`
	}](t, rec)
	if out.Rule.IsDefault {
		t.Error("the response still says the row is a shipped default")
	}
}

func TestUpdateRule_RejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	path := "/api/rules/" + domain.RuleRefuted
	valid := `"title":"t","tier":3,"explanation":"e","leavesOpen":"o"`

	tests := []struct {
		name  string
		body  string
		field string
	}{
		{"not JSON at all", `nonsense`, "body"},
		{"a field this endpoint does not read", `{` + valid + `,"severity":1}`, "body"},
		{"two objects in one body", `{` + valid + `}{` + valid + `}`, "body"},
		{"no title", `{"tier":3,"explanation":"e","leavesOpen":"o"}`, "title"},
		{"no tier", `{"title":"t","explanation":"e","leavesOpen":"o"}`, "tier"},
		{"nothing about what is left open", `{"title":"t","tier":3,"explanation":"e"}`, "leavesOpen"},
		{"an empty title", `{"title":"","tier":3,"explanation":"e","leavesOpen":"o"}`, "title"},
		{"a tier off the scale", `{"title":"t","tier":9,"explanation":"e","leavesOpen":"o"}`, "tier"},
		{"a tier of zero", `{"title":"t","tier":0,"explanation":"e","leavesOpen":"o"}`, "tier"},
		{"an over-long title",
			`{"title":"` + strings.Repeat("x", 201) + `","tier":3,"explanation":"e","leavesOpen":"o"}`, "title"},
	}
	for _, tc := range tests {
		rec := do(t, srv, http.MethodPut, path, tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400; body %s", tc.name, rec.Code, rec.Body.String())
			continue
		}
		errs := fieldErrors(t, rec)
		if _, ok := errs[tc.field]; !ok {
			t.Errorf("%s: rejected on %v, want the %s field named", tc.name, errs, tc.field)
		}
	}
}

func TestUpdateRule_UnknownCodeIs404(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodPut, "/api/rules/RW-NO-SUCH-RULE",
		`{"title":"t","tier":3,"explanation":"e","leavesOpen":"o"}`)
	requireStatus(t, rec, http.StatusNotFound)
}

func TestSetRuleActive(t *testing.T) {
	srv, store := newTestServerWithStore(t)

	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/rules/"+domain.RuleWitness+"/active", `{"active":false}`), http.StatusOK)
	if store.rules[domain.RuleWitness].Active {
		t.Fatal("the rule is still in use")
	}
	if store.rules[domain.RuleWitness].Source != domain.SourceUser {
		t.Fatal("retiring a rule did not mark the row as somebody's own")
	}

	// And the next replay stops producing that finding, with no code change.
	rec := do(t, srv, http.MethodPost, "/api/replays", replayBody(t, "settlement.csv", settlementFile))
	requireStatus(t, rec, http.StatusOK)
	body := decode[struct {
		Report struct {
			Findings []struct {
				RuleCode string `json:"ruleCode"`
			} `json:"findings"`
		} `json:"report"`
	}](t, rec)
	for _, f := range body.Report.Findings {
		if f.RuleCode == domain.RuleWitness {
			t.Fatal("a retired rule still produced findings")
		}
	}

	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/rules/"+domain.RuleWitness+"/active", `{}`), http.StatusBadRequest)
}

// --- settings ---------------------------------------------------------------

func TestSettings(t *testing.T) {
	srv, store := newTestServerWithStore(t)

	list := decode[struct {
		Settings []struct {
			Key       string `json:"key"`
			Label     string `json:"label"`
			Unit      string `json:"unit"`
			ValueInt  int64  `json:"valueInt"`
			IsDefault bool   `json:"isDefault"`
		} `json:"settings"`
	}](t, do(t, srv, http.MethodGet, "/api/settings", ""))
	if len(list.Settings) != 6 {
		t.Fatalf("%d settings, want 6", len(list.Settings))
	}
	for _, s := range list.Settings {
		if s.Label == "" || s.Unit == "" {
			t.Errorf("%s has no words on it", s.Key)
		}
		if !s.IsDefault {
			t.Errorf("%s is not marked as a shipped default", s.Key)
		}
	}

	rec := do(t, srv, http.MethodPut, "/api/settings/"+domain.SettingMinObservations, `{"valueInt":12}`)
	requireStatus(t, rec, http.StatusOK)
	if store.settings[domain.SettingMinObservations].ValueInt != 12 {
		t.Fatalf("the write produced %d", store.settings[domain.SettingMinObservations].ValueInt)
	}
	if store.settings[domain.SettingMinObservations].Source != domain.SourceUser {
		t.Fatal("a write through the app did not mark the setting as somebody's own")
	}

	// The bounds are the ones the rest of the app can honour.
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/settings/"+domain.SettingMinObservations, `{"valueInt":0}`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/settings/"+domain.SettingMaxBytes,
		`{"valueInt":`+strconv.Itoa(domain.MaxSourceChars+1)+`}`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/settings/"+domain.SettingMinObservations, `{}`), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodPut,
		"/api/settings/no_such_setting", `{"valueInt":1}`), http.StatusNotFound)
}

// --- replaying ---------------------------------------------------------------

func TestReplay_HappyPath(t *testing.T) {
	srv := newTestServer(t)
	rec := do(t, srv, http.MethodPost, "/api/replays", replayBody(t, "settlement.csv", settlementFile))
	requireStatus(t, rec, http.StatusOK)

	body := decode[struct {
		Report struct {
			Filename         string `json:"filename"`
			RowCount         int    `json:"rowCount"`
			DocumentCount    int    `json:"documentCount"`
			ObservationCount int    `json:"observationCount"`
			Clean            bool   `json:"clean"`
			Text             string `json:"text"`
			Verdict          struct {
				Tuples        int  `json:"tuples"`
				Behaviours    int  `json:"behaviours"`
				SurvivorCount int  `json:"survivorCount"`
				Eliminated    int  `json:"eliminated"`
				Named         bool `json:"named"`
				Survivors     []struct {
					OneLine string `json:"oneLine"`
					Quantum string `json:"quantum"`
				} `json:"survivors"`
				Dimensions []struct {
					Dimension  string   `json:"dimension"`
					Label      string   `json:"label"`
					Values     []string `json:"values"`
					InertFor   []string `json:"inertFor"`
					InertProof string   `json:"inertProof"`
					Determined bool     `json:"determined"`
					Witness    *struct {
						Rows       []string `json:"rows"`
						FileText   string   `json:"fileText"`
						Ask        string   `json:"ask"`
						Settles    bool     `json:"settles"`
						Verb       string   `json:"verb"`
						AnswerText string   `json:"answerText"`
						Answers    []struct {
							Figure     string   `json:"figure"`
							Values     []string `json:"values"`
							Candidates int      `json:"candidates"`
						} `json:"answers"`
					} `json:"witness"`
				} `json:"dimensions"`
			} `json:"verdict"`
			Findings []struct {
				RuleCode   string `json:"ruleCode"`
				Row        int    `json:"row"`
				RowDisplay string `json:"rowDisplay"`
				Where      string `json:"where"`
				LeavesOpen string `json:"leavesOpen"`
			} `json:"findings"`
		} `json:"report"`
	}](t, rec)

	r := body.Report
	if r.Filename != "settlement.csv" {
		t.Errorf("the report names %q", r.Filename)
	}
	if r.DocumentCount != 2 || r.ObservationCount != 18 {
		t.Errorf("read %d documents and %d figures, want 2 and 18", r.DocumentCount, r.ObservationCount)
	}
	// The fixture ships one rounding mode already retired, so the space is seven
	// modes rather than eight: 7 x 5 x 5 x 2 x 4 tuples, of which 7 x 5 x 13 are
	// distinct functions once the inert dimensions are collapsed.
	if r.Verdict.Tuples != 1400 || r.Verdict.Behaviours != 455 {
		t.Errorf("the space is %d tuples and %d functions, want 1400 and 455",
			r.Verdict.Tuples, r.Verdict.Behaviours)
	}
	if r.Verdict.SurvivorCount == 0 || r.Verdict.Eliminated == 0 {
		t.Errorf("%d survived and %d were eliminated", r.Verdict.SurvivorCount, r.Verdict.Eliminated)
	}
	if !r.Verdict.Named {
		t.Error("eighteen figures were not enough to name anything")
	}
	if r.Clean {
		t.Error("a report with open dimensions called itself clean")
	}
	if r.Text == "" {
		t.Error("the report carries no text for a terminal")
	}

	// Every dimension is on the wire, with its label, and the inert ones carry
	// the argument for why they cannot matter.
	if len(r.Verdict.Dimensions) != 5 {
		t.Fatalf("%d dimensions, want 5", len(r.Verdict.Dimensions))
	}
	sawInert, sawWitness, sawDetermined := false, false, false
	for _, d := range r.Verdict.Dimensions {
		if d.Label == "" {
			t.Errorf("%s has no label", d.Dimension)
		}
		if len(d.InertFor) > 0 {
			sawInert = true
			if d.InertProof == "" {
				t.Errorf("%s is called inert with no argument for why", d.Dimension)
			}
		}
		if d.Determined {
			sawDetermined = true
		}
		if d.Witness != nil {
			sawWitness = true
			w := d.Witness
			if len(w.Rows) < 2 || w.FileText == "" || w.Ask == "" || w.AnswerText == "" {
				t.Errorf("%s carries an empty witness: %+v", d.Dimension, w)
			}
			if len(w.Answers) < 2 {
				t.Errorf("%s: the witness offers %d answers, so nothing about it separates anything",
					d.Dimension, len(w.Answers))
			}
			// The answer key is the claim. Every answer names at least one value,
			// no figure is offered twice, and a witness that says it settles the
			// dimension leaves exactly one value under every answer.
			seen := map[string]bool{}
			for _, a := range w.Answers {
				if seen[a.Figure] {
					t.Errorf("%s: the answer key lists %s twice", d.Dimension, a.Figure)
				}
				seen[a.Figure] = true
				if len(a.Values) == 0 || a.Candidates == 0 {
					t.Errorf("%s: an answer of %s leaves nothing standing", d.Dimension, a.Figure)
				}
				if w.Settles && len(a.Values) != 1 {
					t.Errorf("%s: the witness says it would settle the dimension and an answer of %s leaves %v",
						d.Dimension, a.Figure, a.Values)
				}
			}
			if w.Settles != (w.Verb == "settle") {
				t.Errorf("%s: the witness says it would %q and settles=%v", d.Dimension, w.Verb, w.Settles)
			}
		}
	}
	if !sawInert {
		t.Error("no dimension was reported as inert")
	}
	if !sawWitness {
		t.Error("no dimension that is still open carries a document that would settle it")
	}
	if !sawDetermined {
		t.Error("nothing was settled")
	}

	// Findings are anchored, and a finding about the whole run renders its row
	// as a dash rather than as row zero.
	anchored := 0
	for _, f := range r.Findings {
		if f.LeavesOpen == "" {
			t.Errorf("%s does not say what it leaves open", f.RuleCode)
		}
		if f.Row > 0 {
			anchored++
			if f.RowDisplay != strconv.Itoa(f.Row) {
				t.Errorf("%s renders row %d as %q", f.RuleCode, f.Row, f.RowDisplay)
			}
			if f.Where == "" {
				t.Errorf("%s is anchored at row %d and says nothing about where", f.RuleCode, f.Row)
			}
		} else if f.RowDisplay != "-" {
			t.Errorf("%s has no row and renders it as %q", f.RuleCode, f.RowDisplay)
		}
	}
	if anchored == 0 {
		t.Error("no finding is anchored at a row of the file")
	}
}

// A counterparty outside the catalogue gets the nearest candidate and the shape
// of its error rather than an empty list.
func TestReplay_OutOfSpaceCounterparty(t *testing.T) {
	srv := newTestServer(t)
	// The same rows, with every figure rounded to five cents instead.
	fiveCent := "doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross\n" +
		"SETTLE-1,1,3,19.99,0.1,0.0825,53.95,4.50,58.45\n" +
		"SETTLE-1,2,7,4.255,0,0.0825,29.80,2.45,32.25\n" +
		"SETTLE-1,total,,,,,83.75,6.95,90.70\n" +
		"SETTLE-2,1,2,12.345,0.05,0.19,23.45,4.45,27.90\n" +
		"SETTLE-2,2,5,0.335,0.125,0.19,1.45,0.30,1.75\n" +
		"SETTLE-2,total,,,,,24.90,4.75,29.65\n"

	rec := do(t, srv, http.MethodPost, "/api/replays", replayBody(t, "five-cent.csv", fiveCent))
	requireStatus(t, rec, http.StatusOK)

	body := decode[struct {
		Report struct {
			Verdict struct {
				SurvivorCount int `json:"survivorCount"`
				BestFit       *struct {
					Policy struct {
						OneLine string `json:"oneLine"`
					} `json:"policy"`
					Matched              int      `json:"matched"`
					TotalError           string   `json:"totalError"`
					Residuals            []string `json:"residuals"`
					StepGCD              string   `json:"stepGcd"`
					StepOutsideCatalogue bool     `json:"stepOutsideCatalogue"`
				} `json:"bestFit"`
			} `json:"verdict"`
		} `json:"report"`
	}](t, rec)

	v := body.Report.Verdict
	if v.SurvivorCount != 0 {
		t.Fatalf("a five-cent counterparty left %d survivors", v.SurvivorCount)
	}
	if v.BestFit == nil {
		t.Fatal("nothing matched and no nearest candidate came back")
	}
	if v.BestFit.Policy.OneLine == "" || len(v.BestFit.Residuals) == 0 {
		t.Fatalf("the nearest candidate is empty: %+v", v.BestFit)
	}
	if v.BestFit.StepGCD != "0.05" || !v.BestFit.StepOutsideCatalogue {
		t.Errorf("the step every figure is a multiple of came back as %q (outside=%v), want 0.05 outside",
			v.BestFit.StepGCD, v.BestFit.StepOutsideCatalogue)
	}
}

// Three figures are not enough to name anything, and the API says so.
func TestReplay_ThinEvidence(t *testing.T) {
	srv := newTestServer(t)
	thin := "doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross\n" +
		"THIN-1,1,1,10,0,0,10.00,0.00,10.00\n"

	rec := do(t, srv, http.MethodPost, "/api/replays", replayBody(t, "thin.csv", thin))
	requireStatus(t, rec, http.StatusOK)

	body := decode[struct {
		Report struct {
			Verdict struct {
				Named           bool `json:"named"`
				MinObservations int  `json:"minObservations"`
				Observations    int  `json:"observations"`
			} `json:"verdict"`
			Findings []struct {
				RuleCode string `json:"ruleCode"`
			} `json:"findings"`
		} `json:"report"`
	}](t, rec)

	if body.Report.Verdict.Named {
		t.Fatal("three figures named a policy")
	}
	if body.Report.Verdict.Observations != 3 || body.Report.Verdict.MinObservations != 5 {
		t.Errorf("the verdict says %d figures against a minimum of %d",
			body.Report.Verdict.Observations, body.Report.Verdict.MinObservations)
	}
	found := false
	for _, f := range body.Report.Findings {
		if f.RuleCode == domain.RuleThinEvidence {
			found = true
		}
		if f.RuleCode == domain.RuleDetermined {
			t.Error("something was called settled on three figures")
		}
	}
	if !found {
		t.Error("nothing said the evidence was thin")
	}
}

// An unreadable row is reported where it is, and the rest of the file is still
// replayed.
func TestReplay_ReportsUnreadableRows(t *testing.T) {
	srv := newTestServer(t)
	bad := "doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross\n" +
		"SETTLE-1,1,3,19.99,0.125,0.0825,52.47,4.33,56.80\n" +
		"SETTLE-1,2,seven,4.255,0.05,0.0825,28.30,2.33,30.63\n" +
		"SETTLE-1,total,,,,,80.77,6.66,87.43\n"

	rec := do(t, srv, http.MethodPost, "/api/replays", replayBody(t, "bad.csv", bad))
	requireStatus(t, rec, http.StatusOK)

	body := decode[struct {
		Report struct {
			Findings []struct {
				RuleCode string `json:"ruleCode"`
				Row      int    `json:"row"`
				Field    string `json:"field"`
			} `json:"findings"`
		} `json:"report"`
	}](t, rec)

	for _, f := range body.Report.Findings {
		if f.RuleCode == domain.RuleNotANumber {
			if f.Row != 3 {
				t.Errorf("the unreadable row is reported at row %d, want 3", f.Row)
			}
			if f.Field != "qty" {
				t.Errorf("the unreadable column is reported as %q, want qty", f.Field)
			}
			return
		}
	}
	t.Errorf("nothing said row 3 could not be read: %s", rec.Body.String())
}

func TestReplay_RejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	tests := []struct {
		name  string
		body  string
		field string
	}{
		{"not JSON", `nonsense`, "body"},
		{"a field this endpoint does not read", `{"source":"x","format":"csv"}`, "body"},
		{"nothing to replay", `{"source":""}`, "source"},
		{"no source at all", `{"filename":"x.csv"}`, "source"},
		{"an over-long file name",
			`{"filename":"` + strings.Repeat("x", 201) + `","source":"x"}`, "filename"},
	}
	for _, tc := range tests {
		rec := do(t, srv, http.MethodPost, "/api/replays", tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", tc.name, rec.Code)
			continue
		}
		errs := fieldErrors(t, rec)
		if _, ok := errs[tc.field]; !ok {
			t.Errorf("%s: rejected on %v, want the %s field named", tc.name, errs, tc.field)
		}
	}
}

// --- saved runs ------------------------------------------------------------

func TestCreateAndReadRun(t *testing.T) {
	srv := newTestServer(t)
	body, err := json.Marshal(map[string]string{
		"reference": "JAN-SETTLEMENT",
		"title":     "January settlement",
		"filename":  "settlement.csv",
		"runDate":   "2026-02-09",
		"source":    settlementFile,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	rec := do(t, srv, http.MethodPost, "/api/runs", string(body))
	requireStatus(t, rec, http.StatusCreated)

	created := decode[struct {
		ID           int64  `json:"id"`
		Reference    string `json:"reference"`
		FindingCount int    `json:"findingCount"`
		IsSample     bool   `json:"isSample"`
		Findings     []struct {
			RuleCode string `json:"ruleCode"`
		} `json:"findings"`
	}](t, rec)
	if created.ID == 0 || created.Reference != "JAN-SETTLEMENT" {
		t.Fatalf("the saved run came back as %+v", created)
	}
	if created.IsSample {
		t.Error("a run somebody saved is marked as a sample")
	}
	if created.FindingCount == 0 || len(created.Findings) == 0 {
		t.Error("the saved run carries no findings")
	}

	read := do(t, srv, http.MethodGet, "/api/runs/"+strconv.FormatInt(created.ID, 10), "")
	requireStatus(t, read, http.StatusOK)

	list := decode[struct {
		Runs []struct {
			Reference string `json:"reference"`
		} `json:"runs"`
	}](t, do(t, srv, http.MethodGet, "/api/runs", ""))
	if len(list.Runs) != 1 || list.Runs[0].Reference != "JAN-SETTLEMENT" {
		t.Fatalf("the list came back as %+v", list.Runs)
	}

	// The same reference twice is a conflict, named on the field.
	dup := do(t, srv, http.MethodPost, "/api/runs", string(body))
	requireStatus(t, dup, http.StatusConflict)
	if _, ok := fieldErrors(t, dup)["reference"]; !ok {
		t.Error("the conflict does not name the reference field")
	}
}

func TestCreateRun_RejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	valid := `"title":"t","filename":"f.csv","runDate":"2026-02-09","source":"x"`

	tests := []struct {
		name  string
		body  string
		field string
	}{
		{"not JSON", `nonsense`, "body"},
		{"a field this endpoint does not read", `{"reference":"R",` + valid + `,"notes":"x"}`, "body"},
		{"no reference", `{` + valid + `}`, "reference"},
		// A real run must never be able to wear the sample badge.
		{"a reference claiming the sample marker",
			`{"reference":"` + domain.SampleReferencePrefix + `9",` + valid + `}`, "reference"},
		{"no title", `{"reference":"R","filename":"f.csv","runDate":"2026-02-09","source":"x"}`, "title"},
		{"a date that is not a date",
			`{"reference":"R","title":"t","filename":"f.csv","runDate":"2026-13-45","source":"x"}`, "runDate"},
		{"no date",
			`{"reference":"R","title":"t","filename":"f.csv","runDate":"","source":"x"}`, "runDate"},
		{"nothing to replay",
			`{"reference":"R","title":"t","filename":"f.csv","runDate":"2026-02-09","source":""}`, "source"},
	}
	for _, tc := range tests {
		rec := do(t, srv, http.MethodPost, "/api/runs", tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400; body %s", tc.name, rec.Code, rec.Body.String())
			continue
		}
		errs := fieldErrors(t, rec)
		if _, ok := errs[tc.field]; !ok {
			t.Errorf("%s: rejected on %v, want the %s field named", tc.name, errs, tc.field)
		}
	}
}

// A file the app would not read is not a file there is a report to save.
func TestCreateRun_RefusesAFileNothingRead(t *testing.T) {
	srv, store := newTestServerWithStore(t)
	s := store.settings[domain.SettingMaxBytes]
	s.ValueInt = 10
	store.settings[domain.SettingMaxBytes] = s

	body, err := json.Marshal(map[string]string{
		"reference": "R", "title": "t", "filename": "f.csv",
		"runDate": "2026-02-09", "source": settlementFile,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	rec := do(t, srv, http.MethodPost, "/api/runs", string(body))
	requireStatus(t, rec, http.StatusBadRequest)
	if _, ok := fieldErrors(t, rec)["source"]; !ok {
		t.Error("the refusal does not name the source field")
	}
}

// A report whose list was cut is a part, and saving a part as if it were the
// whole is worse than not saving it.
func TestCreateRun_RefusesATruncatedReport(t *testing.T) {
	srv, store := newTestServerWithStore(t)
	s := store.settings[domain.SettingMaxFindings]
	s.ValueInt = 1
	store.settings[domain.SettingMaxFindings] = s

	body, err := json.Marshal(map[string]string{
		"reference": "R", "title": "t", "filename": "f.csv",
		"runDate": "2026-02-09", "source": settlementFile,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	rec := do(t, srv, http.MethodPost, "/api/runs", string(body))
	requireStatus(t, rec, http.StatusBadRequest)
	if _, ok := fieldErrors(t, rec)["source"]; !ok {
		t.Error("the refusal does not name the source field")
	}
}

func TestGetRun_BadAndMissingIDs(t *testing.T) {
	srv := newTestServer(t)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/runs/abc", ""), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/runs/0", ""), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/runs/-1", ""), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/runs/9999", ""), http.StatusNotFound)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/runs?limit=0", ""), http.StatusBadRequest)
	requireStatus(t, do(t, srv, http.MethodGet, "/api/runs?limit=abc", ""), http.StatusBadRequest)
}

// --- boundaries ------------------------------------------------------------

func TestProfileHeader(t *testing.T) {
	srv := newTestServer(t)
	for _, bad := range []string{"0", "-1", "abc", "1.5"} {
		req := httptest.NewRequest(http.MethodGet, "/api/rules", nil)
		req.Header.Set("X-Profile-Id", bad)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("X-Profile-Id %q gave %d, want 400", bad, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	req.Header.Set("X-Profile-Id", "7")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("a valid profile header gave %d", rec.Code)
	}
}

// A store failure is a 500 with a plain message. The driver's own error is
// logged, never returned: it would leak the schema to the client.
func TestStoreFailureIs500WithoutDetail(t *testing.T) {
	store := newFakeStore()
	store.failWith = errStoreDown
	srv := NewServer(store, WithLogger(quietLogger()))

	for _, target := range []string{"/api/rules", "/api/catalogue", "/api/settings", "/api/runs"} {
		rec := do(t, srv, http.MethodGet, target, "")
		requireStatus(t, rec, http.StatusInternalServerError)
		if strings.Contains(rec.Body.String(), errStoreDown.Error()) {
			t.Fatalf("%s returned the driver error: %s", target, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "replay_rule") {
			t.Fatalf("%s leaked a table name: %s", target, rec.Body.String())
		}
	}
}

func TestOversizedBodyIsRejected(t *testing.T) {
	srv := newTestServer(t)
	huge := `{"reference":"R","title":"` + strings.Repeat("x", maxRequestBytes+16) + `"}`
	requireStatus(t, do(t, srv, http.MethodPost, "/api/runs", huge), http.StatusBadRequest)
}

// The request-size cap is checked before the setting is even read, so a client
// cannot make the server hold an arbitrary amount of text while it goes to the
// database.
func TestOversizedSourceIsRejected(t *testing.T) {
	srv := newTestServer(t)
	body, err := json.Marshal(map[string]string{"source": strings.Repeat("x", maxSourceBytes+1)})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	rec := do(t, srv, http.MethodPost, "/api/replays", string(body))
	requireStatus(t, rec, http.StatusBadRequest)
	if _, ok := fieldErrors(t, rec)["source"]; !ok {
		t.Error("the refusal does not name the source field")
	}
}

func TestWebUIIsServedOutsideTheAPI(t *testing.T) {
	store := newFakeStore()
	srv := NewServer(store, WithLogger(quietLogger()), WithWebUI(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte("the web build")); err != nil {
				return
			}
		})))

	rec := do(t, srv, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "the web build" {
		t.Fatalf("the web handler was not reached: %d %s", rec.Code, rec.Body.String())
	}
	// /api/ still belongs to the API, even with a web handler mounted at the
	// root.
	requireStatus(t, do(t, srv, http.MethodGet, "/api/nope", ""), http.StatusNotFound)
}
