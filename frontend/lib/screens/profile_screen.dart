import 'package:flutter/material.dart';
import '../controller/app_controller.dart';
import '../models/logic_mode.dart';

class ProfileScreen extends StatefulWidget {
  final AppController controller;

  const ProfileScreen({
    super.key,
    required this.controller,
  });

  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> {
  final TextEditingController usernameController = TextEditingController();
  final TextEditingController passwordController = TextEditingController();

  bool _isSubmitting = false;

  @override
  void dispose() {
    usernameController.dispose();
    passwordController.dispose();
    super.dispose();
  }

  Future<void> _handleRegister(AppController controller) async {
  setState(() {
    _isSubmitting = true;
  });

  final errorMessage = await controller.registerAsync(
    usernameController.text.trim(),
    passwordController.text,
  );

  if (!mounted) return;

  setState(() {
    _isSubmitting = false;
  });

  ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(
      content: Text(
        errorMessage == null
            ? 'Registered successfully.'
            : errorMessage,
      ),
    ),
  );
}

  Future<void> _handleLogin(AppController controller) async {
  setState(() {
    _isSubmitting = true;
  });

  final errorMessage = await controller.loginAsync(
    usernameController.text.trim(),
    passwordController.text,
  );

  if (!mounted) return;

  setState(() {
    _isSubmitting = false;
  });

  ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(
      content: Text(
        errorMessage == null
            ? 'Login successful.'
            : errorMessage,
      ),
    ),
  );
}

  Future<void> _handleLogout(AppController controller) async {
    setState(() {
      _isSubmitting = true;
    });

    await controller.logoutAsync();

    if (!mounted) return;

    setState(() {
      _isSubmitting = false;
    });

    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(
        content: Text('Logged out.'),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;

    return Scaffold(
      appBar: AppBar(
        title: Text(controller.isLoggedIn ? 'Profile' : 'Profile (Guest)'),
      ),
      body: OrientationBuilder(
        builder: (context, orientation) {
          final portrait = orientation == Orientation.portrait;

          final accountSection = _buildAccountSection(context, controller);
          final settingsSection = _buildSettingsSection(context, controller);

          if (portrait) {
            return SingleChildScrollView(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  accountSection,
                  const SizedBox(height: 24),
                  const Divider(),
                  const SizedBox(height: 16),
                  settingsSection,
                ],
              ),
            );
          }

          return SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  flex: 6,
                  child: accountSection,
                ),
                const SizedBox(width: 24),
                Expanded(
                  flex: 5,
                  child: settingsSection,
                ),
              ],
            ),
          );
        },
      ),
    );
  }

  Widget _buildAccountSection(BuildContext context, AppController controller) {
    if (!controller.isLoggedIn) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TextField(
            controller: usernameController,
            enabled: !_isSubmitting,
            decoration: const InputDecoration(
              labelText: 'Username',
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          TextField(
            controller: passwordController,
            enabled: !_isSubmitting,
            obscureText: true,
            decoration: const InputDecoration(
              labelText: 'Password',
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          Row(
            children: [
              Expanded(
                child: OutlinedButton(
                  onPressed: _isSubmitting
                      ? null
                      : () => _handleRegister(controller),
                  child: const Text('Register'),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: FilledButton(
                  onPressed:
                      _isSubmitting ? null : () => _handleLogin(controller),
                  child: const Text('Login'),
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          Center(
            child: TextButton(
              onPressed: _isSubmitting ? null : controller.continueAsGuest,
              child: const Text('Continue as Guest'),
            ),
          ),
          if (_isSubmitting) ...[
            const SizedBox(height: 12),
            const Center(child: CircularProgressIndicator()),
          ],
        ],
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Hi ${controller.username}!',
          style: Theme.of(context).textTheme.headlineSmall,
        ),
        const SizedBox(height: 24),
        Wrap(
          spacing: 24,
          runSpacing: 12,
          children: [
            Text('Points: ${controller.points}'),
            Text('Accuracy: ${controller.accuracy.toStringAsFixed(0)}%'),
          ],
        ),
        const SizedBox(height: 16),
        Text(
          'Prop Correct: ${controller.propCorrect}/${controller.propTotal}',
        ),
        const SizedBox(height: 8),
        Text(
          'FOL Correct: ${controller.folCorrect}/${controller.folTotal}',
        ),
        const SizedBox(height: 16),
        Align(
          alignment: Alignment.centerRight,
          child: OutlinedButton(
            onPressed: _isSubmitting ? null : () => _handleLogout(controller),
            child: const Text('Logout'),
          ),
        ),
        if (_isSubmitting) ...[
          const SizedBox(height: 12),
          const Center(child: CircularProgressIndicator()),
        ],
      ],
    );
  }

  Widget _buildSettingsSection(BuildContext context, AppController controller) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Theme Mode',
          style: Theme.of(context).textTheme.titleMedium,
        ),
        const SizedBox(height: 8),
        SegmentedButton<ThemeMode>(
          segments: const [
            ButtonSegment(
              value: ThemeMode.light,
              label: Text('Light'),
              icon: Icon(Icons.light_mode),
            ),
            ButtonSegment(
              value: ThemeMode.dark,
              label: Text('Dark'),
              icon: Icon(Icons.dark_mode),
            ),
          ],
          selected: {controller.themeMode},
          onSelectionChanged: (selection) {
            controller.setThemeMode(selection.first);
          },
        ),
        const SizedBox(height: 24),
        Text(
          'Logic Mode',
          style: Theme.of(context).textTheme.titleMedium,
        ),
        const SizedBox(height: 8),
        SegmentedButton<LogicMode>(
          segments: const [
            ButtonSegment(
              value: LogicMode.propositional,
              label: Text('Prop'),
            ),
            ButtonSegment(
              value: LogicMode.fol,
              label: Text('FOL'),
            ),
            ButtonSegment(
              value: LogicMode.mixed,
              label: Text('Mixed'),
            ),
          ],
          selected: {controller.logicMode},
          onSelectionChanged: (selection) {
            controller.setLogicMode(selection.first);
          },
        ),
      ],
    );
  }
}