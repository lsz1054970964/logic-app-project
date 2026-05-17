import 'package:flutter/material.dart';
import '../controller/app_controller.dart';
import '../widgets/bottom_nav.dart';
import 'profile_screen.dart';
import 'quiz_screen.dart';
import 'statistics_screen.dart';
import 'user_guide_screen.dart';

class RootShell extends StatelessWidget {
  final AppController controller;

  const RootShell({
    super.key,
    required this.controller,
  });

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: IndexedStack(
          index: controller.currentIndex,
          children: [
            ProfileScreen(controller: controller),
            QuizScreen(controller: controller),
            StatisticsScreen(controller: controller),
            UserGuideScreen(controller: controller),
          ],
        ),
      ),
      bottomNavigationBar: BottomNav(
        currentIndex: controller.currentIndex,
        onTap: controller.setCurrentIndex,
      ),
    );
  }
}