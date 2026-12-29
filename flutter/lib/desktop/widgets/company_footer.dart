import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

class CompanyFooter extends StatelessWidget {
  static const _source = 'github.com/miladahadiani/sarvdesk';

  final bool persian;
  const CompanyFooter({Key? key, required this.persian}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    final color =
        Theme.of(context).textTheme.bodyMedium?.color?.withOpacity(0.65);
    final style = TextStyle(fontSize: 11, height: 1.5, color: color);
    final year = DateTime.now().year;
    return Directionality(
      textDirection: persian ? TextDirection.rtl : TextDirection.ltr,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 6, 16, 8),
        child: Wrap(
          spacing: 6,
          children: [
            Text(
              persian
                  ? '© $year شرکت سروسپید. سرودسک محصول شرکت سروسپید و بر پایهٔ RustDesk است. کد منبع:'
                  : '© $year Sarvsepid Company. Sarvdesk is a product of Sarvsepid Company and is based on RustDesk. Source code:',
              style: style,
            ),
            InkWell(
              onTap: () => launchUrl(Uri.parse('https://$_source')),
              child: Text(
                _source,
                textDirection: TextDirection.ltr,
                style: style.copyWith(decoration: TextDecoration.underline),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
