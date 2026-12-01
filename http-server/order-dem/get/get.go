package get

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"
	"vue-golang/internal/model"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type OrderDetailsGetter interface {
	GetOrderDetails(ctx context.Context, orderNum string) ([]*model.ResultOrderDetails, error)
}

// GetOrderDetails возвращает заказ с изделиями по номеру
// @Summary Получить детали заказа по номеру
// @Tags orders
// @Produce json
// @Param orderNum path string true "Номер заказа"
// @Success 200 {array} model.ResultOrderDetails
// @Failure 500 {string} string "Internal server error"
// @Router /api/orders/{orderNum} [get]
func GetOrderDetails(log *slog.Logger, order OrderDetailsGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handler.get_orders.GetOrderDetails"

		orderNum := chi.URLParam(r, "orderNum")

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		details, err := order.GetOrderDetails(ctx, orderNum)
		if err != nil {
			log.With(slog.String("op", op), slog.String("error", err.Error())).Error("ошибка получения заказов из дем")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		render.JSON(w, r, details)
	}
}

type OrdersGetter interface {
	GetOrdersMonth(ctx context.Context, year int, month int, search string) ([]*model.Order, error)
}

// GetOrdersFilter возвращает список заказов с фильтром по году/месяцу или по номеру заказа
// @Summary Получить заказы
// @Tags orders
// @Produce json
// @Param year query int false "Год (обязателен, если не указан search)"
// @Param month query int false "Месяц (обязателен, если не указан search)"
// @Param search query string false "Поиск по номеру заказа (если указан — year/month не нужны)"
// @Success 200 {array} model.Order
// @Failure 400 {string} string "Missing year or month / Invalid year / Invalid month"
// @Failure 500 {string} string "Internal server error"
// @Router /api/orders [get]
func GetOrdersFilter(log *slog.Logger, getOrders OrdersGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handler.orders.orders.GetOrdersFilter"

		yearStr := r.URL.Query().Get("year")
		monthStr := r.URL.Query().Get("month")
		search := r.URL.Query().Get("search")

		var year, month int
		var err error

		if search == "" {
			if yearStr == "" || monthStr == "" {
				log.Error("Missing year or month in query parameters", slog.Bool("has_search", search != ""))
				http.Error(w, "Missing year or month", http.StatusBadRequest)
				return
			}

			year, err = strconv.Atoi(yearStr)
			if err != nil {
				log.With(slog.String("op", op), slog.String("error", err.Error())).Error("некорректный год")
				http.Error(w, "Invalid year", http.StatusBadRequest)
				return
			}

			month, err = strconv.Atoi(monthStr)
			if err != nil {
				log.With(slog.String("op", op), slog.String("error", err.Error())).Error("некорректный месяц")
				http.Error(w, "Invalid month", http.StatusBadRequest)
				return
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		orders, err := getOrders.GetOrdersMonth(ctx, year, month, search)
		if err != nil {
			log.With(slog.String("op", op), slog.String("error", err.Error())).Error("ошибка получения заказов из дем")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		render.JSON(w, r, orders)
	}
}
