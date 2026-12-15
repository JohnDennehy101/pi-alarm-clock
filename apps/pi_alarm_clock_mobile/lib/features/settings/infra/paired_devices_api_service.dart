import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/models/paired_device.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';
import 'package:pi_alarm_clock_mobile/services/api/unauthorized_exception.dart';

class PairedDevicesApiService implements PairedDevicesApi {
  PairedDevicesApiService(this._apiClient);

  final ApiClient _apiClient;

  @override
  Future<List<PairedDevice>> listDevices() async {
    final response = await _apiClient.get('/api/v1/devices');

    _ensureOk(response);

    final decoded = jsonDecode(response.body);

    if (decoded is! List) {
      throw const FormatException(
        'Expected the API response to be a JSON list.',
      );
    }

    return [
      for (final entry in decoded)
        PairedDevice.fromJson(entry as Map<String, dynamic>),
    ];
  }

  @override
  Future<void> revokeDevice(String id) async {
    final response = await _apiClient.delete(
      '/api/v1/devices/${Uri.encodeComponent(id)}',
    );

    // A successful revoke answers with a confirmation message, so
    // there is nothing to parse.
    _ensureOk(response);
  }

  void _ensureOk(http.Response response) {
    if (response.statusCode == 401) {
      throw const UnauthorizedException();
    }

    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ServerErrorException.fromResponse(response);
    }
  }
}
