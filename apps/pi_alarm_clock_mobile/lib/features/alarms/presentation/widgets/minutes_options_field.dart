import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// One field that sets a minute count: a dropdown of the offered
/// options, and picking "Custom…" turns the same field into a
/// digits-only text input carrying a suffix menu for switching back
/// to an option. A stored value outside the options starts the field
/// in that editable mode showing the value, so it stays visible and
/// saves back unchanged.
class MinutesOptionsField extends StatefulWidget {
  const MinutesOptionsField({
    super.key,
    required this.label,
    required this.options,
    required this.value,
    required this.onChanged,
  });

  /// Dropdown entry standing for a hand-typed custom value rather
  /// than one picked from the offered options. Not a valid minute
  /// count, so a stored value can never resolve to it by accident.
  static const customValue = '__custom__';

  final String label;

  final List<int> options;

  final int value;
  final ValueChanged<int> onChanged;

  @override
  State<MinutesOptionsField> createState() => _MinutesOptionsFieldState();
}

class _MinutesOptionsFieldState extends State<MinutesOptionsField> {
  /// True once the user picked the custom entry or typed into an
  /// out-of-options value; the field stays in editable mode until an
  /// offered option is picked again.
  bool _customPicked = false;

  final FocusNode _customFocusNode = FocusNode();

  bool get _isCustom => _customPicked || !widget.options.contains(widget.value);

  @override
  void dispose() {
    _customFocusNode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (!_isCustom) {
      return DropdownButtonFormField<String>(
        initialValue: '${widget.value}',
        decoration: InputDecoration(
          labelText: widget.label,
          border: const OutlineInputBorder(),
        ),
        items: [
          for (final option in widget.options)
            DropdownMenuItem<String>(value: '$option', child: Text('$option')),
          const DropdownMenuItem<String>(
            value: MinutesOptionsField.customValue,
            child: Text('Custom…'),
          ),
        ],
        onChanged: (selected) {
          if (selected == null) return;
          final minutes = int.tryParse(selected);
          if (minutes == null) {
            setState(() => _customPicked = true);
            // The text field mounts on the next frame; requesting
            // focus once it is attached opens the keyboard right away.
            WidgetsBinding.instance.addPostFrameCallback((_) {
              _customFocusNode.requestFocus();
            });
          } else {
            widget.onChanged(minutes);
          }
        },
      );
    }

    return TextFormField(
      focusNode: _customFocusNode,
      initialValue: '${widget.value}',
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      decoration: InputDecoration(
        labelText: widget.label,
        border: const OutlineInputBorder(),
        suffixIcon: PopupMenuButton<String>(
          icon: const Icon(Icons.arrow_drop_down),
          onSelected: (selected) {
            final minutes = int.tryParse(selected);
            if (minutes == null) return;
            setState(() => _customPicked = false);
            widget.onChanged(minutes);
          },
          itemBuilder: (context) => [
            for (final option in widget.options)
              PopupMenuItem<String>(value: '$option', child: Text('$option')),
          ],
        ),
      ),
      onChanged: (text) {
        // Latch editable mode: an intermediate typed value that
        // happens to land inside the options (7 -> 1 on the way to
        // 12) must not swap the field to a dropdown mid-edit.
        _customPicked = true;
        widget.onChanged(int.tryParse(text) ?? 0);
      },
    );
  }
}
