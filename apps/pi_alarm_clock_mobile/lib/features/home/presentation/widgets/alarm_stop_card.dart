import 'package:flutter/material.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/alarm_stop_target.dart';

/// Shown on the home screen while an alarm is firing: one tap stops
/// everything the alarm controls, and each failed service's stop is
/// reported without hiding the others. Expanding reveals one row per
/// service, so a single service can be stopped on its own.
class AlarmStopCard extends StatefulWidget {
  const AlarmStopCard({
    super.key,
    required this.onStop,
    required this.stopTargets,
    required this.onStopTarget,
    required this.isTargetStopping,
    required this.isTargetStopped,
    required this.targetError,
    this.alarmName,
    this.alarmTime,
    this.isStopping = false,
    this.stopErrors = const [],
  });

  final VoidCallback onStop;
  final List<AlarmStopTarget> stopTargets;
  final void Function(AlarmStopTarget target) onStopTarget;
  final bool Function(AlarmStopTarget target) isTargetStopping;
  final bool Function(AlarmStopTarget target) isTargetStopped;
  final String? Function(AlarmStopTarget target) targetError;
  final String? alarmName;
  final String? alarmTime;
  final bool isStopping;
  final List<String> stopErrors;

  @override
  State<AlarmStopCard> createState() => _AlarmStopCardState();
}

class _AlarmStopCardState extends State<AlarmStopCard> {
  bool _expanded = false;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;

    return Card(
      color: colors.errorContainer,
      elevation: 0,
      clipBehavior: Clip.antiAlias,
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Icon(Icons.alarm_on, color: colors.onErrorContainer, size: 20),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    widget.alarmTime == null
                        ? 'ALARM FIRING'
                        : 'ALARM FIRING — ${widget.alarmTime}',
                    style: theme.textTheme.labelMedium?.copyWith(
                      color: colors.onErrorContainer,
                      fontWeight: FontWeight.w600,
                      letterSpacing: 1,
                    ),
                  ),
                ),
              ],
            ),
            if (widget.alarmName != null) ...[
              const SizedBox(height: 8),
              Text(
                widget.alarmName!,
                style: theme.textTheme.titleMedium?.copyWith(
                  color: colors.onErrorContainer,
                ),
              ),
            ],
            const SizedBox(height: 12),
            FilledButton.icon(
              onPressed: widget.isStopping ? null : widget.onStop,
              icon: widget.isStopping
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.stop),
              label: Text(widget.isStopping ? 'Stopping…' : 'Stop alarm'),
            ),
            if (widget.stopTargets.isNotEmpty) ...[
              const SizedBox(height: 8),
              TextButton(
                onPressed: () => setState(() => _expanded = !_expanded),
                child: Text(
                  _expanded ? 'Hide services' : 'Stop individual services',
                  style: TextStyle(color: colors.onErrorContainer),
                ),
              ),
              if (_expanded)
                for (final target in widget.stopTargets)
                  _ServiceStopRow(
                    target: target,
                    isStopping:
                        widget.isStopping || widget.isTargetStopping(target),
                    isStopped: widget.isTargetStopped(target),
                    error: widget.targetError(target),
                    onStop: () => widget.onStopTarget(target),
                  ),
            ],
            if (widget.stopErrors.isNotEmpty) ...[
              const SizedBox(height: 12),
              for (final error in widget.stopErrors)
                Text(
                  error,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: colors.onErrorContainer,
                  ),
                ),
            ],
          ],
        ),
      ),
    );
  }
}

/// One service's row: a stop button while the service runs, its own
/// outcome or error once the stop call has finished.
class _ServiceStopRow extends StatelessWidget {
  const _ServiceStopRow({
    required this.target,
    required this.isStopping,
    required this.isStopped,
    required this.error,
    required this.onStop,
  });

  final AlarmStopTarget target;
  final bool isStopping;
  final bool isStopped;
  final String? error;
  final VoidCallback onStop;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;

    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  target.label,
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: colors.onErrorContainer,
                  ),
                ),
              ),
              if (isStopped)
                Row(
                  children: [
                    Icon(Icons.check, size: 16, color: colors.onErrorContainer),
                    const SizedBox(width: 4),
                    Text(
                      'Stopped',
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: colors.onErrorContainer,
                      ),
                    ),
                  ],
                )
              else if (isStopping)
                const SizedBox(
                  width: 16,
                  height: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              else
                TextButton(onPressed: onStop, child: const Text('Stop')),
            ],
          ),
          if (error != null)
            Text(
              error!,
              style: theme.textTheme.bodySmall?.copyWith(
                color: colors.onErrorContainer,
              ),
            ),
        ],
      ),
    );
  }
}
