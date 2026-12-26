import 'package:flutter/material.dart';

/// Confirms an acknowledged mutation with a transient on-screen
/// message. A message already showing is replaced, so a run of edits
/// confirms the latest one instead of queueing them.
void showSuccessSnack(BuildContext context, String message) {
  final messenger = ScaffoldMessenger.of(context)..removeCurrentSnackBar();
  messenger.showSnackBar(SnackBar(content: Text(message)));
}
