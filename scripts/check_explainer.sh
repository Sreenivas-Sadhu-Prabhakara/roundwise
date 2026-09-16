#!/usr/bin/env bash
#
# check_explainer.sh — prove that the figures printed in the explainer are the
# figures this program produces.
#
# A page that shows a worked example is only worth reading while the example is
# still true. So every figure in explainer/index.html that is meant to be
# reproducible carries a data-repro attribute naming what produces it, and this
# script starts the real server against the demo seed, asks the API for each of
# those things, and compares.
#
# Nothing here re-implements the replay: every expected value is read back out of
# the running service, and the verdict figures are read by REPLAYING one of the
# stored sample files through the real endpoint. A change in the Go code shows up
# as a mismatch rather than being quietly mirrored.
#
# The data-repro key forms:
#
#   catalogue:active                    how many catalogue values are in use
#   catalogue:total                     how many the catalogue carries in all
#   catalogue:<dimension>               how many values of one dimension are in use
#   rules:active                        how many rules are in use
#   rules:total                         how many the rule book carries
#   rule:<code>:tier                    one rule's severity, as the number 1 to 4
#   rule:<code>:title                   one rule's wording
#   setting:<key>:value                 one setting's value
#   run:<reference>:rows                a saved run's row count
#   run:<reference>:findings            how many findings it carries
#   run:<reference>:f<N>:row            the Nth finding's row number
#   run:<reference>:f<N>:code           the Nth finding's rule code
#   run:<reference>:f<N>:detail         the Nth finding's detail text
#   replay:<reference>:tuples           the space, replayed: the cross product
#   replay:<reference>:behaviours       ... the distinct functions in it
#   replay:<reference>:observed         ... the distinct answers on that file
#   replay:<reference>:survivors        ... how many candidates survived
#   replay:<reference>:eliminated       ... how many were refuted
#   replay:<reference>:figures          ... how many figures it compared
#   replay:<reference>:dim:<d>:values   ... what is left of one dimension
#   replay:<reference>:dim:<d>:witness  ... the rows a witness is made of
#   replay:<reference>:dim:<d>:ask      ... the figure it asks the counterparty for
#   replay:<reference>:dim:<d>:answers  ... its answer key, in words
#   replay:<reference>:dim:<d>:verb     ... whether it would settle or narrow
#   replay:<reference>:bestfit:policy   ... the nearest candidate when nothing matched
#   replay:<reference>:bestfit:step     ... the step every figure is a multiple of
#   replay:<reference>:bestfit:residuals ... the shape of what it got wrong
#
# Usage:
#   scripts/check_explainer.sh [--db PATH]
#
# With no --db it makes a throwaway SQLite file in a temporary directory and
# removes it again, so this needs nothing installed and nothing running. The
# database is migrated, reference-seeded and demo-seeded by the server itself,
# so an empty file (or no file at all) is the expected input.

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"

DB_PATH=""
while [ $# -gt 0 ]; do
  case "$1" in
    --db)   DB_PATH="${2:?--db needs a path}"; shift 2 ;;
    --db=*) DB_PATH="${1#*=}"; shift ;;
    *) echo "check_explainer.sh: unknown argument $1" >&2; exit 2 ;;
  esac
done

PAGE="explainer/index.html"
[ -f "$PAGE" ] || { echo "check_explainer.sh: $PAGE does not exist" >&2; exit 1; }

WORK=$(mktemp -d "${TMPDIR:-/tmp}/check-explainer-XXXXXX")
[ -n "$DB_PATH" ] || DB_PATH="$WORK/explainer.db"
SERVER_PID=""
cleanup() {
  [ -n "$SERVER_PID" ] && kill "$SERVER_PID" >/dev/null 2>&1
  [ -n "$SERVER_PID" ] && wait "$SERVER_PID" >/dev/null 2>&1
  rm -rf "$WORK"
  return 0
}
trap cleanup EXIT

echo "==> building the server"
go build -o "$WORK/server" ./backend/cmd/server

PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')

echo "==> starting it against the demo seed on port $PORT, database $DB_PATH"
"$WORK/server" --addr "127.0.0.1:${PORT}" --db "$DB_PATH" --seed=demo >"$WORK/server.log" 2>&1 &
SERVER_PID=$!

UP=0
for _ in $(seq 1 60); do
  if ! kill -0 "$SERVER_PID" 2>/dev/null; then break; fi
  if curl -fsS "http://127.0.0.1:${PORT}/api/health" >/dev/null 2>&1; then UP=1; break; fi
  sleep 0.5
done
if [ "$UP" != 1 ]; then
  echo "check_explainer.sh: the server never came up" >&2
  sed 's/^/    /' "$WORK/server.log" >&2
  exit 1
fi

echo "==> comparing every data-repro figure on $PAGE"
python3 - "$PAGE" "http://127.0.0.1:${PORT}" <<'PY'
import json, re, sys, urllib.request
from html.parser import HTMLParser

page_path, base = sys.argv[1], sys.argv[2]


def get(path):
    with urllib.request.urlopen(base + path, timeout=15) as resp:
        return json.load(resp)


class ReproReader(HTMLParser):
    """Collects (key, text) for every element carrying data-repro."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.stack = []
        self.found = []

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag in ("br", "img", "hr", "meta", "link", "input"):
            return
        self.stack.append({"tag": tag, "key": a.get("data-repro"), "text": []})

    def handle_endtag(self, tag):
        for i in range(len(self.stack) - 1, -1, -1):
            if self.stack[i]["tag"] == tag:
                done = self.stack.pop(i)
                text = "".join(done["text"])
                for parent in self.stack:
                    parent["text"].append(text)
                if done["key"]:
                    self.found.append((done["key"].strip(), " ".join(text.split())))
                break

    def handle_data(self, data):
        if self.stack:
            self.stack[-1]["text"].append(data)


def normalise(value):
    """Compare on the visible characters, ignoring the spacing around them."""
    return " ".join(str(value).split())


def post(path, body):
    request = urllib.request.Request(
        base + path,
        data=json.dumps(body).encode("utf-8"),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=60) as resp:
        return json.load(resp)


catalogue = get("/api/catalogue?includeRetired=true")["values"]
rules = {r["code"]: r for r in get("/api/rules?includeRetired=true")["rules"]}
settings = {s["key"]: s for s in get("/api/settings")["settings"]}

runs = {}
for summary in get("/api/runs?limit=500")["runs"]:
    runs[summary["reference"]] = get("/api/runs/%d" % summary["id"])

# Every verdict figure on the page is read by replaying the stored sample file
# through the real endpoint, so the page is checked against what the app does
# with those bytes rather than against a number somebody wrote down.
replays = {}
for reference, run in runs.items():
    replays[reference] = post(
        "/api/replays",
        {"filename": run["filename"], "source": run["sourceText"]},
    )["report"]


def join(values):
    return ", ".join(values)


def resolve_replay(parts):
    """The live figure for a replay:... key."""
    report = replays.get(parts[1])
    if report is None:
        return None, "no saved run with the reference %r" % parts[1]
    verdict = report["verdict"]
    if len(parts) == 3:
        simple = {
            "tuples": lambda: verdict["tuples"],
            "behaviours": lambda: verdict["behaviours"],
            "observed": lambda: verdict["observedBehaviours"],
            "survivors": lambda: verdict["survivorCount"],
            "eliminated": lambda: verdict["eliminated"],
            "figures": lambda: report["observationCount"],
            "rows": lambda: report["rowCount"],
            "documents": lambda: report["documentCount"],
            "findings": lambda: report["findingCount"],
            "combinations": lambda: verdict["marginalCombinations"],
        }.get(parts[2])
        if simple is None:
            return None, "unknown replay field %r" % parts[2]
        return str(simple()), None
    if len(parts) == 5 and parts[2] == "dim":
        for d in verdict["dimensions"]:
            if d["dimension"] != parts[3]:
                continue
            if parts[4] == "values":
                return join(d["values"]) if d["values"] else "—", None
            if parts[4] == "count":
                return str(len(d["values"])), None
            if parts[4] == "witness":
                witness = d.get("witness")
                if not witness:
                    return None, "no witness for %r" % parts[3]
                # The line rows only: the header is the same every time and the
                # total row states nothing. They are joined with newlines, which
                # normalise() folds to spaces, so the page can print them one to
                # a line the way the file is written.
                rows = witness["rows"]
                return "\n".join(rows[1:-1] if len(rows) > 2 else rows), None
            if parts[4] == "ask":
                witness = d.get("witness")
                if not witness:
                    return None, "no witness for %r" % parts[3]
                return witness["ask"], None
            if parts[4] == "answers":
                witness = d.get("witness")
                if not witness:
                    return None, "no witness for %r" % parts[3]
                return witness["answerText"], None
            if parts[4] == "verb":
                witness = d.get("witness")
                if not witness:
                    return None, "no witness for %r" % parts[3]
                return witness["verb"], None
            if parts[4] == "inert":
                return join(d["inertFor"]) if d["inertFor"] else "—", None
            return None, "unknown dimension field %r" % parts[4]
        return None, "no dimension %r in the verdict" % parts[3]
    if len(parts) == 4 and parts[2] == "bestfit":
        fit = verdict.get("bestFit")
        if not fit:
            return None, "%s produced no best fit" % parts[1]
        field = {
            "policy": lambda: fit["policy"]["oneLine"],
            "step": lambda: fit["stepGcd"],
            "matched": lambda: fit["matched"],
            "error": lambda: fit["totalError"],
            "residuals": lambda: "{%s}" % join(fit["residuals"]),
        }.get(parts[3])
        if field is None:
            return None, "unknown best-fit field %r" % parts[3]
        return str(field()), None
    return None, "the key names nothing this script knows how to look up"


def resolve(key):
    """The live figure for one data-repro key, or a reason it has none."""
    parts = key.split(":")

    if parts == ["catalogue", "active"]:
        return str(len([v for v in catalogue if v["active"]])), None
    if parts == ["catalogue", "total"]:
        return str(len(catalogue)), None
    if parts[0] == "catalogue" and len(parts) == 2:
        values = [v for v in catalogue if v["dimension"] == parts[1] and v["active"]]
        if not values:
            return None, "no catalogue values of the dimension %r" % parts[1]
        return str(len(values)), None

    if parts == ["rules", "active"]:
        return str(len([r for r in rules.values() if r["active"]])), None
    if parts == ["rules", "total"]:
        return str(len(rules)), None

    if parts[0] == "rule" and len(parts) == 3:
        row = rules.get(parts[1])
        if row is None:
            return None, "no rule with the code %r" % parts[1]
        field = {
            "tier": "tier",
            "title": "title",
            "explanation": "explanation",
            "leavesOpen": "leavesOpen",
        }.get(parts[2])
        if field is None:
            return None, "unknown rule field %r" % parts[2]
        return str(row[field]), None

    if parts[0] == "setting" and len(parts) == 3 and parts[2] == "value":
        row = settings.get(parts[1])
        if row is None:
            return None, "no setting with the key %r" % parts[1]
        return str(row["valueInt"]), None

    if parts[0] == "replay" and len(parts) >= 3:
        return resolve_replay(parts)

    if parts[0] == "run" and len(parts) >= 3:
        run = runs.get(parts[1])
        if run is None:
            return None, "no saved run with the reference %r" % parts[1]
        if len(parts) == 3:
            field = {
                "rows": "rowCount",
                "findings": "findingCount",
                "filename": "filename",
                "title": "title",
                "date": "runDate",
            }.get(parts[2])
            if field is None:
                return None, "unknown run field %r" % parts[2]
            return str(run[field]), None
        if len(parts) == 4 and re.fullmatch(r"f\d+", parts[2]):
            n = int(parts[2][1:])
            findings = run["findings"]
            if n < 1 or n > len(findings):
                return None, "run %s has no finding %d" % (parts[1], n)
            field = {
                "row": "rowDisplay",
                "code": "ruleCode",
                "detail": "detail",
                "tier": "tier",
                "excerpt": "excerpt",
                "where": "where",
                "leavesOpen": "leavesOpen",
            }.get(parts[3])
            if field is None:
                return None, "unknown finding field %r" % parts[3]
            return str(findings[n - 1][field]), None

    return None, "the key names nothing this script knows how to look up"


with open(page_path, encoding="utf-8") as fh:
    reader = ReproReader()
    reader.feed(fh.read())

if not reader.found:
    print("no data-repro figure on the page: nothing has been reproduced")
    sys.exit(1)

bad = 0
for key, shown in reader.found:
    actual, why = resolve(key)
    if why is not None:
        print("FAIL  %-38s  %s" % (key, why))
        bad += 1
    elif normalise(shown) != normalise(actual):
        print("FAIL  %-38s  page says %r, the app produces %r" % (key, shown, actual))
        bad += 1
    else:
        print("ok    %-38s  %s" % (key, shown))

print("--- %d figure(s) checked, %d mismatched" % (len(reader.found), bad))
sys.exit(1 if bad else 0)
PY
