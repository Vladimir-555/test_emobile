package handler

import (
	"database/sql"
	"emobile/pkg/dateutil"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
	"fmt"
)

type Subscription struct {
	ID          int     `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       float64 `json:"price"` // лучше float64, если в БД NUMERIC, иначе возможна потеря точности при суммировании
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`         // формат YYYY-MM-DD
	EndDate     *string `json:"end_date,omitempty"` // формат YYYY-MM-DD или null
}

type CreateSubscriptionRequest struct {
	UserID      string  `json:"user_id" binding:"required"`
	ServiceName string  `json:"service_name" binding:"required"`
	Price       float64 `json:"price" binding:"required"`// лучше float64, если в БД NUMERIC, иначе возможна потеря точности при суммировании
	StartDate   string  `json:"start_date" binding:"required" example:"10-2025"`
	EndDate     string  `json:"end_date,omitempty" example:"12-2025"`
}

// CreateSubscription godoc
// @Summary Создать подписку
// @Description Добавляет новую запись в таблицу subscription. Дата передаётся в формате MM-YYYY и нормализуется до первого числа месяца.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body CreateSubscriptionRequest true "Данные подписки (дата в формате MM-YYYY)"
// @Success 201 {object} Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [post]
func CreateSubscription(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateSubscriptionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Println("Ошибка JSON:", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		startDate, err := dateutil.ParseMonthYear(req.StartDate)
		if err != nil {
			log.Println("Неверный формат start_date:", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат start_date, ожидается MM-YYYY"})
			return
		}

		var endDate sql.NullTime
		if req.EndDate != "" {
			parsedEnd, err := dateutil.ParseMonthYear(req.EndDate)
			if err != nil {
				log.Println("Неверный формат end_date:", err)
				c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат end_date, ожидается MM-YYYY"})
				return
			}
			endDate = sql.NullTime{Time: parsedEnd, Valid: true}
		}

		var id int
		err = db.QueryRow(`
            INSERT INTO subscription (service_name, price, user_id, start_date, end_date)
            VALUES ($1, $2, $3, $4, $5)
            RETURNING id`,
			req.ServiceName, req.Price, req.UserID, startDate, endDate,
		).Scan(&id)
		if err != nil {
			log.Println("Ошибка INSERT:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		response := Subscription{
			ID:          id,
			ServiceName: req.ServiceName,
			Price:       req.Price,
			UserID:      req.UserID,
			StartDate:   startDate.Format("2006-01-02"),
			EndDate:     formatNullableDate(endDate),
		}

		log.Printf("Создана подписка: id=%d, user_id=%s, service=%s", response.ID, response.UserID, response.ServiceName)
		c.JSON(http.StatusCreated, response)
	}
}

func formatNullableDate(d sql.NullTime) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}

// GetAllSubscriptions godoc
// @Summary Получить все подписки
// @Tags subscriptions
// @Produce json
// @Success 200 {array} Subscription
// @Failure 500 {object} map[string]string
// @Router /subscriptions [get]
func GetAllSubscriptions(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, service_name, price, user_id, start_date, end_date FROM subscription`)
		if err != nil {
			log.Println("Ошибка SELECT:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении данных"})
			return
		}
		defer rows.Close()

		var subscriptions []Subscription
		for rows.Next() {
			var s Subscription
			err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate)
			if err != nil {
				log.Println("Ошибка при чтении строки:", err)
				continue
			}
			subscriptions = append(subscriptions, s)
		}

		if err := rows.Err(); err != nil {
			log.Println("Ошибка после итерации:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обработке данных"})
			return
		}

		log.Printf("Получено %d подписок\n", len(subscriptions))
		c.JSON(http.StatusOK, subscriptions)
	}
}

// GetSubscriptionByID godoc
// @Summary Получить подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path int true "ID подписки"
// @Success 200 {object} Subscription
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [get]
func GetSubscriptionByID(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr) // предотвращает ошибки типов и SQL-инъекции
		if err != nil {
			log.Println("Некорректный ID:", idStr)
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID должен быть числом"})
			return
		}
		var s Subscription
		err = db.QueryRow(`SELECT id, service_name, price, user_id, start_date, end_date FROM subscription WHERE id = $1`, id).
			Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate)
		if err != nil {
			log.Println("Ошибка SELECT по ID:", err)
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}
		log.Println("Получена подписка:", s)
		c.JSON(http.StatusOK, s)
	}
}

type UpdateSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required"`
	Price       float64 `json:"price" binding:"required"`// лучше float64, если в БД NUMERIC, иначе возможна потеря точности при суммировании
	UserID      string `json:"user_id" binding:"required"`
	StartDate   string `json:"start_date" binding:"required" example:"10-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

// UpdateSubscription godoc
// @Summary Обновить подписку
// @Description Обновляет запись в таблице subscription. Дата передаётся в формате MM-YYYY и нормализуется до первого числа месяца.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Param subscription body UpdateSubscriptionRequest true "Данные подписки"
// @Success 200 {object} Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [put]
func UpdateSubscription(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr) // предотвращает ошибки типов и SQL-инъекции
		if err != nil {
			log.Println("Неверный ID:", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
			return
		}
		var req UpdateSubscriptionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Println("Ошибка JSON:", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		startDate, err := dateutil.ParseMonthYear(req.StartDate)
		if err != nil {
			log.Println("Неверный формат start_date:", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат start_date, ожидается MM-YYYY"})
			return
		}

		var endDate sql.NullTime
		if req.EndDate != "" {
			parsedEnd, err := dateutil.ParseMonthYear(req.EndDate)
			if err != nil {
				log.Println("Неверный формат end_date:", err)
				c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат end_date, ожидается MM-YYYY"})
				return
			}
			endDate = sql.NullTime{Time: parsedEnd, Valid: true}
		}

		if req.Price <= 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Цена должна быть положительной"})
				return
		}

		_, err = db.Exec(`
            UPDATE subscription
            SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5
            WHERE id = $6`,
			req.ServiceName, req.Price, req.UserID, startDate, endDate, id,
		)
		if err != nil {
			log.Println("Ошибка UPDATE:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		response := Subscription{
			ID:          id,
			ServiceName: req.ServiceName,
			Price:       req.Price,
			UserID:      req.UserID,
			StartDate:   startDate.Format("2006-01-02"),
			EndDate:     formatNullableDate(endDate),
		}

		log.Printf("Обновлена подписка: id=%d, user_id=%s, service=%s", response.ID, response.UserID, response.ServiceName)
		c.JSON(http.StatusOK, response)
	}
}

// DeleteSubscription godoc
// @Summary Удалить подписку
// @Tags subscriptions
// @Param id path int true "ID подписки"
// @Success 204
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func DeleteSubscription(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr) // предотвращает ошибки типов и SQL-инъекции
		if err != nil {
			log.Println("Некорректный ID:", idStr)
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID должен быть числом"})
			return
		}
		_, err = db.Exec(`DELETE FROM subscription WHERE id = $1`, id)
		if err != nil {
			log.Println("Ошибка DELETE:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		log.Println("Удалена подписка ID:", id)
		c.Status(http.StatusNoContent)
	}
}

// GetTotalAmount godoc
// @Summary Подсчитать сумму подписок
// @Description Возвращает суммарную стоимость подписок за указанный период. Дата передаётся в формате MM-YYYY и нормализуется до первого числа месяца.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param start_date query string true "Начало периода (MM-YYYY)"
// @Param end_date query string true "Конец периода (MM-YYYY)"
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "Название сервиса"
// @Success 200 {object} map[string]int
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/total [get]
func GetTotalAmount(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        startRaw := c.Query("start_date")
        endRaw := c.Query("end_date")
        userID := c.Query("user_id")
        serviceName := c.Query("service_name")

        startDate, err := dateutil.ParseMonthYear(startRaw)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат start_date, ожидается MM-YYYY"})
            return
        }
        endDate, err := dateutil.ParseMonthYear(endRaw)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат end_date, ожидается MM-YYYY"})
            return
        }

        query := `
            SELECT COALESCE(SUM(price), 0)
            FROM subscription
            WHERE start_date >= $1 AND start_date <= $2`
        args := []interface{}{startDate, endDate}
        placeholder := 3

        if userID != "" {
            query += fmt.Sprintf(" AND user_id = $%d", placeholder)
            args = append(args, userID)
            placeholder++
        }
        if serviceName != "" {
            query += fmt.Sprintf(" AND service_name = $%d", placeholder)
            args = append(args, serviceName)
        }

        var total int
        if err := db.QueryRow(query, args...).Scan(&total); err != nil {
            log.Printf("Ошибка запроса: %s\nАргументы: %v\n", query, args)
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при выполнении запроса"})
            return
        }

        c.JSON(http.StatusOK, gin.H{"total": total})
    }
}
