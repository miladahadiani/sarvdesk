import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_hbb/desktop/widgets/ask_for_help.dart';
import 'package:flutter_hbb/desktop/widgets/brand_header.dart';
import 'package:flutter_hbb/desktop/widgets/company_footer.dart';
import 'package:flutter_hbb/desktop/widgets/own_password.dart';
import 'package:flutter_test/flutter_test.dart';

class _FakeDesk implements HelpDesk {
  @override
  bool sharesPassword = true;
  @override
  List<String> savedTokens = [];
  @override
  HelpContact savedContact = const HelpContact('', '');
  String current = 'waiting';
  int number = 1042;
  List<HelpMessage> talk = [];
  String? sent;
  Object? error;

  void _fail() {
    if (error != null) throw error!;
  }

  @override
  Future<void> saveTokens(List<String> tokens) async => savedTokens = tokens;
  @override
  Future<void> saveContact(HelpContact contact) async => savedContact = contact;
  @override
  Future<String> ask(HelpContact contact, String message) async {
    _fail();
    sent = '${contact.name}|${contact.contact}|$message';
    talk = [HelpMessage(message, DateTime(2026, 12, 28, 9, 5), mine: true)];
    current = 'waiting';
    return 'token';
  }

  @override
  Future<HelpTicket> ticket(String token) async {
    _fail();
    return HelpTicket(token, number, current, [...talk]);
  }

  @override
  Future<List<HelpTicket>> tickets(List<String> tokens) async {
    _fail();
    return [for (final t in tokens) await ticket(t)];
  }

  @override
  Future<HelpTicket> reply(String token, String text) async {
    _fail();
    talk.add(HelpMessage(text, DateTime(2026, 12, 28, 9, 9), mine: true));
    if (current == 'done') current = 'waiting';
    return ticket(token);
  }

  @override
  Future<void> cancel(String token) async {
    _fail();
    current = 'done';
  }
}

void main() {
  var resized = 0;

  Widget app(HelpDesk desk, {bool persian = false, Key? key}) => MaterialApp(
        debugShowCheckedModeBanner: false,
        theme: ThemeData(useMaterial3: false, fontFamily: 'Vazirmatn'),
        home: Scaffold(
          body: SingleChildScrollView(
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
    expect(desk.savedTokens, ['token']);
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

    await tester.tap(find.text('Back'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ask for help'));
    await tester.pumpAndSettle();
    expect(find.text('0912'), findsOneWidget);
    expect(find.text('Printer'), findsNothing);
  });

  testWidgets('the customer reads what is sent along', (tester) async {
    final desk = _FakeDesk();
    await tester.pumpWidget(app(desk));
    await tester.tap(find.text('Ask for help'));
    await tester.pump();
    expect(find.textContaining('one-time password'), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
    desk.sharesPassword = false;
    await tester.pumpWidget(app(desk));
    await tester.tap(find.text('Ask for help'));
    await tester.pump();
    expect(find.textContaining('one-time password'), findsNothing);
    await tester.pumpWidget(const SizedBox());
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

  testWidgets('both sides write in a ticket', (tester) async {
    final desk = _FakeDesk()
      ..savedTokens = ['token']
      ..current = 'taken'
      ..talk = [HelpMessage('Printer', DateTime(2026), mine: true)];
    await tester.pumpWidget(app(desk));
    await tester.pumpAndSettle();
    expect(find.textContaining('A technician is taking care'), findsOneWidget);
    expect(find.textContaining('#1042'), findsOneWidget);

    desk.talk.add(HelpMessage('Restart it', DateTime(2026), mine: false));
    await tester.pump(const Duration(seconds: 10));
    await tester.pumpAndSettle();
    expect(find.text('Restart it'), findsOneWidget);
    expect(find.text('Technician'), findsOneWidget);

    desk.error = Exception('offline');
    await tester.enterText(find.byType(TextField), 'Still broken');
    await tester.tap(find.text('Send'));
    await tester.pumpAndSettle();
    expect(find.textContaining('could not be sent'), findsOneWidget);
    expect(find.text('Still broken'), findsOneWidget);

    desk.error = null;
    await tester.tap(find.text('Send'));
    await tester.pumpAndSettle();
    expect(desk.talk.last.text, 'Still broken');
    expect(tester.widget<TextField>(find.byType(TextField).last).controller!.text,
        isEmpty);

    await tester.tap(find.text('Close the ticket'));
    await tester.pumpAndSettle();
    expect(desk.current, 'done');
    expect(find.text('Ask for help'), findsOneWidget);
  });

  testWidgets('a closed ticket can be opened again', (tester) async {
    final desk = _FakeDesk()
      ..savedTokens = ['token']
      ..current = 'done'
      ..talk = [HelpMessage('Printer', DateTime(2026), mine: true)];
    await tester.pumpWidget(app(desk));
    await tester.pumpAndSettle();
    expect(find.text('Ask for help'), findsOneWidget);
    await tester.tap(find.text('Earlier tickets'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Printer'));
    await tester.pumpAndSettle();
    expect(find.textContaining('is closed'), findsOneWidget);
    await tester.enterText(find.byType(TextField), 'Again');
    await tester.tap(find.text('Send'));
    await tester.pumpAndSettle();
    expect(find.textContaining('was sent'), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('a deleted ticket is forgotten', (tester) async {
    final desk = _FakeDesk()..savedTokens = ['token', 'older'];
    await tester.pumpWidget(app(desk));
    await tester.pumpAndSettle();
    desk
      ..number = 0
      ..current = 'done';
    await tester.pump(const Duration(seconds: 10));
    await tester.pumpAndSettle();
    expect(find.text('Ask for help'), findsOneWidget);
    expect(desk.savedTokens, ['older']);
  });

  testWidgets('it connects again after a start without internet',
      (tester) async {
    final desk = _FakeDesk()
      ..savedTokens = ['token']
      ..error = Exception('offline');
    await tester.pumpWidget(app(desk));
    await tester.pumpAndSettle();
    desk.error = null;
    await tester.pump(const Duration(seconds: 10));
    await tester.pumpAndSettle();
    expect(find.textContaining('#1042'), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('an unattended computer asks for its password', (tester) async {
    var set = false;
    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: OwnPassword(
          persian: false,
          isSet: () async => set,
          change: (changed) async {
            set = true;
            changed();
          },
          onResized: () => resized++,
        ),
      ),
    ));
    await tester.pumpAndSettle();
    expect(find.textContaining('nobody can connect'), findsOneWidget);
    await tester.tap(find.text('Set a password'));
    await tester.pumpAndSettle();
    expect(find.textContaining('A password is set'), findsOneWidget);
    expect(find.text('Change the password'), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('it fits in both languages', (tester) async {
    final font = FontLoader('Vazirmatn');
    for (final weight in ['Regular', 'Medium', 'Bold']) {
      final bytes = File('assets/Vazirmatn-$weight.ttf').readAsBytesSync();
      font.addFont(Future.value(ByteData.sublistView(bytes)));
    }
    await font.load();
    for (final persian in [false, true]) {
      for (final step in ['home', 'form', 'talk', 'list']) {
        final key = GlobalKey();
        final desk = _FakeDesk()
          ..savedTokens = step == 'form' ? [] : ['token']
          ..current = step == 'talk' ? 'taken' : 'done'
          ..talk = [
            HelpMessage(persian ? 'چاپگر کار نمی‌کند.' : 'The printer is dead.',
                DateTime(2026, 12, 28, 9, 5),
                mine: true),
            HelpMessage(
                persian
                    ? 'لطفاً آن را خاموش و دوباره روشن کنید.'
                    : 'Please turn it off and on again.',
                DateTime(2026, 12, 28, 9, 7),
                mine: false),
          ];
        await tester.pumpWidget(const SizedBox());
        await tester.pumpWidget(app(desk, persian: persian, key: key));
        await tester.pumpAndSettle();
        if (step == 'form') {
          await tester.tap(find.byType(ElevatedButton));
          await tester.pumpAndSettle();
          await tester.tap(find.byType(ElevatedButton));
          await tester.pumpAndSettle();
        }
        if (step == 'list') {
          await tester.tap(find.byType(OutlinedButton));
          await tester.pumpAndSettle();
        }
        expect(tester.takeException(), isNull);
        await tester.runAsync(() async {
          final box =
              key.currentContext!.findRenderObject() as RenderRepaintBoundary;
          final image = await box.toImage(pixelRatio: 1.5);
          final png = await image.toByteData(format: ui.ImageByteFormat.png);
          final name = 'help-$step-${persian ? 'fa' : 'en'}';
          File('build/pictures/$name.png')
            ..createSync(recursive: true)
            ..writeAsBytesSync(png!.buffer.asUint8List());
        });
      }
    }
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('the logo and name fit in both languages', (tester) async {
    for (final persian in [false, true]) {
      for (final width in [280.0, 200.0]) {
        final key = GlobalKey();
        await tester.pumpWidget(MaterialApp(
          theme: ThemeData(useMaterial3: false, fontFamily: 'Vazirmatn'),
          home: Scaffold(
            body: Align(
              alignment: Alignment.topLeft,
              child: RepaintBoundary(
                key: key,
                child: SizedBox(
                  width: width,
                  child: BrandHeader(
                      persian: persian,
                      subtitle: width == 200
                          ? (persian ? 'کارشناس' : 'Technician')
                          : ''),
                ),
              ),
            ),
          ),
        ));
        await tester.runAsync(() => precacheImage(
            const AssetImage('assets/brand_tree.png'), key.currentContext!));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        await tester.runAsync(() async {
          final box =
              key.currentContext!.findRenderObject() as RenderRepaintBoundary;
          final image = await box.toImage(pixelRatio: 2);
          final png = await image.toByteData(format: ui.ImageByteFormat.png);
          File('build/pictures/brand-${width.toInt()}-${persian ? 'fa' : 'en'}.png')
            ..createSync(recursive: true)
            ..writeAsBytesSync(png!.buffer.asUint8List());
        });
      }
    }
  });
}
