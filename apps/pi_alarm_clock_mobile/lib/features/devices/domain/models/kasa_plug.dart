/// A discovered Kasa smart plug, mirroring the server's plug response
/// from `GET /api/v1/devices/kasa/plugs`. `id` is the stable device id
/// alarms reference in `kasa.plugIds`.
class KasaPlug {
  const KasaPlug({
    required this.id,
    required this.alias,
    required this.model,
    required this.ip,
    required this.isOn,
  });

  final String id;
  final String alias;
  final String model;
  final String ip;
  final bool isOn;

  factory KasaPlug.fromJson(Map<String, dynamic> json) {
    return KasaPlug(
      id: json['id'] as String,
      alias: json['alias'] as String,
      model: json['model'] as String,
      ip: json['ip'] as String,
      isOn: json['on'] as bool,
    );
  }
}
