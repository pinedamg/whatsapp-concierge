import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import '../../core/repositories/config_repository.dart';
import '../dash/dash_labels.dart';
import 'sandbox_simulator_panel.dart';
import 'whatsapp_bubble.dart';

class ChatInspectorPage extends StatefulWidget {
  const ChatInspectorPage({
    super.key,
    required this.chatId,
    required this.configRepository,
  });

  final String chatId;
  final ConfigRepository configRepository;

  @override
  State<ChatInspectorPage> createState() => _ChatInspectorPageState();
}

class _ChatInspectorPageState extends State<ChatInspectorPage> {
  final TextEditingController _composerCtrl = TextEditingController();
  ChatHistoryInspectDto? _data;
  bool _loading = true;
  bool _hideNoise = false;
  bool _simulating = false;
  SandboxSimulateResultDto? _simResult;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _composerCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final res = await widget.configRepository.getChatHistory(widget.chatId);
      if (!mounted) return;
      setState(() {
        _data = res;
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

  Future<void> _toggleCustomNoise(String body, {required bool add}) async {
    final data = _data;
    if (data == null) return;
    final trimmed = body.trim();
    if (trimmed.isEmpty) return;

    final next = List<String>.from(data.customNoise);
    if (add) {
      if (!next.any((e) => e.toLowerCase() == trimmed.toLowerCase())) {
        next.add(trimmed);
      }
    } else {
      next.removeWhere((e) => e.toLowerCase() == trimmed.toLowerCase());
    }

    try {
      await widget.configRepository.updateChat(
        widget.chatId,
        customNoise: next,
      );
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(
              add ? 'Marcado como ruido: "$trimmed"' : 'Quitado de ruido',
            ),
          ),
        );
      }
      await _load();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Error al actualizar ruido: $e')),
        );
      }
    }
  }

  Future<void> _simulate({
    required String messageText,
    required bool useLlm,
  }) async {
    setState(() => _simulating = true);
    try {
      final res = await widget.configRepository.simulateChatSandbox(
        widget.chatId,
        messageText: messageText,
        useLlm: useLlm,
      );
      if (!mounted) return;
      setState(() {
        _simResult = res;
        _simulating = false;
      });
      _showSimResultSheet(res);
    } catch (e) {
      if (!mounted) return;
      setState(() => _simulating = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Error al simular: $e')),
      );
    }
  }

  void _showSimResultSheet(SandboxSimulateResultDto res) {
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      showDragHandle: true,
      builder: (ctx) => Padding(
        padding: const EdgeInsets.only(bottom: AppConstants.spaceMd),
        child: SingleChildScrollView(
          child: SandboxSimulatorPanel(
            isSimulating: false,
            result: res,
            onSimulate: ({required messageText, required useLlm}) {
              Navigator.pop(ctx);
              _simulate(messageText: messageText, useLlm: useLlm);
            },
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    final canvasBg = isDark ? const Color(0xFF0B141A) : const Color(0xFFEFEAE2);
    final data = _data;

    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null || data == null) {
      return Center(
        child: Text(_error ?? 'No se pudo cargar el historial del chat.'),
      );
    }

    final filtered = _hideNoise
        ? data.items.where((m) => !m.isNoise).toList()
        : data.items;
    // Reverse so ListView.builder(reverse: true) opens directly at newest message at bottom.
    final newestFirst = filtered.reversed.toList();
    final customNoiseLower =
        data.customNoise.map((e) => e.trim().toLowerCase()).toSet();

    return Column(
      children: [
        AppBar(
          leading: IconButton(
            icon: const Icon(Icons.arrow_back_rounded),
            onPressed: () {
              if (context.canPop()) {
                context.pop();
              } else {
                context.go(AppConstants.routeSettings);
              }
            },
          ),
          titleSpacing: 0,
          title: Row(
            children: [
              CircleAvatar(
                radius: 18,
                backgroundImage: data.chatAvatarUrl.isNotEmpty
                    ? NetworkImage(data.chatAvatarUrl)
                    : null,
                child: data.chatAvatarUrl.isEmpty
                    ? const Icon(Icons.group_outlined, size: 18)
                    : null,
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      data.chatName,
                      style: Theme.of(context).textTheme.titleMedium,
                      overflow: TextOverflow.ellipsis,
                    ),
                    Text(
                      '${data.categoryName} · ${SpanishLabels.autonomy(data.effectiveAutonomy)} · ${data.total} msgs · ${data.matchedCount} coincid.',
                      style: Theme.of(context).textTheme.labelSmall,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ],
                ),
              ),
            ],
          ),
          actions: [
            IconButton(
              icon: Icon(
                _hideNoise
                    ? Icons.filter_alt_rounded
                    : Icons.filter_alt_outlined,
              ),
              tooltip: _hideNoise ? 'Mostrar ruido' : 'Ocultar ruido',
              onPressed: () => setState(() => _hideNoise = !_hideNoise),
            ),
            IconButton(
              icon: const Icon(Icons.refresh_rounded),
              tooltip: 'Refrescar',
              onPressed: _load,
            ),
          ],
        ),
        if (_simulating) const LinearProgressIndicator(),
        Expanded(
          child: Container(
            color: canvasBg,
            child: newestFirst.isEmpty
                ? const Center(child: Text('Sin mensajes para mostrar.'))
                : ListView.builder(
                    reverse: true,
                    padding: const EdgeInsets.symmetric(
                      horizontal: AppConstants.spaceMd,
                      vertical: AppConstants.spaceSm,
                    ),
                    itemCount: newestFirst.length,
                    itemBuilder: (context, index) {
                      final msg = newestFirst[index];
                      final msgDay =
                          DateGrouping.labelFor(msg.timestamp.toLocal());
                      final older = index + 1 < newestFirst.length
                          ? newestFirst[index + 1]
                          : null;
                      final showDate = older == null ||
                          DateGrouping.labelFor(older.timestamp.toLocal()) !=
                              msgDay;
                      final inCustom = customNoiseLower
                          .contains(msg.body.trim().toLowerCase());

                      return Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          if (showDate) DateSeparatorPill(label: msgDay),
                          WhatsappMessageBubble(
                            msg: msg,
                            inCustomNoise: inCustom,
                            onToggleNoise: (add) =>
                                _toggleCustomNoise(msg.body, add: add),
                          ),
                        ],
                      );
                    },
                  ),
          ),
        ),
        SafeArea(
          top: false,
          child: Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppConstants.spaceSm,
              vertical: AppConstants.spaceXs,
            ),
            color: Theme.of(context).colorScheme.surfaceContainerLow,
            child: Row(
              children: [
                if (_simResult != null)
                  IconButton(
                    icon: const Icon(Icons.preview_outlined),
                    tooltip: 'Ver última simulación',
                    onPressed: () => _showSimResultSheet(_simResult!),
                  ),
                Expanded(
                  child: TextField(
                    controller: _composerCtrl,
                    textInputAction: TextInputAction.send,
                    onSubmitted: (v) =>
                        _simulate(messageText: v.trim(), useLlm: false),
                    decoration: InputDecoration(
                      hintText: 'Probar mensaje ficticio...',
                      isDense: true,
                      filled: true,
                      border: OutlineInputBorder(
                        borderRadius: BorderRadius.circular(24),
                        borderSide: BorderSide.none,
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: 4),
                IconButton.filledTonal(
                  onPressed: _simulating
                      ? null
                      : () => _simulate(
                            messageText: _composerCtrl.text.trim(),
                            useLlm: false,
                          ),
                  tooltip: 'Probar (\$0)',
                  icon: const Icon(Icons.bolt_rounded),
                ),
                const SizedBox(width: 4),
                IconButton.filled(
                  onPressed: _simulating
                      ? null
                      : () => _simulate(
                            messageText: _composerCtrl.text.trim(),
                            useLlm: true,
                          ),
                  tooltip: 'Simular tarjeta con IA',
                  icon: const Icon(Icons.auto_awesome),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
