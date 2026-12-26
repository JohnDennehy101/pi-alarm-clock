import 'kasa_plug.dart';

class KasaPlugsResponse {
  const KasaPlugsResponse({required this.plugs});

  final List<KasaPlug> plugs;

  factory KasaPlugsResponse.fromJson(List<dynamic> json) {
    return KasaPlugsResponse(
      plugs: json
          .map((item) => KasaPlug.fromJson(item as Map<String, dynamic>))
          .toList(),
    );
  }
}
