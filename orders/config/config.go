package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr string
	Port string
}

var conf *Config


func loadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error to load env.")
	}
	addr := os.Getenv("ADDR")
	port := os.Getenv("GRPC_PORT")

	conf = &Config{
		Addr: addr,
		Port: port,
	}
	
}

func GetConfig() *Config{
	if conf == nil {
		loadConfig()
	}
	
	return conf
}