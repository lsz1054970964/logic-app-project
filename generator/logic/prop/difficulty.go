package prop

type Difficulty int

// 3 difficulty levels
const (
	Easy Difficulty = iota
	Medium
	Hard
)

type DifficultyConfig struct {
	MaxDepth      int // maximum formula depth
	MinDepth      int // minimum formula depth
	MaxVariables  int // number of variables used
	AllowNegation bool // whether certain operators are allowed
}

var DifficultySettings = map[Difficulty]DifficultyConfig{

	Easy: {
		MaxDepth:      4,
		MinDepth:      2,
		MaxVariables:  3,
		AllowNegation: true,
	},

	Medium: {
		MaxDepth:      5,
		MinDepth:      3,
		MaxVariables:  4,
		AllowNegation: true,
	},

	Hard: {
		MaxDepth:      6,
		MinDepth:      3,
		MaxVariables:  5,
		AllowNegation: true,
	},
}

func DifficultyString(d Difficulty) string {
	switch d {
	case Easy:
		return "easy"
	case Medium:
		return "medium"
	case Hard:
		return "hard"
	default:
		return "unknown"
	}
}