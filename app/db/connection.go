package db

import (
    "database/sql"
    "fmt"
    "log"

    "emobile/config"
    _ "github.com/lib/pq"
)

func Connect() *sql.DB {
    c := config.Settings

    // Строгое подключение с учётом всех параметров
    connStr := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s search_path=%s",
        c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode, c.Schema,
    )

    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("Ошибка подключения к БД:", err)
    }

    if err := db.Ping(); err != nil {
        log.Fatal("БД недоступна:", err)
    }

    // Маскируем пароль в логах
    log.Printf("Подключение к БД: host=%s port=%d user=%s password=*** dbname=%s sslmode=%s schema=%s",
        c.Host, c.Port, c.User, c.Name, c.SSLMode, c.Schema,
    )

    return db
}
