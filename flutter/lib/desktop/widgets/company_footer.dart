import 'package:flutter/material.dart';
import 'package:flutter_hbb/models/platform_model.dart';
import 'package:url_launcher/url_launcher.dart';

class CompanyFooter extends StatelessWidget {
  final bool persian;
  const CompanyFooter({Key? key, required this.persian}) : super(key: key);

  /// Our server says there what Sarvdesk is made of and where its source is.
  Future<void> _openLicense() async {
    final server = await bind.mainGetApiServer();
    await launchUrl(
        Uri.parse('$server/license?lang=${persian ? 'fa' : 'en'}'));
  }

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
                  ? '© $year شرکت سروسپید. سرودسک محصول شرکت سروسپید است.'
                  : '© $year Sarvsepid Company. Sarvdesk is a product of Sarvsepid Company.',
              style: style,
            ),
            InkWell(
              onTap: () => _openLicense(),
              child: Text(
                persian ? 'بر پایهٔ RustDesk' : 'Based on RustDesk',
                style: style,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
