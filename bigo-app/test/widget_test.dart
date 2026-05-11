import 'package:flutter_test/flutter_test.dart';

import 'package:bigo_app/main.dart';

void main() {
  testWidgets('App boots', (WidgetTester tester) async {
    await tester.pumpWidget(const BigoApp());
    expect(find.byType(BigoApp), findsOneWidget);
  });
}
