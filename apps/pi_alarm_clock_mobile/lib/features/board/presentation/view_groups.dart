// Grouping helpers for board view names: a view's source is its
// `.`-prefix, so a view list can render as labeled Bus/Weather/
// Calendar groups instead of flat dotted names. Shared by the
// preset builder's offered-views catalog.

/// The dot-less bus aliases: the server renders "bus", "buses", and
/// "schedule" all as the bus schedule panel, so they share the Bus
/// group and display as one "Schedule" row instead of each spawning
/// a group of its own.
const _busAliases = {'bus', 'buses', 'schedule'};

/// A view's source: its `.`-prefix, or the view itself when it has
/// no prefix.
String _viewSourceOf(String view) {
  final dot = view.indexOf('.');
  return dot < 0 ? view : view.substring(0, dot);
}

/// A view's group label: the dot-less bus aliases fold into "Bus";
/// anything else is its source capitalized.
String groupLabelForView(String view) {
  final source = _viewSourceOf(view);
  if (_busAliases.contains(source)) return 'Bus';
  if (source.isEmpty) return source;
  return source[0].toUpperCase() + source.substring(1);
}

/// Whether a view renders from a calendar payload: its `.`-prefix is
/// the calendar source. Only these views' previews carry the preset
/// builder's preview-calendar parameter.
bool isCalendarView(String view) => _viewSourceOf(view) == 'calendar';

/// A view's display name: bus aliases show as "Schedule", the panel
/// they all resolve to; anything else is the capitalized name after
/// the source prefix ("bus.map" → "Map"), or, for a view without a
/// prefix, its own capitalized name ("weather" → "Weather").
String displayNameForView(String view) {
  if (_busAliases.contains(view)) return 'Schedule';
  final dot = view.indexOf('.');
  final name = dot < 0 ? view : view.substring(dot + 1);
  if (name.isEmpty) return view;
  return name[0].toUpperCase() + name.substring(1);
}
