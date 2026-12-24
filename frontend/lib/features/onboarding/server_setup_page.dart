import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';
import '../../core/constants/app_constants.dart';
import '../../core/storage/auth_storage.dart';

class ServerSetupPage extends StatefulWidget {
  const ServerSetupPage({
    super.key,
    required this.authStorage,
    required this.onConfigured,
  });

  final AuthStorage authStorage;
  final VoidCallback onConfigured;

  @override
  State<ServerSetupPage> createState() => _ServerSetupPageState();
}

class _ServerSetupPageState extends State<ServerSetupPage> {
  final _formKey = GlobalKey<FormState>();
  late final TextEditingController _urlCtrl;
  late final TextEditingController _tokenCtrl;
  bool _obscureToken = true;
  bool _saving = false;

  @override
  void initState() {
    super.initState();
    final savedUrl = widget.authStorage.baseUrl;
    final defaultUrl = (savedUrl != null && savedUrl.isNotEmpty)
        ? savedUrl
        : (kIsWeb ? Uri.base.origin : '');
    _urlCtrl = TextEditingController(text: defaultUrl);
    _tokenCtrl = TextEditingController(text: widget.authStorage.token ?? '');
  }

  @override
  void dispose() {
    _urlCtrl.dispose();
    _tokenCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!(_formKey.currentState?.validate() ?? false)) return;
    setState(() => _saving = true);
    try {
      await widget.authStorage.saveCredentials(
        baseUrl: _urlCtrl.text,
        token: _tokenCtrl.text,
      );
      if (!mounted) return;
      widget.onConfigured();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('No se pudo guardar la configuración: $e')),
      );
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    final colors = Theme.of(context).colorScheme;

    return Scaffold(
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppConstants.spaceXl),
          child: ConstrainedBox(
            constraints: const BoxConstraints(
              maxWidth: AppConstants.editPanelWidth,
            ),
            child: Card(
              child: Padding(
                padding: const EdgeInsets.all(AppConstants.spaceXl),
                child: Form(
                  key: _formKey,
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Icon(
                        Icons.chat_bubble_outline_rounded,
                        size: AppConstants.emptyStateIconSize,
                        color: colors.primary,
                      ),
                      const SizedBox(height: AppConstants.spaceMd),
                      Text(
                        AppConstants.appName,
                        style: textTheme.headlineSmall,
                        textAlign: TextAlign.center,
                      ),
                      const SizedBox(height: AppConstants.spaceXs),
                      Text(
                        'Configurá la URL de tu servidor self-hosted y tu token de acceso.',
                        style: textTheme.bodyMedium?.copyWith(
                          color: colors.onSurfaceVariant,
                        ),
                        textAlign: TextAlign.center,
                      ),
                      const SizedBox(height: AppConstants.spaceXl),
                      TextFormField(
                        controller: _urlCtrl,
                        keyboardType: TextInputType.url,
                        decoration: const InputDecoration(
                          labelText: 'URL del servidor',
                          hintText: 'https://concierge.tudominio.com',
                        ),
                        validator: (value) {
                          final trimmed = value?.trim() ?? '';
                          if (trimmed.isEmpty) {
                            return 'Ingresá la URL del servidor';
                          }
                          final uri = Uri.tryParse(trimmed);
                          if (uri == null || !uri.hasScheme) {
                            return 'La URL debe incluir http:// o https://';
                          }
                          return null;
                        },
                      ),
                      const SizedBox(height: AppConstants.spaceMd),
                      TextFormField(
                        controller: _tokenCtrl,
                        obscureText: _obscureToken,
                        decoration: InputDecoration(
                          labelText: 'Token de API (APP_API_TOKEN)',
                          suffixIcon: IconButton(
                            onPressed: () => setState(
                              () => _obscureToken = !_obscureToken,
                            ),
                            icon: Icon(
                              _obscureToken
                                  ? Icons.visibility_outlined
                                  : Icons.visibility_off_outlined,
                            ),
                          ),
                        ),
                        validator: (value) {
                          if ((value?.trim() ?? '').isEmpty) {
                            return 'Ingresá el token de acceso';
                          }
                          return null;
                        },
                      ),
                      const SizedBox(height: AppConstants.spaceXl),
                      FilledButton(
                        onPressed: _saving ? null : _submit,
                        child: _saving
                            ? const SizedBox(
                                width: AppConstants.iconSizeMd,
                                height: AppConstants.iconSizeMd,
                                child: CircularProgressIndicator(
                                  strokeWidth: AppConstants.highlightBorderWidth,
                                ),
                              )
                            : const Text('Conectar'),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
