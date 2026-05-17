import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;

import '../models/me_response.dart';
import '../models/quiz_task.dart';

class ApiService {
  static String get baseUrl {
    if (Platform.isAndroid) {
      return 'http://10.0.2.2:8080';
    }
    return 'http://localhost:8080';
  }

  static Future<String> register({
    required String username,
    required String password,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/register'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'username': username,
        'password': password,
      }),
    );

    if (response.statusCode != 200) {
      throw Exception(response.body);
    }

    final json = jsonDecode(response.body) as Map<String, dynamic>;
    return json['token'] as String;
  }

  static Future<String> login({
    required String username,
    required String password,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/login'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'username': username,
        'password': password,
      }),
    );

    if (response.statusCode != 200) {
      throw Exception(response.body);
    }

    final json = jsonDecode(response.body) as Map<String, dynamic>;
    return json['token'] as String;
  }

  static Future<void> logout(String token) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/logout'),
      headers: {
        'Authorization': 'Bearer $token',
      },
    );

    if (response.statusCode != 200) {
      throw Exception(response.body);
    }
  }

  static Future<MeResponse> getMe(String token) async {
    final response = await http.get(
      Uri.parse('$baseUrl/api/me'),
      headers: {
        'Authorization': 'Bearer $token',
      },
    );

    if (response.statusCode != 200) {
      throw Exception(response.body);
    }

    return MeResponse.fromJson(
      jsonDecode(response.body) as Map<String, dynamic>,
    );
  }

  static Future<void> submitAttempt({
    required String token,
    required QuizTask task,
    required String selectedAnswer,
    required bool isCorrect,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/stats'),
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $token',
      },
      body: jsonEncode({
        'task_id': task.id,
        'selected_answer': selectedAnswer,
        'is_correct': isCorrect,
        'logic_type': task.logicType,
        'task_type': task.taskType,
        'difficulty': task.difficulty,
      }),
    );

    if (response.statusCode != 200) {
      throw Exception(response.body);
    }
  }

  static Future<List<QuizTask>> getTasks({
    String? token,
    String mode = 'mixed',
    String? difficulty,
    String? taskType,
    int? limit,
    bool excludeCompleted = false,
  }) async {
    final query = <String, String>{};

    query['mode'] = mode;

    if (difficulty != null && difficulty.isNotEmpty) {
      query['difficulty'] = difficulty;
    }
    if (taskType != null && taskType.isNotEmpty) {
      query['task_type'] = taskType;
    }
    if (limit != null) {
      query['limit'] = '$limit';
    }
    if (excludeCompleted) {
      query['exclude_completed'] = 'true';
    }

    final uri = Uri.parse('$baseUrl/api/tasks')
        .replace(queryParameters: query);

    final response = await http.get(
      uri,
      headers: token != null && token.isNotEmpty
          ? {'Authorization': 'Bearer $token'}
          : {},
    );

    if (response.statusCode != 200) {
      throw Exception(response.body);
    }

    final decoded = jsonDecode(response.body) as List<dynamic>;
    return decoded
        .map((e) => QuizTask.fromJson(e as Map<String, dynamic>))
        .toList();
  }
}