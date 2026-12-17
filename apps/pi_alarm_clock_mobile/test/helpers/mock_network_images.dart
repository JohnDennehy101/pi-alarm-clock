import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/painting.dart';

/// A transparent 1x1 PNG: the smallest payload a successful network
/// image fetch can hand to the decoder.
final Uint8List _transparentPng = Uint8List.fromList(
  base64Decode(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8'
    'z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  ),
);

/// Serves [debugNetworkImageHttpClientProvider] with a client that
/// answers every URL with a tiny valid PNG, except the URLs in
/// [failUrls], which get a 404 — so widget tests can drive
/// `Image.network`'s loaded and failed paths without a real network.
/// Pair it with [removeMockNetworkImages] (or use
/// [withMockNetworkImages], which does both around a test body).
void installMockNetworkImages({Set<String> failUrls = const {}}) {
  debugNetworkImageHttpClientProvider = () => _MockHttpClient(failUrls);
}

/// Clears the mock provider and the image cache, so a later test
/// never inherits an earlier test's fetched images.
void removeMockNetworkImages() {
  debugNetworkImageHttpClientProvider = null;
  PaintingBinding.instance.imageCache.clear();
  PaintingBinding.instance.imageCache.clearLiveImages();
}

/// Runs [body] with [installMockNetworkImages] in place and the mock
/// (and image cache) cleared afterwards.
Future<void> withMockNetworkImages(
  Future<void> Function() body, {
  Set<String> failUrls = const {},
}) async {
  installMockNetworkImages(failUrls: failUrls);

  try {
    await body();
  } finally {
    removeMockNetworkImages();
  }
}

class _MockHttpClient implements HttpClient {
  _MockHttpClient(this._failUrls);

  final Set<String> _failUrls;

  @override
  Future<HttpClientRequest> getUrl(Uri url) async =>
      _MockRequest(failing: _failUrls.contains(url.toString()));

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnsupportedError('Unexpected HttpClient call.');
}

class _MockRequest implements HttpClientRequest {
  _MockRequest({required this.failing});

  final bool failing;

  @override
  HttpHeaders get headers => _MockHeaders();

  @override
  Future<HttpClientResponse> close() async {
    if (failing) {
      return _MockResponse(statusCode: HttpStatus.notFound);
    }

    return _MockResponse(statusCode: HttpStatus.ok, content: [_transparentPng]);
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnsupportedError('Unexpected HttpClientRequest call.');
}

class _MockHeaders implements HttpHeaders {
  @override
  void add(String name, Object value, {bool preserveHeaderCase = false}) {}

  @override
  void set(String name, Object value, {bool preserveHeaderCase = false}) {}

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnsupportedError('Unexpected HttpHeaders call.');
}

class _MockResponse implements HttpClientResponse {
  _MockResponse({required this.statusCode, this.content = const []});

  @override
  final int statusCode;

  final List<List<int>> content;

  @override
  int get contentLength =>
      content.fold(0, (total, chunk) => total + chunk.length);

  @override
  HttpClientResponseCompressionState get compressionState =>
      HttpClientResponseCompressionState.notCompressed;

  @override
  StreamSubscription<List<int>> listen(
    void Function(List<int> event)? onData, {
    Function? onError,
    void Function()? onDone,
    bool? cancelOnError,
  }) => Stream<List<int>>.fromIterable(content).listen(
    onData,
    onError: onError,
    onDone: onDone,
    cancelOnError: cancelOnError,
  );

  @override
  Future<E> drain<E>([E? futureValue]) async => futureValue as E;

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnsupportedError('Unexpected HttpClientResponse call.');
}
