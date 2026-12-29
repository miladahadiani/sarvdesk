import 'dart:convert';
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_hbb/desktop/widgets/ask_for_help.dart';
import 'package:flutter_hbb/desktop/widgets/company_footer.dart';
import 'package:flutter_test/flutter_test.dart';

class _FakeDesk implements HelpDesk {
  @override
  String savedToken = '';
  @override
  HelpContact savedContact = const HelpContact('', '');
  String current = 'waiting';
  String? sent;
  Object? error;

  @override
  Future<void> saveToken(String token) async => savedToken = token;
  @override
  Future<void> saveContact(HelpContact contact) async => savedContact = contact;
  @override
  Future<String> ask(HelpContact contact, String message) async {
    if (error != null) throw error!;
    sent = '${contact.name}|${contact.contact}|$message';
    return 'token';
  }

  @override
  Future<String> state(String token) async {
    if (error != null) throw error!;
    return current;
  }

  @override
  Future<void> cancel(String token) async {
    if (error != null) throw error!;
    current = 'done';
  }
}

void main() {
  var resized = 0;

  Widget app(HelpDesk desk, {bool persian = false, Key? key}) => MaterialApp(
        debugShowCheckedModeBanner: false,
        theme: ThemeData(useMaterial3: false, fontFamily: 'Vazirmatn'),
        home: Scaffold(
          body: Align(
            alignment: Alignment.topLeft,
            child: RepaintBoundary(
              key: key,
              child: Container(
                color: Colors.white,
                width: 280,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    AskForHelp(
                        desk: desk,
                        persian: persian,
                        onResized: () => resized++),
                    CompanyFooter(persian: persian),
                  ],
                ),
              ),
            ),
          ),
        ),
      );

  Future<void> fill(WidgetTester tester, String contact, String message) async {
    await tester.enterText(find.byType(TextField).at(0), 'Sara');
    await tester.enterText(find.byType(TextField).at(1), contact);
    await tester.enterText(find.byType(TextField).at(2), message);
  }

  testWidgets('a request is sent, taken and closed', (tester) async {
    final desk = _FakeDesk();
    await tester.pumpWidget(app(desk));
    await tester.tap(find.text('Ask for help'));
    await tester.pumpAndSettle();
    expect(resized, greaterThan(0));

    await tester.tap(find.text('Send'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Please enter'), findsOneWidget);
    expect(desk.sent, isNull);

    await fill(tester, ' 0912 ', 'Printer');
    await tester.tap(find.text('Send'));
    await tester.pumpAndSettle();
    expect(desk.sent, 'Sara|0912|Printer');
    expect(desk.savedToken, 'token');
    expect(desk.savedContact.contact, '0912');
    expect(find.textContaining('was sent'), findsOneWidget);

    desk.current = 'taken';
    await tester.pump(const Duration(seconds: 10));
    await tester.pumpAndSettle();
    expect(find.textContaining('A technician is taking care'), findsOneWidget);

    desk.current = 'done';
    await tester.pump(const Duration(seconds: 10));
    await tester.pumpAndSettle();
    expect(find.textContaining('is closed'), findsOneWidget);
    expect(desk.savedToken, isEmpty);

    await tester.tap(find.text('Ask for help'));
    await tester.pumpAndSettle();
    expect(find.text('0912'), findsOneWidget);
    expect(find.text('Printer'), findsNothing);
  });

  testWidgets('a failure keeps what was written', (tester) async {
    final desk = _FakeDesk()..error = Exception('offline');
    await tester.pumpWidget(app(desk));
    await tester.tap(find.text('Ask for help'));
    await tester.pumpAndSettle();
    await fill(tester, '0912', 'Printer');
    await tester.tap(find.text('Send'));
    await tester.pumpAndSettle();
    expect(find.textContaining('could not be sent'), findsOneWidget);
    expect(find.text('Printer'), findsOneWidget);

    desk.error = const HelpException(tooMany: true);
    await tester.tap(find.text('Send'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Too many'), findsOneWidget);
  });

  testWidgets('a request survives a restart and can be cancelled',
      (tester) async {
    final desk = _FakeDesk()
      ..savedToken = 'token'
      ..current = 'taken';
    await tester.pumpWidget(app(desk));
    await tester.pumpAndSettle();
    expect(find.textContaining('A technician is taking care'), findsOneWidget);

    desk.error = Exception('offline');
    await tester.pump(const Duration(seconds: 10));
    expect(find.textContaining('A technician is taking care'), findsOneWidget);

    desk.error = null;
    await tester.tap(find.text('Cancel the request'));
    await tester.pumpAndSettle();
    expect(find.text('Ask for help'), findsOneWidget);
    expect(desk.savedToken, isEmpty);
  });

  testWidgets('it fits in both languages', (tester) async {
    final font = FontLoader('Vazirmatn');
    for (final weight in ['Regular', 'Medium', 'Bold']) {
      final bytes = File('assets/Vazirmatn-$weight.ttf').readAsBytesSync();
      font.addFont(Future.value(ByteData.sublistView(bytes)));
    }
    await font.load();
    for (final persian in [false, true]) {
      for (final step in ['closed', 'form', 'taken']) {
        final key = GlobalKey();
        final desk = _FakeDesk()
          ..savedToken = step == 'taken' ? 'token' : ''
          ..current = 'taken';
        await tester.pumpWidget(const SizedBox());
        await tester.pumpWidget(app(desk, persian: persian, key: key));
        await tester.pumpAndSettle();
        if (step == 'form') {
          await tester.tap(find.byType(ElevatedButton));
          await tester.pumpAndSettle();
          await tester.tap(find.byType(ElevatedButton));
          await tester.pumpAndSettle();
        }
        expect(tester.takeException(), isNull);
        await tester.runAsync(() async {
          final box =
              key.currentContext!.findRenderObject() as RenderRepaintBoundary;
          final image = await box.toImage(pixelRatio: 1.5);
          final png = await image.toByteData(format: ui.ImageByteFormat.png);
          final name = 'help-$step-${persian ? 'fa' : 'en'}';
          // Read from the build log to look at the result.
          // ignore: avoid_print
          print('PICTURE $name ${base64Encode(png!.buffer.asUint8List())}');
        });
      }
    }
    await tester.pumpWidget(const SizedBox());
  });
}
