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

class HelpMessage {
  final bool mine;
  final String text;
  final DateTime at;
  const HelpMessage(this.text, this.at, {required this.mine});
}

class HelpTicket {
  final String token;

  /// 0 when the ticket no longer exists.
  final int number;

  /// waiting, taken or done
  final String state;

  /// The request itself, then what both sides wrote.
  final List<HelpMessage> messages;
  const HelpTicket(this.token, this.number, this.state, this.messages);

  bool get open => state != 'done';
}

/// The server and the saved values, kept apart so that the widget can be tested alone.
abstract class HelpDesk {
  /// Whether the technician gets the one-time password with an open ticket.
  bool get sharesPassword;

  /// The newest ticket is first.
  List<String> get savedTokens;
  HelpContact get savedContact;
  Future<void> saveTokens(List<String> tokens);
  Future<void> saveContact(HelpContact contact);

  /// Returns the token of the new ticket.
  Future<String> ask(HelpContact contact, String message);
  Future<HelpTicket> ticket(String token);
  Future<List<HelpTicket>> tickets(List<String> tokens);
  Future<HelpTicket> reply(String token, String text);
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
  'waiting':
      'Your request was sent. Keep Sarvdesk open. We will answer here or call you.',
  'taken':
      'A technician is taking care of your request, and will answer here or call you.',
  'secret': 'Tell the password only to the technician who calls you.',
  'shared':
      'The technician also gets your ID and one-time password. Nobody can connect until you click Accept.',
  'closed': 'This ticket is closed. Write here to open it again.',
  'withdraw': 'Close the ticket',
  'ticket': 'Ticket',
  'earlier': 'Earlier tickets',
  'write': 'Write a message',
  'technician': 'Technician',
  'you': 'You',
  'home': 'Back',
  'none': 'There are no earlier tickets.',
  'state-waiting': 'Waiting',
  'state-taken': 'In progress',
  'state-done': 'Closed',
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
      'درخواست شما فرستاده شد. سرودسک را باز نگه دارید. همین‌جا جواب می‌دهیم یا با شما تماس می‌گیریم.',
  'taken':
      'یک کارشناس درخواست شما را پیگیری می‌کند و همین‌جا جواب می‌دهد یا تماس می‌گیرد.',
  'secret': 'رمز عبور را فقط به کارشناسی بگویید که با شما تماس می‌گیرد.',
  'shared':
      'شناسه و رمز یک‌بارمصرف شما هم برای کارشناس فرستاده می‌شود. تا «پذیرش» را نزنید، کسی وصل نمی‌شود.',
  'closed': 'این تیکت بسته شده است. برای باز کردن دوباره، همین‌جا بنویسید.',
  'withdraw': 'بستن تیکت',
  'ticket': 'تیکت',
  'earlier': 'تیکت‌های قبلی',
  'write': 'پیام خود را بنویسید',
  'technician': 'کارشناس',
  'you': 'شما',
  'home': 'بازگشت',
  'none': 'تیکت قبلی وجود ندارد.',
  'state-waiting': 'در انتظار',
  'state-taken': 'در حال رسیدگی',
  'state-done': 'بسته شده',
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

enum _View { home, form, ticket, list }

class _AskForHelpState extends State<AskForHelp> {
  static const _interval = Duration(seconds: 10);
  static const _kept = 30;

  late final TextEditingController _name;
  late final TextEditingController _contact;
  final _message = TextEditingController();
  final _reply = TextEditingController();
  Timer? _timer;
  List<String> _tokens = [];
  List<HelpTicket> _list = [];
  _View _view = _View.home;
  String _token = '';
  HelpTicket? _ticket;
  String _problem = '';
  bool _busy = false;

  String _t(String key) => (widget.persian ? _fa : _en)[key]!;

  @override
  void initState() {
    super.initState();
    final saved = widget.desk.savedContact;
    _name = TextEditingController(text: saved.name);
    _contact = TextEditingController(text: saved.contact);
    _tokens = widget.desk.savedTokens;
    if (_tokens.isNotEmpty) _resume();
  }

  @override
  void dispose() {
    _timer?.cancel();
    for (final c in [_name, _contact, _message, _reply]) {
      c.dispose();
    }
    super.dispose();
  }

  void _change(VoidCallback change) {
    if (!mounted) return;
    setState(change);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) widget.onResized();
    });
  }

  /// Shows the ticket that was open when the app was closed.
  Future<void> _resume() async {
    final token = _tokens.first;
    try {
      final ticket = await widget.desk.ticket(token);
      if (ticket.open && mounted && _view == _View.home) _show(ticket);
    } catch (_) {
      _timer = Timer(_interval, () {
        if (mounted && _view == _View.home) _resume();
      });
    }
  }

  void _show(HelpTicket ticket) {
    _token = ticket.token;
    _reply.clear();
    _timer?.cancel();
    _timer = Timer.periodic(_interval, (_) => _check());
    _change(() {
      _busy = false;
      _problem = '';
      _ticket = ticket;
      _view = _View.ticket;
    });
  }

  void _go(_View view) {
    _timer?.cancel();
    _token = '';
    _change(() {
      _problem = '';
      _ticket = null;
      _view = view;
    });
  }

  Future<void> _check() async {
    final token = _token;
    if (token.isEmpty || _busy) return;
    try {
      final ticket = await widget.desk.ticket(token);
      if (token != _token || _busy) return;
      if (ticket.number == 0 && !ticket.open) {
        await _forget(token);
        _go(_View.home);
      } else if (ticket.state != _ticket?.state ||
          ticket.messages.length != _ticket?.messages.length) {
        _change(() => _ticket = ticket);
      }
    } catch (_) {}
  }

  Future<void> _forget(String token) {
    _tokens = _tokens.where((t) => t != token).toList();
    return widget.desk.saveTokens(_tokens);
  }

  /// Runs one request to the server, and shows what went wrong.
  Future<void> _run(Future<void> Function() action) async {
    if (_busy) return;
    _change(() {
      _busy = true;
      _problem = '';
    });
    try {
      await action();
      _change(() => _busy = false);
    } catch (e) {
      _change(() {
        _busy = false;
        _problem = e is HelpException && e.tooMany ? 'many' : 'failed';
      });
    }
  }

  Future<void> _send() async {
    final contact = HelpContact(_name.text.trim(), _contact.text.trim());
    final message = _message.text.trim();
    if (contact.contact.isEmpty || message.isEmpty) {
      _change(() => _problem = 'missing');
      return;
    }
    await _run(() async {
      final token = await widget.desk.ask(contact, message);
      _tokens = [token, ..._tokens].take(_kept).toList();
      await widget.desk.saveTokens(_tokens);
      await widget.desk.saveContact(contact);
      _contact.text = contact.contact;
      _message.clear();
      if (!mounted) return;
      _show(HelpTicket(token, 0, 'waiting',
          [HelpMessage(message, DateTime.now(), mine: true)]));
      unawaited(_check());
    });
  }

  Future<void> _sendReply() async {
    final text = _reply.text.trim();
    if (text.isEmpty) return;
    await _run(() async {
      final ticket = await widget.desk.reply(_token, text);
      if (!mounted) return;
      _reply.clear();
      _ticket = ticket;
    });
  }

  Future<void> _withdraw() => _run(() async {
        await widget.desk.cancel(_token);
        _go(_View.home);
      });

  Future<void> _earlier() => _run(() async {
        final list = await widget.desk.tickets(_tokens);
        if (!mounted) return;
        _list = list;
        _go(_View.list);
      });

  Widget _field(TextEditingController controller, String label, int max,
      {int lines = 1, int? maxLines}) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: TextField(
        controller: controller,
        enabled: !_busy,
        maxLength: max,
        minLines: lines,
        maxLines: maxLines ?? lines,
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

  Widget _text(String text, {Color? color, bool strong = false}) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Text(
        text,
        style: TextStyle(
          fontSize: 13,
          height: 1.5,
          color: color,
          fontWeight: strong ? FontWeight.w500 : null,
        ),
      ),
    );
  }

  Widget _quiet(String key, VoidCallback onPressed) => OutlinedButton(
        onPressed: _busy ? null : onPressed,
        child: Text(_t(key)),
      );

  String _time(DateTime at) => at.toLocal().toString().substring(0, 16);

  /// Text in either language reads in its own direction.
  static TextDirection _direction(String text) =>
      RegExp(r'^[^A-Za-z]*[\u0600-\u06FF]').hasMatch(text)
          ? TextDirection.rtl
          : TextDirection.ltr;

  Widget _bubble(HelpMessage m) {
    final scheme = Theme.of(context).colorScheme;
    return Align(
      alignment: m.mine
          ? AlignmentDirectional.centerStart
          : AlignmentDirectional.centerEnd,
      child: Container(
        margin: const EdgeInsets.only(bottom: 8),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        constraints: const BoxConstraints(maxWidth: 220),
        decoration: BoxDecoration(
          color: (m.mine ? scheme.onSurface : scheme.primary).withOpacity(0.08),
          borderRadius: BorderRadius.circular(12),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Wrap(spacing: 6, children: [
              Text(_t(m.mine ? 'you' : 'technician'),
                  style: const TextStyle(
                      fontSize: 11, fontWeight: FontWeight.w500)),
              Text(_time(m.at),
                  textDirection: TextDirection.ltr,
                  style: TextStyle(
                      fontSize: 11, color: scheme.onSurface.withOpacity(0.6))),
            ]),
            SelectableText(
              m.text,
              textDirection: _direction(m.text),
              style: const TextStyle(fontSize: 13, height: 1.5),
            ),
          ],
        ),
      ),
    );
  }

  String _title(HelpTicket ticket) => ticket.number > 0
      ? '${_t('ticket')} \u2068#${ticket.number}\u2069'
      : _t('ticket');

  List<Widget> _ticketView(HelpTicket ticket, List<Widget> problem) => [
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Text(_title(ticket),
              style:
                  const TextStyle(fontSize: 15, fontWeight: FontWeight.w600)),
        ),
        _text(_t(ticket.open ? ticket.state : 'closed'), strong: true),
        ConstrainedBox(
          constraints: const BoxConstraints(maxHeight: 180),
          child: ListView(
            reverse: true,
            shrinkWrap: true,
            children: ticket.messages.reversed.map(_bubble).toList(),
          ),
        ),
        const SizedBox(height: 8),
        _field(_reply, 'write', 2000, maxLines: 4),
        ...problem,
        ElevatedButton(
          onPressed: _busy ? null : _sendReply,
          child: Text(_t('send')),
        ),
        const SizedBox(height: 10),
        if (ticket.open)
          _text(_t(widget.desk.sharesPassword ? 'shared' : 'secret')),
        ticket.open
            ? _quiet('withdraw', _withdraw)
            : _quiet('home', () => _go(_View.home)),
      ];

  List<Widget> _listView(List<Widget> problem) => [
        if (_list.isEmpty) _text(_t('none')),
        ConstrainedBox(
          constraints: const BoxConstraints(maxHeight: 300),
          child: ListView(
            shrinkWrap: true,
            children: _list
                .map((ticket) => ListTile(
                      dense: true,
                      contentPadding: const EdgeInsets.symmetric(horizontal: 4),
                      onTap: () => _show(ticket),
                      title: Text(
                          '${_title(ticket)}${widget.persian ? '،' : ','} ${_t('state-${ticket.state}')}',
                          style: const TextStyle(
                              fontSize: 13, fontWeight: FontWeight.w500)),
                      subtitle: Text(
                          ticket.messages.isEmpty
                              ? ''
                              : ticket.messages.first.text,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(fontSize: 12)),
                    ))
                .toList(),
          ),
        ),
        ...problem,
        const SizedBox(height: 8),
        _quiet('home', () => _go(_View.home)),
      ];

  List<Widget> _content(BuildContext context) {
    final problem = _problem.isEmpty
        ? const <Widget>[]
        : [_text(_t(_problem), color: Theme.of(context).colorScheme.error)];
    final ticket = _ticket;
    if (_view == _View.ticket && ticket != null) {
      return _ticketView(ticket, problem);
    }
    if (_view == _View.list) return _listView(problem);
    if (_view == _View.form) {
      return [
        _field(_name, 'name', 100),
        _field(_contact, 'contact', 200),
        _field(_message, 'message', 2000, lines: 3),
        if (widget.desk.sharesPassword) _text(_t('shared')),
        ...problem,
        ElevatedButton(
          onPressed: _busy ? null : _send,
          child: Text(_t('send')),
        ),
        const SizedBox(height: 8),
        _quiet('back', () => _go(_View.home)),
      ];
    }
    return [
      ElevatedButton(
        onPressed: _busy ? null : () => _go(_View.form),
        child: Text(_t('ask')),
      ),
      if (_tokens.isNotEmpty) ...[
        const SizedBox(height: 8),
        _quiet('earlier', _earlier),
        ...problem,
      ],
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
