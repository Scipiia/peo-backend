package main

import (
	"net/http"
	"os"
	"path/filepath"
	getadmincoef "vue-golang/http-server/admin/get"
	saveadmincoef "vue-golang/http-server/admin/save"
	upadmincoef "vue-golang/http-server/admin/update"
	authLDAP "vue-golang/http-server/auth"
	generateexcel "vue-golang/http-server/generate-report/generate-excel"
	gethealth "vue-golang/http-server/health/get"
	"vue-golang/http-server/health/ready"
	getmaterials "vue-golang/http-server/materials/get"
	getorder "vue-golang/http-server/order-dem/get"
	getordernorm "vue-golang/http-server/order-norm/get"
	saveordernorm "vue-golang/http-server/order-norm/save"
	putordernorm "vue-golang/http-server/order-norm/update"
	recalculatenorm "vue-golang/http-server/recalculate-norm"
	gettemplate "vue-golang/http-server/template/get"
	savetemplate "vue-golang/http-server/template/save"
	uptemplate "vue-golang/http-server/template/update"
	getWorkers "vue-golang/http-server/workers/get"
	saveWorkers "vue-golang/http-server/workers/save"
	"vue-golang/internal/middleware/auth"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
	swagger "github.com/swaggo/http-swagger"
)

func routes(app *App) *chi.Mux {
	router := chi.NewRouter()

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8081", "http://localhost:5173"}, // Разрешаем запросы с фронтенда
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	})

	router.Use(corsHandler.Handler)

	router.Use(middleware.RequestID)
	//ip пользователя
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	//router.Use(middleware.URLFormat)

	// login
	router.Post("/api/auth/login", authLDAP.HandleLogin(app.Log, app.ConfigClient, app.JWTService))
	router.With(
		auth.JWTAuth(app.JWTService),
		auth.RequirePermission("norms:read"),
	).Get("/api/auth/test", authLDAP.HandleTestProtected(app.Log))

	router.Get("/swagger/*", swagger.WrapHandler)

	// получение заказов + детали
	router.Get("/api/orders", getorder.GetOrdersFilter(app.Log, app.Storage))
	router.Get("/api/orders/order/{orderNum}", getorder.GetOrderDetails(app.Log, app.Storage))

	// получение шаблонов
	router.Get("/api/template", gettemplate.GetTemplatesByCode(app.Log, app.Service.TemplateService))
	router.Get("/api/all_templates", gettemplate.GetAllTemplates(app.Log, app.Service.TemplateService))

	// сохранение нормированных нарядов
	router.Post("/api/orders/order-norm/operations", saveordernorm.SaveNormOrderOperation(app.Log, app.Storage))

	// обновление статуса нормировки(отмена)
	router.Post("/api/orders/cancel", putordernorm.UpdateCancelStatus(app.Log, app.Storage))

	// get получение нормированного наряда
	router.Get("/api/orders/order/norm/{id}", getordernorm.GetNormOrder(app.Log, app.Storage))
	// получение нескольких заказов нормирования(связанных между собой)
	router.Get("/api/orders/order-norm/by-order", getordernorm.GetNormOrdersOrderNum(app.Log, app.Storage))
	router.Get("/api/orders/order-norm/{id}/details", getordernorm.DoubleReportOrder(app.Log, app.Storage))

	// get получение всех нормированных нарядов
	router.Get("/api/orders/order/norm/all", getordernorm.GetNormOrders(app.Log, app.Storage))

	// update обновление нормированного наряда
	router.Put("/api/orders/order/norm/update/{id}", putordernorm.UpdateNormOrderOperation(app.Log, app.Storage))

	// назначение сотрудников
	router.Post("/api/workers", saveWorkers.SaveWorkersOperation(app.Log, app.Storage))
	// получение всех сотрудников
	router.Get("/api/workers/all", getWorkers.GetWorkers(app.Log, app.Storage))

	// финальные маршруты для всех готовых заказов и возможность провалиться в них
	router.Get("/api/all_final_order", getordernorm.FinalReportNormOrders(app.Log, app.Storage))

	//на будущее, маршрут для правки заказов через админку
	//router.Get("/api/allians/{order_num}", get.FinalReportNormOrder(app.Log, app.Storage))

	// финальное обновление
	router.Put("/api/final/update/{id}", putordernorm.UpdateFinalOrder(app.Log, app.Storage))

	// Материалы к заказу
	router.Get("/api/materials", getmaterials.GetMaterials(app.Log, app.Storage))
	router.Post("/api/materials/calculation", recalculatenorm.CalculateNormOperations(app.Log, app.Service.RecalculateService))

	// генерация excel
	router.Get("/api/report/excel", generateexcel.GenerateReportExcel(app.Log, app.Service.GenerateExcelService))

	// вытягивание москиток
	// сохранение и расчет водоотливов
	router.Post("/api/orders/nashchelnik/calc", saveordernorm.SaveNashchelnikCalc(app.Log, app.Storage))
	router.Get("/api/orders/nashchelnik/raw/{id}", getordernorm.GetNashchelnikRawHandler(app.Log, app.Storage))

	router.Get("/api/orders/{id}/vitr-assign", getordernorm.GetVitrageAssignments(app.Log, app.Storage))

	// adminPanel
	adminRouter := chi.NewRouter()
	adminRouter.Use(auth.JWTAuth(app.JWTService))

	adminRouter.Get("/all_templates", gettemplate.GetAllTemplatesAdmin(app.Log, app.Service.TemplateService))
	adminRouter.Get("/template", gettemplate.GetTemplatesByCodeAdmin(app.Log, app.Service.TemplateService))
	adminRouter.Put("/template/update/{id}", uptemplate.UpdateTemplateAdmin(app.Log, app.Service.TemplateService))
	adminRouter.Post("/template/new", savetemplate.SaveTemplateAdmin(app.Log, app.Service.TemplateService))
	adminRouter.Get("/coefficient", getadmincoef.GetCoefficientAdmin(app.Log, app.Storage))
	adminRouter.Put("/coefficient/update", upadmincoef.UpdateCoefficientAdmin(app.Log, app.Storage))
	adminRouter.Get("/employees", getadmincoef.GetAllEmployeesAdmin(app.Log, app.Storage))
	adminRouter.Get("/employees/teams", getadmincoef.GetAllTeams(app.Log, app.Storage))
	adminRouter.Put("/employees/update/{id}", upadmincoef.UpdateEmployeesAdmin(app.Log, app.Storage))
	adminRouter.Post("/employees/save", saveadmincoef.SaveEmployerAdmin(app.Log, app.Storage))
	//
	router.Mount("/api/admin", adminRouter)
	//
	//  Статика, vue
	frontendDir := "./frontend-dist"
	if _, err := os.Stat(frontendDir); os.IsNotExist(err) {
		app.Log.Error("Папка фронтенда не найдена", "path", frontendDir)
		os.Exit(1) // или panic — лучше упасть при старте
	}

	//Отдаём статические файлы: assets/, js/, css/, img/, favicon.ico и т.д.
	fileServer := http.StripPrefix("/", http.FileServer(http.Dir(frontendDir)))

	// Регистрируем точные префиксы для ассетов
	router.Handle("/assets/*", fileServer)
	router.Handle("/js/*", fileServer)
	router.Handle("/css/*", fileServer)
	router.Handle("/img/*", fileServer)
	//router.Handle("/favicon.ico", fileServer)

	router.Handle("/admin/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("./frontend-dist", "index.html"))
	}))

	//SPA fallback: любой другой путь → index.html
	router.HandleFunc("/*", func(w http.ResponseWriter, r *http.Request) {
		// Проверяем, существует ли файл — если да, отдаем его
		path := filepath.Join(frontendDir, r.URL.Path)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			http.ServeFile(w, r, path)
			return
		}
		// Иначе — SPA
		http.ServeFile(w, r, filepath.Join(frontendDir, "index.html"))
	})

	router.Get("/health", gethealth.Health(app.Log))
	router.Get("/ready", ready.Ready(app.Log, app.Storage))

	return router
}
