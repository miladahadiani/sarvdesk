import 'dart:convert';

import 'package:flutter_hbb/desktop/widgets/ask_for_help.dart';
import 'package:flutter_hbb/models/platform_model.dart';
import 'package:flutter_hbb/utils/http_service.dart' as http;

/// Sends help requests to the Sarvdesk API server.
class ServerHelpDesk implements HelpDesk {
  static const _tokenKey = 'sarvdesk-help-token';
  static const _nameKey = 'sarvdesk-help-name';
  static const _contactKey = 'sarvdesk-help-contact';
  static const _tooMany = 102;

  @override
  String get savedToken => bind.mainGetLocalOption(key: _tokenKey);

  @override
  HelpContact get savedContact => HelpContact(
      bind.mainGetLocalOption(key: _nameKey),
      bind.mainGetLocalOption(key: _contactKey));

  @override
  Future<void> saveToken(String token) =>
      bind.mainSetLocalOption(key: _tokenKey, value: token);

  @override
  Future<void> saveContact(HelpContact contact) async {
    await bind.mainSetLocalOption(key: _nameKey, value: contact.name);
    await bind.mainSetLocalOption(key: _contactKey, value: contact.contact);
  }

  Future<dynamic> _post(String path, Map<String, String> body) async {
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
    });
    return data['token'];
  }

  @override
  Future<String> state(String token) async =>
      (await _post('/state', {'token': token}))['state'];

  @override
  Future<void> cancel(String token) => _post('/cancel', {'token': token});
}
