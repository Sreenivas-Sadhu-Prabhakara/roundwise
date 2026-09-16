package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/Sreenivas-Sadhu-Prabhakara/roundwise/backend/domain"
	"github.com/Sreenivas-Sadhu-Prabhakara/roundwise/db"
)

// Every test in this file runs against a real database, and none of them skips.
//
// That is the whole point of the SQLite edition: the database is a file this
// process creates in t.TempDir(), so there is no server to install, no
// container to wait for and no DATABASE_URL to set. A test that would have been
// skipped for want of a server is a test that was not run.
//
// backend/domain has no test in it that needs any of this, which is the point
// of the split: the calculation is tested with no database at all.

const profileOne = domain.DefaultProfileID

// freshStore returns a store onto a brand-new, empty database file. Each test
// gets its own file, so the order tests run in cannot matter.
func freshStore(t *testing.T) *SQLite {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return st
}

// migrated returns a store with every migration applied and nothing seeded.
func migrated(t *testing.T) *SQLite {
	t.Helper()
	st := freshStore(t)
	if _, err := Migrate(context.Background(), st.DB()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return st
}

// seeded returns a store with every migration applied and the reference seed
// applied once.
func seeded(t *testing.T) *SQLite {
	t.Helper()
	st := migrated(t)
	if err := Seed(context.Background(), st.DB(), SeedNone); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return st
}

// mustDate parses a fixture date and fails the test rather than discarding the
// error.
func mustDate(t *testing.T, s string) domain.Date {
	t.Helper()
	d, err := domain.ParseDate(s)
	if err != nil {
		t.Fatalf("fixture date %q: %v", s, err)
	}
	return d
}

func countRows(t *testing.T, st *SQLite, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := st.DB().QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count (%s): %v", query, err)
	}
	return n
}

func tableExists(t *testing.T, st *SQLite, name string) bool {
	t.Helper()
	var n int64
	if err := st.DB().QueryRowContext(context.Background(),
		`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		t.Fatalf("look up %s: %v", name, err)
	}
	return n == 1
}

// migrationFileCount is how many files db/migrations holds, read from the
// embedded filesystem rather than hard-coded, so adding a migration does not
// silently make the test assert the old number.
func migrationFileCount(t *testing.T) int {
	t.Helper()
	files, err := migrationFiles(db.Migrations, db.MigrationsDir)
	if err != nil {
		t.Fatalf("list migrations: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("db/migrations is empty")
	}
	return len(files)
}

// --- the engine ------------------------------------------------------------

// The three things SQLite will not do unless asked, each of which silently
// changes what every other test in this file proves.
func TestOpen_SetsThePragmasTheSchemaDependsOn(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	// Foreign keys are OFF by default in SQLite. Without this pragma the
	// composite tenancy keys in db/migrations are decoration, and
	// TestStore_CrossTenantInsertMustFail below would pass for no reason.
	var fk int
	if err := st.DB().QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil {
		t.Fatalf("read foreign_keys: %v", err)
	}
	if fk != 1 {
		t.Fatalf("foreign_keys is %d, want 1: no foreign key in this schema is being enforced", fk)
	}

	var mode string
	if err := st.DB().QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Fatalf("journal_mode is %q, want \"wal\"", mode)
	}

	// One connection, so two writers cannot race for SQLite's database-wide
	// write lock and turn a save into SQLITE_BUSY.
	if got := st.DB().Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections is %d, want 1", got)
	}
}

// The reference seed's merge rule is written as ON CONFLICT ... DO UPDATE ...
// WHERE, which SQLite gained in 3.24.0, and this package uses RETURNING, which
// arrived in 3.35.0. The version is asserted rather than assumed, and printed,
// because on an older library the seed would fail to parse at run time.
func TestVersion_IsNewEnoughForTheSQLThisAppShips(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	v, err := st.Version(ctx)
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	t.Logf("bundled SQLite version: %s", v)

	var major, minor, patch int
	if _, err := fmt.Sscanf(v, "%d.%d.%d", &major, &minor, &patch); err != nil {
		t.Fatalf("cannot read the version %q: %v", v, err)
	}
	if major < 3 || (major == 3 && minor < 35) {
		t.Fatalf("SQLite %d.%d.%d is too old: ON CONFLICT ... DO UPDATE needs 3.24 "+
			"and RETURNING needs 3.35", major, minor, patch)
	}

	// And both features are exercised against the real schema, not just
	// version-checked. A version string is a claim; this is the thing itself.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO replay_setting (profile_id, setting_key, label, unit, value_int, source)
		VALUES (?, 'version_probe', 'Probe', 'count', 1, 'seed')
		ON CONFLICT (profile_id, setting_key) DO UPDATE
		   SET value_int = excluded.value_int
		 WHERE replay_setting.source = 'seed'`, profileOne); err != nil {
		t.Fatalf("ON CONFLICT ... DO UPDATE ... WHERE is not available: %v", err)
	}
	var got int64
	if err := st.DB().QueryRowContext(ctx,
		`UPDATE replay_setting SET value_int = 2
		  WHERE profile_id = ? AND setting_key = 'version_probe'
		 RETURNING value_int`, profileOne).Scan(&got); err != nil {
		t.Fatalf("RETURNING is not available: %v", err)
	}
	if got != 2 {
		t.Fatalf("RETURNING gave %d, want 2", got)
	}
}

// --- migrations ------------------------------------------------------------

// Every constraint test in this file rests on the migrations having applied, so
// this is the first thing asserted. A constraint test that runs against a
// database whose migration failed proves nothing.
func TestMigrate_AppliesToAnEmptyDatabase(t *testing.T) {
	st := freshStore(t)
	ctx := context.Background()

	applied, err := Migrate(ctx, st.DB())
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	want := migrationFileCount(t)
	if len(applied) != want {
		t.Fatalf("applied %d migrations (%v), want %d", len(applied), applied, want)
	}
	if n := countRows(t, st, `SELECT count(*) FROM schema_migrations`); n != int64(want) {
		t.Fatalf("schema_migrations holds %d rows, want %d", n, want)
	}

	// Every table the app needs exists, and the profile every foreign key
	// points at is there.
	for _, table := range []string{
		"profiles", "policy_dimension_value", "replay_rule", "replay_setting",
		"replay_run", "replay_finding",
	} {
		if !tableExists(t, st, table) {
			t.Fatalf("table %s was not created", table)
		}
	}
	if n := countRows(t, st, `SELECT count(*) FROM profiles WHERE id = 1 AND name = 'default'`); n != 1 {
		t.Fatal("migration 0001 did not create the default profile")
	}

	// Schema only: the migration seeds nothing but that one profile.
	if n := countRows(t, st, `SELECT count(*) FROM policy_dimension_value`); n != 0 {
		t.Fatalf("migrations inserted %d catalogue rows; reference data belongs in db/seed", n)
	}
	if n := countRows(t, st, `SELECT count(*) FROM replay_rule`); n != 0 {
		t.Fatalf("migrations inserted %d rule book rows; reference data belongs in db/seed", n)
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	type ledgerRow struct {
		version   string
		appliedAt string
	}
	read := func() []ledgerRow {
		rows, err := st.DB().QueryContext(ctx, `SELECT version, applied_at FROM schema_migrations ORDER BY version`)
		if err != nil {
			t.Fatalf("read ledger: %v", err)
		}
		defer rows.Close()
		var out []ledgerRow
		for rows.Next() {
			var r ledgerRow
			if err := rows.Scan(&r.version, &r.appliedAt); err != nil {
				t.Fatalf("scan ledger: %v", err)
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("read ledger: %v", err)
		}
		return out
	}

	before := read()
	applied, err := Migrate(ctx, st.DB())
	if err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("second run applied %v, want nothing", applied)
	}
	after := read()
	if len(before) != len(after) {
		t.Fatalf("ledger went from %d rows to %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("ledger row %d changed: %+v -> %+v", i, before[i], after[i])
		}
	}
}

// A migration that fails must leave nothing behind: not a partial object, not a
// ledger row. One transaction per file is what guarantees it, and SQLite honours
// it for schema changes as well as for rows.
func TestMigrate_FailingFileLeavesNothingBehind(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	// The first statement succeeds and the second does not. The object the
	// first one creates is a view rather than a table, so this fixture does not
	// put a stray DDL statement anywhere outside db/.
	broken := fstest.MapFS{
		"migrations/0002_broken.sql": &fstest.MapFile{Data: []byte(
			"CREATE VIEW half_applied_view AS SELECT 1 AS one;\n" +
				"THIS IS NOT SQL;\n")},
	}
	applied, err := MigrateFS(ctx, st.DB(), broken, db.MigrationsDir, db.SchemaMigrationsDDL)
	if err == nil {
		t.Fatal("a broken migration was accepted")
	}
	if len(applied) != 0 {
		t.Fatalf("applied %v before failing, want nothing", applied)
	}
	if n := countRows(t, st, `SELECT count(*) FROM schema_migrations WHERE version = '0002'`); n != 0 {
		t.Fatal("the failed migration was recorded in schema_migrations")
	}
	if n := countRows(t, st,
		`SELECT count(*) FROM sqlite_master WHERE type = 'view' AND name = 'half_applied_view'`); n != 0 {
		t.Fatal("the failed migration left an object behind; the file was not one transaction")
	}
}

func TestMigrate_RejectsMisnamedAndDuplicateFiles(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	tests := []struct {
		name string
		fsys fstest.MapFS
	}{
		{
			"a file with no version prefix",
			fstest.MapFS{"migrations/add_index.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}},
		},
		{
			"a version prefix that is not four digits",
			fstest.MapFS{"migrations/2_init.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}},
		},
		{
			"two files sharing a version",
			fstest.MapFS{
				"migrations/0002_one.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
				"migrations/0002_two.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := MigrateFS(ctx, st.DB(), tc.fsys, db.MigrationsDir, db.SchemaMigrationsDDL); err == nil {
				t.Fatal("accepted, want an error")
			}
		})
	}
}

// --- the reference seed ----------------------------------------------------

// referenceTables are the three tables db/seed/reference.sql writes, each with
// the query that reads it back whole.
//
// The queries are written out per table rather than formatted with the table
// name, because SQL a program builds with a format verb is SQL a value can be
// smuggled into -- and the gate that forbids it reads this file too, test or
// not, which is the right way round.
var referenceTables = []string{"policy_dimension_value", "replay_rule", "replay_setting"}

var referenceTableQuery = map[string]string{
	"policy_dimension_value": `SELECT * FROM policy_dimension_value ORDER BY id`,
	"replay_rule":            `SELECT * FROM replay_rule ORDER BY id`,
	"replay_setting":         `SELECT * FROM replay_setting ORDER BY id`,
}

// demoTables are the two tables db/seed/demo.sql writes, each with the query
// that counts it.
var demoTableCount = map[string]string{
	"replay_run":     `SELECT count(*) FROM replay_run`,
	"replay_finding": `SELECT count(*) FROM replay_finding`,
}

// fingerprint renders every column of every row of a table, so that
// "idempotent" can mean identical values and not identical counts. Reading the
// columns from the driver rather than naming them means a column added by a
// later migration is compared too, without anyone having to remember to add it
// here.
func fingerprint(t *testing.T, st *SQLite, table string) string {
	t.Helper()
	query, ok := referenceTableQuery[table]
	if !ok {
		t.Fatalf("no query for the reference table %q", table)
	}
	rows, err := st.DB().QueryContext(context.Background(), query)
	if err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("columns of %s: %v", table, err)
	}
	var out strings.Builder
	for rows.Next() {
		cells := make([]any, len(cols))
		into := make([]any, len(cols))
		for i := range cells {
			into[i] = &cells[i]
		}
		if err := rows.Scan(into...); err != nil {
			t.Fatalf("scan %s: %v", table, err)
		}
		for i, c := range cols {
			fmt.Fprintf(&out, "%s=%v|", c, cells[i])
		}
		out.WriteByte('\n')
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	return out.String()
}

func TestReferenceSeed_IsIdempotent(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	// Compare values row by row, not just counts: a seed that quietly rewrote a
	// value on every start would pass a count comparison and would silently undo
	// somebody's edit.
	before := map[string]string{}
	for _, table := range referenceTables {
		before[table] = fingerprint(t, st, table)
		if before[table] == "" {
			t.Fatalf("the reference seed wrote no rows to %s", table)
		}
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	for _, table := range referenceTables {
		if got := fingerprint(t, st, table); got != before[table] {
			t.Fatalf("re-applying the reference seed changed %s:\n%s\n---\n%s",
				table, before[table], got)
		}
	}
}

// The reference seed is the catalogue and the rule book, and the code in
// backend/domain is written against the codes it carries. A row missing from one
// side or the other is a promise nothing keeps.
func TestReferenceSeed_CarriesEveryCodeTheAppKnows(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	rules, err := st.ListRules(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list rules: %v", err)
	}
	seeded := map[string]domain.Rule{}
	for _, r := range rules {
		seeded[r.Code] = r
	}
	for _, code := range domain.AllRuleCodes {
		r, ok := seeded[code]
		if !ok {
			t.Errorf("backend/domain can produce %s and the rule book has no row for it", code)
			continue
		}
		if !r.Active {
			t.Errorf("%s ships retired, so the finding it explains never appears", code)
		}
		if !r.Tier.Known() {
			t.Errorf("%s ships at tier %d, which is off the four-way scale", code, r.Tier)
		}
		if r.Source != domain.SourceSeed {
			t.Errorf("%s ships as %q, want seed", code, r.Source)
		}
		if r.Title == "" || r.Explanation == "" || r.LeavesOpen == "" {
			t.Errorf("%s ships with an empty field", code)
		}
	}
	for code := range seeded {
		found := false
		for _, known := range domain.AllRuleCodes {
			if known == code {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("the rule book carries %s and nothing in backend/domain can produce it", code)
		}
	}
	if len(seeded) != len(domain.AllRuleCodes) {
		t.Errorf("the rule book holds %d rows and the app knows %d codes",
			len(seeded), len(domain.AllRuleCodes))
	}
}

// And the same for the catalogue: every value the replay switches on has a row,
// and every row is a value the replay knows what to do with.
func TestReferenceSeed_CatalogueMatchesTheReplay(t *testing.T) {
	st := seeded(t)
	values, err := st.ListCatalogue(context.Background(), profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	want := map[string][]string{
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

	got := map[string][]string{}
	for _, v := range values {
		if !v.Active {
			t.Errorf("%s/%s ships retired", v.Dimension, v.Code)
		}
		if v.Source != domain.SourceSeed {
			t.Errorf("%s/%s ships as %q, want seed", v.Dimension, v.Code, v.Source)
		}
		if v.Label == "" || v.Definition == "" {
			t.Errorf("%s/%s ships with no words on it", v.Dimension, v.Code)
		}
		got[v.Dimension] = append(got[v.Dimension], v.Code)
	}
	for dim, codes := range want {
		if len(got[dim]) != len(codes) {
			t.Errorf("the catalogue holds %d values of %s and the replay knows %d: %v against %v",
				len(got[dim]), dim, len(codes), got[dim], codes)
			continue
		}
		for i := range codes {
			if got[dim][i] != codes[i] {
				t.Errorf("%s value %d is %q, want %q", dim, i+1, got[dim][i], codes[i])
			}
		}
	}
	for dim := range got {
		if _, ok := want[dim]; !ok {
			t.Errorf("the catalogue carries a dimension %q the replay does not know", dim)
		}
	}

	// And the shipped catalogue really does describe the space the app claims.
	catalogue := domain.NewCatalogue(values)
	if n := catalogue.TupleCount(); n != 1600 {
		t.Errorf("the shipped catalogue's cross product is %d tuples, want 1600", n)
	}
	if n := catalogue.BehaviourCount(); n != 520 {
		t.Errorf("the shipped catalogue describes %d distinct functions, want 520", n)
	}
}

// The merge rule, exercised on every value column the seed claims to maintain:
// a row somebody edited is left alone for good, and an untouched sibling is
// brought up to date when the shipped value differs.
func TestReferenceSeed_ProvenanceMerge(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	// One rule is edited through the app, which is the only way a row ever flips
	// to 'user'.
	edited := domain.AllRuleCodes[0]
	untouched := domain.AllRuleCodes[1]
	before, err := st.GetRule(ctx, profileOne, untouched)
	if err != nil {
		t.Fatalf("get %s: %v", untouched, err)
	}

	mine, err := st.UpdateRule(ctx, profileOne, edited, domain.RuleUpdate{
		Title:       "my own wording",
		Tier:        domain.TierOpen,
		Explanation: "my own explanation",
		LeavesOpen:  "my own sentence about what is open",
	})
	if err != nil {
		t.Fatalf("update %s: %v", edited, err)
	}
	if mine.Source != domain.SourceUser {
		t.Fatalf("a write through the app left %s at %q", edited, mine.Source)
	}

	// And an untouched row is moved away from the shipped value by hand, so that
	// the re-seed has something to put back. Without this the check could pass
	// on the seed being a no-op.
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE replay_rule SET title = 'drifted', tier = tier + 1 WHERE profile_id = ? AND code = ?`,
		profileOne, untouched); err != nil {
		t.Fatalf("drift %s: %v", untouched, err)
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}

	after, err := st.GetRule(ctx, profileOne, edited)
	if err != nil {
		t.Fatalf("get %s: %v", edited, err)
	}
	if after.Title != "my own wording" || after.Tier != domain.TierOpen ||
		after.Explanation != "my own explanation" || after.LeavesOpen != "my own sentence about what is open" {
		t.Fatalf("the reference seed overwrote an edited row: %+v", after)
	}
	if after.Source != domain.SourceUser {
		t.Fatalf("the edited row's provenance went back to %q", after.Source)
	}

	restored, err := st.GetRule(ctx, profileOne, untouched)
	if err != nil {
		t.Fatalf("get %s: %v", untouched, err)
	}
	if restored.Title != before.Title || restored.Tier != before.Tier {
		t.Fatalf("an untouched row was not brought back to the shipped value: %q/%d, want %q/%d",
			restored.Title, restored.Tier, before.Title, before.Tier)
	}
	if restored.Source != domain.SourceSeed {
		t.Fatalf("an untouched row's provenance changed to %q", restored.Source)
	}
}

// A setting somebody has changed is theirs, permanently.
func TestReferenceSeed_ProtectsAnEditedSetting(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	before, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	if len(before) < 2 {
		t.Fatalf("the seed wrote %d settings", len(before))
	}

	mine, err := st.UpdateSetting(ctx, profileOne, domain.SettingMinObservations, 12)
	if err != nil {
		t.Fatalf("update setting: %v", err)
	}
	if mine.ValueInt != 12 || mine.Source != domain.SourceUser {
		t.Fatalf("the write produced %+v", mine)
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	after, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	for _, s := range after {
		if s.Key != domain.SettingMinObservations {
			continue
		}
		if s.ValueInt != 12 {
			t.Fatalf("the reference seed put the shipped value back: %d", s.ValueInt)
		}
		if s.Source != domain.SourceUser {
			t.Fatalf("the edited setting's provenance went back to %q", s.Source)
		}
		return
	}
	t.Fatal("the setting disappeared")
}

// A catalogue value somebody has retired stays retired. A reference seed that
// switched a rounding mode back on would silently widen the space every later
// run searches, and the answer would change without anyone touching anything.
func TestReferenceSeed_DoesNotRestoreARetiredValue(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	retired, err := st.SetCatalogueActive(ctx, profileOne, domain.DimMode, domain.ModeHalfOdd, false)
	if err != nil {
		t.Fatalf("retire: %v", err)
	}
	if retired.Active {
		t.Fatal("the value is still in use after being retired")
	}
	if retired.Source != domain.SourceUser {
		t.Fatalf("retiring left the row at %q", retired.Source)
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	values, err := st.ListCatalogue(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	for _, v := range values {
		if v.Dimension == domain.DimMode && v.Code == domain.ModeHalfOdd {
			if v.Active {
				t.Fatal("the reference seed switched a retired rounding mode back on")
			}
			return
		}
	}
	t.Fatal("the retired value disappeared")
}

// A retired rule also stays retired, and a retired value is left out of the list
// unless it is asked for.
func TestRetiredRowsAreExcludedUnlessAsked(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.SetRuleActive(ctx, profileOne, domain.RuleWitness, false); err != nil {
		t.Fatalf("retire rule: %v", err)
	}
	if _, err := st.SetCatalogueActive(ctx, profileOne, domain.DimAlloc, domain.AllocRoundRobin, false); err != nil {
		t.Fatalf("retire value: %v", err)
	}

	rules, err := st.ListRules(ctx, profileOne, false)
	if err != nil {
		t.Fatalf("list rules: %v", err)
	}
	for _, r := range rules {
		if r.Code == domain.RuleWitness {
			t.Fatal("a retired rule came back in the list of rules in use")
		}
	}
	all, err := st.ListRules(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list rules: %v", err)
	}
	if len(all) != len(rules)+1 {
		t.Fatalf("the full list holds %d rules and the list in use holds %d", len(all), len(rules))
	}

	values, err := st.ListCatalogue(ctx, profileOne, false)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	for _, v := range values {
		if v.Code == domain.AllocRoundRobin {
			t.Fatal("a retired catalogue value came back in the list of values in use")
		}
	}
}

// --- the demo seed ---------------------------------------------------------

func TestDemoSeed_IsOptIn(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	for table, query := range demoTableCount {
		if n := countRows(t, st, query); n != 0 {
			t.Fatalf("%s holds %d rows without --seed=demo", table, n)
		}
	}

	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("demo seed: %v", err)
	}
	for table, query := range demoTableCount {
		if n := countRows(t, st, query); n == 0 {
			t.Fatalf("%s is still empty with --seed=demo", table)
		}
	}

	// And applying it twice changes nothing.
	before := countRows(t, st, `SELECT count(*) FROM replay_finding`)
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("second demo seed: %v", err)
	}
	if after := countRows(t, st, `SELECT count(*) FROM replay_finding`); after != before {
		t.Fatalf("a second demo seed took the findings from %d to %d", before, after)
	}
}

// Every sample run carries the marker, so nothing made up can be shown as
// somebody's own work.
func TestDemoSeed_EveryRunIsMarkedAsASample(t *testing.T) {
	st := seeded(t)
	if err := Seed(context.Background(), st.DB(), SeedDemo); err != nil {
		t.Fatalf("demo seed: %v", err)
	}
	runs, err := st.ListRuns(context.Background(), profileOne, 0)
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	if len(runs) == 0 {
		t.Fatal("the demo seed wrote no runs")
	}
	for _, r := range runs {
		if !r.IsSample() {
			t.Errorf("the sample run %q does not carry the marker", r.Reference)
		}
		if r.Provenance != domain.SourceUser {
			t.Errorf("%q is stored as %q; a sample stands for somebody's own file, not a shipped default",
				r.Reference, r.Provenance)
		}
	}
}

// The findings in the demo seed are not typed out by hand: they are what the
// replay produces for the file stored beside them. This re-derives every one of
// them from the stored bytes, so a change to the replay that this file does not
// follow goes red here rather than quietly making the sample a fiction about
// what the app does.
func TestDemoSeed_FindingsAreReDerivable(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("demo seed: %v", err)
	}

	rules, err := st.ListRules(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list rules: %v", err)
	}
	values, err := st.ListCatalogue(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	settings, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}

	summaries, err := st.ListRuns(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	if len(summaries) < 3 {
		t.Fatalf("the demo seed wrote %d runs, want at least three", len(summaries))
	}

	for _, summary := range summaries {
		run, err := st.GetRun(ctx, profileOne, summary.ID)
		if err != nil {
			t.Fatalf("get %s: %v", summary.Reference, err)
		}
		fresh := domain.Evaluate(run.Source, run.Filename,
			domain.NewRuleSet(rules), domain.NewCatalogue(values),
			domain.ReplaySettingsFrom(settings))

		if fresh.RowCount != run.RowCount {
			t.Errorf("%s: the stored run says %d rows and replaying it gives %d",
				run.Reference, run.RowCount, fresh.RowCount)
		}
		if len(fresh.Findings) != len(run.Findings) {
			t.Errorf("%s: the stored run holds %d findings and replaying it gives %d",
				run.Reference, len(run.Findings), len(fresh.Findings))
			continue
		}
		for i := range fresh.Findings {
			got, want := fresh.Findings[i], run.Findings[i]
			if got.RuleCode != want.RuleCode || got.Row != want.Row || got.Doc != want.Doc ||
				got.Line != want.Line || got.Field != want.Field ||
				got.Detail != want.Detail || got.Excerpt != want.Excerpt ||
				got.Tier != want.Tier {
				t.Errorf("%s finding %d:\n  stored:   %+v\n  replayed: %+v",
					run.Reference, i+1, want, got)
			}
			// The wording travels from the rule book, so a stored finding and
			// the book can never disagree about what a rule says.
			if got.RuleTitle != want.RuleTitle || got.Explanation != want.Explanation ||
				got.LeavesOpen != want.LeavesOpen {
				t.Errorf("%s finding %d carries different wording from the rule book",
					run.Reference, i+1)
			}
		}
	}
}

// The three samples are the three shapes this app has to be able to report: a
// file that narrows the answer, a file too thin to name anything from, and a
// counterparty outside the catalogue altogether.
func TestDemoSeed_CoversTheThreeShapes(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("demo seed: %v", err)
	}
	rules, _ := st.ListRules(ctx, profileOne, true)
	values, _ := st.ListCatalogue(ctx, profileOne, true)
	settings, _ := st.ListSettings(ctx, profileOne)

	shapes := map[string]func(domain.Report) bool{
		"DEMO-0001": func(r domain.Report) bool {
			return r.Verdict.Named && len(r.Verdict.Survivors) > 0
		},
		"DEMO-0002": func(r domain.Report) bool { return !r.Verdict.Named },
		"DEMO-0003": func(r domain.Report) bool { return r.Verdict.BestFit != nil },
	}

	summaries, err := st.ListRuns(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	seen := map[string]bool{}
	for _, summary := range summaries {
		run, err := st.GetRun(ctx, profileOne, summary.ID)
		if err != nil {
			t.Fatalf("get %s: %v", summary.Reference, err)
		}
		want, ok := shapes[run.Reference]
		if !ok {
			continue
		}
		r := domain.Evaluate(run.Source, run.Filename,
			domain.NewRuleSet(rules), domain.NewCatalogue(values),
			domain.ReplaySettingsFrom(settings))
		if !want(r) {
			t.Errorf("%s does not have the shape it is there to show:\n%s",
				run.Reference, r.VerdictText())
		}
		seen[run.Reference] = true
	}
	for ref := range shapes {
		if !seen[ref] {
			t.Errorf("the demo seed has no %s", ref)
		}
	}
}

// --- saved runs ------------------------------------------------------------

func sampleReport(t *testing.T, st *SQLite) (domain.RunInput, domain.Report) {
	t.Helper()
	ctx := context.Background()
	rules, err := st.ListRules(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list rules: %v", err)
	}
	values, err := st.ListCatalogue(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list catalogue: %v", err)
	}
	settings, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	src := domain.HeaderLine + "\n" +
		"INV-9,1,3,19.99,0.125,0.0825,52.47,4.33,56.80\n" +
		"INV-9,2,7,4.255,0.05,0.0825,28.30,2.33,30.63\n" +
		"INV-9,total,,,,,80.77,6.66,87.43\n"
	report := domain.Evaluate(src, "settlement.csv",
		domain.NewRuleSet(rules), domain.NewCatalogue(values),
		domain.ReplaySettingsFrom(settings))
	in := domain.RunInput{
		Reference: "JAN-SETTLEMENT",
		Title:     "January settlement",
		Filename:  "settlement.csv",
		RunDate:   mustDate(t, "2026-02-09"),
		Source:    src,
	}
	return in, report
}

func TestStore_CreateAndReadBackARun(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, report := sampleReport(t, st)
	if len(report.Findings) == 0 {
		t.Fatal("the fixture produced no findings to save")
	}

	saved, err := st.CreateRun(ctx, profileOne, in, report)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	if saved.ID == 0 {
		t.Fatal("the saved run has no id")
	}
	if saved.Provenance != domain.SourceUser {
		t.Errorf("a saved run is stored as %q, want user", saved.Provenance)
	}
	if saved.FindingCount != len(report.Findings) {
		t.Errorf("the saved run counts %d findings and the report holds %d",
			saved.FindingCount, len(report.Findings))
	}

	read, err := st.GetRun(ctx, profileOne, saved.ID)
	if err != nil {
		t.Fatalf("get run: %v", err)
	}
	if read.Source != in.Source {
		t.Error("the file was not kept verbatim")
	}
	if read.RunDate.String() != in.RunDate.String() {
		t.Errorf("the date came back as %s, want %s", read.RunDate, in.RunDate)
	}
	if len(read.Findings) != len(report.Findings) {
		t.Fatalf("read back %d findings, want %d", len(read.Findings), len(report.Findings))
	}
	for i := range read.Findings {
		if read.Findings[i] != report.Findings[i] {
			t.Errorf("finding %d came back as %+v, want %+v", i+1, read.Findings[i], report.Findings[i])
		}
	}

	// And the list view carries the summary without the findings, which is what
	// a list of a hundred runs needs.
	list, err := st.ListRuns(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("the list holds %d runs", len(list))
	}
	if len(list[0].Findings) != 0 {
		t.Error("the list view carries the findings")
	}
	if list[0].FindingCount != len(report.Findings) {
		t.Errorf("the list says %d findings, want %d", list[0].FindingCount, len(report.Findings))
	}
}

func TestStore_DuplicateRunReferenceIsRejected(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, report := sampleReport(t, st)

	if _, err := st.CreateRun(ctx, profileOne, in, report); err != nil {
		t.Fatalf("first save: %v", err)
	}
	_, err := st.CreateRun(ctx, profileOne, in, report)
	if err == nil {
		t.Fatal("the same reference was saved twice")
	}
	if !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("the second save failed with %v, want a duplicate", err)
	}
}

// A report of a file nothing read, or one whose list was cut, must not be saved:
// the first would be a record of nothing and the second would be a part stored
// as if it were the whole.
func TestStore_RefusesToSaveAReportThatIsNotWhole(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, report := sampleReport(t, st)

	tooLarge := report
	tooLarge.TooLarge = true
	if _, err := st.CreateRun(ctx, profileOne, in, tooLarge); err == nil {
		t.Error("a report of a file nothing read was saved")
	}

	cut := report
	cut.Truncated = true
	cut.TruncatedAt = 2
	if _, err := st.CreateRun(ctx, profileOne, in, cut); err == nil {
		t.Error("a report whose list was cut was saved")
	}
}

func TestStore_MissingRowsAreNotFound(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.GetRun(ctx, profileOne, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a run that does not exist came back with %v", err)
	}
	if _, err := st.GetRule(ctx, profileOne, "RW-NO-SUCH-RULE"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a rule that does not exist came back with %v", err)
	}
	if _, err := st.UpdateSetting(ctx, profileOne, "no_such_setting", 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a setting that does not exist came back with %v", err)
	}
	if _, err := st.SetCatalogueActive(ctx, profileOne, domain.DimMode, "no_such_mode", false); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a catalogue value that does not exist came back with %v", err)
	}
}

// A date that does not parse is an error, not a zero date. A run dated
// 0001-01-01 because the text was unreadable is a wrong figure shown as a fact.
func TestStore_AStoredDateThatIsNotADateIsAnError(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, report := sampleReport(t, st)
	saved, err := st.CreateRun(ctx, profileOne, in, report)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}

	// The column's GLOB check is a shape check, so a shape-valid impossible date
	// gets past it. The domain's parser is what refuses it.
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE replay_run SET run_date = '2026-13-45' WHERE profile_id = ? AND id = ?`,
		profileOne, saved.ID); err != nil {
		t.Fatalf("plant the bad date: %v", err)
	}
	if _, err := st.GetRun(ctx, profileOne, saved.ID); err == nil {
		t.Fatal("a run dated 2026-13-45 was read back without complaint")
	}
}

// --- tenancy ---------------------------------------------------------------

func addSecondProfile(t *testing.T, st *SQLite) {
	t.Helper()
	if _, err := st.DB().ExecContext(context.Background(),
		`INSERT INTO profiles (id, name) VALUES (2, 'second')`); err != nil {
		t.Fatalf("add a second profile: %v", err)
	}
}

func TestStore_ProfileIsolationOnReads(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	addSecondProfile(t, st)

	in, report := sampleReport(t, st)
	saved, err := st.CreateRun(ctx, profileOne, in, report)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}

	// Profile 2 cannot see profile 1's run, and gets "not found" rather than
	// anything that would let it tell the two apart.
	if _, err := st.GetRun(ctx, 2, saved.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("profile 2 read profile 1's run: %v", err)
	}
	runs, err := st.ListRuns(ctx, 2, 0)
	if err != nil {
		t.Fatalf("list runs for profile 2: %v", err)
	}
	if len(runs) != 0 {
		t.Fatalf("profile 2 sees %d of profile 1's runs", len(runs))
	}
	rules, err := st.ListRules(ctx, 2, true)
	if err != nil {
		t.Fatalf("list rules for profile 2: %v", err)
	}
	if len(rules) != 0 {
		t.Fatalf("profile 2 sees %d of profile 1's rules", len(rules))
	}
	values, err := st.ListCatalogue(ctx, 2, true)
	if err != nil {
		t.Fatalf("list catalogue for profile 2: %v", err)
	}
	if len(values) != 0 {
		t.Fatalf("profile 2 sees %d of profile 1's catalogue", len(values))
	}
	// And a write against the other profile touches nothing.
	if _, err := st.SetRuleActive(ctx, 2, domain.AllRuleCodes[0], false); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("profile 2 wrote to profile 1's rule book: %v", err)
	}
}

// A single-column foreign key does not enforce tenancy. The child tables declare
// composite ones, and this is the must-fail case that proves it: a row of
// profile 2 pointing at profile 1's parent.
func TestStore_CrossTenantInsertMustFail(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	addSecondProfile(t, st)

	in, report := sampleReport(t, st)
	saved, err := st.CreateRun(ctx, profileOne, in, report)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}

	// Profile 2 tries to hang a finding off profile 1's run.
	_, err = st.DB().ExecContext(ctx, `
		INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, tier)
		VALUES (2, ?, 1, ?, 1, 4)`, saved.ID, domain.AllRuleCodes[0])
	if err == nil {
		t.Fatal("a finding of profile 2 was hung off profile 1's run")
	}

	// And the same insert for the owning profile is accepted, so the refusal
	// above is the tenancy key doing its work and not something else.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, tier)
		VALUES (?, ?, 9999, ?, 1, 4)`, profileOne, saved.ID, domain.AllRuleCodes[0]); err != nil {
		t.Fatalf("the same insert for the owning profile was rejected: %v", err)
	}
}

// A finding points at a rule by its code, which is a name, and a name is what a
// later version renames. The foreign key declares ON UPDATE CASCADE, so a rename
// carries the saved findings with it instead of aborting the migration on every
// install that has ever saved a report.
func TestStore_RenamingARuleCarriesItsFindings(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, report := sampleReport(t, st)
	saved, err := st.CreateRun(ctx, profileOne, in, report)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	code := report.Findings[0].RuleCode
	before := countRows(t, st,
		`SELECT count(*) FROM replay_finding WHERE profile_id = ? AND rule_code = ?`, profileOne, code)
	if before == 0 {
		t.Fatalf("no saved finding points at %s", code)
	}

	if _, err := st.DB().ExecContext(ctx,
		`UPDATE replay_rule SET code = ? WHERE profile_id = ? AND code = ?`,
		code+"-V2", profileOne, code); err != nil {
		t.Fatalf("rename a rule on a database that has saved a report: %v", err)
	}
	after := countRows(t, st,
		`SELECT count(*) FROM replay_finding WHERE profile_id = ? AND rule_code = ?`, profileOne, code+"-V2")
	if after != before {
		t.Fatalf("%d findings followed the rename, want %d", after, before)
	}

	// And the saved run still reads back, which is the thing the cascade is for.
	if _, err := st.GetRun(ctx, profileOne, saved.ID); err != nil {
		t.Fatalf("the saved run no longer reads back: %v", err)
	}
}

// A rule a saved report was produced under cannot be deleted out from under it.
// Retiring is the supported way to take a rule out of use.
func TestStore_ARuleWithSavedFindingsCannotBeDeleted(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	in, report := sampleReport(t, st)
	if _, err := st.CreateRun(ctx, profileOne, in, report); err != nil {
		t.Fatalf("create run: %v", err)
	}
	code := report.Findings[0].RuleCode

	if _, err := st.DB().ExecContext(ctx,
		`DELETE FROM replay_rule WHERE profile_id = ? AND code = ?`, profileOne, code); err == nil {
		t.Fatal("a rule a saved report was produced under was deleted")
	}
}

// Two processes starting against the same brand-new file both migrate it. The
// check that decides whether a migration is needed and the act of applying it
// have to be one transaction, or both decide to apply 0001 and the loser dies
// on the ledger's UNIQUE constraint with a raw driver error on its first run.
func TestMigrate_TwoConnectionsAgainstOneFreshFileApplyItOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "race.db")
	const n = 6

	stores := make([]*SQLite, n)
	for i := range stores {
		st, err := Open(context.Background(), path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		defer st.Close()
		stores[i] = st
	}

	var wg sync.WaitGroup
	applied := make([][]string, n)
	errs := make([]error, n)
	start := make(chan struct{})
	for i, st := range stores {
		wg.Add(1)
		go func(i int, st *SQLite) {
			defer wg.Done()
			<-start
			applied[i], errs[i] = Migrate(context.Background(), st.DB())
		}(i, st)
	}
	close(start)
	wg.Wait()

	ran := 0
	for i := range stores {
		if errs[i] != nil {
			t.Errorf("connection %d failed to migrate a fresh database: %v", i, errs[i])
		}
		ran += len(applied[i])
	}
	if t.Failed() {
		return
	}
	// Every migration ran exactly once across all of them.
	var rows int
	if err := stores[0].DB().QueryRowContext(context.Background(),
		`SELECT count(*) FROM schema_migrations`).Scan(&rows); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if ran != rows {
		t.Errorf("%d migration(s) reported as applied across %d connections, but "+
			"schema_migrations holds %d row(s)", ran, n, rows)
	}
}
