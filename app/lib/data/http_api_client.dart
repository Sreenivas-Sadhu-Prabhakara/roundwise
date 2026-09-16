import 'dart:convert';

import 'package:http/http.dart' as http;

import '../domain/models.dart';
import 'api_client.dart';

/// Talks to the Go service.
///
/// The service serves this interface itself, so the default base URL is empty
/// and every request is relative: the page is already on the right origin, and
/// hard-coding a port would break the moment the server is started on another
/// one.
class HttpApiClient implements ApiClient {
  HttpApiClient({
    String baseUrl = '',
    http.Client? client,
    this.profileId = 1,
  })  : _baseUrl = _stripTrailingSlash(baseUrl),
        _client = client ?? http.Client();

  final String _baseUrl;
  final http.Client _client;

  /// The profile every request is scoped to. A one-machine install runs one, but
  /// it is always sent, because every query on the other side filters on it.
  final int profileId;

  static String _stripTrailingSlash(String s) =>
      s.endsWith('/') ? s.substring(0, s.length - 1) : s;

  Map<String, String> get _headers => <String, String>{
        'Content-Type': 'application/json; charset=utf-8',
        'Accept': 'application/json',
        'X-Profile-Id': '$profileId',
      };

  Uri _uri(String path, [Map<String, String>? query]) => Uri.parse(
        '$_baseUrl$path',
      ).replace(queryParameters: query == null || query.isEmpty ? null : query);

  @override
  Future<List<CatalogueValue>> listCatalogue({bool includeRetired = false}) async {
    final body = await _send(
      () => _client.get(
        _uri('/api/catalogue',
            includeRetired ? {'includeRetired': 'true'} : null),
        headers: _headers,
      ),
    );
    final values = body['values'] as List<dynamic>? ?? <dynamic>[];
    return values
        .map((v) => CatalogueValue.fromJson(v as Map<String, dynamic>))
        .toList(growable: false);
  }

  @override
  Future<CatalogueValue> setCatalogueActive(
    String dimension,
    String code, {
    required bool active,
  }) async {
    final body = await _send(
      () => _client.put(
        _uri('/api/catalogue/${Uri.encodeComponent(dimension)}'
            '/${Uri.encodeComponent(code)}/active'),
        headers: _headers,
        body: jsonEncode(<String, dynamic>{'active': active}),
      ),
    );
    return CatalogueValue.fromJson(
        (body['value'] as Map<String, dynamic>?) ?? <String, dynamic>{});
  }

  @override
  Future<List<Rule>> listRules({bool includeRetired = false}) async {
    final body = await _send(
      () => _client.get(
        _uri('/api/rules', includeRetired ? {'includeRetired': 'true'} : null),
        headers: _headers,
      ),
    );
    final rules = body['rules'] as List<dynamic>? ?? <dynamic>[];
    return rules
        .map((r) => Rule.fromJson(r as Map<String, dynamic>))
        .toList(growable: false);
  }

  @override
  Future<Rule> updateRule(String code, RuleUpdate update) async {
    final body = await _send(
      () => _client.put(
        _uri('/api/rules/${Uri.encodeComponent(code)}'),
        headers: _headers,
        body: jsonEncode(update.toJson()),
      ),
    );
    return Rule.fromJson(
        (body['rule'] as Map<String, dynamic>?) ?? <String, dynamic>{});
  }

  @override
  Future<Rule> setRuleActive(String code, {required bool active}) async {
    final body = await _send(
      () => _client.put(
        _uri('/api/rules/${Uri.encodeComponent(code)}/active'),
        headers: _headers,
        body: jsonEncode(<String, dynamic>{'active': active}),
      ),
    );
    return Rule.fromJson(
        (body['rule'] as Map<String, dynamic>?) ?? <String, dynamic>{});
  }

  @override
  Future<List<Setting>> listSettings() async {
    final body = await _send(
      () => _client.get(_uri('/api/settings'), headers: _headers),
    );
    final settings = body['settings'] as List<dynamic>? ?? <dynamic>[];
    return settings
        .map((s) => Setting.fromJson(s as Map<String, dynamic>))
        .toList(growable: false);
  }

  @override
  Future<Setting> updateSetting(String key, int valueInt) async {
    final body = await _send(
      () => _client.put(
        _uri('/api/settings/${Uri.encodeComponent(key)}'),
        headers: _headers,
        body: jsonEncode(<String, dynamic>{'valueInt': valueInt}),
      ),
    );
    return Setting.fromJson(
        (body['setting'] as Map<String, dynamic>?) ?? <String, dynamic>{});
  }

  @override
  Future<Report> replay({
    required String filename,
    required String source,
  }) async {
    final body = await _send(
      () => _client.post(
        _uri('/api/replays'),
        headers: _headers,
        body: jsonEncode(<String, dynamic>{
          'filename': filename,
          'source': source,
        }),
      ),
    );
    return Report.fromJson(
        (body['report'] as Map<String, dynamic>?) ?? <String, dynamic>{});
  }

  @override
  Future<List<Run>> listRuns({int limit = 0}) async {
    final body = await _send(
      () => _client.get(
        _uri('/api/runs', limit > 0 ? {'limit': '$limit'} : null),
        headers: _headers,
      ),
    );
    final runs = body['runs'] as List<dynamic>? ?? <dynamic>[];
    return runs
        .map((r) => Run.fromJson(r as Map<String, dynamic>))
        .toList(growable: false);
  }

  @override
  Future<Run> getRun(int id) async {
    final body = await _send(
      () => _client.get(_uri('/api/runs/$id'), headers: _headers),
    );
    return Run.fromJson(body);
  }

  @override
  Future<Run> createRun(RunDraft draft) async {
    final body = await _send(
      () => _client.post(
        _uri('/api/runs'),
        headers: _headers,
        body: jsonEncode(draft.toJson()),
      ),
    );
    return Run.fromJson(body);
  }

  /// Runs one request and returns its decoded object, or throws an
  /// [ApiException] carrying the service's field errors.
  ///
  /// A transport failure is reported as unreachable rather than as a status,
  /// because the two mean different things to the person looking at the screen:
  /// one says their figures were refused, the other says the service is not
  /// running.
  Future<Map<String, dynamic>> _send(
    Future<http.Response> Function() request,
  ) async {
    late final http.Response response;
    try {
      response = await request();
    } on http.ClientException catch (e) {
      throw ApiException.unreachable(
        'The replay service did not answer: ${e.message}',
      );
    } on FormatException catch (e) {
      throw ApiException.unreachable(
        'The replay service address is not usable: ${e.message}',
      );
    }

    final decoded = _decode(response);
    if (response.statusCode >= 200 && response.statusCode < 300) {
      return decoded;
    }
    throw ApiException(response.statusCode, _fieldErrors(decoded));
  }

  Map<String, dynamic> _decode(http.Response response) {
    if (response.body.isEmpty) {
      return <String, dynamic>{};
    }
    try {
      final decoded = jsonDecode(response.body);
      return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
    } on FormatException {
      return <String, dynamic>{};
    }
  }

  /// Reads the `{"errors":{...}}` envelope every non-2xx response carries. A
  /// response without one still produces a message, so a failure is never shown
  /// as a blank.
  Map<String, String> _fieldErrors(Map<String, dynamic> body) {
    final errors = body['errors'];
    if (errors is Map<String, dynamic> && errors.isNotEmpty) {
      return errors.map((k, v) => MapEntry(k, '$v'));
    }
    return <String, String>{'request': 'The request could not be completed.'};
  }
}
