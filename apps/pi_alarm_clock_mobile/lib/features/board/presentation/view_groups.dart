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

/// The view-name aliases that render the same board panel, keyed by
/// the canonical name the server's timing settings use. Presets may
/// store any alias — built-ins store canonical names ("bus.schedule"),
/// the builder composes offered names ("bus", "schedule") — while the
/// timeline response keys preview URLs by offered names and timing
/// settings by canonical names, so a stored segment name matches
/// neither map directly. Mirrors the server's panelForViewName table.
const _panelAliases = <String, List<String>>{
  'weather': ['weather'],
  'bus.schedule': [
    ..._busAliases,
    'timetable',
    'bus.schedule',
    'bus.timetable',
  ],
  'bus.map': ['map', 'bus.map'],
  'bus.progress': ['progress', 'bus.progress', 'track', 'bus.track'],
  'calendar.grid': ['calendar', 'calendar.grid', 'grid'],
  'calendar.countdown': ['calendar.countdown', 'countdown'],
  'calendar.reveal': ['calendar.reveal', 'reveal'],
  'calendar.content': ['calendar.content', 'content'],
};

/// The canonical name of the panel [view] renders; unknown names
/// keep themselves.
String canonicalViewName(String view) {
  final lowered = view.toLowerCase().trim();

  for (final entry in _panelAliases.entries) {
    if (entry.value.contains(lowered)) return entry.key;
  }

  return view;
}

/// Every name the server may key [view]'s panel under, most specific
/// first: the stored name itself, its canonical name, then the
/// panel's remaining aliases. Lookups of preview URLs and timing
/// settings try each in turn so any stored alias resolves.
List<String> viewNameCandidates(String view) {
  final canonical = canonicalViewName(view);
  final candidates = <String>[view];

  if (canonical != view) candidates.add(canonical);

  for (final alias in _panelAliases[canonical] ?? const <String>[]) {
    if (!candidates.contains(alias)) candidates.add(alias);
  }

  return candidates;
}
