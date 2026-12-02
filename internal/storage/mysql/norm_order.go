package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"vue-golang/internal/model"

	"github.com/go-sql-driver/mysql"
)

func (s *Storage) GetNormOrder(ctx context.Context, id int64) (*model.GetOrderDetails, error) {
	const op = "storage.mysql.GetNormOrder"

	stmtOrder := "SELECT order_num, name, count, total_time, created_at, updated_at, type FROM dem_product_instances_al WHERE id = ?"

	stmtOperation := "SELECT operation_name, operation_label, count, value, minutes FROM dem_operation_values_al WHERE product_id = ? ORDER BY sort_operation ASC"

	var res model.GetOrderDetails

	err := s.db.QueryRowContext(ctx, stmtOrder, id).Scan(&res.OrderNum, &res.Name, &res.Count, &res.TotalTime, &res.CreatedAT, &res.UpdatedAT, &res.Type)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: нормировка не найдена: %w", op, err)
		}
		return nil, fmt.Errorf("%s: ошибка запроса: %w", op, err)
	}

	rows, err := s.db.QueryContext(ctx, stmtOperation, id)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка получения операций: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var opr model.NormOperation
		err := rows.Scan(&opr.Name, &opr.Label, &opr.Count, &opr.Value, &opr.Minutes)
		if err != nil {
			return nil, fmt.Errorf("%s: ошибка сканирования операции: %w", op, err)
		}
		res.Operations = append(res.Operations, opr)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: ошибка при итерации: %w", op, err)
	}

	return &res, nil
}

func (s *Storage) GetNormOrdersByOrderNum(ctx context.Context, orderNum string, position int) ([]*model.GetOrderDetails, error) {
	const op = "storage.mysql.GetNormOrdersByOrderNum"

	stmt := `
        SELECT id, name, count, total_time, created_at, updated_at, type, part_type, parent_assembly, parent_product_id, position
        FROM dem_product_instances_al
        WHERE order_num = ? AND position = ?
        ORDER BY CASE WHEN part_type = 'main' THEN 0 ELSE 1 END, id
    `

	rows, err := s.db.QueryContext(ctx, stmt, orderNum, position)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка выполнения запроса: %w", op, err)
	}
	defer rows.Close()

	var results []*model.GetOrderDetails
	for rows.Next() {
		var detail model.GetOrderDetails
		var parentAssembly sql.NullString

		if err := rows.Scan(&detail.ID, &detail.Name, &detail.Count, &detail.TotalTime,
			&detail.CreatedAT, &detail.UpdatedAT, &detail.Type, &detail.PartType,
			&parentAssembly, &detail.ParentProductID, &detail.Position); err != nil {
			return nil, fmt.Errorf("%s: ошибка сканирования: %w", op, err)
		}

		if parentAssembly.Valid {
			detail.ParentAssembly = parentAssembly.String
		}
		results = append(results, &detail)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: ошибка итерации: %w", op, err)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("%s: не найдено нарядов для order_num=%s и position=%d: %w", op, orderNum, position, sql.ErrNoRows)
	}

	return results, nil
}

func (s *Storage) GetNormOrders(ctx context.Context, orderNum, orderType string) ([]model.GetOrderDetails, error) {
	const op = "storage.mysql.GetNormOrders"

	stmt := `SELECT id, order_num, name, count, total_time, created_at, type, part_type, parent_product_id, parent_assembly, status, position FROM dem_product_instances_al 
        	WHERE 1=1 AND (?='' OR order_num LIKE CONCAT('%', ?, '%')) AND (? = '' OR type = ?) AND part_type='main' ORDER BY created_at DESC LIMIT 50`

	rows, err := s.db.QueryContext(ctx, stmt, orderNum, orderNum, orderType, orderType)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка получения всех нормированных заказов %w", op, err)
	}
	defer rows.Close()

	var items []model.GetOrderDetails
	for rows.Next() {
		var item model.GetOrderDetails
		err = rows.Scan(
			&item.ID,
			&item.OrderNum,
			&item.Name,
			&item.Count,
			&item.TotalTime,
			&item.CreatedAT,
			&item.Type,
			&item.PartType,
			&item.ParentProductID,
			&item.ParentAssembly,
			&item.Status,
			&item.Position,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: сканирование: %w", op, err)
		}
		items = append(items, item)
	}

	if orderType == "" || orderType == "mosquito" {
		//COLLATE utf8mb4_0900_ai_ci
		stmtMoskit := `
	   SELECT idorders, numorders, 'Москитная сетка', ordername, 1, 0, FROM_UNIXTIME(date),
       'mosquito', 'main', 0, '', 'in_production', 0
		FROM dem_orders
		WHERE class_id = '4'
  		AND (?= '' OR numorders LIKE CONCAT('%', ?, '%'))
  		AND NOT EXISTS (
      	SELECT 1 FROM dem_product_instances_al 
      	WHERE dem_product_instances_al.order_num = dem_orders.numorders COLLATE utf8mb4_0900_ai_ci
        	AND dem_product_instances_al.type = 'mosquito'
        	AND dem_product_instances_al.part_type = 'main')
		ORDER BY date DESC
		LIMIT 25`

		rowsMoskit, err := s.db.QueryContext(ctx, stmtMoskit, orderNum, orderNum)

		if err != nil {
			slog.Warn("failed to fetch mosquito orders", "op", op, "err", err)
		} else {
			defer rowsMoskit.Close()

			for rowsMoskit.Next() {
				var item model.GetOrderDetails
				if err = rowsMoskit.Scan(
					&item.ID, &item.OrderNum, &item.Name, &item.Customer, &item.Count, &item.TotalTime, &item.CreatedAT,
					&item.Type, &item.PartType, &item.ParentProductID, &item.ParentAssembly, &item.Status, &item.Position,
				); err != nil {
					slog.Warn("failed to scan mosquito order", "op", op, "err", err)
					continue // Пропускаем битую строку, не ломаем весь список
				}
				//item.Type = "mosquito" // ✅ Помечаем источник
				items = append(items, item)
			}
			if err = rowsMoskit.Err(); err != nil {
				slog.Warn("error iterating mosquito orders", "op", op, "err", err)
			}
		}
	}

	if orderType == "" || orderType == "vodootliv" {
		//COLLATE utf8mb4_0900_ai_ci
		stmtVodootliv := `
	  SELECT idorders, numorders, 'Водоотлив или оцинковка', ordername, 1, 0, FROM_UNIXTIME(date),
	  'vodootliv', 'main', 0, '', 'in_production', 0
		FROM dem_orders
		WHERE class_id = '6'
		AND (?= '' OR numorders LIKE CONCAT('%', ?, '%'))
		AND NOT EXISTS (
	 	SELECT 1 FROM dem_product_instances_al
	 	WHERE dem_product_instances_al.order_num = dem_orders.numorders COLLATE utf8mb4_0900_ai_ci
	   	AND dem_product_instances_al.type = 'vodootliv'
	   	AND dem_product_instances_al.part_type = 'main')
		ORDER BY date DESC
		LIMIT 25`

		rowsVodootliv, err := s.db.QueryContext(ctx, stmtVodootliv, orderNum, orderNum)
		if err != nil {
			// ⚠️ Не падаем, если легаси недоступен — просто вернём внутренние заказы
			slog.Warn("failed to fetch mosquito orders", "op", op, "err", err)
		} else {
			defer rowsVodootliv.Close()

			for rowsVodootliv.Next() {
				var item model.GetOrderDetails
				if err = rowsVodootliv.Scan(
					&item.ID, &item.OrderNum, &item.Name, &item.Customer, &item.Count, &item.TotalTime, &item.CreatedAT,
					&item.Type, &item.PartType, &item.ParentProductID, &item.ParentAssembly, &item.Status, &item.Position,
				); err != nil {
					slog.Warn("failed to scan mosquito order", "op", op, "err", err)
					continue // Пропускаем битую строку, не ломаем весь список
				}
				//item.Type = "vodootliv" // ✅ Помечаем источник
				items = append(items, item)
			}
			if err = rowsVodootliv.Err(); err != nil {
				slog.Warn("error iterating vodootliv orders", "op", op, "err", err)
			}
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: ошибка итерации: %w", op, err)
	}

	return items, nil
}

func (s *Storage) GetNormOrderIdSub(ctx context.Context, id int64) ([]*model.GetOrderDetails, error) {
	const op = "storage.mysql.GetNormOrderIdSub"

	stmt := `
		SELECT 
			pi.id, pi.name, pi.count, pi.total_time, pi.created_at, pi.updated_at, pi.type, pi.part_type, pi.parent_assembly, 
			pi.parent_product_id, pi.order_num, pi.template_code, t.head_name, pi.type_izd, pi.status, pi.ready_date, pi.position
		FROM dem_product_instances_al pi
		LEFT JOIN dem_templates_al t ON pi.template_code = t.code
		WHERE pi.id = ? OR pi.parent_product_id = ?
		ORDER BY 
			CASE WHEN pi.part_type = 'main' THEN 0 ELSE 1 END, 
			pi.id
	`

	stmtOps := `SELECT operation_name, operation_label, count, value, minutes FROM dem_operation_values_al WHERE product_id = ? ORDER BY sort_operation ASC`
	stmtExecOper := ` SELECT employee_id, actual_minutes, actual_value FROM dem_operation_executors_al WHERE product_id = ? AND operation_name = ?`

	rows, err := s.db.QueryContext(ctx, stmt, id, id)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка получения основного и дочернего заказа: %w", op, err)
	}
	defer rows.Close()

	var results []*model.GetOrderDetails

	for rows.Next() {
		var detail model.GetOrderDetails
		var parentAssembly sql.NullString

		err := rows.Scan(
			&detail.ID,
			&detail.Name,
			&detail.Count,
			&detail.TotalTime,
			&detail.CreatedAT,
			&detail.UpdatedAT,
			&detail.Type,
			&detail.PartType,
			&parentAssembly,
			&detail.ParentProductID,
			&detail.OrderNum,
			&detail.TemplateCode,
			&detail.HeadName,
			&detail.TypeIzd,
			&detail.Status,
			&detail.ReadyDate,
			&detail.Position,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: ошибка сканирования: %w", op, err)
		}
		if parentAssembly.Valid {
			detail.ParentAssembly = parentAssembly.String
		} else {
			detail.ParentAssembly = ""
		}

		// Операции
		opsRows, err := s.db.QueryContext(ctx, stmtOps, detail.ID)
		if err != nil {
			return nil, fmt.Errorf("%s: ошибка операций для id=%d: %w", op, detail.ID, err)
		}

		if err = opsRows.Err(); err != nil {
			return nil, fmt.Errorf("%s: ошибка итерации", err)
		}
		for opsRows.Next() {
			var oper model.NormOperation
			err := opsRows.Scan(&oper.Name, &oper.Label, &oper.Count, &oper.Value, &oper.Minutes)
			if err != nil {
				opsRows.Close()
				return nil, fmt.Errorf("%s: ошибка сканирования операции: %w", op, err)
			}

			// Загрузка исполнителей
			execRows, err := s.db.QueryContext(ctx, stmtExecOper, detail.ID, oper.Name)
			if err != nil {
				opsRows.Close()
				return nil, fmt.Errorf("%s: ошибка загрузки исполнителей для операции %s: %w", op, oper.Name, err)
			}
			defer execRows.Close()

			var workers []model.AssignedWorker
			for execRows.Next() {
				var ex model.AssignedWorker
				err := execRows.Scan(&ex.EmployeeID, &ex.ActualMinutes, &ex.ActualValue)
				if err != nil {
					opsRows.Close()
					return nil, fmt.Errorf("%s: ошибка сканирования исполнителя: %w", op, err)
				}
				workers = append(workers, ex)
			}
			if err = execRows.Err(); err != nil {
				opsRows.Close()
				return nil, fmt.Errorf("%s: ошибка при чтении исполнителей: %w", op, err)
			}

			oper.AssignedWorkers = workers
			detail.Operations = append(detail.Operations, oper)
		}
		opsRows.Close()

		if err != nil {
			opsRows.Close()
			return nil, fmt.Errorf("%s: ошибка загрузки исполнителей для операции %w", op, err)
		}

		results = append(results, &detail)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: итерация строк: %w", op, err)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("%s: наряд с id=%d не найден", op, id)
	}

	return results, nil
}

func (s *Storage) GetNormOrderVitrage(ctx context.Context, id int64) ([]model.GetWorkersVitrage, error) {
	const op = "storage.mysql.GetNormOrderVitrage"

	stmt := `SELECT employee_id, COALESCE(notes, '') as notes FROM dem_operation_executors_al WHERE product_id = ? AND operation_name = 'Витраж' ORDER BY employee_id`

	rows, err := s.db.QueryContext(ctx, stmt, id)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка запроса назначений для product_id=%d: %w", op, id, err)
	}
	defer rows.Close()

	var result []model.GetWorkersVitrage
	for rows.Next() {
		var ex model.GetWorkersVitrage
		err := rows.Scan(&ex.ID, &ex.Notes)
		if err != nil {
			return nil, fmt.Errorf("%s: ошибка сканирования: %w", op, err)
		}

		result = append(result, ex)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: итерация строк: %w", op, err)
	}

	if result == nil {
		result = []model.GetWorkersVitrage{}
	}

	return result, nil
}

func (s *Storage) SaveNormOrder(ctx context.Context, result model.OrderNormDetails) (int64, error) {
	const op = "storage.mysql.sql.SaveNormOrder"
	stmt := `INSERT INTO dem_product_instances_al (order_num, template_code, name, count, total_time, type, part_type, 
            parent_assembly, parent_product_id, customer, position, status, systema, type_izd, profile, sqr) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,?,?,?)`

	strCustm := result.Customer
	strCustmRune := []rune(strCustm)
	if len(strCustmRune) > 30 {
		strCustm = string(strCustmRune[:30])
	}

	exec, err := s.db.ExecContext(ctx, stmt, result.OrderNum, result.TemplateCode, result.Name, result.Count, result.TotalTime,
		result.Type, result.PartType, result.ParentAssembly, result.ParentProductID, strCustm, result.Position,
		result.Status, result.Systema, result.TypeIzd, result.Profile, result.Sqr)
	if err != nil {
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1452 {
			return 0, fmt.Errorf("%s: Ошибка сохранения нормировки в базу='%s'", op, err)
		}
		return 0, fmt.Errorf("%s: Ошибка сохранения нормировки в базу='%s'", op, err)
	}

	return exec.LastInsertId()
}

func (s *Storage) SaveNormOperation(ctx context.Context, OrderID int64, operations []model.NormOperation) error {
	const op = "storage.mysql.sql.SaveNormOperation"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: begin transaction: %w", op, err)
	}

	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO dem_operation_values_al 
			(product_id, operation_name, operation_label, count, value, minutes, sort_operation)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		    operation_name = VALUES(operation_name),
			count = VALUES(count),
			value = VALUES(value),
			sort_operation = VALUES(sort_operation)
	`)
	if err != nil {
		return fmt.Errorf("%s: prepare statement: %w", op, err)
	}

	defer stmt.Close()

	for i, opr := range operations {
		opName := opr.Name
		if opName == "" {
			opName = fmt.Sprintf("manual_%d", rand.Intn(10000))
		}

		_, err := stmt.ExecContext(ctx, OrderID, opName, opr.Label, opr.Count, opr.Value, opr.Minutes, i)
		if err != nil {
			return fmt.Errorf("%s: Ошибка сохранения нормированных операции в базу='%s'", op, err)
		}
	}

	return tx.Commit()
}

func (s *Storage) UpdateNormOrder(ctx context.Context, ID int64, update model.UpdateOrderDetails) error {
	const op = "storage.mysql.UpdateNormOrder"

	stmtUpdate := `UPDATE dem_product_instances_al SET total_time = ?, type = ?, status = ? WHERE id = ?`
	stmtDelete := `DELETE FROM dem_operation_values_al WHERE product_id = ?`
	stmtInsert := `INSERT INTO dem_operation_values_al (product_id, operation_name, operation_label, count, value, minutes, sort_operation) VALUES (?, ?, ?, ?, ?, ?, ?)`

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: старт транзакции: %w", op, err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, stmtUpdate, update.TotalTime, update.Type, update.Status, ID)
	if err != nil {
		return fmt.Errorf("%s: ошибка обновление основной информации об изделии: %w", op, err)
	}

	_, err = tx.ExecContext(ctx, stmtDelete, ID)
	if err != nil {
		return fmt.Errorf("%s: ошибка удаления старых операции: %w", op, err)
	}

	prepareInsert, err := tx.PrepareContext(ctx, stmtInsert)
	if err != nil {
		return fmt.Errorf("%s: ошибка при подготовке вставки новых операции: %w", op, err)
	}
	defer prepareInsert.Close()

	for i, operation := range update.Operations {
		opName := operation.Name
		if opName == "" {
			opName = fmt.Sprintf("extra_%d", rand.Intn(10000))
		}

		_, err := prepareInsert.ExecContext(ctx, ID, opName, operation.Label, operation.Count, operation.Value, operation.Minutes, i)
		if err != nil {
			return fmt.Errorf("%s: ошибка вставки новых операции %s: %w", op, opName, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("%s: ошибка завершения транзакции: %w", op, err)
	}

	return nil
}

func (s *Storage) UpdateFinalOrder(ctx context.Context, ID int64, update model.UpdateFinalOrderDetails) error {
	const op = "storage.mysql.UpdateFinalOrder"

	stmt := `UPDATE dem_product_instances_al SET customer_type = ?, norm_money = ?, profile = ?, sqr = ?, systema = ?, 
            parent_assembly = ?, brigade = ?, type_izd = ?, status = 'final', coefficient = ?, sqr_stv = ? WHERE id = ?`

	_, err := s.db.ExecContext(ctx, stmt, update.CustomerType, update.NormMoney, update.Profile, update.Sqr, update.Systema, update.ParentAssembly,
		update.Brigade, update.TypeIzd, update.Coefficient, update.SqrStv, ID)
	if err != nil {
		return fmt.Errorf("%s: ошибка обновления  %w", op, err)
	}

	return nil
}

func (s *Storage) UpdateStatus(ctx context.Context, rootProductID int64, status string) error {
	const op = "storage.mysql.UpdateStatus"

	stmtUpdateStatus := `UPDATE dem_product_instances_al SET status = ? WHERE id = ? OR parent_product_id = ?`
	stmtDeleteExecutors := `DELETE FROM dem_operation_executors_al WHERE product_id IN (SELECT id FROM dem_product_instances_al WHERE id = ? OR parent_product_id = ?)`

	_, err := s.db.ExecContext(ctx, stmtUpdateStatus, status, rootProductID, rootProductID)
	if err != nil {
		return fmt.Errorf("%s: ошибка обновления статуса root ID %d: %w", op, rootProductID, err)
	}

	_, err = s.db.ExecContext(ctx, stmtDeleteExecutors, rootProductID, rootProductID)
	if err != nil {
		return fmt.Errorf("%s: ошибка удаления назначенных сотрудников заказа с ID %d: %w", op, rootProductID, err)
	}

	return nil
}

func (s *Storage) UpdateStatusTx(ctx context.Context, tx *sql.Tx, rootProductID int64, status string) error {
	const op = "storage.mysql.UpdateStatusTx"

	stmtUpdateStatus := `UPDATE dem_product_instances_al SET status = ? WHERE id = ? OR parent_product_id = ?`

	_, err := tx.ExecContext(ctx, stmtUpdateStatus, status, rootProductID, rootProductID)
	if err != nil {
		return fmt.Errorf("%s: failed to update status in tx for root ID %d: %w", op, rootProductID, err)
	}

	return nil
}
