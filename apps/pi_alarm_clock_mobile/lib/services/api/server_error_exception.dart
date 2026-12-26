import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;

/// An HTTP API failure that carries the server's own explanation.
///
/// dart:io's [HttpException] has nowhere to put a response body, so
/// the API services throw with a message that embeds the raw body —
/// useful in a debug log, unsafe to show. This subclass keeps that
/// message and additionally carries the server's `error` field when
/// the response body is a JSON object with a non-empty `error`
/// string, so the error mapper can prefer the server's own sentence
/// over a generic one.
class ServerErrorException extends HttpException {
  ServerErrorException._(super.message, this.serverError);

  /// The server's `error` field, or null when the response carried
  /// none. This is the safe-to-show text; [message] embeds the raw
  /// body and is not.
  final String? serverError;

  /// Builds the failure for a non-2xx [response].
  factory ServerErrorException.fromResponse(http.Response response) {
    String? serverError;

    try {
      final decoded = jsonDecode(response.body);

      if (decoded is Map<String, dynamic>) {
        final error = decoded['error'];

        if (error is String && error.trim().isNotEmpty) {
          serverError = error.trim();
        }
      }
    } on FormatException {
      // The body is not JSON; nothing to carry.
    }

    return ServerErrorException._(
      'API request failed (${response.statusCode}): ${response.body}',
      serverError,
    );
  }
}
