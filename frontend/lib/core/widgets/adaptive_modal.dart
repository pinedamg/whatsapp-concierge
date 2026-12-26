import 'package:material_ui/material_ui.dart';
import '../constants/app_constants.dart';

/// Shows a Material 3 modal bottom sheet on mobile (<600px) and an AlertDialog on desktop (>=600px).
Future<T?> showAdaptiveModal<T>({
  required BuildContext context,
  required String title,
  required Widget Function(BuildContext ctx) builder,
  List<Widget> Function(BuildContext ctx)? actionsBuilder,
}) {
  final isDesktop =
      MediaQuery.sizeOf(context).width >= AppConstants.desktopBreakpoint;

  if (isDesktop) {
    return showDialog<T>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(title),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 540),
          child: SingleChildScrollView(child: builder(ctx)),
        ),
        actions: actionsBuilder?.call(ctx),
      ),
    );
  }

  return showModalBottomSheet<T>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    showDragHandle: true,
    builder: (ctx) => Padding(
      padding: EdgeInsets.only(
        left: AppConstants.spaceLg,
        right: AppConstants.spaceLg,
        bottom: MediaQuery.viewInsetsOf(ctx).bottom + AppConstants.spaceLg,
      ),
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.sizeOf(ctx).height * 0.85,
        ),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      title,
                      style: Theme.of(ctx).textTheme.titleLarge,
                    ),
                  ),
                  IconButton(
                    icon: const Icon(Icons.close_rounded),
                    onPressed: () => Navigator.pop(ctx),
                  ),
                ],
              ),
              const SizedBox(height: AppConstants.spaceMd),
              builder(ctx),
              if (actionsBuilder != null) ...[
                const SizedBox(height: AppConstants.spaceLg),
                Wrap(
                  alignment: WrapAlignment.end,
                  spacing: AppConstants.spaceSm,
                  runSpacing: AppConstants.spaceSm,
                  children: actionsBuilder(ctx),
                ),
              ],
            ],
          ),
        ),
      ),
    ),
  );
}
