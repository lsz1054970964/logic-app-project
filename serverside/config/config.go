package config

type Config struct {
	Port        string
	TasksFile    string
	PostgresDSN string
}

func Load() Config {
	return Config{
		Port:     "8080",
		TasksFile: "../generator/tasks.json",
		PostgresDSN: "host=localhost port=5432 user=logicuser password=logicpass dbname=logicquiz sslmode=disable",
	}
}