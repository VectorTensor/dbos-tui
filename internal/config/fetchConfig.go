package config

import (
    "os"

    "github.com/joho/godotenv"
    "log/slog"
)

func loadEnv(){
  err := godotenv.Load()

  if err != nil{
    slog.Error("Env file not loaded ")
  }

}

func Cfg(key string, defaultValue string) string{
  loadEnv()
  value := os.Getenv(key)
  if value == ""{
    return defaultValue
  }
  slog.Debug(value)

  return value
}
