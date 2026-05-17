import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../models/logic_mode.dart';
import '../models/me_response.dart';
import '../models/quiz_task.dart';
import '../models/api_service.dart';

class AppController extends ChangeNotifier {
  int _currentIndex = 0;

  ThemeMode _themeMode = ThemeMode.light;
  LogicMode _logicMode = LogicMode.mixed;

  bool _isLoggedIn = false;
  bool _isGuest = true;
  String _username = '';
  String? _authToken;

  final List<QuizTask> _allTasks = [];
  int _currentTaskIndex = 0;
  String? _selectedAnswer;
  bool _hasSubmitted = false;

  int _points = 0;
  int _totalSolved = 0;
  int _correct = 0;
  int _incorrect = 0;

  int _propCorrect = 0;
  int _propTotal = 0;
  int _folCorrect = 0;
  int _folTotal = 0;

  bool _isInitialized = false;

  int get currentIndex => _currentIndex;
  ThemeMode get themeMode => _themeMode;
  LogicMode get logicMode => _logicMode;

  bool get isLoggedIn => _isLoggedIn;
  bool get isGuest => _isGuest;
  String get username => _username;
  String? get authToken => _authToken;

  int get points => _points;
  int get totalSolved => _totalSolved;
  int get correct => _correct;
  int get incorrect => _incorrect;

  int get propCorrect => _propCorrect;
  int get propTotal => _propTotal;
  int get folCorrect => _folCorrect;
  int get folTotal => _folTotal;

  bool get isInitialized => _isInitialized;

  double get accuracy {
    if (_totalSolved == 0) return 0;
    return (_correct / _totalSolved) * 100;
  }

  List<QuizTask> get allTasks => List.unmodifiable(_allTasks);

  List<QuizTask> get filteredTasks {
    switch (_logicMode) {
      case LogicMode.propositional:
        return _allTasks.where((t) => t.logicType == 'propositional').toList();
      case LogicMode.fol:
        return _allTasks.where((t) => t.logicType == 'fol').toList();
      case LogicMode.mixed:
        return _allTasks;
    }
  }

  QuizTask? get currentTask {
    final tasks = filteredTasks;
    if (tasks.isEmpty) return null;

    if (_currentTaskIndex >= tasks.length) {
      _currentTaskIndex = 0;
    }

    return tasks[_currentTaskIndex];
  }

  String? get selectedAnswer => _selectedAnswer;
  bool get hasSubmitted => _hasSubmitted;

  bool get isAnswerCorrect {
    final task = currentTask;
    if (task == null || _selectedAnswer == null) return false;
    return _selectedAnswer == task.correctAnswer;
  }

  Future<void> initialize() async {
    final prefs = await SharedPreferences.getInstance();

    _themeMode = _themeModeFromString(prefs.getString('theme_mode'));
    _logicMode = LogicModeLabel.fromStorageValue(
      prefs.getString('logic_mode'),
    );

    _points = prefs.getInt('points') ?? 0;
    _totalSolved = prefs.getInt('total_solved') ?? 0;
    _correct = prefs.getInt('correct') ?? 0;
    _incorrect = prefs.getInt('incorrect') ?? 0;

    _propCorrect = prefs.getInt('prop_correct') ?? 0;
    _propTotal = prefs.getInt('prop_total') ?? 0;
    _folCorrect = prefs.getInt('fol_correct') ?? 0;
    _folTotal = prefs.getInt('fol_total') ?? 0;

    _currentTaskIndex = prefs.getInt('current_task_index') ?? 0;

    _isLoggedIn = prefs.getBool('is_logged_in') ?? false;
    _isGuest = prefs.getBool('is_guest') ?? true;
    _username = prefs.getString('username') ?? '';
    _authToken = prefs.getString('auth_token');

    if (_authToken != null && _authToken!.isNotEmpty) {
      try {
        await refreshRemoteProfile();
        await refreshTasksForCurrentMode();
        _isLoggedIn = true;
        _isGuest = false;
      } catch (_) {
        _authToken = null;
        await prefs.remove('auth_token');
        _isLoggedIn = false;
        _isGuest = true;
      }
    }

    _isInitialized = true;
    notifyListeners();
  }

  void setCurrentIndex(int index) {
    _currentIndex = index;
    notifyListeners();
  }

  void setThemeMode(ThemeMode mode) {
    _themeMode = mode;
    _saveSettings();
    notifyListeners();
  }

  void setLogicMode(LogicMode mode) {
  _logicMode = mode;
  _currentTaskIndex = 0;
  _selectedAnswer = null;
  _hasSubmitted = false;
  _saveSettings();

  if (_isLoggedIn && _authToken != null && _authToken!.isNotEmpty) {
    refreshTasksForCurrentMode();
  }

  notifyListeners();
}

  void continueAsGuest() {
  _isGuest = true;
  _isLoggedIn = false;
  _username = '';
  _authToken = null;

  _allTasks.clear();
  _currentTaskIndex = 0;
  _selectedAnswer = null;
  _hasSubmitted = false;

  _saveAuthToken();
  _saveLocalProfileState();
  notifyListeners();
}

  Future<String?> registerAsync(String username, String password) async {
    try {
      final token = await ApiService.register(
        username: username,
        password: password,
      );

      _authToken = token;
      await _saveAuthToken();

      await refreshRemoteProfile();
      await refreshTasksForCurrentMode();
      await _saveLocalProfileState();

      notifyListeners();
      return null;
    } catch (e) {
      return e.toString();
    }
  }

  Future<String?> loginAsync(String username, String password) async {
    try {
      final token = await ApiService.login(
        username: username,
        password: password,
      );

      _authToken = token;
      await _saveAuthToken();

      await refreshRemoteProfile();
      await refreshTasksForCurrentMode();
      await _saveLocalProfileState();

      notifyListeners();
      return null;
    } catch (e) {
      return e.toString();
    }
  }

  Future<void> logoutAsync() async {
  try {
    if (_authToken != null && _authToken!.isNotEmpty) {
      await ApiService.logout(_authToken!);
    }
  } catch (_) {
    // Ignore remote logout failure locally
  }

  _authToken = null;
  await _saveAuthToken();

  _username = '';
  _isLoggedIn = false;
  _isGuest = true;

  _allTasks.clear();
  _currentTaskIndex = 0;
  _selectedAnswer = null;
  _hasSubmitted = false;

  await _saveLocalProfileState();
  notifyListeners();
}

  Future<void> refreshRemoteProfile() async {
    if (_authToken == null || _authToken!.isEmpty) return;

    final MeResponse me = await ApiService.getMe(_authToken!);

    _username = me.username;
    _isLoggedIn = true;
    _isGuest = false;

    _points = me.points;
    _totalSolved = me.totalSolved;
    _correct = me.correct;
    _incorrect = me.incorrect;
    _propCorrect = me.propCorrect;
    _propTotal = me.propTotal;
    _folCorrect = me.folCorrect;
    _folTotal = me.folTotal;

    notifyListeners();
  }

  Future<void> refreshTasksForCurrentMode() async {
    try {
      if (_isLoggedIn && _authToken != null && _authToken!.isNotEmpty) {
        final backendMode = switch (_logicMode) {
          LogicMode.propositional => 'propositional',
          LogicMode.fol => 'fol',
          LogicMode.mixed => 'mixed',
        };

        final tasks = await ApiService.getTasks(
          token: _authToken,
          mode: backendMode,
          excludeCompleted: true,
        );

        _allTasks
          ..clear()
          ..addAll(tasks);
      }

      if (_currentTaskIndex >= _allTasks.length) {
        _currentTaskIndex = 0;
      }

      notifyListeners();
    } catch (_) {
      // Keep existing tasks if backend refresh fails
    }
  }

  void setTasks(List<QuizTask> tasks) {
    // For guest mode / local asset loading
    if (_isLoggedIn && _authToken != null && _authToken!.isNotEmpty) {
      return;
    }

    _allTasks
      ..clear()
      ..addAll(tasks);

    if (_currentTaskIndex >= _allTasks.length) {
      _currentTaskIndex = 0;
    }

    _selectedAnswer = null;
    _hasSubmitted = false;
    notifyListeners();
  }

  void selectAnswer(String answer) {
    if (_hasSubmitted) return;
    _selectedAnswer = answer;
    notifyListeners();
  }

  Future<void> submitAnswer() async {
    final task = currentTask;
    if (task == null || _selectedAnswer == null || _hasSubmitted) return;

    _hasSubmitted = true;

    // Guest/local mode still updates local stats immediately.
    if (!_isLoggedIn) {
      _totalSolved++;

      if (task.logicType == 'propositional') {
        _propTotal++;
      } else if (task.logicType == 'fol') {
        _folTotal++;
      }

      final correctNow = _selectedAnswer == task.correctAnswer;

      if (correctNow) {
        _correct++;
        _points += task.points;

        if (task.logicType == 'propositional') {
          _propCorrect++;
        } else if (task.logicType == 'fol') {
          _folCorrect++;
        }
      } else {
        _incorrect++;
      }

      await _saveProgress();
      notifyListeners();
      return;
    }

    // Logged-in mode:
    // backend is the source of truth for synced stats.
    notifyListeners();

    if (_authToken != null && _authToken!.isNotEmpty) {
      try {
        await ApiService.submitAttempt(
          token: _authToken!,
          task: task,
          selectedAnswer: _selectedAnswer!,
          isCorrect: _selectedAnswer == task.correctAnswer,
        );

        await refreshRemoteProfile();
        await _saveProgress();
      } catch (_) {
        // Keep app usable if backend sync fails
      }
    }
  }

  Future<void> nextTask() async {
    if (_isLoggedIn && _authToken != null && _authToken!.isNotEmpty) {
      await refreshTasksForCurrentMode();
      _currentTaskIndex = 0;
    } else {
      if (filteredTasks.isEmpty) return;
      _currentTaskIndex = (_currentTaskIndex + 1) % filteredTasks.length;
    }

    _selectedAnswer = null;
    _hasSubmitted = false;

    await _saveProgress();
    notifyListeners();
  }

  Future<void> _saveProgress() async {
    final prefs = await SharedPreferences.getInstance();

    await prefs.setInt('points', _points);
    await prefs.setInt('total_solved', _totalSolved);
    await prefs.setInt('correct', _correct);
    await prefs.setInt('incorrect', _incorrect);

    await prefs.setInt('prop_correct', _propCorrect);
    await prefs.setInt('prop_total', _propTotal);
    await prefs.setInt('fol_correct', _folCorrect);
    await prefs.setInt('fol_total', _folTotal);

    await prefs.setInt('current_task_index', _currentTaskIndex);
  }

  Future<void> _saveSettings() async {
    final prefs = await SharedPreferences.getInstance();

    await prefs.setString('theme_mode', _themeModeString(_themeMode));
    await prefs.setString('logic_mode', _logicMode.storageValue);
  }

  Future<void> _saveLocalProfileState() async {
    final prefs = await SharedPreferences.getInstance();

    await prefs.setBool('is_logged_in', _isLoggedIn);
    await prefs.setBool('is_guest', _isGuest);
    await prefs.setString('username', _username);
  }

  Future<void> _saveAuthToken() async {
    final prefs = await SharedPreferences.getInstance();

    if (_authToken == null || _authToken!.isEmpty) {
      await prefs.remove('auth_token');
    } else {
      await prefs.setString('auth_token', _authToken!);
    }
  }

  String _themeModeString(ThemeMode mode) {
    switch (mode) {
      case ThemeMode.light:
        return 'light';
      case ThemeMode.dark:
        return 'dark';
      case ThemeMode.system:
        return 'system';
    }
  }

  ThemeMode _themeModeFromString(String? value) {
    switch (value) {
      case 'dark':
        return ThemeMode.dark;
      case 'system':
        return ThemeMode.system;
      case 'light':
      default:
        return ThemeMode.light;
    }
  }
}