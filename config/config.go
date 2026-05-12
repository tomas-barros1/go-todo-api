package config

import "github.com/plaid/go-envvar/envvar"

type Config struct {
	DB_DSN    string `envvar:"DB_DSN" default:"root:root@tcp(127.0.0.1:3306)/todo_api_go?charset=utf8mb4&parseTime=True&loc=Local"`
	SecretKey string `envvar:"SECRET_KEY" required:"true"`
}

var Cfg Config

func Load() error {
	return envvar.Parse(&Cfg)
}
