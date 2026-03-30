package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	GRPCPort string
}

var conf *Config


func loadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error to load env.")
	}
	port := os.Getenv("PORT")
	grpcPort := os.Getenv("GRPCPORT")

	conf = &Config{
		Port: port,
		GRPCPort: grpcPort,
	}
	
}

func GetConfig() *Config{
	if conf == nil {
		loadConfig()
	}
	
	return conf
}