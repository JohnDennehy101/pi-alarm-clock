/// One item of the server's media library: the stored metadata, the
/// fetchable media-server URLs for the original and its thumbnail,
/// and the calendars referencing the item.
class MediaItem {
  const MediaItem({
    required this.id,
    required this.name,
    required this.byteSize,
    required this.createdAt,
    required this.url,
    required this.previewUrl,
    required this.referencedBy,
  });

  final String id;
  final String name;
  final int byteSize;
  final DateTime createdAt;

  /// The fetchable URL of the stored original, normalised to the
  /// board canvas.
  final String url;

  /// The fetchable URL of the generated thumbnail for the library
  /// grid.
  final String previewUrl;

  /// The names of the calendars referencing the item; empty when
  /// nothing references it.
  final List<String> referencedBy;

  factory MediaItem.fromJson(Map<String, dynamic> json) {
    return MediaItem(
      id: json['id'] as String,
      name: json['name'] as String,
      byteSize: json['byteSize'] as int,
      createdAt: DateTime.parse(json['createdAt'] as String),
      url: json['url'] as String,
      previewUrl: json['previewUrl'] as String,
      referencedBy: (json['referencedBy'] as List? ?? const []).cast<String>(),
    );
  }
}
