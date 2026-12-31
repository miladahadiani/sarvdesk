import 'package:flutter/material.dart';

/// The logo and the name of the app, in the colors of the panel and the download page.
class BrandHeader extends StatelessWidget {
  final bool persian;
  final String subtitle;
  const BrandHeader({Key? key, required this.persian, this.subtitle = ''})
      : super(key: key);

  @override
  Widget build(BuildContext context) {
    return Directionality(
      textDirection: persian ? TextDirection.rtl : TextDirection.ltr,
      child: Container(
        color: const Color(0xFF1B3D38),
        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 12),
        child: Row(
          children: [
            Image.asset('assets/brand_tree.png',
                height: 44, filterQuality: FilterQuality.medium),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    persian ? 'سرودسک' : 'Sarvdesk',
                    maxLines: 1,
                    style: const TextStyle(
                        fontSize: 20,
                        height: 1.3,
                        fontWeight: FontWeight.w700,
                        color: Colors.white),
                  ),
                  if (subtitle.isNotEmpty)
                    Text(
                      subtitle,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                          fontSize: 12, height: 1.5, color: Color(0xFFBDDBD0)),
                    ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
