class QuizTask {
  final String id;
  final String logicType;
  final String taskType;
  final String difficulty;
  final int points;
  final String questionText;
  final String? formula;
  final String? formulaLeft;
  final String? formulaRight;
  final Map<String, dynamic>? assignment;
  final Map<String, dynamic>? structure;
  final List<String> options;
  final String correctAnswer;
  final String explanation;
  final List<dynamic>? truthTable;
  final List<dynamic>? equivalenceTable;

  QuizTask({
    required this.id,
    required this.logicType,
    required this.taskType,
    required this.difficulty,
    required this.points,
    required this.questionText,
    required this.options,
    required this.correctAnswer,
    required this.explanation,
    this.formula,
    this.formulaLeft,
    this.formulaRight,
    this.assignment,
    this.structure,
    this.truthTable,
    this.equivalenceTable,
  });

  factory QuizTask.fromJson(Map<String, dynamic> json) {
    return QuizTask(
      id: json['id'] as String,
      logicType: json['logic_type'] as String,
      taskType: json['task_type'] as String,
      difficulty: (json['difficulty'] as String?) ?? 'unknown',
      points: json['points'] as int,
      questionText: json['question_text'] as String,
      formula: json['formula'] as String?,
      formulaLeft: json['formula_left'] as String?,
      formulaRight: json['formula_right'] as String?,
      assignment: json['assignment'] as Map<String, dynamic>?,
      structure: json['structure'] as Map<String, dynamic>?,
      options: (json['options'] as List<dynamic>).cast<String>(),
      correctAnswer: json['correct_answer'] as String,
      explanation: json['explanation'] as String,
      truthTable: json['truth_table'] as List<dynamic>?,
      equivalenceTable: json['equivalence_table'] as List<dynamic>?,
    );
  }

  bool get isPropTruth =>
      logicType == 'propositional' && taskType == 'truth_evaluation';

  bool get isPropEquiv =>
      logicType == 'propositional' && taskType == 'equivalence';

  bool get isFOL =>
      logicType == 'fol' && taskType == 'model_checking';

  String get assignmentText {
    if (assignment == null || assignment!.isEmpty) return '';
    final entries = assignment!.entries.toList()
      ..sort((a, b) => a.key.compareTo(b.key));
    return entries.map((e) => '${e.key} = ${e.value}').join('\n');
  }

  String get structureText {
    if (structure == null) return '';

    final buffer = StringBuffer();

    final domain = structure!['domain'];
    if (domain is List) {
      buffer.writeln('Domain: {${domain.join(', ')}}');
    }

    final unary = structure!['unary_predicates'];
    if (unary is Map<String, dynamic>) {
      unary.forEach((key, value) {
        if (value is List) {
          buffer.writeln('$key: {${value.join(', ')}}');
        }
      });
    }

    final binary = structure!['binary_predicates'];
    if (binary is Map<String, dynamic>) {
      binary.forEach((key, value) {
        if (value is List) {
          final pairs = value
              .map((e) => e is List && e.length == 2 ? '(${e[0]}, ${e[1]})' : '$e')
              .join(', ');
          buffer.writeln('$key: {$pairs}');
        }
      });
    }

    return buffer.toString().trim();
  }
}