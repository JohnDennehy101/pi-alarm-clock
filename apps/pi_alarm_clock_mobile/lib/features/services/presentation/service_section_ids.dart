/// The services screen's section identifiers, used as the services
/// route's `expand` query parameter so a device status tile can open
/// the screen with one section expanded and the others collapsed.
abstract final class ServiceSectionIds {
  static const sonos = 'sonos';
  static const hue = 'hue';
  static const kasa = 'kasa';
  static const chromecast = 'chromecast';
  static const audio = 'audio';

  /// Every section id, in screen order.
  static const all = <String>[sonos, hue, kasa, chromecast, audio];
}
