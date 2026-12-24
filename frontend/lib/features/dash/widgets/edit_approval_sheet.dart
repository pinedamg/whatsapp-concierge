import 'package:material_ui/material_ui.dart';
import '../../../core/constants/app_constants.dart';
import '../../../core/models/models.dart';

Future<ProposedPayloadDto?> showEditApprovalDialog({
  required BuildContext context,
  required ApprovalCardDto card,
}) {
  final width = MediaQuery.sizeOf(context).width;
  final isDesktop = width >= AppConstants.desktopBreakpoint;

  if (isDesktop) {
    return showGeneralDialog<ProposedPayloadDto>(
      context: context,
      barrierDismissible: true,
      barrierLabel: 'Cerrar editor',
      pageBuilder: (dialogContext, _, _) => Align(
        alignment: Alignment.centerRight,
        child: Material(
          elevation: AppConstants.spaceSm,
          child: SizedBox(
            width: AppConstants.editPanelWidth,
            height: double.infinity,
            child: SafeArea(
              child: _EditApprovalForm(card: card),
            ),
          ),
        ),
      ),
    );
  }

  return showModalBottomSheet<ProposedPayloadDto>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    builder: (sheetContext) => Padding(
      padding: EdgeInsets.only(
        bottom: MediaQuery.viewInsetsOf(sheetContext).bottom,
      ),
      child: _EditApprovalForm(card: card),
    ),
  );
}

class _EditApprovalForm extends StatefulWidget {
  const _EditApprovalForm({required this.card});

  final ApprovalCardDto card;

  @override
  State<_EditApprovalForm> createState() => _EditApprovalFormState();
}

class _EditApprovalFormState extends State<_EditApprovalForm> {
  late final TextEditingController _dateCtrl;
  late final TextEditingController _timeCtrl;
  late final TextEditingController _locationCtrl;
  late final TextEditingController _replyCtrl;
  late bool _calendarEnabled;

  @override
  void initState() {
    super.initState();
    final p = widget.card.proposedPayload;
    _dateCtrl = TextEditingController(text: p.date);
    _timeCtrl = TextEditingController(text: p.time);
    _locationCtrl = TextEditingController(text: p.location);
    _replyCtrl = TextEditingController(text: p.replyText);
    _calendarEnabled = p.calendarEnabled;
  }

  @override
  void dispose() {
    _dateCtrl.dispose();
    _timeCtrl.dispose();
    _locationCtrl.dispose();
    _replyCtrl.dispose();
    super.dispose();
  }

  void _confirm() {
    Navigator.of(context).pop(
      ProposedPayloadDto(
        date: _dateCtrl.text.trim(),
        time: _timeCtrl.text.trim(),
        location: _locationCtrl.text.trim(),
        replyText: _replyCtrl.text.trim(),
        calendarEnabled: _calendarEnabled,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return SingleChildScrollView(
      padding: const EdgeInsets.all(AppConstants.spaceLg),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  'Editar y aprobar',
                  style: textTheme.titleLarge,
                ),
              ),
              IconButton(
                onPressed: () => Navigator.of(context).pop(),
                icon: const Icon(Icons.close_rounded),
                tooltip: 'Cerrar',
              ),
            ],
          ),
          const SizedBox(height: AppConstants.spaceXs),
          Text(
            widget.card.title,
            style: textTheme.bodyMedium,
          ),
          const SizedBox(height: AppConstants.spaceLg),
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Agendar en Google Calendar'),
            value: _calendarEnabled,
            onChanged: (value) => setState(() => _calendarEnabled = value),
          ),
          const SizedBox(height: AppConstants.spaceSm),
          TextField(
            controller: _dateCtrl,
            decoration: const InputDecoration(
              labelText: 'Fecha (YYYY-MM-DD)',
            ),
          ),
          const SizedBox(height: AppConstants.spaceMd),
          TextField(
            controller: _timeCtrl,
            decoration: const InputDecoration(
              labelText: 'Hora (HH:mm)',
            ),
          ),
          const SizedBox(height: AppConstants.spaceMd),
          TextField(
            controller: _locationCtrl,
            decoration: const InputDecoration(
              labelText: 'Lugar',
            ),
          ),
          const SizedBox(height: AppConstants.spaceMd),
          TextField(
            controller: _replyCtrl,
            maxLines: 3,
            decoration: const InputDecoration(
              labelText: 'Borrador de respuesta',
            ),
          ),
          const SizedBox(height: AppConstants.spaceXl),
          Row(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              TextButton(
                onPressed: () => Navigator.of(context).pop(),
                child: const Text('Cancelar'),
              ),
              const SizedBox(width: AppConstants.spaceSm),
              FilledButton.icon(
                onPressed: _confirm,
                icon: const Icon(Icons.check_rounded),
                label: const Text('Guardar y aprobar'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
