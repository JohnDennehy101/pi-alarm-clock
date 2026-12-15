import 'dart:async';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
import 'package:pi_alarm_clock_mobile/services/api/unauthorized_exception.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

void main() {
  group('userMessage', () {
    test('maps known failures to the sentences that describe them', () {
      expect(
        userMessage(const HttpException('API request failed (503)')),
        'The alarm clock server returned an error.',
      );
      expect(
        userMessage(const SocketException('connection refused')),
        'The alarm clock server could not be reached.',
      );
      expect(
        userMessage(TimeoutException('timed out')),
        'The alarm clock server took too long to respond.',
      );
      expect(
        userMessage(const FormatException('bad json')),
        'The alarm clock server sent an unexpected response.',
      );
    });

    test("passes the unauthorized exception's own sentence through", () {
      expect(
        userMessage(const UnauthorizedException()),
        'This device is no longer paired with the alarm '
        'clock. Pair again to continue.',
      );
    });

    test(
      "prefers the server's own error message over the generic sentence",
      () {
        // The raw body stays in the exception's message and out of the UI.
        final error = ServerErrorException.fromResponse(
          http.Response('{"error":"no Sonos speaker connected"}', 503),
        );

        expect(userMessage(error), 'no Sonos speaker connected');
      },
    );

    test(
      'falls back to the generic sentence when the server has no message',
      () {
        // Raw exception text and stack details stay out of the UI.
        expect(
          userMessage(
            ServerErrorException.fromResponse(
              http.Response('{"code":"E_INTERNAL"}', 500),
            ),
          ),
          'The alarm clock server returned an error.',
        );
        expect(
          userMessage(
            ServerErrorException.fromResponse(http.Response('not json', 502)),
          ),
          'The alarm clock server returned an error.',
        );
        expect(
          userMessage(
            ServerErrorException.fromResponse(
              http.Response('{"error":"  "}', 500),
            ),
          ),
          'The alarm clock server returned an error.',
        );
      },
    );

    test('falls back to a generic sentence for unknown errors', () {
      // Raw exception text and stack details stay out of the UI.
      expect(userMessage(Exception('boom')), 'Something went wrong.');
      expect(userMessage('raw text'), 'Something went wrong.');
    });
  });
}
