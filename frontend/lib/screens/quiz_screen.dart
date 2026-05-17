// Inspired by AI
// prompt: please suggest some improvements based on my current code
// answer:
// Right now the FOL structure is rendered as one long text block, which becomes hard to read when predicates like S and T contain many pairs. The cleanest fix is:

// keep QuizTask.structureText as-is for now

// only improve how the structure is rendered in quiz_screen.dart

// show:

// Domain

// Unary predicates

// Binary predicates

// use small cards / wrapped chips so long sets break nicely

// This only needs changes in:

// lib/screens/quiz_screen.dart
// What to change
// 1. In _buildTaskCard, replace the FOL block

// Find this part:

// ] else if (task.isFOL) ...[
//   Text(
//     task.formula ?? '',
//     style: Theme.of(context).textTheme.headlineSmall,
//   ),
//   const SizedBox(height: 16),
//   Text(
//     task.structureText,
//     style: Theme.of(context).textTheme.bodyLarge,
//   ),
// ],

// Replace it with:

// ] else if (task.isFOL) ...[
//   Text(
//     task.formula ?? '',
//     style: Theme.of(context).textTheme.headlineSmall,
//   ),
//   const SizedBox(height: 16),
//   _buildFOLStructure(context, task),
// ],
// 2. Add these helper widgets inside _QuizContent

// Add the following methods below _buildTaskCard(...) and before _buildAnswerOptions(...).

//   Widget _buildFOLStructure(BuildContext context, QuizTask task) {
//     final structure = task.structure;
//     if (structure == null) {
//       return const Text('No structure available.');
//     }

//     final domain = structure['domain'];
//     final unary = structure['unary_predicates'];
//     final binary = structure['binary_predicates'];

//     return Column(
//       crossAxisAlignment: CrossAxisAlignment.start,
//       children: [
//         _buildStructureSection(
//           context,
//           title: 'Domain',
//           child: _buildDomainView(domain),
//         ),
//         const SizedBox(height: 12),
//         _buildStructureSection(
//           context,
//           title: 'Unary Predicates',
//           child: _buildUnaryPredicatesView(unary),
//         ),
//         const SizedBox(height: 12),
//         _buildStructureSection(
//           context,
//           title: 'Binary Predicates',
//           child: _buildBinaryPredicatesView(binary),
//         ),
//       ],
//     );
//   }

//   Widget _buildStructureSection(
//     BuildContext context, {
//     required String title,
//     required Widget child,
//   }) {
//     return Container(
//       width: double.infinity,
//       padding: const EdgeInsets.all(12),
//       decoration: BoxDecoration(
//         border: Border.all(
//           color: Theme.of(context).colorScheme.outlineVariant,
//         ),
//         borderRadius: BorderRadius.circular(12),
//       ),
//       child: Column(
//         crossAxisAlignment: CrossAxisAlignment.start,
//         children: [
//           Text(title, style: Theme.of(context).textTheme.titleSmall),
//           const SizedBox(height: 8),
//           child,
//         ],
//       ),
//     );
//   }

//   Widget _buildDomainView(dynamic domain) {
//     if (domain is! List) {
//       return const Text('No domain data.');
//     }

//     return Wrap(
//       spacing: 8,
//       runSpacing: 8,
//       children: domain.map<Widget>((e) {
//         return Chip(label: Text('$e'));
//       }).toList(),
//     );
//   }

//   Widget _buildUnaryPredicatesView(dynamic unary) {
//     if (unary is! Map<String, dynamic> || unary.isEmpty) {
//       return const Text('No unary predicates.');
//     }

//     final keys = unary.keys.toList()..sort();

//     return Column(
//       crossAxisAlignment: CrossAxisAlignment.start,
//       children: keys.map((key) {
//         final values = unary[key];
//         final list = values is List ? values : <dynamic>[];

//         return Padding(
//           padding: const EdgeInsets.only(bottom: 10),
//           child: Column(
//             crossAxisAlignment: CrossAxisAlignment.start,
//             children: [
//               Text('$key', style: const TextStyle(fontWeight: FontWeight.bold)),
//               const SizedBox(height: 6),
//               Wrap(
//                 spacing: 8,
//                 runSpacing: 8,
//                 children: list.map<Widget>((e) {
//                   return Chip(
//                     label: Text('$e'),
//                     visualDensity: VisualDensity.compact,
//                   );
//                 }).toList(),
//               ),
//             ],
//           ),
//         );
//       }).toList(),
//     );
//   }

//   Widget _buildBinaryPredicatesView(dynamic binary) {
//     if (binary is! Map<String, dynamic> || binary.isEmpty) {
//       return const Text('No binary predicates.');
//     }

//     final keys = binary.keys.toList()..sort();

//     return Column(
//       crossAxisAlignment: CrossAxisAlignment.start,
//       children: keys.map((key) {
//         final values = binary[key];
//         final list = values is List ? values : <dynamic>[];

//         return Padding(
//           padding: const EdgeInsets.only(bottom: 10),
//           child: Column(
//             crossAxisAlignment: CrossAxisAlignment.start,
//             children: [
//               Text('$key', style: const TextStyle(fontWeight: FontWeight.bold)),
//               const SizedBox(height: 6),
//               Wrap(
//                 spacing: 8,
//                 runSpacing: 8,
//                 children: list.map<Widget>((pair) {
//                   if (pair is List && pair.length == 2) {
//                     return Chip(
//                       label: Text('(${pair[0]}, ${pair[1]})'),
//                       visualDensity: VisualDensity.compact,
//                     );
//                   }
//                   return Chip(
//                     label: Text('$pair'),
//                     visualDensity: VisualDensity.compact,
//                   );
//                 }).toList(),
//               ),
//             ],
//           ),
//         );
//       }).toList(),
//     );
//   }
// What this improves
// Before

// FOL structure is one long block like:

// Domain: {a, b, c, d, e, f}
// P: {b, c, d, f}
// Q: {a, b, c, d, e}
// S: {(a,c), (a,d), ... many more ...}

// Hard to scan, especially in landscape.

// After

// It becomes:

// Domain as chips

// Unary predicates grouped by predicate name

// Binary predicates grouped by predicate name

// long lists wrap naturally across lines

// That makes the structure much more readable.

// Why this is a good minimal change

// It only changes presentation, not:

// task model

// JSON format

// controller

// generator

// So it is safe and fits your current codebase.

import 'package:flutter/material.dart';
import '../controller/app_controller.dart';
import '../models/logic_mode.dart';
import '../models/quiz_task.dart';
import '../services/task_loader.dart';

class QuizScreen extends StatefulWidget {
  final AppController controller;

  const QuizScreen({
    super.key,
    required this.controller,
  });

  @override
  State<QuizScreen> createState() => _QuizScreenState();
}

class _QuizScreenState extends State<QuizScreen> {
  Future<void> _ensureTasksLoaded() async {
    // Guest mode should use bundled local tasks.
    if (!widget.controller.isLoggedIn) {
      if (widget.controller.allTasks.isEmpty) {
        final tasks = await TaskLoader.loadTasks();
        widget.controller.setTasks(tasks);
      }
      return;
    }

    // Logged-in mode should use backend-filtered tasks.
    if (widget.controller.allTasks.isEmpty) {
      await widget.controller.refreshTasksForCurrentMode();
    }
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<void>(
      future: _ensureTasksLoaded(),
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Scaffold(
            body: Center(child: CircularProgressIndicator()),
          );
        }

        if (snapshot.hasError) {
          return Scaffold(
            appBar: AppBar(title: const Text('Quiz')),
            body: Center(
              child: Text('Failed to load tasks:\n${snapshot.error}'),
            ),
          );
        }

        return _QuizContent(controller: widget.controller);
      },
    );
  }
}

class _QuizContent extends StatelessWidget {
  final AppController controller;

  const _QuizContent({required this.controller});

  @override
  Widget build(BuildContext context) {
    final task = controller.currentTask;

    return Scaffold(
      appBar: AppBar(title: const Text('Quiz')),
      body: OrientationBuilder(
        builder: (context, orientation) {
          if (task == null) {
            return const Center(child: Text('No tasks available.'));
          }

          final portrait = orientation == Orientation.portrait;

          if (portrait) {
            return _buildPortrait(context, task);
          }

          return _buildLandscape(context, task);
        },
      ),
    );
  }

  Widget _buildPortrait(BuildContext context, QuizTask task) {
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _buildHeader(context, task),
          const SizedBox(height: 16),
          Expanded(
            child: SingleChildScrollView(
              child: _buildTaskCard(context, task),
            ),
          ),
          const SizedBox(height: 16),
          _buildAnswerOptions(context, task),
          const SizedBox(height: 16),
          _buildActionSection(task),
          if (controller.hasSubmitted) ...[
            const SizedBox(height: 16),
            Expanded(
              child: SingleChildScrollView(
                child: _buildExplanationCard(context, task),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildLandscape(BuildContext context, QuizTask task) {
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            flex: 6,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _buildHeader(context, task),
                const SizedBox(height: 16),
                Expanded(
                  child: SingleChildScrollView(
                    child: _buildTaskCard(context, task),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: 20),
          Expanded(
            flex: 5,
            child: SingleChildScrollView(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _buildAnswerOptions(context, task),
                  const SizedBox(height: 16),
                  _buildActionSection(task),
                  if (controller.hasSubmitted) ...[
                    const SizedBox(height: 16),
                    _buildExplanationCard(context, task),
                  ],
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildHeader(BuildContext context, QuizTask task) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Mode: ${controller.logicMode.label}',
          style: Theme.of(context).textTheme.titleMedium,
        ),
        const SizedBox(height: 8),
        Text('Task ID: ${task.id}'),
        Text('Difficulty: ${task.difficulty}'),
        Text('Points: ${task.points}'),
      ],
    );
  }

  Widget _buildTaskCard(BuildContext context, QuizTask task) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              task.questionText,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 16),
            if (task.isPropTruth) ...[
              Text(
                task.formula ?? '',
                style: Theme.of(context).textTheme.headlineSmall,
              ),
              const SizedBox(height: 16),
              Text(
                task.assignmentText,
                style: Theme.of(context).textTheme.bodyLarge,
              ),
            ] else if (task.isPropEquiv) ...[
              Text(
                task.formulaLeft ?? '',
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 12),
              Text(
                task.formulaRight ?? '',
                style: Theme.of(context).textTheme.titleLarge,
              ),
            ] else if (task.isFOL) ...[
              Text(
                task.formula ?? '',
                style: Theme.of(context).textTheme.headlineSmall,
              ),
              const SizedBox(height: 16),
              _buildFOLStructure(context, task),
            ],
          ],
        ),
      ),
    );
  }

  Widget _buildFOLStructure(BuildContext context, QuizTask task) {
    final structure = task.structure;
    if (structure == null) {
      return const Text('No structure available.');
    }

    final domain = structure['domain'];
    final unary = structure['unary_predicates'];
    final binary = structure['binary_predicates'];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _buildStructureSection(
          context,
          title: 'Domain',
          child: _buildDomainView(domain),
        ),
        const SizedBox(height: 12),
        _buildStructureSection(
          context,
          title: 'Unary Predicates',
          child: _buildUnaryPredicatesView(unary),
        ),
        const SizedBox(height: 12),
        _buildStructureSection(
          context,
          title: 'Binary Predicates',
          child: _buildBinaryPredicatesView(binary),
        ),
      ],
    );
  }

  Widget _buildStructureSection(
    BuildContext context, {
    required String title,
    required Widget child,
  }) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        border: Border.all(
          color: Theme.of(context).colorScheme.outlineVariant,
        ),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: Theme.of(context).textTheme.titleSmall),
          const SizedBox(height: 8),
          child,
        ],
      ),
    );
  }

  Widget _buildDomainView(dynamic domain) {
    if (domain is! List) {
      return const Text('No domain data.');
    }

    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: domain.map<Widget>((e) {
        return Chip(label: Text('$e'));
      }).toList(),
    );
  }

  Widget _buildUnaryPredicatesView(dynamic unary) {
    if (unary is! Map<String, dynamic> || unary.isEmpty) {
      return const Text('No unary predicates.');
    }

    final keys = unary.keys.toList()..sort();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: keys.map((key) {
        final values = unary[key];
        final list = values is List ? values : <dynamic>[];

        return Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('$key', style: const TextStyle(fontWeight: FontWeight.bold)),
              const SizedBox(height: 6),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: list.map<Widget>((e) {
                  return Chip(
                    label: Text('$e'),
                    visualDensity: VisualDensity.compact,
                  );
                }).toList(),
              ),
            ],
          ),
        );
      }).toList(),
    );
  }

  Widget _buildBinaryPredicatesView(dynamic binary) {
    if (binary is! Map<String, dynamic> || binary.isEmpty) {
      return const Text('No binary predicates.');
    }

    final keys = binary.keys.toList()..sort();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: keys.map((key) {
        final values = binary[key];
        final list = values is List ? values : <dynamic>[];

        return Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('$key', style: const TextStyle(fontWeight: FontWeight.bold)),
              const SizedBox(height: 6),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: list.map<Widget>((pair) {
                  if (pair is List && pair.length == 2) {
                    return Chip(
                      label: Text('(${pair[0]}, ${pair[1]})'),
                      visualDensity: VisualDensity.compact,
                    );
                  }
                  return Chip(
                    label: Text('$pair'),
                    visualDensity: VisualDensity.compact,
                  );
                }).toList(),
              ),
            ],
          ),
        );
      }).toList(),
    );
  }

  Widget _buildAnswerOptions(BuildContext context, QuizTask task) {
    return Wrap(
      spacing: 12,
      runSpacing: 12,
      children: task.options.map((option) {
        final selected = controller.selectedAnswer == option;
        final submitted = controller.hasSubmitted;
        final correct = option == task.correctAnswer;
        final chosenWrong =
            submitted && selected && option != task.correctAnswer;

        Color? borderColor;
        if (submitted && correct) {
          borderColor = Colors.green;
        } else if (chosenWrong) {
          borderColor = Colors.red;
        }

        return SizedBox(
          width: 150,
          child: OutlinedButton(
            style: OutlinedButton.styleFrom(
              side: borderColor != null
                  ? BorderSide(color: borderColor, width: 2)
                  : null,
              backgroundColor: selected
                  ? Theme.of(context).colorScheme.primaryContainer
                  : null,
            ),
            onPressed: submitted ? null : () => controller.selectAnswer(option),
            child: Text(option),
          ),
        );
      }).toList(),
    );
  }

  Widget _buildActionSection(QuizTask task) {
    if (!controller.hasSubmitted) {
      return SizedBox(
        width: double.infinity,
        child: FilledButton(
          onPressed: controller.selectedAnswer == null
              ? null
              : () async {
                  await controller.submitAnswer();
                },
          child: const Text('Submit Answer'),
        ),
      );
    }

    return SizedBox(
      width: double.infinity,
      child: FilledButton(
        onPressed: () async {
          await controller.nextTask();
        },
        child: const Text('Next Task'),
      ),
    );
  }

  Widget _buildExplanationCard(BuildContext context, QuizTask task) {
    final correct = controller.isAnswerCorrect;
    final earned = correct ? task.points : 0;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              correct ? '✔ Correct' : '✘ Incorrect',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            Text('Your answer: ${controller.selectedAnswer}'),
            Text('Correct answer: ${task.correctAnswer}'),
            Text('Points earned: $earned'),
            const SizedBox(height: 12),
            Text(
              'Explanation',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            Text(task.explanation),
            if (task.isPropTruth && task.truthTable != null) ...[
              const SizedBox(height: 16),
              Text(
                'Truth Table',
                style: Theme.of(context).textTheme.titleSmall,
              ),
              const SizedBox(height: 8),
              _buildTruthTable(task),
            ],
            if (task.isPropEquiv && task.equivalenceTable != null) ...[
              const SizedBox(height: 16),
              Text(
                'Equivalence Table',
                style: Theme.of(context).textTheme.titleSmall,
              ),
              const SizedBox(height: 8),
              _buildEquivalenceTable(task),
            ],
          ],
        ),
      ),
    );
  }

  Widget _buildTruthTable(QuizTask task) {
    final truthTable = task.truthTable;
    if (truthTable == null || truthTable.isEmpty) {
      return const Text('No truth table available.');
    }

    final firstRow = truthTable.first;
    if (firstRow is! Map<String, dynamic>) {
      return const Text('Truth table format not supported.');
    }

    final assignment = firstRow['assignment'];
    if (assignment is! Map<String, dynamic>) {
      return const Text('Truth table format not supported.');
    }

    final vars = assignment.keys.toList()..sort();

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: DataTable(
        columns: [
          ...vars.map((v) => DataColumn(label: Text(v))),
          const DataColumn(label: Text('Value')),
        ],
        rows: truthTable.map((row) {
          final mapRow = row as Map<String, dynamic>;
          final rowAssignment = mapRow['assignment'] as Map<String, dynamic>;
          final value = mapRow['value'];

          return DataRow(
            cells: [
              ...vars.map((v) => DataCell(Text('${rowAssignment[v]}'))),
              DataCell(Text('$value')),
            ],
          );
        }).toList(),
      ),
    );
  }

  Widget _buildEquivalenceTable(QuizTask task) {
    final eqTable = task.equivalenceTable;
    if (eqTable == null || eqTable.isEmpty) {
      return const Text('No equivalence table available.');
    }

    final firstRow = eqTable.first;
    if (firstRow is! Map<String, dynamic>) {
      return const Text('Equivalence table format not supported.');
    }

    final assignment = firstRow['assignment'];
    if (assignment is! Map<String, dynamic>) {
      return const Text('Equivalence table format not supported.');
    }

    final vars = assignment.keys.toList()..sort();

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: DataTable(
        columns: [
          ...vars.map((v) => DataColumn(label: Text(v))),
          const DataColumn(label: Text('Left')),
          const DataColumn(label: Text('Right')),
        ],
        rows: eqTable.map((row) {
          final mapRow = row as Map<String, dynamic>;
          final rowAssignment = mapRow['assignment'] as Map<String, dynamic>;
          final leftValue = mapRow['left_value'];
          final rightValue = mapRow['right_value'];

          return DataRow(
            cells: [
              ...vars.map((v) => DataCell(Text('${rowAssignment[v]}'))),
              DataCell(Text('$leftValue')),
              DataCell(Text('$rightValue')),
            ],
          );
        }).toList(),
      ),
    );
  }
}