package mysql

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"vue-golang/internal/model"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestSaveNormOrder_OK(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var parentProductID int64 = 100
	req := model.OrderNormDetails{
		OrderNum:        "order_num",
		TemplateCode:    "template_code",
		Name:            "name",
		Count:           float64(2),
		TotalTime:       float64(1.5),
		Type:            "door",
		PartType:        "main",
		ParentAssembly:  "",
		ParentProductID: &parentProductID,
		Customer:        "Ivanov",
		Position:        1,
		Status:          "assigned",
		Systema:         "x",
		TypeIzd:         "2p",
		Profile:         "alutech",
		Sqr:             float64(100),
	}

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO dem_product_instances_al (order_num, template_code, name, count, total_time, type, part_type, 
            parent_assembly, parent_product_id, customer, position, status, systema, type_izd, profile, sqr) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,?,?,?)`)).
		WithArgs(req.OrderNum, req.TemplateCode, req.Name, req.Count, req.TotalTime, req.Type, req.PartType, req.ParentAssembly, req.ParentProductID, req.Customer, req.Position, req.Status, req.Systema, req.TypeIzd, req.Profile, req.Sqr).
		WillReturnResult(sqlmock.NewResult(1, 1))

	result, err := stor.SaveNormOrder(context.Background(), req)
	require.NoError(t, err)
	require.NotZero(t, result)
	require.Equal(t, int64(1), result)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveNormOrder_InsertError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var parentProductID int64 = 100
	req := model.OrderNormDetails{
		OrderNum:        "order_num",
		TemplateCode:    "template_code",
		Name:            "name",
		Count:           float64(2),
		TotalTime:       float64(1.5),
		Type:            "door",
		PartType:        "main",
		ParentAssembly:  "",
		ParentProductID: &parentProductID,
		Customer:        "Ivanov",
		Position:        1,
		Status:          "assigned",
		Systema:         "x",
		TypeIzd:         "2p",
		Profile:         "alutech",
		Sqr:             float64(100),
	}

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO dem_product_instances_al (order_num, template_code, name, count, total_time, type, part_type, 
            parent_assembly, parent_product_id, customer, position, status, systema, type_izd, profile, sqr) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,?,?,?)`)).
		WithArgs(req.OrderNum, req.TemplateCode, req.Name, req.Count, req.TotalTime, req.Type, req.PartType, req.ParentAssembly, req.ParentProductID, req.Customer, req.Position, req.Status, req.Systema, req.TypeIzd, req.Profile, req.Sqr).
		WillReturnError(errors.New("Ошибка сохранения нормировки в базу"))

	result, err := stor.SaveNormOrder(context.Background(), req)
	require.Error(t, err)
	require.Zero(t, result)
	require.Contains(t, err.Error(), "Ошибка сохранения нормировки в базу")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveNormOperation_OK(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var OrderID int64 = 100

	req := []model.NormOperation{
		{
			Name:    "name",
			Label:   "label",
			Count:   float64(2),
			Value:   float64(1.5),
			Minutes: float64(2.5),
		},
	}

	mock.ExpectBegin()

	mock.ExpectPrepare(regexp.QuoteMeta(`INSERT INTO dem_operation_values_al 
			(product_id, operation_name, operation_label, count, value, minutes, sort_operation)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		    operation_name = VALUES(operation_name),
			count = VALUES(count),
			value = VALUES(value),
			sort_operation = VALUES(sort_operation)`)).
		ExpectExec().
		WithArgs(OrderID, "name", "label", float64(2), float64(1.5), float64(2.5), int64(0)).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectCommit()

	err = stor.SaveNormOperation(context.Background(), OrderID, req)
	require.NoError(t, err)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveNormOperation_PrepareError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var OrderID int64 = 100

	req := []model.NormOperation{
		{
			Name:    "name",
			Label:   "label",
			Count:   float64(2),
			Value:   float64(1.5),
			Minutes: float64(2.5),
		},
	}

	mock.ExpectBegin()

	mock.ExpectPrepare(regexp.QuoteMeta(`INSERT INTO dem_operation_values_al 
			(product_id, operation_name, operation_label, count, value, minutes, sort_operation)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		    operation_name = VALUES(operation_name),
			count = VALUES(count),
			value = VALUES(value),
			sort_operation = VALUES(sort_operation)`)).
		ExpectExec().
		WithArgs(OrderID, "name", "label", float64(2), float64(1.5), float64(2.5), int64(0)).
		WillReturnError(errors.New("prepare statement"))

	mock.ExpectRollback()

	err = stor.SaveNormOperation(context.Background(), OrderID, req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "prepare statement")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveNormOperation_InsertError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var OrderID int64 = 100

	req := []model.NormOperation{
		{
			Name:    "name",
			Label:   "label",
			Count:   float64(2),
			Value:   float64(1.5),
			Minutes: float64(2.5),
		},
	}

	mock.ExpectBegin()

	mock.ExpectPrepare(regexp.QuoteMeta(`INSERT INTO dem_operation_values_al 
			(product_id, operation_name, operation_label, count, value, minutes, sort_operation)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		    operation_name = VALUES(operation_name),
			count = VALUES(count),
			value = VALUES(value),
			sort_operation = VALUES(sort_operation)`)).
		ExpectExec().
		WithArgs(OrderID, "name", "label", float64(2), float64(1.5), float64(2.5), int64(0)).
		WillReturnError(errors.New("Ошибка сохранения нормированных операции"))

	mock.ExpectRollback()

	err = stor.SaveNormOperation(context.Background(), OrderID, req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "Ошибка сохранения нормированных операции")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateNormOrder_OK(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}
	var status = "assigned"
	var ID int64 = 100

	req := model.UpdateOrderDetails{
		ID:        int64(100),
		Type:      "door",
		TotalTime: float64(1.5),
		Count:     float64(2),
		Status:    &status,
		Operations: []model.NormOperation{
			{
				Name:            "cut",
				Label:           "резка",
				Count:           float64(2),
				Value:           float64(10),
				Minutes:         float64(1.5),
				AssignedWorkers: nil,
			},
		},
	}

	mock.ExpectBegin()

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE dem_product_instances_al SET total_time = ?, type = ?, status = ? WHERE id = ?`)).
		WithArgs(
			float64(1.5),
			"door",
			"assigned",
			int64(100),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM dem_operation_values_al WHERE product_id = ?`)).
		WithArgs(100).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectPrepare(regexp.QuoteMeta(`INSERT INTO dem_operation_values_al (product_id, operation_name, operation_label, count, value, minutes, sort_operation) VALUES (?, ?, ?, ?, ?, ?, ?)`)).
		ExpectExec().
		WithArgs(
			int64(100),
			"cut",
			"резка",
			float64(2),
			float64(10),
			float64(1.5),
			int64(0),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectCommit()

	err = stor.UpdateNormOrder(context.Background(), ID, req)
	require.NoError(t, err)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateNormOrder_Error(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(mock sqlmock.Sqlmock, ID int64, update model.UpdateOrderDetails)
		wantError string
	}{
		{
			name: "Update norm order error",
			setupMock: func(mock sqlmock.Sqlmock, ID int64, update model.UpdateOrderDetails) {
				mock.ExpectBegin()

				mock.ExpectExec(regexp.QuoteMeta(`UPDATE dem_product_instances_al SET total_time = ?, type = ?, status = ? WHERE id = ?`)).
					WithArgs(
						update.TotalTime,
						update.Type,
						update.Status,
						ID,
					).
					WillReturnError(errors.New("ошибка обновление основной информации об изделии"))

				mock.ExpectRollback()
			},
			wantError: "ошибка обновление основной информации об изделии",
		},
		{
			name: "Delete operation error",
			setupMock: func(mock sqlmock.Sqlmock, ID int64, update model.UpdateOrderDetails) {
				mock.ExpectBegin()

				mock.ExpectExec(regexp.QuoteMeta(`UPDATE dem_product_instances_al SET total_time = ?, type = ?, status = ? WHERE id = ?`)).
					WithArgs(
						update.TotalTime,
						update.Type,
						update.Status,
						ID,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM dem_operation_values_al WHERE product_id = ?`)).
					WithArgs(ID).
					WillReturnError(errors.New("ошибка удаления старых операции"))

				mock.ExpectRollback()
			},
			wantError: "ошибка удаления старых операции",
		},
		{
			name: "Prepare error",
			setupMock: func(mock sqlmock.Sqlmock, ID int64, update model.UpdateOrderDetails) {
				mock.ExpectBegin()

				mock.ExpectExec(regexp.QuoteMeta(`UPDATE dem_product_instances_al SET total_time = ?, type = ?, status = ? WHERE id = ?`)).
					WithArgs(
						update.TotalTime,
						update.Type,
						update.Status,
						ID,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM dem_operation_values_al WHERE product_id = ?`)).
					WithArgs(ID).
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectPrepare(regexp.QuoteMeta(`INSERT INTO dem_operation_values_al`)).
					WillReturnError(errors.New("оошибка при подготовке вставки новых операции"))

				mock.ExpectRollback()
			},
			wantError: "ошибка при подготовке вставки новых операции",
		},
		{
			name: "Insert error",
			setupMock: func(mock sqlmock.Sqlmock, ID int64, update model.UpdateOrderDetails) {
				mock.ExpectBegin()

				mock.ExpectExec(regexp.QuoteMeta(`UPDATE dem_product_instances_al SET total_time = ?, type = ?, status = ? WHERE id = ?`)).
					WithArgs(
						update.TotalTime,
						update.Type,
						update.Status,
						ID,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM dem_operation_values_al WHERE product_id = ?`)).
					WithArgs(ID).
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectPrepare(regexp.QuoteMeta(`INSERT INTO dem_operation_values_al (product_id, operation_name, operation_label, count, value, minutes, sort_operation) VALUES (?, ?, ?, ?, ?, ?, ?)`)).
					ExpectExec().
					WithArgs(
						ID,
						"cut",
						"резка",
						float64(2),
						float64(10),
						float64(1.5),
						int64(0),
					).
					WillReturnError(errors.New("оошибка вставки новых операции"))

				mock.ExpectRollback()
			},
			wantError: "ошибка вставки новых операции",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			stor := &Storage{db: db}

			var status = "assigned"
			var ID int64 = 100

			req := model.UpdateOrderDetails{
				ID:        ID,
				Type:      "door",
				TotalTime: float64(1.5),
				Count:     float64(2),
				Status:    &status,
				Operations: []model.NormOperation{
					{
						Name:            "cut",
						Label:           "резка",
						Count:           float64(2),
						Value:           float64(10),
						Minutes:         float64(1.5),
						AssignedWorkers: nil,
					},
				},
			}
			tt.setupMock(mock, ID, req)

			err = stor.UpdateNormOrder(context.Background(), ID, req)
			require.Error(t, err)
			require.Contains(t, err.Error(), tt.wantError)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdateFinalOrder_OK(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var ID int64 = 100
	var Brigade = "door"
	var NormMoney float64 = 100
	var ParentAssembly = "parent_assembly"
	var Profile = "profile"
	var Sqr float64 = 100
	var Systema = "x"
	var TypeIzd = "type_izd"
	var CustomerType = "customer_type"
	var Coefficient float64 = 100
	var SqrStv float64 = 100

	req := model.UpdateFinalOrderDetails{
		ID:             ID,
		Brigade:        &Brigade,
		Systema:        &Systema,
		NormMoney:      &NormMoney,
		ParentAssembly: &ParentAssembly,
		Profile:        &Profile,
		Sqr:            &Sqr,
		TypeIzd:        &TypeIzd,
		CustomerType:   &CustomerType,
		Coefficient:    &Coefficient,
		SqrStv:         &SqrStv,
	}

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE dem_product_instances_al SET customer_type = ?, norm_money = ?, profile = ?, sqr = ?, systema = ?, 
            parent_assembly = ?, brigade = ?, type_izd = ?, status = 'final', coefficient = ?, sqr_stv = ? WHERE id = ?`)).
		WithArgs(
			CustomerType, NormMoney, Profile, Sqr, Systema, ParentAssembly, Brigade, TypeIzd, Coefficient, SqrStv, ID,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = stor.UpdateFinalOrder(context.Background(), ID, req)
	require.NoError(t, err)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateFinalOrder_UpdateError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var ID int64 = 100
	var Brigade = "door"
	var NormMoney float64 = 100
	var ParentAssembly = "parent_assembly"
	var Profile = "profile"
	var Sqr float64 = 100
	var Systema = "x"
	var TypeIzd = "type_izd"
	var CustomerType = "customer_type"
	var Coefficient float64 = 100
	var SqrStv float64 = 100

	req := model.UpdateFinalOrderDetails{
		ID:             ID,
		Brigade:        &Brigade,
		Systema:        &Systema,
		NormMoney:      &NormMoney,
		ParentAssembly: &ParentAssembly,
		Profile:        &Profile,
		Sqr:            &Sqr,
		TypeIzd:        &TypeIzd,
		CustomerType:   &CustomerType,
		Coefficient:    &Coefficient,
		SqrStv:         &SqrStv,
	}

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE dem_product_instances_al SET customer_type = ?, norm_money = ?, profile = ?, sqr = ?, systema = ?, 
            parent_assembly = ?, brigade = ?, type_izd = ?, status = 'final', coefficient = ?, sqr_stv = ? WHERE id = ?`)).
		WithArgs(
			CustomerType, NormMoney, Profile, Sqr, Systema, ParentAssembly, Brigade, TypeIzd, Coefficient, SqrStv, ID,
		).
		WillReturnError(errors.New("ошибка обновления заказа"))

	err = stor.UpdateFinalOrder(context.Background(), ID, req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "ошибка обновления заказа")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateStatus_OK(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var ID int64 = 100
	var Status = "assigned"

	mock.ExpectExec(regexp.QuoteMeta("UPDATE dem_product_instances_al SET status = ? WHERE id = ? OR parent_product_id = ?")).
		WithArgs(
			Status,
			ID,
			ID,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM dem_operation_executors_al WHERE product_id IN (SELECT id FROM dem_product_instances_al WHERE id = ? OR parent_product_id = ?)`)).
		WithArgs(
			ID,
			ID,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = stor.UpdateStatus(context.Background(), ID, Status)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateStatus_UpdateStatusError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var ID int64 = 100
	var Status = "assigned"

	mock.ExpectExec(regexp.QuoteMeta("UPDATE dem_product_instances_al SET status = ? WHERE id = ? OR parent_product_id = ?")).
		WithArgs(
			Status,
			ID,
			ID,
		).
		WillReturnError(errors.New("ошибка обновления статуса"))

	err = stor.UpdateStatus(context.Background(), ID, Status)
	require.Error(t, err)
	require.Contains(t, err.Error(), "ошибка обновления статуса")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateStatus_DeleteExecutorsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	stor := &Storage{db: db}

	var ID int64 = 100
	var Status = "assigned"

	mock.ExpectExec(regexp.QuoteMeta("UPDATE dem_product_instances_al SET status = ? WHERE id = ? OR parent_product_id = ?")).
		WithArgs(
			Status,
			ID,
			ID,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM dem_operation_executors_al WHERE product_id IN (SELECT id FROM dem_product_instances_al WHERE id = ? OR parent_product_id = ?)`)).
		WithArgs(
			ID,
			ID,
		).
		WillReturnError(errors.New("ошибка удаления назначенных сотрудников заказа"))

	err = stor.UpdateStatus(context.Background(), ID, Status)
	require.Error(t, err)
	require.Contains(t, err.Error(), "ошибка удаления назначенных сотрудников заказа")
	require.NoError(t, mock.ExpectationsWereMet())
}
