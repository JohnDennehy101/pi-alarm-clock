import 'package:pi_alarm_clock_mobile/app/navigation/app_router.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';

/// Routes the app back to the pairing gate when the server answers
/// 401: the stored device token is revoked or expired, so it is
/// cleared and the user must pair again. Navigation defaults to the
/// app router; tests inject their own router destination.
class UnauthorizedHandler {
  UnauthorizedHandler(this._apiClient, {void Function()? navigateToPairing})
    : _navigateToPairing = navigateToPairing ?? _goToPairingGate;

  final ApiClient _apiClient;
  final void Function() _navigateToPairing;

  static void _goToPairingGate() => appRouter.go('/pairing');

  Future<void> handle() async {
    await _apiClient.deleteAuthToken();
    _navigateToPairing();
  }
}
