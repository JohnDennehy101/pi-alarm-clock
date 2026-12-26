import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/models/alarm_stop_target.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/user_message.dart';

/// The firing-alarm panel: while an alarm fires, this renders above
/// the home dashboard instead of replacing it — the dashboard stays
/// visible beneath the panel and the other tabs stay usable. The
/// panel shows the alarm's name and time, one dominant full-width
/// stop control, and expandable per-service rows so a single service
/// can be stopped on its own. The controller decides when the panel
/// ends (every controlled service stopped); this widget only presents
/// and gives the haptic feedback. One tap stops everything, and each
/// failed service's stop is reported without hiding the others. The
/// panel chrome uses the primaryContainer roles; error colors are
/// reserved for per-service failures.
class FiringAlarmPanel extends StatefulWidget {
  const FiringAlarmPanel({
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

  /// The last caught error from stopping [target]'s service, mapped
  /// to a friendly sentence by [userMessage].
  final Object? Function(AlarmStopTarget target) targetError;
  final String? alarmName;
  final String? alarmTime;
  final bool isStopping;

  /// One entry per service whose composed stop failed during the
  /// last stop-all: the service's label and the caught error.
  final List<({String label, Object error})> stopErrors;

  @override
  State<FiringAlarmPanel> createState() => _FiringAlarmPanelState();
}

class _FiringAlarmPanelState extends State<FiringAlarmPanel> {
  bool _expanded = false;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;

    return Container(
      width: double.infinity,
      color: colors.primaryContainer,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(24, 24, 24, 24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Icon(
                  Icons.alarm_on,
                  size: 28,
                  color: colors.onPrimaryContainer,
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    widget.alarmTime == null
                        ? 'ALARM FIRING'
                        : 'ALARM FIRING — ${widget.alarmTime}',
                    style: theme.textTheme.labelLarge?.copyWith(
                      color: colors.onPrimaryContainer,
                      fontWeight: FontWeight.w600,
                      letterSpacing: 1,
                    ),
                  ),
                ),
              ],
            ),
            if (widget.alarmName != null) ...[
              const SizedBox(height: 12),
              Text(
                widget.alarmName!,
                style: theme.textTheme.headlineMedium?.copyWith(
                  color: colors.onPrimaryContainer,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
            const SizedBox(height: 32),
            // The stop control is the dominant element: full-width
            // and tall enough to hit mid-scroll, half asleep. It
            // takes the primary fill because a default FilledButton
            // would sit on the panel's own primaryContainer fill and
            // lose its dominance.
            FilledButton.icon(
              onPressed: widget.isStopping ? null : _stop,
              style: FilledButton.styleFrom(
                backgroundColor: colors.primary,
                foregroundColor: colors.onPrimary,
                minimumSize: const Size.fromHeight(64),
              ),
              icon: widget.isStopping
                  ? const SizedBox(
                      width: 24,
                      height: 24,
                      child: CircularProgressIndicator(strokeWidth: 2.5),
                    )
                  : const Icon(Icons.stop, size: 28),
              label: Text(
                widget.isStopping ? 'Stopping…' : 'Stop alarm',
                style: theme.textTheme.titleMedium,
              ),
            ),
            if (widget.stopTargets.isNotEmpty) ...[
              const SizedBox(height: 8),
              TextButton(
                onPressed: () => setState(() => _expanded = !_expanded),
                child: Text(
                  _expanded ? 'Hide services' : 'Stop individual services',
                  style: TextStyle(color: colors.onPrimaryContainer),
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
              for (final failure in widget.stopErrors)
                Text(
                  '${failure.label}: ${userMessage(failure.error)}',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: colors.error,
                  ),
                ),
            ],
          ],
        ),
      ),
    );
  }

  /// Stops every controlled service; the haptic fires as the stop
  /// calls dispatch, so the stop registers without looking at the
  /// screen, gated by the device's master haptics switch.
  void _stop() {
    context.haptic(HapticFeedback.mediumImpact);
    widget.onStop();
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

  /// The caught error from this service's last stop attempt, if
  /// any; mapped to a friendly sentence by [userMessage].
  final Object? error;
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
                    color: colors.onPrimaryContainer,
                  ),
                ),
              ),
              if (isStopped)
                Row(
                  children: [
                    Icon(
                      Icons.check,
                      size: 16,
                      color: colors.onPrimaryContainer,
                    ),
                    const SizedBox(width: 4),
                    Text(
                      'Stopped',
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: colors.onPrimaryContainer,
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
                TextButton(
                  // The haptic fires as the stop call dispatches,
                  // gated by the master haptics switch.
                  onPressed: () {
                    context.haptic(HapticFeedback.mediumImpact);
                    onStop();
                  },
                  child: const Text('Stop'),
                ),
            ],
          ),
          if (error != null)
            Text(
              userMessage(error!),
              style: theme.textTheme.bodySmall?.copyWith(color: colors.error),
            ),
        ],
      ),
    );
  }
}
