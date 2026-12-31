import 'package:flutter/material.dart';

class CompanyFooter extends StatelessWidget {
  final bool persian;
  final bool french;
  const CompanyFooter({Key? key, required this.persian, this.french = false})
      : super(key: key);

  @override
  Widget build(BuildContext context) {
    final color =
        Theme.of(context).textTheme.bodyMedium?.color?.withOpacity(0.65);
    final year = DateTime.now().year;
    return Directionality(
      textDirection: persian ? TextDirection.rtl : TextDirection.ltr,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 6, 16, 8),
        child: Text(
          persian
              ? '© $year شرکت سروسپید. بر پایهٔ RustDesk'
              : french
                  ? '© $year Société Sarvsepid. Basé sur RustDesk'
                  : '© $year Sarvsepid Company. Based on RustDesk',
          style: TextStyle(fontSize: 11, height: 1.5, color: color),
        ),
      ),
    );
  }
}
