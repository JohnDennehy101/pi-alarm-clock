/// The server rejected the stored device token with a 401: the
/// token has been revoked or has expired, and the device must pair
/// again.
class UnauthorizedException implements Exception {
  const UnauthorizedException();

  @override
  String toString() =>
      'This device is no longer paired with the alarm '
      'clock. Pair again to continue.';
}
