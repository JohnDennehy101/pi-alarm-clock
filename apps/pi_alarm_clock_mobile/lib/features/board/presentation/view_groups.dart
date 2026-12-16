// Grouping helpers for board view names: a view's source is its
// `.`-prefix, so a view list can render as labeled Bus/Weather/
// Calendar groups instead of flat dotted names. Shared by the
// preset builder's offered-views catalog.

/// The view's source: its `.`-prefix, or the view itself when it has
/// no prefix.
String viewSourceOf(String view) {
  final dot = view.indexOf('.');
  return dot < 0 ? view : view.substring(0, dot);
}

/// A group's display label: the capitalized source.
String groupLabelFor(String source) {
  if (source.isEmpty) return source;
  return source[0].toUpperCase() + source.substring(1);
}

/// A tile's title: the capitalized name after the source prefix
/// ("bus.map" → "Map"); an undotted view keeps its own name.
String viewShortName(String view) {
  final dot = view.indexOf('.');
  if (dot < 0) return view;
  final name = view.substring(dot + 1);
  return name.isEmpty ? view : name[0].toUpperCase() + name.substring(1);
}
