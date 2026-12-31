import 'dart:convert';

import 'package:flutter_hbb/consts.dart';
import 'package:flutter_hbb/desktop/widgets/ask_for_help.dart';
import 'package:flutter_hbb/models/platform_model.dart';
import 'package:flutter_hbb/models/server_model.dart' show kUsePermanentPassword;
import 'package:flutter_hbb/utils/http_service.dart' as http;

/// Sends help requests to the Sarvdesk API server.
class ServerHelpDesk implements HelpDesk {
  static const _tokensKey = 'sarvdesk-help-tokens';
  static const _nameKey = 'sarvdesk-help-name';
  static const _contactKey = 'sarvdesk-help-contact';
  static const _tooMany = 102;

  @override
  bool get sharesPassword =>
      bind.mainGetOptionSync(key: kOptionVerificationMethod) !=
      kUsePermanentPassword;

  /// Only the one-time password, which opens nothing until the customer accepts.
  Future<Map<String, String>> _password() async => sharesPassword
      ? {'password': await bind.mainGetTemporaryPassword()}
      : {};

  @override
  List<String> get savedTokens => bind
      .mainGetLocalOption(key: _tokensKey)
      .split(',')
      .where((t) => t.isNotEmpty)
      .toList();

  @override
  HelpContact get savedContact => HelpContact(
      bind.mainGetLocalOption(key: _nameKey),
      bind.mainGetLocalOption(key: _contactKey));

  @override
  Future<void> saveTokens(List<String> tokens) =>
      bind.mainSetLocalOption(key: _tokensKey, value: tokens.join(','));

  @override
  Future<void> saveContact(HelpContact contact) async {
    await bind.mainSetLocalOption(key: _nameKey, value: contact.name);
    await bind.mainSetLocalOption(key: _contactKey, value: contact.contact);
  }

  Future<dynamic> _post(String path, Map<String, dynamic> body) async {
    final server = await bind.mainGetApiServer();
    final response = await http.post(Uri.parse('$server/api/help$path'),
        headers: {'Content-Type': 'application/json'}, body: jsonEncode(body));
    if (response.statusCode != 200) throw const HelpException();
    final answer = jsonDecode(utf8.decode(response.bodyBytes));
    if (answer['code'] != 0) {
      throw HelpException(tooMany: answer['code'] == _tooMany);
    }
    return answer['data'];
  }

  @override
  Future<String> ask(HelpContact contact, String message) async {
    final data = await _post('', {
      'id': await bind.mainGetMyId(),
      'name': contact.name,
      'contact': contact.contact,
      'message': message,
      ...await _password(),
    });
    return data['token'];
  }

  HelpTicket _read(String token, dynamic data) {
    DateTime time(dynamic at) =>
        DateTime.fromMillisecondsSinceEpoch((at ?? 0) * 1000);
    return HelpTicket(token, data['number'] ?? 0, data['state'], [
      if ((data['message'] ?? '') != '')
        HelpMessage(data['message'], time(data['at']), mine: true),
      for (final r in data['replies'] ?? [])
        HelpMessage(r['text'], time(r['at']), mine: r['by'] == ''),
    ]);
  }

  @override
  Future<HelpTicket> ticket(String token) async =>
      _read(
      token, await _post('/state', {'token': token, ...await _password()}));

  @override
  Future<List<HelpTicket>> tickets(List<String> tokens) async => [
        for (final t in await _post('/list', {'tokens': tokens}))
          _read(t['token'], t)
      ];

  @override
  Future<HelpTicket> reply(String token, String text) async =>
      _read(token, await _post('/reply', {'token': token, 'text': text}));

  @override
  Future<void> cancel(String token) => _post('/cancel', {'token': token});
}
