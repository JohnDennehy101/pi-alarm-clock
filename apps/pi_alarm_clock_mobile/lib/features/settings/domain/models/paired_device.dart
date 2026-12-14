/// A device paired with the server through the pairing flow.
class PairedDevice {
  const PairedDevice({required this.id, required this.name});

  final String id;
  final String name;

  factory PairedDevice.fromJson(Map<String, dynamic> json) {
    return PairedDevice(id: json['id'] as String, name: json['name'] as String);
  }
}
