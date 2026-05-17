import 'package:flutter/material.dart';
import 'controller/app_controller.dart';
import 'screens/root_shell.dart';

class LogicQuizApp extends StatefulWidget {
  const LogicQuizApp({super.key});

  @override
  State<LogicQuizApp> createState() => _LogicQuizAppState();
}

class _LogicQuizAppState extends State<LogicQuizApp> {
  final AppController controller = AppController();
  late final Future<void> _initFuture;

  @override
  void initState() {
    super.initState();
    controller.addListener(_onControllerChanged);
    _initFuture = controller.initialize();
  }

  @override
  void dispose() {
    controller.removeListener(_onControllerChanged);
    controller.dispose();
    super.dispose();
  }

  void _onControllerChanged() {
    setState(() {});
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<void>(
      future: _initFuture,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return MaterialApp(
            debugShowCheckedModeBanner: false,
            home: const Scaffold(
              body: Center(child: CircularProgressIndicator()),
            ),
          );
        }

        return MaterialApp(
          title: 'Logic Quiz App',
          debugShowCheckedModeBanner: false,
          themeMode: controller.themeMode,
          theme: ThemeData(
            colorScheme: ColorScheme.fromSeed(
              seedColor: Colors.indigo,
              brightness: Brightness.light,
            ),
            useMaterial3: true,
          ),
          darkTheme: ThemeData(
            colorScheme: ColorScheme.fromSeed(
              seedColor: Colors.indigo,
              brightness: Brightness.dark,
            ),
            useMaterial3: true,
          ),
          home: RootShell(controller: controller),
        );
      },
    );
  }
}