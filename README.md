# roundwise

Give it your source rows and somebody else's totals. It replays them under every
candidate rounding and allocation policy in exact integers, tells you which ones
survive, which row refuted each one that did not, and — this is the part that
matters — which parts of the answer your figures can never settle, with the
argument for why.

Where a dimension is left open it prints one document that would settle it, in
the same format it reads, so you can send it to the counterparty and paste the
answer back.

It is one Go binary with two ways to run it. Name some files and it prints what
it found; start it with none and it serves a JSON API on localhost. Both read
the same catalogue and the same rule book, out of one SQLite file it makes for
you.

Nothing it does reaches a network.

## Run it

Replay some files:

```
go run ./backend/cmd/server settlement-jan.csv
```

One line per finding, in the shape editors and scripts already understand, with
the rule and the sentence saying what the finding does not settle:

```
settlement-jan.csv:2: settled  RW-RP-REFUTED  SETTLE-1 line 1 their_net — no candidate with rounding quantum = 0.1 survives. This figure refuted 104 of the 104 of them: it states 52.47, and half_up / 0.1 / per_line / — / — computes 52.50
        | SETTLE-1,1,3,19.99,0.125,0.0825,52.47,4.33,56.80
        rule:        A catalogue value was ruled out, and this is the figure that ruled it out.
        leaves open: This is the row that refuted the largest number of the candidates carrying the value, not necessarily the row that refuted each one of them.
```

and then the verdict:

```
the space:   8 rounding modes, 5 rounding quanta, 5 quantisation stages, 2 operand orders, 4 residual allocations
             1600 tuples, 520 of them distinct arithmetic, 132 distinct answers on this file
figures:     18 figures over 2 documents
survivors:   8 of 520 (512 refuted)
  rounding mode        half_up, half_down, half_even, half_odd 4 still standing
  rounding quantum     0.01                               settled
  quantisation stage   after_discount, per_tax_component  2 still standing
  operand order        discount_then_tax                  settled
  residual allocation  —                                  cannot matter under after_discount and per_tax_component
  these lists do combine: the 8 policies they imply are the 8 that survived
  one document would settle the rounding mode:
    doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross
    WITNESS,1,1,0.005,0,0,,,
    WITNESS,2,1,0.015,0,0,,,
    WITNESS,3,1,0.005,0,0,,,
    WITNESS,total,,,,,,,
    the total row's their_net: 0.01 means half_down; 0.02 means half_even; 0.03 means half_odd; 0.04 means half_up
    any other figure refutes every candidate still standing
```

The five dimension lines are marginals: each is what is left of that dimension on
its own. They are not a menu to combine, and the line under them says which of
the two cases this run is — the policies they imply and the ones that survived
are the same set here, and where they are not it prints how many of the implied
combinations your own figures refuted.

The answer key under a witness is the replay of **every** candidate still
standing, not of two of them, and the program says a document would *settle* a
dimension only when every answer to it leaves exactly one value. Where the best
question it can find still leaves several — two rounding modes that agree on
every figure above zero, say — it says the document would *narrow* the dimension
and prints what each answer would leave.

It exits `0` when every figure is reproduced and nothing is left open, `1` when
something is still open or could not be read, and `2` when it could not do the
job at all. Most of what it prints is good news — a dimension pinned down, a
candidate a row refuted — so the status is about what is still open rather than
about how much the report said.

Serve the JSON API instead:

```
go run ./backend/cmd/server
```

The browser interface is built separately, by `scripts/build-web.sh`, which
writes the published page into `docs/`. The binary serves whatever has been
copied into `backend/cmd/server/webdist/`, and what is checked in there is a
placeholder page that says so, so a fresh clone serves the API and nothing else.

There is nothing to install and nothing to start first. The database is a single
file, created on the first run under your own config directory
(`~/Library/Application Support/roundwise/roundwise.db` on macOS,
`~/.config/roundwise/` on Linux); `--db /some/other/path.db` puts it wherever you
like.

To fill it with sample runs for a first look:

```
go run ./backend/cmd/server --seed=demo
```

Every run it puts there is labelled `DEMO-`, the documents inside them are called
`SAMPLE-`, and the interface keeps a SAMPLE banner up while any of them are
present. `DEMO-` is reserved: a run you save yourself is refused if it starts
with it, so nothing of yours is ever shown to you as made up.

## The file it reads

A comma-separated table with this header, in any order and with nothing else in
it:

```
doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross
```

One row per line of a document, plus a row whose `line` column says `total` for
the figures the document states about itself. The `their_` columns are the
counterparty's own numbers; leave one blank where they did not state it, because
a blank and a zero are different claims. A row it cannot read is reported where
it is and takes no part in the answer.

## The policy space

`db/seed/reference.sql` is the product. It carries the five dimensions of the
space — 8 rounding modes, 5 steps, 5 quantisation stages, 2 operand orders and 4
residual allocations — with a definition of each written out in full.

Nothing in that file is quoted from an outside document, and nothing in it is
presented as if it were. There is no standard that says how a counterparty rounds
a settlement line; that is the whole reason this program exists. The eight modes
carry their conventional names and the definition beside each one is this
program's own.

Two of the dimensions are provably inert under some of the stages, and the
program proves it before it enumerates anything:

| Stage | Cannot matter under it |
|---|---|
| `per_line` | operand order, residual allocation |
| `after_discount` | residual allocation |
| `per_tax_component` | residual allocation |
| `at_total` | operand order |
| `none_until_end` | operand order |

The discount and the tax are both multiplications by a scalar and multiplication
commutes, so the operand order can only show where a rounding sits between the
two. A residual only exists where a rounded total and the sum of the rounded
parts can differ, which the three per-line stages make impossible. So the cross
product of 1600 tuples is 520 distinct functions, and the other 1080 are never
reported as separate answers.

The catalogue is also yours. Retire a rounding mode in the interface and every
later run stops considering it — and says the space was narrowed, because an
answer found in a smaller space is an answer conditional on the narrowing.

## The rule book

`db/seed/reference.sql` also carries one row per thing a report is allowed to
say. Each one has a severity on a four-way scale, an explanation, and a sentence
saying what a finding of that kind does **not** settle — which travels with the
finding into the report and into the terminal.

| Tier | Meaning |
|------|---------|
| 1 | nothing in the catalogue reproduces the figures at all |
| 2 | a row of the file could not be read, so it took no part |
| 3 | the figures do not settle this |
| 4 | settled, and the report says why |

The scale runs from most serious to least, so the worst thing in a report is the
lowest number in it. A code with no active rule produces no finding at all, so
switching a rule off stops the findings it explained on the very next run.

## The two seed layers

`db/seed/reference.sql` is applied on every start. Each row it writes is marked
`source = 'seed'`, and the moment you change one through the app that row is
marked `source = 'user'` and the seed never touches it again.

`db/seed/demo.sql` is three sample files and the reports this program produced
for them, applied only under `--seed=demo`. The findings in it are not typed out
by hand: they are the replay's own output, and the test suite re-derives them
from the stored bytes on every run.

## Layout

```
backend/domain/     the reader and the replay: no SQL driver, no net/http, no database/sql
backend/store/      SQLite, migrations and seeding
backend/api/        HTTP handlers, request shapes, validation
backend/cmd/server/ flags, wiring, and the command-line mode
db/migrations/      numbered SQL, forward only, applied in one transaction each
db/seed/            reference.sql and demo.sql
app/                the browser interface, and a Dart port of the replay
explainer/          the page that shows how the replay is done, in full
docs/               the built demonstration and its landing page
scripts/            verify.sh, test.sh, build-web.sh, check_explainer.sh
```

The replay exists twice — once in Go and once in Dart, because the browser
demonstration has no binary behind it. `app/test/fixtures/parity.json` is what
stops the two drifting: it is produced from the Go replay and asserted, finding
for finding, by a test on each side.

`scripts/verify.sh` is the gate: Go, Flutter, the built page in a real browser,
the migrations and both seeds against a throwaway SQLite file, and both
reader-facing pages. It prints `ALL VERIFY GREEN` only when every check passes.

## Honest limits

<!-- limits:start -->
- It replays your rows under a finite catalogue of policies, and a counterparty doing something outside that catalogue — a minimum charge, a tier, a proration, a per-jurisdiction tax rounding, a currency conversion, a coarser step — cannot be matched by it
- On a real settlement file that is the ordinary outcome rather than the exception, so the nearest candidate and the shape of its error are what you will usually get
- What survives is almost never one policy: it is a set, and picking a member of that set breaks the first time a figure lands on a boundary where the members differ
- What the report prints per dimension is a marginal and not a menu: the values left in one dimension do not combine freely with the values left in another, and the line that says how many of the implied combinations your figures refuted is the one to read before picking any of them
- Two rounding modes that differ only on an exact tie will not separate on figures that never land on one, and a file of any size can leave several of them standing together
- The rounding mode and the step are the easy half and a spreadsheet full of ROUND columns will pin them down too; what it cannot do is the stage and the residual allocation, because each answer to those is a different model
- It says nothing about what any accounting system will do with a file, because it replays arithmetic and cannot see their software
- It reads the rows you give it and nothing else: no spreadsheet, no PDF, no bank statement, and a row it cannot read takes no part in the answer
- It repairs nothing and re-issues nothing, so the reconciling is yours
- Your files and your saved runs live in one file on your own machine, nothing here copies it anywhere and there is no backup, so copying that file is your job
<!-- limits:end -->

To save a copy of your data, copy that file while nothing is running. There is no
import and no restore button, so this is a copy you make and keep, not a backup
the app manages.

## Licence

MIT. See `LICENSE`.
