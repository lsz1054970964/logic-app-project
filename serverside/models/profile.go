package models

type MeResponse struct {
	UserID      int    `json:"user_id"`
	Username    string `json:"username"`
	ThemeMode   string `json:"theme_mode"`
	LogicMode   string `json:"logic_mode"`

	Points      int     `json:"points"`
	TotalSolved int     `json:"total_solved"`
	Correct     int     `json:"correct"`
	Incorrect   int     `json:"incorrect"`
	Accuracy    float64 `json:"accuracy"`

	PropCorrect int `json:"prop_correct"`
	PropTotal   int `json:"prop_total"`
	FolCorrect  int `json:"fol_correct"`
	FolTotal    int `json:"fol_total"`
}