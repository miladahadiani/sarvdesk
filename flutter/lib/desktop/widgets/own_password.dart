import 'dart:async';

import 'package:flutter/material.dart';

/// Tells whether the unattended computer has its password, and lets an administrator set it.
class OwnPassword extends StatefulWidget {
  final bool persian;
  final Future<bool> Function() isSet;

  /// Asks for the new password, then calls back.
  final Future<void> Function(VoidCallback changed) change;
  final VoidCallback onResized;

  const OwnPassword({
    Key? key,
    required this.persian,
    required this.isSet,
    required this.change,
    required this.onResized,
  }) : super(key: key);

  @override
  State<OwnPassword> createState() => _OwnPasswordState();
}

class _OwnPasswordState extends State<OwnPassword> {
  bool? _set;
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    _check();
    // The dialog can also remove the password.
    _timer = Timer.periodic(const Duration(seconds: 5), (_) => _check());
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _check() async {
    final set = await widget.isSet();
    if (!mounted || set == _set) return;
    setState(() => _set = set);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) widget.onResized();
    });
  }

  @override
  Widget build(BuildContext context) {
    final set = _set;
    if (set == null) return const SizedBox();
    final fa = widget.persian;
    final button = Text(set
        ? (fa ? 'تغییر رمز' : 'Change the password')
        : (fa ? 'تعیین رمز' : 'Set a password'));
    onPressed() => widget.change(_check);
    return Directionality(
      textDirection: fa ? TextDirection.rtl : TextDirection.ltr,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 10, 16, 10),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              set
                  ? (fa
                      ? 'رمز تعیین شده است. کارشناسی که آن را می‌داند، هر زمان می‌تواند وصل شود، حتی وقتی کسی اینجا نیست.'
                      : 'A password is set. A technician who knows it can connect at any time, also when nobody is here.')
                  : (fa
                      ? 'این رایانه هنوز رمز ندارد، پس کسی نمی‌تواند وصل شود. رمزی بلند تعیین کنید که جای دیگری از آن استفاده نمی‌کنید.'
                      : 'This computer has no password yet, so nobody can connect. Set a long one that you use nowhere else.'),
              style: const TextStyle(fontSize: 13, height: 1.5),
            ),
            const SizedBox(height: 10),
            set
                ? OutlinedButton(onPressed: onPressed, child: button)
                : ElevatedButton(onPressed: onPressed, child: button),
          ],
        ),
      ),
    );
  }
}
