import 'package:flutter/material.dart';

/// Asks the user to confirm a destructive action that targets [what]
/// (for example 'preset "Evening"'). Returns true only when the user
/// confirms; cancelling, tapping outside, or dismissing returns
/// false and the caller dispatches nothing.
///
/// [title] defaults to 'Delete [what]?'; pass a custom [title],
/// [message], and [confirmLabel] when the action is not a deletion
/// (the services screen's stop-all uses one).
Future<bool> confirmDestructive(
  BuildContext context,
  String what, {
  String? title,
  String? message,
  String confirmLabel = 'Delete',
}) async {
  final confirmed = await showDialog<bool>(
    context: context,
    builder: (dialogContext) => AlertDialog(
      title: Text(title ?? 'Delete $what?'),
      content: message == null ? null : Text(message),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(dialogContext, false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(dialogContext, true),
          child: Text(confirmLabel),
        ),
      ],
    ),
  );

  return confirmed ?? false;
}
