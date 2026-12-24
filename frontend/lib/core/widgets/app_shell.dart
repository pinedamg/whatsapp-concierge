import 'package:flutter/foundation.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import '../constants/app_constants.dart';
import '../models/models.dart';
import '../theme/app_theme.dart';

class AppShell extends StatelessWidget {
  const AppShell({
    super.key,
    required this.currentLocation,
    required this.healthNotifier,
    required this.child,
  });

  final String currentLocation;
  final ValueListenable<SystemHealth?> healthNotifier;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final isSettings = currentLocation.startsWith(AppConstants.routeSettings);

    return Scaffold(
      appBar: AppBar(
        title: const Text(AppConstants.appName),
        actions: [
          TextButton.icon(
            onPressed: () => context.go(AppConstants.routeDash),
            icon: Icon(
              isSettings ? Icons.inbox_outlined : Icons.inbox_rounded,
              size: AppConstants.iconSizeMd,
            ),
            label: const Text('Dash'),
          ),
          TextButton.icon(
            onPressed: () => context.go(AppConstants.routeSettings),
            icon: Icon(
              isSettings ? Icons.settings_rounded : Icons.settings_outlined,
              size: AppConstants.iconSizeMd,
            ),
            label: const Text('Settings'),
          ),
          const SizedBox(width: AppConstants.spaceSm),
          ValueListenableBuilder<SystemHealth?>(
            valueListenable: healthNotifier,
            builder: (context, health, _) => _HealthBadge(health: health),
          ),
          const SizedBox(width: AppConstants.spaceMd),
        ],
      ),
      body: Column(
        children: [
          ValueListenableBuilder<SystemHealth?>(
            valueListenable: healthNotifier,
            builder: (context, health, _) {
              if (health == null || health.isWahaConnected) {
                return const SizedBox.shrink();
              }
              return Material(
                color: AppTheme.errorColor,
                child: InkWell(
                  onTap: () => context.push(AppConstants.routeConnections),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: AppConstants.spaceLg,
                      vertical: AppConstants.spaceSm,
                    ),
                    child: Row(
                      children: [
                        const Icon(
                          Icons.link_off_rounded,
                          color: Colors.white,
                          size: AppConstants.iconSizeMd,
                        ),
                        const SizedBox(width: AppConstants.spaceSm),
                        const Expanded(
                          child: Text(
                            'WhatsApp desconectado. Tocá para escanear el QR.',
                            style: TextStyle(color: Colors.white),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              );
            },
          ),
          Expanded(child: child),
        ],
      ),
    );
  }
}

class _HealthBadge extends StatelessWidget {
  const _HealthBadge({required this.health});

  final SystemHealth? health;

  @override
  Widget build(BuildContext context) {
    final (label, color) = switch (health) {
      null => ('Atención', AppTheme.warningColor),
      final h when !h.isWahaConnected => ('Desconectado', AppTheme.errorColor),
      final h when h.hasWarning => ('Atención', AppTheme.warningColor),
      _ => ('Conectado', AppTheme.successColor),
    };

    return InkWell(
      borderRadius: BorderRadius.circular(AppConstants.radiusPill),
      onTap: () => context.push(AppConstants.routeConnections),
      child: Padding(
        padding: const EdgeInsets.symmetric(
          horizontal: AppConstants.spaceSm,
          vertical: AppConstants.spaceXs,
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: AppConstants.statusDotSize,
              height: AppConstants.statusDotSize,
              decoration: BoxDecoration(color: color, shape: BoxShape.circle),
            ),
            const SizedBox(width: AppConstants.spaceXs),
            Text(
              label,
              style: Theme.of(context).textTheme.labelSmall,
            ),
          ],
        ),
      ),
    );
  }
}
