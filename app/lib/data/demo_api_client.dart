import '../domain/models.dart';
import '../domain/replay.dart' as engine;
import 'api_client.dart';
import 'demo_seed.dart';
import 'reference_seed.dart';

/// The in-browser implementation.
///
/// It carries the same catalogue, the same rule book and the same six settings
/// as db/seed/reference.sql, and the same three made-up files as
/// db/seed/demo.sql. What it does NOT carry is a list of findings: it replays
/// those files through the Dart port of the same arithmetic the Go service runs,
/// exactly as the product does, so the demonstration cannot quietly become a
/// fiction about what the app answers.
///
/// Nothing here reaches a network and nothing here is stored anywhere. Edits
/// live in this object for as long as the page is open and are gone when it is
/// closed, and the page says so.
class DemoApiClient implements ApiClient {
  DemoApiClient() {
    for (final v in referenceCatalogue) {
      _catalogue['${v.dimension}/${v.code}'] = v;
    }
    for (final r in referenceRules) {
      _rules[r.code] = r;
    }
    for (final s in referenceSettings) {
      _settings[s.key] = s;
    }
    for (final d in demoRuns) {
      _nextId++;
      _runs[_nextId] = _RunSeed(_nextId, d);
    }
  }

  final Map<String, CatalogueValue> _catalogue = <String, CatalogueValue>{};
  final Map<String, Rule> _rules = <String, Rule>{};
  final Map<String, Setting> _settings = <String, Setting>{};
  final Map<int, _RunSeed> _runs = <int, _RunSeed>{};
  int _nextId = 0;

  List<Rule> get _ruleList => _rules.values.toList()
    ..sort((a, b) => a.code.compareTo(b.code));

  Catalogue get _catalogueObject => Catalogue(_catalogue.values.toList());

  ReplaySettings get _replaySettings =>
      ReplaySettings.from(_settings.values.toList());

  @override
  Future<List<CatalogueValue>> listCatalogue({bool includeRetired = false}) async {
    final out = _catalogue.values
        .where((v) => v.active || includeRetired)
        .toList()
      ..sort((a, b) {
        final byDim = a.dimension.compareTo(b.dimension);
        if (byDim != 0) return byDim;
        return a.ordinal.compareTo(b.ordinal);
      });
    return out;
  }

  @override
  Future<CatalogueValue> setCatalogueActive(
    String dimension,
    String code, {
    required bool active,
  }) async {
    final key = '$dimension/$code';
    final v = _catalogue[key];
    if (v == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    // A write marks the row as somebody's own, permanently. Nothing here ever
    // sets it back.
    final next = v.copyWith(active: active, source: 'user');
    _catalogue[key] = next;
    return next;
  }

  @override
  Future<List<Rule>> listRules({bool includeRetired = false}) async =>
      _ruleList.where((r) => r.active || includeRetired).toList();

  @override
  Future<Rule> updateRule(String code, RuleUpdate update) async {
    final r = _rules[code];
    if (r == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final errors = <String, String>{};
    if (update.title.trim().isEmpty || update.title.length > 200) {
      errors['title'] = 'the title must be between 1 and 200 characters';
    }
    if (!update.tier.known) {
      errors['tier'] = 'severity must be 1 (nothing matches), 2 (an unreadable '
          'row), 3 (not settled) or 4 (settled)';
    }
    if (update.explanation.trim().isEmpty || update.explanation.length > 900) {
      errors['explanation'] = 'the explanation must be between 1 and 900 characters';
    }
    if (update.leavesOpen.trim().isEmpty || update.leavesOpen.length > 600) {
      errors['leavesOpen'] =
          'what the finding leaves open must be between 1 and 600 characters';
    }
    if (errors.isNotEmpty) throw ApiException(400, errors);

    final next = r.copyWith(
      title: update.title,
      tier: update.tier,
      explanation: update.explanation,
      leavesOpen: update.leavesOpen,
      source: Source.user,
    );
    _rules[code] = next;
    return next;
  }

  @override
  Future<Rule> setRuleActive(String code, {required bool active}) async {
    final r = _rules[code];
    if (r == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final next = r.copyWith(active: active, source: Source.user);
    _rules[code] = next;
    return next;
  }

  @override
  Future<List<Setting>> listSettings() async =>
      _settings.values.toList()..sort((a, b) => a.key.compareTo(b.key));

  @override
  Future<Setting> updateSetting(String key, int valueInt) async {
    final s = _settings[key];
    if (s == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final problem = validateSettingValue(key, valueInt);
    if (problem != null) {
      throw ApiException(400, <String, String>{'valueInt': problem});
    }
    final next = s.copyWith(valueInt: valueInt, source: Source.user);
    _settings[key] = next;
    return next;
  }

  @override
  Future<Report> replay({
    required String filename,
    required String source,
  }) async {
    if (source.isEmpty) {
      throw ApiException(400, <String, String>{
        'source': 'there is no file content to replay',
      });
    }
    final name = filename.trim().isEmpty ? '(pasted text)' : filename.trim();
    return engine.evaluate(
        source, name, _ruleList, _catalogueObject, _replaySettings);
  }

  @override
  Future<List<Run>> listRuns({int limit = 0}) async {
    final out = _runs.values.toList()..sort((a, b) => b.id.compareTo(a.id));
    final kept = limit > 0 && out.length > limit ? out.sublist(0, limit) : out;
    return kept.map((r) => _summary(r)).toList();
  }

  @override
  Future<Run> getRun(int id) async {
    final r = _runs[id];
    if (r == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final report = engine.evaluate(
        r.source, r.filename, _ruleList, _catalogueObject, _replaySettings);
    return Run(
      id: r.id,
      reference: r.reference,
      title: r.title,
      filename: r.filename,
      runDate: r.runDate,
      rowCount: report.rowCount,
      findingCount: report.findingCount,
      sourceText: r.source,
      findings: report.findings,
    );
  }

  @override
  Future<Run> createRun(RunDraft draft) async {
    final errors = <String, String>{};
    final reference = draft.reference.trim();
    if (reference.isEmpty) {
      errors['reference'] = 'a reference is needed so the run can be found again';
    } else if (reference.length > 40) {
      errors['reference'] = 'the reference must be 40 characters or fewer';
    } else if (reference.toUpperCase().startsWith(sampleReferencePrefix)) {
      // A real run must never be able to wear the sample badge.
      errors['reference'] = 'a reference starting with $sampleReferencePrefix is '
          'reserved for the sample runs, which are made up';
    }
    if (draft.title.trim().isEmpty || draft.title.trim().length > 120) {
      errors['title'] = 'the title must be between 1 and 120 characters';
    }
    if (draft.filename.trim().isEmpty || draft.filename.trim().length > 200) {
      errors['filename'] = 'the file name must be between 1 and 200 characters';
    }
    if (!RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(draft.runDate)) {
      errors['runDate'] = 'the date the file was replayed is needed, as '
          'YYYY-MM-DD';
    }
    if (draft.source.isEmpty) {
      errors['source'] = 'there is no file content to replay';
    }
    for (final r in _runs.values) {
      if (r.reference == reference) {
        errors['reference'] = 'a saved run with this reference already exists';
      }
    }
    if (errors.isNotEmpty) throw ApiException(400, errors);

    final report = engine.evaluate(draft.source, draft.filename.trim(),
        _ruleList, _catalogueObject, _replaySettings);
    if (report.tooLarge) {
      throw ApiException(400, <String, String>{
        'source': 'this file is larger than the limit in the settings, so it '
            'was not read and there is no report to save',
      });
    }
    if (report.truncated) {
      throw ApiException(400, <String, String>{
        'source': 'this file produced more findings than the limit in the '
            'settings, so the list is not the whole one and saving it would be '
            'saving a part as if it were all',
      });
    }

    _nextId++;
    _runs[_nextId] = _RunSeed(
      _nextId,
      DemoRun(
        reference: reference,
        title: draft.title.trim(),
        filename: draft.filename.trim(),
        runDate: draft.runDate,
        source: draft.source,
      ),
    );
    return getRun(_nextId);
  }

  Run _summary(_RunSeed r) {
    final report = engine.evaluate(
        r.source, r.filename, _ruleList, _catalogueObject, _replaySettings);
    return Run(
      id: r.id,
      reference: r.reference,
      title: r.title,
      filename: r.filename,
      runDate: r.runDate,
      rowCount: report.rowCount,
      findingCount: report.findingCount,
      sourceText: r.source,
      findings: const <Finding>[],
    );
  }
}

/// One stored run in the demonstration: the file, and what it is called.
class _RunSeed {
  _RunSeed(this.id, DemoRun run)
      : reference = run.reference,
        title = run.title,
        filename = run.filename,
        runDate = run.runDate,
        source = run.source;

  final int id;
  final String reference;
  final String title;
  final String filename;
  final String runDate;
  final String source;
}
