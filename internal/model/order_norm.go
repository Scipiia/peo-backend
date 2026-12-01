package model

import (
	"time"
)

type OrderNormDetails struct {
	OrderNum        string          `json:"order_num"`
	TemplateCode    string          `json:"template_code"`
	Name            string          `json:"name"`
	Count           float64         `json:"count"`
	TotalTime       float64         `json:"total_time"`
	Operations      []NormOperation `json:"operations"`
	Type            string          `json:"type"`
	PartType        string          `json:"part_type"`
	ParentAssembly  string          `json:"parent_assembly"`
	ParentProductID *int64          `json:"parent_product_id"`
	Customer        string          `json:"customer"`
	Position        int             `json:"position"`
	Status          string          `json:"status"`
	Systema         string          `json:"systema"`
	TypeIzd         string          `json:"type_izd"`
	Profile         string          `json:"profile"`
	Sqr             float64         `json:"sqr"`
}

type NormOperation struct {
	Name            string           `json:"operation_name"`
	Label           string           `json:"operation_label"`
	Count           float64          `json:"count"`
	Value           float64          `json:"value"`
	Minutes         float64          `json:"minutes"`
	AssignedWorkers []AssignedWorker `json:"assign_workers,omitempty"`
}

type AssignedWorker struct {
	EmployeeID    int64   `json:"employee_id"`
	ActualMinutes float64 `json:"actual_minutes"`
	ActualValue   float64 `json:"actual_value"`
}

type GetOrderDetails struct {
	ID              int64           `json:"id"`
	OrderNum        string          `json:"order_num"`
	Name            string          `json:"name"`
	Count           float64         `json:"count"`
	TotalTime       float64         `json:"total_time"`
	CreatedAT       time.Time       `json:"created_at"`
	UpdatedAT       time.Time       `json:"updated_at"`
	Operations      []NormOperation `json:"operations"`
	Type            string          `json:"type"`
	PartType        string          `json:"part_type"`
	ParentAssembly  string          `json:"parent_assembly"`
	ParentProductID *int64          `json:"parent_product_id"`
	Status          *string         `json:"status"`
	TemplateCode    string          `json:"template_code"`
	HeadName        *string         `json:"head_name"`
	TypeIzd         string          `json:"type_izd"`
	ReadyDate       *string         `json:"ready_date"`
	Position        int             `json:"position"`
	Sqr             float64         `json:"sqr"`
	Customer        *string         `json:"customer"`
	Profile         string          `json:"profile"`
	Systema         string          `json:"systema"`
	//AssignWorkers   []AssignedWorkers `json:"assign_workers"`
}

type UpdateOrderDetails struct {
	ID              int64           `json:"id"`
	OrderNum        string          `json:"order_num"`
	Name            string          `json:"name"`
	Count           float64         `json:"count"`
	TotalTime       float64         `json:"total_time"`
	CreatedAT       time.Time       `json:"created_at"`
	UpdatedAT       time.Time       `json:"updated_at"`
	Operations      []NormOperation `json:"operations"`
	Type            string          `json:"type"`
	PartType        string          `json:"part_type"`
	ParentAssembly  string          `json:"parent_assembly"`
	ParentProductID *int64          `json:"parent_product_id"`
	Status          *string         `json:"status"`
}

type UpdateFinalOrderDetails struct {
	Brigade        *string  `json:"brigade"`
	NormMoney      *float64 `json:"norm_money"`
	ParentAssembly *string  `json:"parent_assembly"`
	Profile        *string  `json:"profile"`
	Sqr            *float64 `json:"sqr"`
	Systema        *string  `json:"systema"`
	TypeIzd        *string  `json:"type_izd"`
	CustomerType   *string  `json:"customer_type"`
	Coefficient    *float64 `json:"coefficient"`
	SqrStv         *float64 `json:"sqr_stv"`
	ID             int64    `json:"id"`
}

type NashchelnikRawData struct {
	LegacyID    int64           `json:"legacy_id"`
	OrderNum    string          `json:"order_num"`
	Customer    string          `json:"customer"`
	Count       float64         `json:"count"`
	Sqr         float64         `json:"sqr"`
	Pgm         float64         `json:"pgm"`
	ExistingOps []NormOperation `json:"existing_ops"` // Только "Разметка", "Резка" и т.д.
}

type MosquitoOrderDTO struct {
	ID        int64
	OrderID   int64
	OrderNum  string
	ClassID   int
	Status    string
	OrderDate time.Time

	CreatedAt time.Time
	UpdatedAt time.Time

	// Операции подтягиваются отдельно
	Operations []MosquitoOpDTO
}

type MosquitoOpDTO struct {
	ID          int64
	OpCode      string
	OpName      string
	NormMinutes int
	NormHours   float64
}

type OrderFinalReport struct {
	OrderNum string        `json:"order_num"`
	Izdelie  []IzdelieInfo `json:"izdelie"`
}

type IzdelieInfo struct {
	ID           int64            `json:"id"`
	Name         string           `json:"name"`
	TemplateName string           `json:"template_name"`
	Operations   []OperationsNorm `json:"operations"`
}

type OperationsNorm struct {
	OperationName  string    `json:"operation_name"`
	OperationLabel string    `json:"operation_label"`
	NormMinutes    float64   `json:"norm_minutes"`
	NormValue      float64   `json:"norm_value"`
	Executors      []Workers `json:"executors"`
}

type Workers struct {
	WorkerName    string  `json:"worker_name"`
	ActualMinutes float64 `json:"actual_minutes"`
	ActualValue   float64 `json:"actual_value"`
}

type ReportFinalOrders struct {
	OrderNum     string    `json:"order_num"`
	IzdCount     int       `json:"izd_count"`
	FirstCreated time.Time `json:"first_created"`
}

type PEOProduct struct {
	ID              int64      `json:"id"`
	OrderNum        string     `json:"order_num"`
	Customer        string     `json:"customer"`
	TotalTime       float64    `json:"total_time"`
	CreatedAt       time.Time  `json:"created_at"`
	Status          string     `json:"status"`
	PartType        string     `json:"part_type"`
	Type            string     `json:"type"`
	ParentProductID *int64     `json:"parent_product_id"`
	ParentAssembly  string     `json:"parent_assembly"`
	CustomerType    string     `json:"customer_type"`
	Systema         string     `json:"systema"`
	TypeIzd         string     `json:"type_izd"`
	Profile         string     `json:"profile"`
	Count           int        `json:"count"`
	Sqr             float64    `json:"sqr"`
	Brigade         string     `json:"brigade"`
	NormMoney       float64    `json:"norm_money"`
	Position        float64    `json:"position"`
	ReadyDate       *time.Time `json:"ready_date"`
	Coefficient     *float64   `json:"coefficient"`
	Name            string     `json:"name"`
	SqrStv          *float64   `json:"sqr_stv"`

	// Мапа: employee_id → суммарные минуты
	EmployeeMinutes map[int64]float64 `json:"employee_minutes"`
	EmployeeValue   map[int64]float64 `json:"employee_value"`
}

type PEOEmployee struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
