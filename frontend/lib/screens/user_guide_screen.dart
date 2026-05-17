import 'package:flutter/material.dart';
import '../controller/app_controller.dart';

class UserGuideScreen extends StatelessWidget {
  final AppController controller;

  const UserGuideScreen({
    super.key,
    required this.controller,
  });

  @override
  Widget build(BuildContext context) {
    final sections = [
      _GuideSectionData(
        title: 'About the App',
        body:
            'This app is a quiz app for formal logic. It contains propositional logic tasks and restricted first-order logic (FOL) tasks. You can practice offline with bundled tasks and receive immediate feedback after submitting an answer.',
      ),
      _GuideSectionData(
        title: 'Quiz Screen',
        body:
            'The Quiz screen shows one task at a time. Depending on the selected Logic Mode, the app shows propositional tasks, FOL tasks, or a mixed sequence. Select one answer and press "Submit Answer". After submission, the app shows whether your answer was correct, the correct solution, earned points, and an explanation panel.',
      ),
      _GuideSectionData(
        title: 'Task Types',
        body:
            'There are three main task types:\n\n'
            '• Propositional truth evaluation: evaluate a formula under a given assignment.\n'
            '• Propositional equivalence: decide whether two formulas are logically equivalent.\n'
            '• FOL model checking: decide whether a first-order logic formula is true in a given finite structure.',
      ),
      _GuideSectionData(
        title: 'Explanation Panel',
        body:
            'After submitting an answer, the explanation panel appears inline on the Quiz screen. For propositional truth tasks, it can show the truth table. For propositional equivalence tasks, it can show a comparison table. For FOL tasks, it explains how the formula is evaluated over the given domain and predicate interpretation.',
      ),
      _GuideSectionData(
        title: 'Points and Difficulty',
        body:
            'Propositional tasks give 3 points if answered correctly. FOL tasks give 2 points if answered correctly. Each task also has a difficulty level (easy, medium, or hard), which indicates the complexity of the formula and reasoning required.',
      ),
      _GuideSectionData(
        title: 'Statistics Screen',
        body:
            'The Statistics screen summarizes your local progress, including total solved tasks, number of correct and incorrect answers, accuracy percentage, earned points, and a breakdown for propositional vs FOL performance.',
      ),
      _GuideSectionData(
        title: 'Profile Screen',
        body:
            'The Profile screen supports both guest and local logged-in states. In guest mode, you can continue using the app offline. In the logged-in state, the app shows your username and your local progress summary. A logout button returns the app to guest mode.',
      ),
      _GuideSectionData(
        title: 'Theme Mode and Logic Mode',
        body:
            'The Profile screen allows you to switch between Light Mode and Dark Mode. It also allows you to choose the Logic Mode:\n\n'
            '• Prop: only propositional tasks\n'
            '• FOL: only first-order logic tasks\n'
            '• Mixed: both task families',
      ),
      _GuideSectionData(
        title: 'Offline Use',
        body:
            'The app is designed to work offline. The bundled task dataset is included in the app assets, and local progress, theme mode, and logic mode are stored persistently on the device.',
      ),
    ];

    return Scaffold(
      appBar: AppBar(title: const Text('User Guide')),
      body: OrientationBuilder(
        builder: (context, orientation) {
          final portrait = orientation == Orientation.portrait;

          if (portrait) {
            return ListView.separated(
              padding: const EdgeInsets.all(16),
              itemCount: sections.length,
              separatorBuilder: (_, __) => const SizedBox(height: 16),
              itemBuilder: (context, index) {
                return _GuideCard(section: sections[index]);
              },
            );
          }

          return GridView.builder(
            padding: const EdgeInsets.all(16),
            itemCount: sections.length,
            gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
              crossAxisCount: 2,
              mainAxisSpacing: 16,
              crossAxisSpacing: 16,
              childAspectRatio: 1.5,
            ),
            itemBuilder: (context, index) {
              return _GuideCard(section: sections[index]);
            },
          );
        },
      ),
    );
  }
}

class _GuideSectionData {
  final String title;
  final String body;

  const _GuideSectionData({
    required this.title,
    required this.body,
  });
}

class _GuideCard extends StatelessWidget {
  final _GuideSectionData section;

  const _GuideCard({required this.section});

  @override
  Widget build(BuildContext context) {
    return Card(
      clipBehavior: Clip.antiAlias,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                section.title,
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 12),
              Text(section.body),
            ],
          ),
        ),
      ),
    );
  }
}