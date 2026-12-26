import 'dart:convert';

import 'package:pi_alarm_clock_mobile/features/pairing/domain/interfaces/pairing_api.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';

class PairingApiService implements PairingApi {
  PairingApiService(this._apiClient);

  final ApiClient _apiClient;

  @override
  Future<int> pair({required String pin, required String deviceName}) async {
    final response = await _apiClient.post('/api/v1/auth/pair', {
      'pin': pin,
      'deviceName': deviceName,
    });

    if (response.statusCode == 201) {
      final data = jsonDecode(response.body);

      if (data is! Map<String, dynamic>) {
        throw const FormatException('Invalid pairing response.');
      }

      if (data['token'] is! String || (data['token'] as String).isEmpty) {
        throw const FormatException('Invalid pairing response.');
      }

      // The device id lets the app identify its own entry in the
      // paired-devices list, so record it alongside the token.
      if (data['deviceId'] is! String || (data['deviceId'] as String).isEmpty) {
        throw const FormatException('Invalid pairing response.');
      }

      await _apiClient.saveAuthToken(data['token'] as String);
      await _apiClient.saveDeviceId(data['deviceId'] as String);
    }

    return response.statusCode;
  }
}
