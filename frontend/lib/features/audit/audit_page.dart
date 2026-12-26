import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/models/models.dart';
import 'audit_cubit.dart';

class AuditPage extends StatefulWidget {
  const AuditPage({super.key});

  @override
  State<AuditPage> createState() => _AuditPageState();
}

class _AuditPageState extends State<AuditPage> {
  @override
  void initState() {
    super.initState();
    context.read<AuditCubit>().loadAll();
  }

  void _showLogDetail(BuildContext context, AuditLogDto log) {
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (ctx) => SingleChildScrollView(
        padding: const EdgeInsets.all(AppConstants.spaceLg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              'Traza ${log.traceId}',
              style: Theme.of(ctx).textTheme.titleMedium,
            ),
            const SizedBox(height: AppConstants.spaceSm),
            Text('Nivel: ${log.pipelineLevel} · Estado: ${log.status}'),
            if (log.confidence != null)
              Text('Confianza: ${log.confidence!.toStringAsFixed(2)}'),
            if (log.actionTaken != null) Text('Acción: ${log.actionTaken}'),
            if (log.errorMessage != null) Text('Error: ${log.errorMessage}'),
            const SizedBox(height: AppConstants.spaceMd),
            const Text('Payload:'),
            SelectableText(log.payloadJson),
            if (log.ocrText != null && log.ocrText!.isNotEmpty) ...[
              const SizedBox(height: AppConstants.spaceSm),
              const Text('OCR:'),
              SelectableText(log.ocrText!),
            ],
            if (log.weightsJson != null) ...[
              const SizedBox(height: AppConstants.spaceSm),
              const Text('Pesos:'),
              SelectableText(log.weightsJson!),
            ],
            if (log.llmOutputJson != null) ...[
              const SizedBox(height: AppConstants.spaceSm),
              const Text('Salida LLM:'),
              SelectableText(log.llmOutputJson!),
            ],
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return DefaultTabController(
      length: 2,
      child: Column(
        children: [
          const TabBar(
            tabs: [
              Tab(text: 'Auditoría'),
              Tab(text: 'Memoria de correcciones'),
            ],
          ),
          Expanded(
            child: BlocBuilder<AuditCubit, AuditState>(
              builder: (context, state) {
                final cubit = context.read<AuditCubit>();
                if (state.isLoading) {
                  return const Center(child: CircularProgressIndicator());
                }
                return TabBarView(
                  children: [
                    ListView(
                      padding: const EdgeInsets.all(AppConstants.spaceLg),
                      children: [
                        SwitchListTile(
                          contentPadding: EdgeInsets.zero,
                          title: const Text('Mostrar ruido (Nivel 0)'),
                          value: state.includeNoise,
                          onChanged: cubit.toggleIncludeNoise,
                        ),
                        const SizedBox(height: AppConstants.spaceSm),
                        Wrap(
                          spacing: AppConstants.spaceSm,
                          runSpacing: AppConstants.spaceSm,
                          children: [
                            SizedBox(
                              width: 220,
                              child: DropdownButtonFormField<String>(
                                initialValue: state.chatIdFilter,
                                decoration: const InputDecoration(
                                  labelText: 'Chat',
                                  isDense: true,
                                ),
                                items: [
                                  const DropdownMenuItem(
                                    value: '',
                                    child: Text('Todos'),
                                  ),
                                  for (final c in state.chats)
                                    DropdownMenuItem(
                                      value: c.id,
                                      child: Text(
                                        c.name,
                                        overflow: TextOverflow.ellipsis,
                                      ),
                                    ),
                                ],
                                onChanged: (v) =>
                                    cubit.setChatFilter(v ?? ''),
                              ),
                            ),
                            SizedBox(
                              width: 180,
                              child: DropdownButtonFormField<String>(
                                initialValue: state.statusFilter,
                                decoration: const InputDecoration(
                                  labelText: 'Estado',
                                  isDense: true,
                                ),
                                items: const [
                                  DropdownMenuItem(
                                    value: '',
                                    child: Text('Todos'),
                                  ),
                                  DropdownMenuItem(
                                    value: 'executed',
                                    child: Text('Ejecutado'),
                                  ),
                                  DropdownMenuItem(
                                    value: 'pending',
                                    child: Text('Pendiente'),
                                  ),
                                  DropdownMenuItem(
                                    value: 'discarded',
                                    child: Text('Descartado'),
                                  ),
                                  DropdownMenuItem(
                                    value: 'rejected',
                                    child: Text('Rechazado'),
                                  ),
                                  DropdownMenuItem(
                                    value: 'error',
                                    child: Text('Error'),
                                  ),
                                ],
                                onChanged: (v) =>
                                    cubit.setStatusFilter(v ?? ''),
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: AppConstants.spaceMd),
                        for (final log in state.logs)
                          Card(
                            margin: const EdgeInsets.only(
                              bottom: AppConstants.spaceSm,
                            ),
                            child: ListTile(
                              title: Text(
                                'Nivel ${log.pipelineLevel} · ${log.status}',
                              ),
                              subtitle: Text(
                                log.actionTaken ?? log.errorMessage ?? log.traceId,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                              ),
                              onTap: () => _showLogDetail(context, log),
                            ),
                          ),
                      ],
                    ),
                    ListView(
                      padding: const EdgeInsets.all(AppConstants.spaceLg),
                      children: [
                        if (state.corrections.isEmpty)
                          const Center(
                            child: Text('Sin correcciones registradas.'),
                          )
                        else
                          for (final c in state.corrections)
                            Card(
                              margin: const EdgeInsets.only(
                                bottom: AppConstants.spaceSm,
                              ),
                              child: ListTile(
                                title: Text(
                                  c.kind == 'edit' ? 'Edición' : 'Rechazo',
                                ),
                                subtitle: Text(
                                  c.kind == 'edit'
                                      ? '${c.beforeJson} → ${c.afterJson ?? ''}'
                                      : (c.rejectionReason ?? 'Descartado'),
                                  maxLines: 2,
                                  overflow: TextOverflow.ellipsis,
                                ),
                                trailing: IconButton(
                                  icon: const Icon(Icons.delete_outline),
                                  onPressed: () =>
                                      cubit.deleteCorrection(c.id),
                                ),
                              ),
                            ),
                      ],
                    ),
                  ],
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}
