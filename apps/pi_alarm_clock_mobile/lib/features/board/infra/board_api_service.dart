import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_list_response.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_preset_segment.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/models/board_timeline_response.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/api/server_error_exception.dart';

class BoardApiService implements BoardApi {
  BoardApiService(this._apiClient);

  final ApiClient _apiClient;

  @override
  Future<BoardTimelineResponse> getTimeline() async {
    final response = await _apiClient.get('/api/v1/board/timeline');

    return BoardTimelineResponse.fromJson(_parseObject(response));
  }

  @override
  Future<BoardTimelineResponse> updateTimelineView(
    String view, {
    int? durationSeconds,
    int? refreshSeconds,
  }) async {
    final response = await _apiClient.put(_viewPath(view), {
      // The server rejects a body with neither field, so only send
      // the ones the caller actually changed.
      'durationSeconds': ?durationSeconds,
      'refreshSeconds': ?refreshSeconds,
    });

    return BoardTimelineResponse.fromJson(_parseObject(response));
  }

  @override
  Future<BoardTimelineResponse> setTimelineOrder(List<String> views) async {
    final response = await _apiClient.put('/api/v1/board/timeline/order', {
      'order': views,
    });

    return BoardTimelineResponse.fromJson(_parseObject(response));
  }

  @override
  Future<BoardTimelineResponse> setTimelinePresetOrder(
    String presetName,
  ) async {
    // The order endpoint also accepts a preset name in place of the
    // view list.
    final response = await _apiClient.put('/api/v1/board/timeline/order', {
      'order': presetName,
    });

    return BoardTimelineResponse.fromJson(_parseObject(response));
  }

  @override
  Future<BoardTimelineResponse> setTimelineIntro(List<String> intro) async {
    final response = await _apiClient.put('/api/v1/board/timeline/intro', {
      'intro': intro,
    });

    return BoardTimelineResponse.fromJson(_parseObject(response));
  }

  @override
  Future<BoardPresetListResponse> listPresets() async {
    final response = await _apiClient.get('/api/v1/board/timeline/presets');

    return BoardPresetListResponse.fromJson(_parseObject(response));
  }

  @override
  Future<BoardPreset> createPreset(
    String name,
    List<BoardPresetSegment> segments,
  ) async {
    final response = await _apiClient.post('/api/v1/board/timeline/presets', {
      'name': name,
      'order': _expressions(segments),
    });

    return BoardPreset.fromJson(_parseObject(response));
  }

  @override
  Future<BoardPreset> getPreset(String name) async {
    final response = await _apiClient.get(_presetPath(name));

    return BoardPreset.fromJson(_parseObject(response));
  }

  @override
  Future<BoardPreset> updatePreset(
    String name,
    List<BoardPresetSegment> segments,
  ) async {
    final response = await _apiClient.put(_presetPath(name), {
      'order': _expressions(segments),
    });

    return BoardPreset.fromJson(_parseObject(response));
  }

  @override
  Future<void> deletePreset(String name) async {
    final response = await _apiClient.delete(_presetPath(name));

    // A successful delete answers 204 with no body, so there is
    // nothing to parse.
    _ensureOk(response);
  }

  /// Serializes each segment through the view expression grammar the
  /// preset endpoints post.
  List<String> _expressions(List<BoardPresetSegment> segments) =>
      segments.map((segment) => segment.toExpression()).toList();

  String _viewPath(String view) {
    final encodedView = Uri.encodeComponent(view);

    return '/api/v1/board/timeline/views/$encodedView';
  }

  String _presetPath(String name) {
    final encodedName = Uri.encodeComponent(name);

    return '/api/v1/board/timeline/presets/$encodedName';
  }

  void _ensureOk(http.Response response) {
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ServerErrorException.fromResponse(response);
    }
  }

  Map<String, dynamic> _parseObject(http.Response response) {
    _ensureOk(response);

    final decoded = jsonDecode(response.body);

    if (decoded is! Map<String, dynamic>) {
      throw const FormatException(
        'Expected the API response to be a JSON object.',
      );
    }

    return decoded;
  }
}
