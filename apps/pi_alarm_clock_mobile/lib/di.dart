import 'package:kiwi/kiwi.dart';
import 'package:pi_alarm_clock_mobile/app/navigation/app_navigator.dart';
import 'package:pi_alarm_clock_mobile/app/navigation/unauthorized_handler.dart';
import 'package:pi_alarm_clock_mobile/app/startup/infra/startup_api_service.dart';
import 'package:pi_alarm_clock_mobile/app/startup/infra/startup_device_discovery_service.dart';
import 'package:pi_alarm_clock_mobile/app/startup/interfaces/startup_api.dart';
import 'package:pi_alarm_clock_mobile/app/startup/interfaces/startup_device_discovery.dart';
import 'package:pi_alarm_clock_mobile/app/startup/startup_service.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/alarm_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/application/device_options_controller.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/infra/alarm_repository.dart';
import 'package:pi_alarm_clock_mobile/features/alarms/domain/interfaces/alarm_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/application/board_controller.dart';
import 'package:pi_alarm_clock_mobile/features/board/domain/interfaces/board_api.dart';
import 'package:pi_alarm_clock_mobile/features/board/infra/board_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/calendar_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/application/media_controller.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/calendar_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/domain/interfaces/media_api.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/infra/calendar_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/calendar/infra/media_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/devices/domain/interfaces/devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/devices/infra/devices_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/haptics/application/haptics_controller.dart';
import 'package:pi_alarm_clock_mobile/features/home/application/home_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/application/services_controller.dart';
import 'package:pi_alarm_clock_mobile/features/services/domain/interfaces/services_api.dart';
import 'package:pi_alarm_clock_mobile/features/services/infra/services_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/home/domain/interfaces/home_api.dart';
import 'package:pi_alarm_clock_mobile/features/home/infra/home_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/domain/interfaces/pairing_api.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/infra/pairing_api_service.dart';
import 'package:pi_alarm_clock_mobile/features/pairing/pairing_service.dart';
import 'package:pi_alarm_clock_mobile/features/settings/application/paired_devices_controller.dart';
import 'package:pi_alarm_clock_mobile/features/settings/domain/interfaces/paired_devices_api.dart';
import 'package:pi_alarm_clock_mobile/features/settings/infra/paired_devices_api_service.dart';
import 'package:pi_alarm_clock_mobile/services/api/api_client.dart';
import 'package:pi_alarm_clock_mobile/services/device_discovery/device_discovery_service.dart';
import 'package:pi_alarm_clock_mobile/widgets/shared/verify_server_dialog.dart';

final KiwiContainer _container = KiwiContainer();

void setupDependencies({required HapticsController hapticsController}) {
  // The haptics state is created in main.dart (its master switch reads
  // before the first frame) and registered here so the controllers
  // that dispatch haptics resolve the same instance the UI reads.
  _container.registerInstance(hapticsController);

  final apiClient = ApiClient()
    ..fingerprintVerifier = (fingerprint, {required identityChanged}) async {
      final context = AppNavigator.context;
      if (context == null) return false;

      return showVerifyServerDialog(
        context,
        fingerprint: fingerprint,
        identityChanged: identityChanged,
      );
    };

  _container.registerInstance(apiClient);

  _container.registerFactory<DeviceDiscoveryService>(
    (c) => DeviceDiscoveryService(),
  );

  _container.registerFactory<StartupDeviceDiscovery>(
    (c) => StartupDeviceDiscoveryService(c.resolve<DeviceDiscoveryService>()),
  );

  _container.registerFactory<StartupApi>(
    (c) => StartupApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<StartupService>(
    (c) => StartupService(
      discovery: c.resolve<StartupDeviceDiscovery>(),
      api: c.resolve<StartupApi>(),
    ),
  );

  _container.registerFactory<PairingApi>(
    (c) => PairingApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<PairingService>(
    (c) => PairingService(api: c.resolve<PairingApi>()),
  );

  _container.registerFactory<HomeApi>(
    (c) => HomeApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<HomeController>(
    (c) => HomeController(
      c.resolve<HomeApi>(),
      c.resolve<AlarmApi>(),
      c.resolve<ServicesApi>(),
      c.resolve<DevicesApi>(),
      hapticsController: c.resolve<HapticsController>(),
    ),
  );

  _container.registerFactory<AlarmApi>(
    (c) => AlarmApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<AlarmRepository>(
    (c) => AlarmRepository(api: c.resolve<AlarmApi>()),
  );

  _container.registerFactory<AlarmController>(
    (c) => AlarmController(c.resolve<AlarmRepository>()),
  );

  _container.registerFactory<DeviceOptionsController>(
    (c) =>
        DeviceOptionsController(c.resolve<DevicesApi>(), c.resolve<BoardApi>()),
  );

  _container.registerFactory<DevicesApi>(
    (c) => DevicesApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<BoardApi>(
    (c) => BoardApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<BoardController>(
    (c) => BoardController(c.resolve<BoardApi>()),
  );

  _container.registerFactory<CalendarApi>(
    (c) => CalendarApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<CalendarController>(
    (c) => CalendarController(c.resolve<CalendarApi>()),
  );

  _container.registerFactory<MediaApi>(
    (c) => MediaApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<MediaController>(
    (c) => MediaController(c.resolve<MediaApi>()),
  );

  _container.registerFactory<ServicesApi>(
    (c) => ServicesApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<ServicesController>(
    (c) => ServicesController(c.resolve<ServicesApi>()),
  );

  _container.registerFactory<PairedDevicesApi>(
    (c) => PairedDevicesApiService(c.resolve<ApiClient>()),
  );

  _container.registerFactory<PairedDevicesController>(
    (c) => PairedDevicesController(
      c.resolve<PairedDevicesApi>(),
      c.resolve<ApiClient>().readDeviceId,
      onUnauthorized: UnauthorizedHandler(c.resolve<ApiClient>()).handle,
    ),
  );
}

T resolve<T>() => _container.resolve<T>();
