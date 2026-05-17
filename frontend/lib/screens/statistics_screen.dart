import 'package:flutter/material.dart';
import '../controller/app_controller.dart';

class StatisticsScreen extends StatelessWidget {
  final AppController controller;

  const StatisticsScreen({
    super.key,
    required this.controller,
  });

  @override
  Widget build(BuildContext context) {
    final summaryCard = _StatCard(
      title: 'Overall',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('Total Tasks Solved: ${controller.totalSolved}'),
          const SizedBox(height: 8),
          Text('Correct: ${controller.correct}'),
          Text('Incorrect: ${controller.incorrect}'),
          const SizedBox(height: 8),
          Text('Accuracy: ${controller.accuracy.toStringAsFixed(1)}%'),
        ],
      ),
    );

    final breakdownCard = _StatCard(
      title: 'Breakdown',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('Points Earned: ${controller.points}'),
          const SizedBox(height: 8),
          Text('Prop: ${controller.propCorrect}/${controller.propTotal} correct'),
          Text('FOL: ${controller.folCorrect}/${controller.folTotal} correct'),
        ],
      ),
    );

    return Scaffold(
      appBar: AppBar(title: const Text('Statistics')),
      body: OrientationBuilder(
        builder: (context, orientation) {
          final portrait = orientation == Orientation.portrait;

          if (portrait) {
            return Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                children: [
                  summaryCard,
                  const SizedBox(height: 16),
                  breakdownCard,
                ],
              ),
            );
          }

          return Padding(
            padding: const EdgeInsets.all(16),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: summaryCard),
                const SizedBox(width: 16),
                Expanded(child: breakdownCard),
              ],
            ),
          );
        },
      ),
    );
  }
}

class _StatCard extends StatelessWidget {
  final String title;
  final Widget child;

  const _StatCard({
    required this.title,
    required this.child,
  });

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: SizedBox(
          width: double.infinity,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title, style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 12),
              child,
            ],
          ),
        ),
      ),
    );
  }
}