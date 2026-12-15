import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';

import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
import 'package:pi_alarm_clock_mobile/services/api/unauthorized_exception.dart';

/// Maps a caught error to a short sentence a person can read.
///
/// The API services surface a non-2xx response as a [ServerErrorException]
/// (an [HttpException] carrying the server's own `error` field when the
/// response had one, which is preferred over the generic sentence) and
/// transport problems as [TimeoutException], [SocketException], and
/// [FormatException]; each maps to what actually happened so the
/// user can act on it. Unknown types fall back to a generic sentence
/// — raw exception text and stack details stay out of the UI. Debug
/// builds print the raw error behind an assert so bugs stay
/// diagnosable without shipping the detail to the screen.
String userMessage(Object error) {
  assert(() {
    debugPrint('userMessage: $error');
    return true;
  }());

  if (error is UnauthorizedException) {
    // The exception's own text is already a user-facing sentence.
    return error.toString();
  }

  if (error is ServerErrorException) {
    // The server's own explanation is a user-facing sentence; the
    // exception's message embeds the raw body and stays out.
    final serverError = error.serverError;

    if (serverError != null) {
      return serverError;
    }
  }

  if (error is HttpException) {
    return 'The alarm clock server returned an error.';
  }

  if (error is SocketException) {
    return 'The alarm clock server could not be reached.';
  }

  if (error is TimeoutException) {
    return 'The alarm clock server took too long to respond.';
  }

  if (error is FormatException) {
    return 'The alarm clock server sent an unexpected response.';
  }

  return 'Something went wrong.';
}
