package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

//把 YAML 配置文件读进 Go 结构体 的配置加载器

type Config struct {
	Server   ServerConfig   `yaml:"server"` // YAML 文件里的字段名，要映射到结构体里的这些字段
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	RabbitMQ RabbitMQConfig `yaml:"rabbitmq"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type RabbitMQConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// 当方法使用值接收者时，方法内部操作的是接收者的一个副本。这意味着：
// 方法内对接收者的修改不会影响原始变量。
func (c Config) validate() error {
	if c.Server.Port == 0 {
		return errors.New("server.port is required")
	}
	if c.Database.Host == "" {
		return errors.New("database.host is required")
	}
	return nil
}

// 负责YAML配置加载
func Load(filename string) (Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
