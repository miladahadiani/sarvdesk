import 'dart:async';

import 'package:flutter/material.dart';

class HelpException implements Exception {
  final bool tooMany;
  const HelpException({this.tooMany = false});
}

class HelpContact {
  final String name;
  final String contact;
  const HelpContact(this.name, this.contact);
}

/// The server and the saved values, kept apart so that the widget can be tested alone.
abstract class HelpDesk {
  String get savedToken;
  HelpContact get savedContact;
  Future<void> saveToken(String token);
  Future<void> saveContact(HelpContact contact);

  /// Returns the token of the new request.
  Future<String> ask(HelpContact contact, String message);

  /// Returns waiting, taken or done.
  Future<String> state(String token);
  Future<void> cancel(String token);
}

const _en = {
  'ask': 'Ask for help',
  'name': 'Your name (optional)',
  'contact': 'Your phone number',
  'message': 'What is wrong?',
  'send': 'Send',
  'back': 'Cancel',
  'missing': 'Please enter your phone number and what is wrong.',
  'many': 'Too many requests. Please try again in an hour, or call us.',
  'failed': 'The request could not be sent. Check your internet connection.',
  'waiting': 'Your request was sent. Keep Sarvdesk open. We will call you.',
  'taken': 'A technician is taking care of your request and will call you.',
  'secret': 'Tell the password only to the technician who calls you.',
  'done': 'Your request is closed.',
  'withdraw': 'Cancel the request',
};

const _fa = {
  'ask': 'درخواست کمک',
  'name': 'نام شما (اختیاری)',
  'contact': 'شمارهٔ تلفن شما',
  'message': 'مشکل چیست؟',
  'send': 'ارسال',
  'back': 'انصراف',
  'missing': 'لطفاً شمارهٔ تلفن و مشکل خود را بنویسید.',
  'many':
      'درخواست‌های زیادی فرستاده شده است. یک ساعت دیگر دوباره تلاش کنید یا با ما تماس بگیرید.',
  'failed': 'درخواست فرستاده نشد. اتصال اینترنت خود را بررسی کنید.',
  'waiting':
      'درخواست شما فرستاده شد. سرودسک را باز نگه دارید. با شما تماس می‌گیریم.',
  'taken': 'یک کارشناس درخواست شما را پیگیری می‌کند و با شما تماس می‌گیرد.',
  'secret': 'رمز عبور را فقط به کارشناسی بگویید که با شما تماس می‌گیرد.',
  'done': 'درخواست شما بسته شد.',
  'withdraw': 'لغو درخواست',
};

class AskForHelp extends StatefulWidget {
  final HelpDesk desk;
  final bool persian;
  final VoidCallback onResized;

  const AskForHelp({
    Key? key,
    required this.desk,
    required this.persian,
    required this.onResized,
  }) : super(key: key);

  @override
  State<AskForHelp> createState() => _AskForHelpState();
}

class _AskForHelpState extends State<AskForHelp> {
  static const _interval = Duration(seconds: 10);

  late final TextEditingController _name;
  late final TextEditingController _contact;
  final _message = TextEditingController();
  Timer? _timer;
  String _token = '';
  String _state = '';
  String _problem = '';
  bool _writing = false;
  bool _busy = false;

  String _t(String key) => (widget.persian ? _fa : _en)[key]!;

  @override
  void initState() {
    super.initState();
    final saved = widget.desk.savedContact;
    _name = TextEditingController(text: saved.name);
    _contact = TextEditingController(text: saved.contact);
    _token = widget.desk.savedToken;
    if (_token.isNotEmpty) {
      _state = 'waiting';
      _watch();
      _check();
    }
  }

  @override
  void dispose() {
    _timer?.cancel();
    _name.dispose();
    _contact.dispose();
    _message.dispose();
    super.dispose();
  }

  void _change(VoidCallback change) {
    if (!mounted) return;
    setState(change);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) widget.onResized();
    });
  }

  void _watch() {
    _timer?.cancel();
    _timer = Timer.periodic(_interval, (_) => _check());
  }

  Future<void> _check() async {
    final token = _token;
    if (token.isEmpty) return;
    String state;
    try {
      state = await widget.desk.state(token);
    } catch (_) {
      return;
    }
    if (token != _token || state == _state) return;
    if (state == 'done') {
      await _forget();
    }
    _change(() => _state = state);
  }

  Future<void> _forget() async {
    _timer?.cancel();
    _token = '';
    await widget.desk.saveToken('');
  }

  Future<void> _send() async {
    if (_busy) return;
    final contact = HelpContact(_name.text.trim(), _contact.text.trim());
    final message = _message.text.trim();
    if (contact.contact.isEmpty || message.isEmpty) {
      _change(() => _problem = 'missing');
      return;
    }
    _change(() {
      _busy = true;
      _problem = '';
    });
    try {
      _token = await widget.desk.ask(contact, message);
      await widget.desk.saveToken(_token);
      await widget.desk.saveContact(contact);
      _contact.text = contact.contact;
      _message.clear();
      if (mounted) _watch();
      _change(() {
        _busy = false;
        _writing = false;
        _state = 'waiting';
      });
    } catch (e) {
      _change(() {
        _busy = false;
        _problem = e is HelpException && e.tooMany ? 'many' : 'failed';
      });
    }
  }

  Future<void> _withdraw() async {
    if (_busy) return;
    _change(() => _busy = true);
    try {
      await widget.desk.cancel(_token);
      await _forget();
      _change(() {
        _busy = false;
        _problem = '';
        _state = '';
      });
    } catch (_) {
      _change(() {
        _busy = false;
        _problem = 'failed';
      });
    }
  }

  Widget _field(TextEditingController controller, String label, int max,
      {int lines = 1}) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: TextField(
        controller: controller,
        enabled: !_busy,
        maxLength: max,
        minLines: lines,
        maxLines: lines,
        style: const TextStyle(fontSize: 14),
        decoration: InputDecoration(
          labelText: _t(label),
          alignLabelWithHint: true,
          counterText: '',
          isDense: true,
          border: const OutlineInputBorder(),
          contentPadding:
              const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
        ),
      ),
    );
  }

  Widget _text(String key, {Color? color, bool strong = false}) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Text(
        _t(key),
        style: TextStyle(
          fontSize: 13,
          height: 1.5,
          color: color,
          fontWeight: strong ? FontWeight.w500 : null,
        ),
      ),
    );
  }

  List<Widget> _content(BuildContext context) {
    final problem = _problem.isEmpty
        ? const <Widget>[]
        : [_text(_problem, color: Theme.of(context).colorScheme.error)];
    if (_token.isNotEmpty) {
      return [
        _text(_state == 'taken' ? 'taken' : 'waiting', strong: true),
        _text('secret'),
        ...problem,
        OutlinedButton(
          onPressed: _busy ? null : _withdraw,
          child: Text(_t('withdraw')),
        ),
      ];
    }
    if (_writing) {
      return [
        _field(_name, 'name', 100),
        _field(_contact, 'contact', 200),
        _field(_message, 'message', 2000, lines: 3),
        ...problem,
        ElevatedButton(
          onPressed: _busy ? null : _send,
          child: Text(_t('send')),
        ),
        const SizedBox(height: 8),
        OutlinedButton(
          onPressed: _busy
              ? null
              : () => _change(() {
                    _writing = false;
                    _problem = '';
                  }),
          child: Text(_t('back')),
        ),
      ];
    }
    return [
      if (_state == 'done') _text('done'),
      ElevatedButton(
        onPressed: () => _change(() {
          _writing = true;
          _state = '';
        }),
        child: Text(_t('ask')),
      ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    return Directionality(
      textDirection: widget.persian ? TextDirection.rtl : TextDirection.ltr,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 4, 16, 14),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: _content(context),
        ),
      ),
    );
  }
}
