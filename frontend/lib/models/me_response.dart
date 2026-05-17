class MeResponse {
  final int userId;
  final String username;
  final String themeMode;
  final String logicMode;
  final int points;
  final int totalSolved;
  final int correct;
  final int incorrect;
  final double accuracy;
  final int propCorrect;
  final int propTotal;
  final int folCorrect;
  final int folTotal;

  MeResponse({
    required this.userId,
    required this.username,
    required this.themeMode,
    required this.logicMode,
    required this.points,
    required this.totalSolved,
    required this.correct,
    required this.incorrect,
    required this.accuracy,
    required this.propCorrect,
    required this.propTotal,
    required this.folCorrect,
    required this.folTotal,
  });

  factory MeResponse.fromJson(Map<String, dynamic> json) {
    return MeResponse(
      userId: json['user_id'] as int,
      username: json['username'] as String,
      themeMode: json['theme_mode'] as String,
      logicMode: json['logic_mode'] as String,
      points: json['points'] as int,
      totalSolved: json['total_solved'] as int,
      correct: json['correct'] as int,
      incorrect: json['incorrect'] as int,
      accuracy: (json['accuracy'] as num).toDouble(),
      propCorrect: json['prop_correct'] as int,
      propTotal: json['prop_total'] as int,
      folCorrect: json['fol_correct'] as int,
      folTotal: json['fol_total'] as int,
    );
  }
}