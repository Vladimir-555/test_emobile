package config

import (
    log "log"
    "os"
    "strconv"

    "github.com/joho/godotenv"
    "github.com/spf13/viper"
)

// DBConfig — строго типизированная структура конфигурации БД
type DBConfig struct {
    Host     string
    Port     int
    User     string
    Password string
    Name     string
    SSLMode  string
    Schema   string
}

var Settings DBConfig

func Load() {
    // Загружаем переменные из .env, если файл существует
    _ = godotenv.Load(".env") // не паникуем, если .env отсутствует

    // Настройка Viper для чтения config.yaml
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(".")

    if err := viper.ReadInConfig(); err != nil {
        log.Println("config.yaml не найден, читаем из .env")
    }

    // Чтение из YAML-конфига
    Settings = DBConfig{
        Host:     viper.GetString("database.host"),
        Port:     viper.GetInt("database.port"),
        User:     viper.GetString("database.user"),
        Password: viper.GetString("database.password"),
        Name:     viper.GetString("database.name"),
        SSLMode:  viper.GetString("database.sslmode"),
        Schema:   viper.GetString("database.schema"),
    }

    // Fallback из ENV, если YAML не сработал или пуст
    if Settings.Host == "" {
        Settings.Host = os.Getenv("DB_HOST")
        Settings.Port, _ = strconv.Atoi(os.Getenv("DB_PORT"))
        Settings.User = os.Getenv("DB_USER")
        Settings.Password = os.Getenv("DB_PASSWORD")
        Settings.Name = os.Getenv("DB_NAME")
        Settings.SSLMode = os.Getenv("DB_SSLMODE")
        Settings.Schema = os.Getenv("DB_SCHEMA")
    }

    // Можно добавить валидацию: если Host или Name пусты — логировать ошибку

    log.Printf("Конфигурация загружена: {Host:%s Port:%d User:%s Password:*** Name:%s SSLMode:%s Schema:%s}\n",
        Settings.Host,
        Settings.Port,
        Settings.User,
        Settings.Name,
        Settings.SSLMode,
        Settings.Schema,
    )
}
