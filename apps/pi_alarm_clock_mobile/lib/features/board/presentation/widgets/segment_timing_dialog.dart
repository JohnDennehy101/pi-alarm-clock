import 'package:flutter/material.dart';

import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';

/// The common timing values the segment timing dialog offers, keyed
/// by the label shown in the dropdown. A UX convenience, not a server
/// capability: the server accepts any positive duration, which the
/// custom entry covers.
const Map<String, int> _commonTimings = {
  '30 seconds': 30,
  '1 minute': 60,
  '2 minutes': 120,
  '5 minutes': 300,
};

/// The dropdown entry keeping the server's default timing for the
/// segment's view.
const String _defaultTiming = 'Default';

/// The dropdown entry that reveals the custom-seconds field.
const String _customTiming = 'Custom…';

/// The dialog editing one segment's timing: duration and refresh are
/// picked from common values or typed as custom seconds, each
/// optionally left at the view's default. A refresh without a
/// duration has no expression form, so the dialog refuses it and
/// says why instead of returning a segment that cannot save. It owns
/// its text controllers so they dispose with the dialog, not while
/// its exit animation still animates the fields. Invalid input keeps
/// the dialog open.
class SegmentTimingDialog extends StatefulWidget {
  const SegmentTimingDialog({super.key, required this.segment});

  /// The segment being edited; its stored timing prefills the pickers.
  final BoardPresetSegment segment;

  @override
  State<SegmentTimingDialog> createState() => _SegmentTimingDialogState();
}

class _SegmentTimingDialogState extends State<SegmentTimingDialog> {
  final _formKey = GlobalKey<FormState>();

  late String _durationChoice = _choiceFor(widget.segment.durationSeconds);
  late String _refreshChoice = _choiceFor(widget.segment.refreshSeconds);
  late final TextEditingController _durationCustom = TextEditingController(
    text: '${widget.segment.durationSeconds ?? ''}',
  );
  late final TextEditingController _refreshCustom = TextEditingController(
    text: '${widget.segment.refreshSeconds ?? ''}',
  );

  /// The cross-field rejection shown in the dialog: a refresh needs a
  /// duration to ride along with.
  String? _crossFieldError;

  @override
  void dispose() {
    _durationCustom.dispose();
    _refreshCustom.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text('Timing for ${widget.segment.view}'),
      content: Form(
        key: _formKey,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            _buildPicker(
              'Duration',
              _durationChoice,
              _durationCustom,
              (choice) => setState(() {
                _durationChoice = choice;
                _crossFieldError = null;
              }),
            ),
            const SizedBox(height: 12),
            _buildPicker(
              'Refresh',
              _refreshChoice,
              _refreshCustom,
              (choice) => setState(() {
                _refreshChoice = choice;
                _crossFieldError = null;
              }),
            ),
            if (_crossFieldError != null)
              Padding(
                padding: const EdgeInsets.only(top: 12),
                child: Text(
                  _crossFieldError!,
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        FilledButton(onPressed: _save, child: const Text('Save')),
      ],
    );
  }

  /// Builds one timing's dropdown, plus the custom-seconds field it
  /// reveals when [_customTiming] is selected.
  Widget _buildPicker(
    String label,
    String choice,
    TextEditingController customController,
    ValueChanged<String> onChoiceChanged,
  ) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        DropdownButtonFormField<String>(
          initialValue: choice,
          decoration: InputDecoration(labelText: label),
          items: [
            const DropdownMenuItem<String>(
              value: _defaultTiming,
              child: Text(_defaultTiming),
            ),
            for (final entry in _commonTimings.entries)
              DropdownMenuItem<String>(
                value: entry.key,
                child: Text(entry.key),
              ),
            const DropdownMenuItem<String>(
              value: _customTiming,
              child: Text(_customTiming),
            ),
          ],
          onChanged: (value) {
            if (value != null) onChoiceChanged(value);
          },
        ),
        if (choice == _customTiming)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: TextFormField(
              controller: customController,
              keyboardType: TextInputType.number,
              decoration: InputDecoration(labelText: '$label (seconds)'),
              validator: _validateCustomSeconds,
            ),
          ),
      ],
    );
  }

  /// The custom field's gate: a whole number of seconds above zero.
  String? _validateCustomSeconds(String? value) {
    final seconds = int.tryParse(value?.trim() ?? '');
    if (seconds == null || seconds <= 0) {
      return 'Enter a whole number of seconds above 0';
    }
    return null;
  }

  void _save() {
    if (!_formKey.currentState!.validate()) return;

    final duration = _secondsFor(_durationChoice, _durationCustom.text);
    final refresh = _secondsFor(_refreshChoice, _refreshCustom.text);

    // The grammar places refresh after duration, so a refresh with no
    // duration has no expression form — explain instead of saving a
    // segment the server would refuse.
    if (refresh != null && duration == null) {
      setState(
        () => _crossFieldError =
            'A refresh needs a duration — pick one instead of Default.',
      );
      return;
    }

    Navigator.pop(
      context,
      BoardPresetSegment(
        view: widget.segment.view,
        durationSeconds: duration,
        refreshSeconds: refresh,
      ),
    );
  }

  /// The seconds [choice] stands for, or null for the view's default.
  int? _secondsFor(String choice, String customText) {
    if (choice == _defaultTiming) return null;
    if (choice == _customTiming) return int.parse(customText.trim());
    return _commonTimings[choice];
  }

  /// The dropdown choice [seconds] starts on: Default, its common
  /// label, or Custom for a stored value no common value matches.
  static String _choiceFor(int? seconds) {
    if (seconds == null) return _defaultTiming;
    for (final entry in _commonTimings.entries) {
      if (entry.value == seconds) return entry.key;
    }
    return _customTiming;
  }
}
