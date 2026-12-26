import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import 'dash_cubit.dart';
import 'dash_labels.dart';
import 'dash_state.dart';
import 'widgets/approval_card.dart';
import 'widgets/category_empty_state.dart';
import 'widgets/edit_approval_sheet.dart';
import 'widgets/thread_card.dart';

class DashPage extends StatefulWidget {
  const DashPage({super.key, this.highlightId});

  final String? highlightId;

  @override
  State<DashPage> createState() => _DashPageState();
}

class _DashPageState extends State<DashPage> {
  String? _lastUndoIdShown;

  @override
  void initState() {
    super.initState();
    context.read<DashCubit>().loadInitial(highlightId: widget.highlightId);
  }

  @override
  void didUpdateWidget(covariant DashPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.highlightId != null &&
        widget.highlightId != oldWidget.highlightId) {
      context.read<DashCubit>().refreshPending(highlightId: widget.highlightId);
    }
  }

  void _listenSideEffects(BuildContext context, DashState state) {
    final messenger = ScaffoldMessenger.of(context);
    final cubit = context.read<DashCubit>();

    final undoCard = state.lastUndoCard;
    if (undoCard != null && undoCard.id != _lastUndoIdShown) {
      _lastUndoIdShown = undoCard.id;
      messenger.hideCurrentSnackBar();
      messenger.showSnackBar(
        SnackBar(
          duration: AppConstants.undoWindowDuration,
          content: Text('Aprobado: ${undoCard.title}'),
          action: SnackBarAction(
            label: 'Deshacer',
            onPressed: () => cubit.undo(undoCard.id),
          ),
        ),
      );
    } else if (undoCard == null) {
      _lastUndoIdShown = null;
    }

    if (state.undoConflictMessage != null) {
      messenger.hideCurrentSnackBar();
      messenger.showSnackBar(
        SnackBar(content: Text(state.undoConflictMessage!)),
      );
      cubit.clearTransientMessages();
    } else if (state.errorMessage != null) {
      messenger.hideCurrentSnackBar();
      messenger.showSnackBar(SnackBar(content: Text(state.errorMessage!)));
      cubit.clearTransientMessages();
    } else if (state.feedbackMessage != null) {
      messenger.hideCurrentSnackBar();
      messenger.showSnackBar(SnackBar(content: Text(state.feedbackMessage!)));
      cubit.clearTransientMessages();
    }
  }

  Future<void> _openEdit(BuildContext context, ApprovalCardDto card) async {
    final updated = await showEditApprovalDialog(context: context, card: card);
    if (updated != null && context.mounted) {
      await context.read<DashCubit>().editAndApprove(card.id, updated);
    }
  }

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<DashCubit, DashState>(
      listener: _listenSideEffects,
      builder: (context, state) {
        final cubit = context.read<DashCubit>();
        return Column(
          children: [
            _CategoryChipBar(state: state, onSelect: cubit.selectTab),
            if (state.selectedCategoryId != null)
              Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: AppConstants.spaceLg,
                  vertical: AppConstants.spaceXs,
                ),
                child: Row(
                  children: [
                    FilterChip(
                      selected: state.unreadOnly,
                      label: const Text('Solo no leídos'),
                      onSelected: cubit.toggleUnreadOnly,
                    ),
                  ],
                ),
              ),
            Expanded(
              child: state.isLoading
                  ? const Center(child: CircularProgressIndicator())
                  : state.selectedCategoryId == null
                      ? _PendingList(
                          state: state,
                          onEdit: (card) => _openEdit(context, card),
                        )
                      : _CategoryFeed(state: state),
            ),
          ],
        );
      },
    );
  }
}

class _CategoryChipBar extends StatelessWidget {
  const _CategoryChipBar({required this.state, required this.onSelect});

  final DashState state;
  final void Function(String? categoryId) onSelect;

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      padding: const EdgeInsets.symmetric(
        horizontal: AppConstants.spaceLg,
        vertical: AppConstants.spaceSm,
      ),
      child: Row(
        children: [
          ChoiceChip(
            selected: state.selectedCategoryId == null,
            label: Text('Pendientes (${state.pendingCount})'),
            onSelected: (_) => onSelect(null),
          ),
          for (final category in state.categories) ...[
            const SizedBox(width: AppConstants.spaceSm),
            ChoiceChip(
              selected: state.selectedCategoryId == category.id,
              label: Text(category.name),
              onSelected: (_) => onSelect(category.id),
            ),
          ],
        ],
      ),
    );
  }
}

class _PendingList extends StatelessWidget {
  const _PendingList({required this.state, required this.onEdit});

  final DashState state;
  final void Function(ApprovalCardDto card) onEdit;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<DashCubit>();
    if (state.pendingApprovals.isEmpty && state.promotionSuggestions.isEmpty) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.check_circle_outline_rounded,
              size: AppConstants.emptyStateIconSize,
              color: Theme.of(context).colorScheme.primary,
            ),
            const SizedBox(height: AppConstants.spaceMd),
            Text(
              'Todo al día',
              style: Theme.of(context).textTheme.titleMedium,
            ),
          ],
        ),
      );
    }

    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: AppConstants.maxContentWidth),
        child: RefreshIndicator(
          onRefresh: cubit.refreshPending,
          child: ListView(
            padding: const EdgeInsets.all(AppConstants.spaceLg),
            children: [
              for (final p in state.promotionSuggestions)
                Card(
                  margin: const EdgeInsets.only(bottom: AppConstants.spaceMd),
                  child: ListTile(
                    leading: const Icon(Icons.auto_awesome_outlined),
                    title: Text('¿Pasar "${p.ruleName}" a Autónomo?'),
                    subtitle: Text(
                      'Aprobaste ${p.consecutiveApprovals} tarjetas seguidas sin cambios.',
                    ),
                    trailing: Wrap(
                      spacing: AppConstants.spaceXs,
                      children: [
                        TextButton(
                          onPressed: () =>
                              cubit.dismissPromotionSuggestion(p.ruleId),
                          child: const Text('Ahora no'),
                        ),
                        FilledButton.tonal(
                          onPressed: () => cubit.promoteRule(p.ruleId),
                          child: const Text('Pasar'),
                        ),
                      ],
                    ),
                  ),
                ),
              for (final card in state.pendingApprovals)
                Padding(
                  padding: const EdgeInsets.only(bottom: AppConstants.spaceMd),
                  child: ApprovalCard(
                    card: card,
                    highlighted: card.id == state.highlightedApprovalId,
                    messages: state.expandedMessages[card.threadId],
                    ruleName: state.expandedRuleNames[card.threadId] ?? '',
                    onExpand: () => cubit.loadThreadMessages(card.threadId),
                    onApprove: () => cubit.approve(card.id),
                    onApproveWithPayload: (payload) =>
                        cubit.editAndApprove(card.id, payload),
                    onEdit: () => onEdit(card),
                    onReject: (reason) => cubit.reject(card.id, reason: reason),
                    onQuickReply: (text, replyToId) => cubit.sendQuickReply(
                      card.threadId,
                      text: text,
                      replyToMessageId: replyToId,
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _CategoryFeed extends StatelessWidget {
  const _CategoryFeed({required this.state});

  final DashState state;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<DashCubit>();
    if (state.threads.isEmpty) {
      return CategoryEmptyState(state: state);
    }

    final entries = <Widget>[];
    String? lastLabel;
    for (final thread in state.threads) {
      final label = DateGrouping.labelFor(thread.createdAt.toLocal());
      if (label != lastLabel) {
        lastLabel = label;
        entries.add(
          Padding(
            padding: const EdgeInsets.only(
              top: AppConstants.spaceMd,
              bottom: AppConstants.spaceSm,
            ),
            child: Text(
              label,
              style: Theme.of(context).textTheme.labelLarge?.copyWith(
                    color: Theme.of(context).colorScheme.onSurfaceVariant,
                  ),
            ),
          ),
        );
      }
      entries.add(
        Padding(
          padding: const EdgeInsets.only(bottom: AppConstants.spaceMd),
          child: ThreadCard(
            thread: thread,
            messages: state.expandedMessages[thread.id],
            ruleName: state.expandedRuleNames[thread.id] ?? '',
            onExpand: () => cubit.loadThreadMessages(thread.id),
            onMarkRead: () => cubit.markThreadRead(thread.id),
            onSchedule: () => _handleScheduleThread(context, cubit, thread),
            onQuickReply: (text, replyToId) => cubit.sendQuickReply(
              thread.id,
              text: text,
              replyToMessageId: replyToId,
            ),
          ),
        ),
      );
    }

    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: AppConstants.maxContentWidth),
        child: ListView(
          padding: const EdgeInsets.all(AppConstants.spaceLg),
          children: entries,
        ),
      ),
    );
  }

  Future<void> _handleScheduleThread(
    BuildContext context,
    DashCubit cubit,
    ThreadCardDto thread,
  ) async {
    final existingDate = (thread.eventDate ?? '').trim();
    if (existingDate.isNotEmpty) {
      await cubit.scheduleThread(
        thread.id,
        date: existingDate,
        time: thread.eventTime ?? '',
        location: thread.eventLocation ?? '',
      );
      return;
    }

    final dateCtrl = TextEditingController();
    final timeCtrl = TextEditingController(text: thread.eventTime ?? '');
    final locCtrl = TextEditingController(text: thread.eventLocation ?? '');
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Agendar en Calendar'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: dateCtrl,
              decoration: const InputDecoration(
                labelText: 'Fecha (YYYY-MM-DD)',
              ),
            ),
            const SizedBox(height: AppConstants.spaceSm),
            TextField(
              controller: timeCtrl,
              decoration: const InputDecoration(labelText: 'Hora (HH:MM)'),
            ),
            const SizedBox(height: AppConstants.spaceSm),
            TextField(
              controller: locCtrl,
              decoration: const InputDecoration(labelText: 'Lugar'),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancelar'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Agendar'),
          ),
        ],
      ),
    );
    if (confirmed == true && dateCtrl.text.trim().isNotEmpty) {
      await cubit.scheduleThread(
        thread.id,
        date: dateCtrl.text.trim(),
        time: timeCtrl.text.trim(),
        location: locCtrl.text.trim(),
      );
    }
  }
}
