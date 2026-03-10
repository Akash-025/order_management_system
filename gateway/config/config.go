package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
}

var conf *Config


func loadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error to load env.")
	}
	port := os.Getenv("PORT")

	conf = &Config{
		Port: port,
	}
	
}

func GetConfig() *Config{
	if conf == nil {
		loadConfig()
	}
	
	return conf
}