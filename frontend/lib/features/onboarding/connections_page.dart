import 'dart:convert';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import '../../core/repositories/config_repository.dart';
import '../../core/theme/app_theme.dart';

class ConnectionsPage extends StatefulWidget {
  const ConnectionsPage({super.key, required this.configRepository});

  final ConfigRepository configRepository;

  @override
  State<ConnectionsPage> createState() => _ConnectionsPageState();
}

class _ConnectionsPageState extends State<ConnectionsPage> {
  SystemHealth? _health;
  WahaQrDto? _qr;
  String? _calendarUrl;
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final health = await widget.configRepository.getHealth();
      WahaQrDto? qr;
      if (!health.isWahaConnected) {
        qr = await widget.configRepository.getWahaQr();
      }
      if (!mounted) return;
      setState(() {
        _health = health;
        _qr = qr;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString();
        _loading = false;
      });
    }
  }

  Future<void> _refreshQr() async {
    try {
      final qr = await widget.configRepository.getWahaQr();
      if (!mounted) return;
      setState(() => _qr = qr);
      if (qr.isConnected) await _load();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(e.toString())),
      );
    }
  }

  Future<void> _relinkCalendar() async {
    try {
      final url = await widget.configRepository.getCalendarAuthUrl();
      if (!mounted) return;
      setState(() => _calendarUrl = url);
      if (url.isNotEmpty) {
        await launchUrl(
          Uri.parse(url),
          mode: LaunchMode.externalApplication,
        );
      }
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(e.toString())),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_error!),
            const SizedBox(height: AppConstants.spaceMd),
            FilledButton(onPressed: _load, child: const Text('Reintentar')),
          ],
        ),
      );
    }

    final health = _health!;
    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: AppConstants.maxContentWidth),
        child: ListView(
          padding: const EdgeInsets.all(AppConstants.spaceLg),
          children: [
            Text('Conexiones', style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: AppConstants.spaceLg),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(AppConstants.spaceLg),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Icon(
                          Icons.circle,
                          size: AppConstants.statusDotSize,
                          color: health.isWahaConnected
                              ? AppTheme.successColor
                              : AppTheme.errorColor,
                        ),
                        const SizedBox(width: AppConstants.spaceSm),
                        Text(
                          health.isWahaConnected
                              ? 'WhatsApp: Conectado'
                              : 'WhatsApp: Desconectado',
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                      ],
                    ),
                    if (!health.isWahaConnected) ...[
                      const SizedBox(height: AppConstants.spaceMd),
                      if (_qr != null && _qr!.qrBase64.isNotEmpty)
                        Image.memory(
                          base64Decode(_qr!.qrBase64),
                          width: AppConstants.qrSize,
                          height: AppConstants.qrSize,
                        ),
                      const SizedBox(height: AppConstants.spaceSm),
                      OutlinedButton.icon(
                        onPressed: _refreshQr,
                        icon: const Icon(Icons.qr_code_rounded),
                        label: const Text('Generar nuevo QR'),
                      ),
                    ],
                  ],
                ),
              ),
            ),
            const SizedBox(height: AppConstants.spaceMd),
            Card(
              child: ListTile(
                leading: Icon(
                  Icons.calendar_today_outlined,
                  color: health.isCalendarLinked
                      ? AppTheme.successColor
                      : AppTheme.warningColor,
                ),
                title: const Text('Google Calendar'),
                subtitle: Text(
                  health.isCalendarLinked
                      ? 'Vinculado'
                      : (health.calendar.status == 'expired'
                          ? 'Atención: sesión vencida'
                          : 'Sin vincular (opcional)'),
                ),
                trailing: TextButton(
                  onPressed: _relinkCalendar,
                  child: const Text('Re-vincular Google'),
                ),
              ),
            ),
            if (_calendarUrl != null && _calendarUrl!.isNotEmpty) ...[
              const SizedBox(height: AppConstants.spaceSm),
              OutlinedButton.icon(
                onPressed: () => launchUrl(
                  Uri.parse(_calendarUrl!),
                  mode: LaunchMode.externalApplication,
                ),
                icon: const Icon(Icons.open_in_new_rounded),
                label: const Text('Abrir enlace de Google'),
              ),
              Padding(
                padding: const EdgeInsets.only(top: AppConstants.spaceXs),
                child: SelectableText(
                  _calendarUrl!,
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ),
            ],
            const SizedBox(height: AppConstants.spaceMd),
            Card(
              child: ListTile(
                leading: Icon(
                  Icons.auto_awesome_outlined,
                  color: health.isLlmOk
                      ? AppTheme.successColor
                      : AppTheme.warningColor,
                ),
                title: const Text('Proveedor de IA'),
                subtitle: Text(
                  health.isLlmOk
                      ? '${health.llm.provider ?? ''} · ${health.llm.model ?? ''}'
                      : 'Atención: revisar API Key',
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
