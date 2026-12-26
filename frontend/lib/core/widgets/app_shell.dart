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

  bool get _isSettings => currentLocation.startsWith(AppConstants.routeSettings);
  bool get _isInspector => currentLocation.contains('/inspector');
  bool get _isSubRoute =>
      currentLocation == AppConstants.routeConnections ||
      currentLocation == AppConstants.routeAudit ||
      _isInspector;

  int get _selectedIndex => _isSettings ? 1 : 0;

  void _onDestinationSelected(BuildContext context, int index) {
    if (index == 0) {
      context.go(AppConstants.routeDash);
    } else {
      context.go(AppConstants.routeSettings);
    }
  }

  String _titleForLocation() {
    if (currentLocation == AppConstants.routeConnections) return 'Conexiones';
    if (currentLocation == AppConstants.routeAudit) return 'Auditoría y memoria';
    if (_isSettings) return 'Ajustes';
    return AppConstants.appName;
  }

  @override
  Widget build(BuildContext context) {
    final isDesktop =
        MediaQuery.sizeOf(context).width >= AppConstants.desktopBreakpoint;

    final bodyWithBanner = Column(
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
                    children: const [
                      Icon(
                        Icons.link_off_rounded,
                        color: Colors.white,
                        size: AppConstants.iconSizeMd,
                      ),
                      SizedBox(width: AppConstants.spaceSm),
                      Expanded(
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
    );

    final showAppBar = !_isInspector;

    return Scaffold(
      appBar: showAppBar
          ? AppBar(
              leading: _isSubRoute
                  ? IconButton(
                      icon: const Icon(Icons.arrow_back_rounded),
                      onPressed: () {
                        if (context.canPop()) {
                          context.pop();
                        } else {
                          context.go(AppConstants.routeSettings);
                        }
                      },
                    )
                  : null,
              title: Text(_titleForLocation()),
              actions: [
                ValueListenableBuilder<SystemHealth?>(
                  valueListenable: healthNotifier,
                  builder: (context, health, _) =>
                      _HealthBadge(health: health),
                ),
                const SizedBox(width: AppConstants.spaceMd),
              ],
            )
          : null,
      body: isDesktop && !_isInspector
          ? Row(
              children: [
                NavigationRail(
                  selectedIndex: _selectedIndex,
                  onDestinationSelected: (i) =>
                      _onDestinationSelected(context, i),
                  labelType: NavigationRailLabelType.all,
                  destinations: const [
                    NavigationRailDestination(
                      icon: Icon(Icons.inbox_outlined),
                      selectedIcon: Icon(Icons.inbox_rounded),
                      label: Text('Dash'),
                    ),
                    NavigationRailDestination(
                      icon: Icon(Icons.settings_outlined),
                      selectedIcon: Icon(Icons.settings_rounded),
                      label: Text('Ajustes'),
                    ),
                  ],
                ),
                const VerticalDivider(width: 1),
                Expanded(child: bodyWithBanner),
              ],
            )
          : bodyWithBanner,
      bottomNavigationBar: (!isDesktop && !_isSubRoute)
          ? NavigationBar(
              selectedIndex: _selectedIndex,
              onDestinationSelected: (i) =>
                  _onDestinationSelected(context, i),
              destinations: const [
                NavigationDestination(
                  icon: Icon(Icons.inbox_outlined),
                  selectedIcon: Icon(Icons.inbox_rounded),
                  label: 'Dash',
                ),
                NavigationDestination(
                  icon: Icon(Icons.settings_outlined),
                  selectedIcon: Icon(Icons.settings_rounded),
                  label: 'Ajustes',
                ),
              ],
            )
          : null,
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
