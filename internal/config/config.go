package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	MinIO    MinIOConfig    `mapstructure:"minio"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Monitor  MonitorConfig  `mapstructure:"monitor"`
	Migrator MigratorConfig `mapstructure:"migrator"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

type MinIOConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	UseSSL    bool   `mapstructure:"use_ssl"`
	Bucket    string `mapstructure:"bucket"`
}

type StorageConfig struct {
	LocalPath string `mapstructure:"local_path"`
}

type MonitorConfig struct {
	Cron string `mapstructure:"cron"`
}

type MigratorConfig struct {
	Cron                 string  `mapstructure:"cron"`
	DiskUsageThreshold   float64 `mapstructure:"disk_usage_threshold"`
	ColdAccessDays       int     `mapstructure:"cold_access_days"`
	AccessCountThreshold int     `mapstructure:"access_count_threshold"`
}

var App Config

func Load() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5432")
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "postgres")
	viper.SetDefault("database.dbname", "storage_gateway")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("minio.endpoint", "localhost:9000")
	viper.SetDefault("minio.access_key", "minioadmin")
	viper.SetDefault("minio.secret_key", "minioadmin")
	viper.SetDefault("minio.use_ssl", false)
	viper.SetDefault("minio.bucket", "cold-storage")
	viper.SetDefault("storage.local_path", "./data/hot")
	viper.SetDefault("monitor.cron", "0 * * * *")
	viper.SetDefault("migrator.cron", "0 2 * * *")
	viper.SetDefault("migrator.disk_usage_threshold", 80.0)
	viper.SetDefault("migrator.cold_access_days", 30)
	viper.SetDefault("migrator.access_count_threshold", 0)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	return viper.Unmarshal(&App)
}
