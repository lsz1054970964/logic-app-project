import 'dart:convert';
import 'package:flutter/services.dart';
import '../models/quiz_task.dart';

class TaskLoader {
  static Future<List<QuizTask>> loadTasks() async {
    final raw = await rootBundle.loadString('assets/data/tasks.json');
    final decoded = jsonDecode(raw) as List<dynamic>;

    return decoded
        .map((e) => QuizTask.fromJson(e as Map<String, dynamic>))
        .toList();
  }
}