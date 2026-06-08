package ServerConfig

import "github.com/joho/godotenv"
type Config struct{
	ServerPort string
	DatabaseUrl string
	Environment string
	LogLevel string
}

func LoadConfig () (*Config, error){
	if err = godotenv.Load(); err != nil{
		return nil
	}

	return &Config{
		ServerPort: LoadDataFromConfig("SERVER_PORT", "5000"),
		DatabaseUrl: LoadDataFromConfig("DATABASE_URL", "postgres"),
		Environment: LoadDataFromConfig("ENVIRONMENT", "Development"),
		LogLevel: LoadDataFromConfig("LOG_LEVEL", "info"
	}
}
func LoadDataFromConfig(key, DefaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return key
	}
	return DefaultValue
}
