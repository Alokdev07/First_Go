package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpSever struct {
	Addr string `yaml:"http_server"`
}
type Config struct {
	Env          string `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	Storage_path string `yaml:"storage_path" env-required:"true"`
	HttpSever    `yaml:"http_server"`
}

func MustLoad() *Config{
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")
	if configPath == ""{
		flags := flag.String("config","","path to configuration file")
		flag.Parse()
		configPath = *flags
		if configPath == ""{
			log.Fatal("config path is not set")
		}
	}
	if _,err := os.Stat(configPath); os.IsNotExist(err){
		log.Fatalf("config file doesn't exists :%s",configPath)
	}
	var cfg Config
	err :=  cleanenv.ReadConfig(configPath,&cfg)
	if err != nil{
		log.Fatalf("can't read file config file%s",err.Error())
	}
	return &cfg
}