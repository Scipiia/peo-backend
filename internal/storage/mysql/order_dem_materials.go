package mysql

import (
	"context"
	"fmt"
	"vue-golang/internal/model"
)

func (s *Storage) GetOrderMaterials(ctx context.Context, orderNum string, pos int) ([]*model.KlaesMaterials, error) {
	const op = "storage.order-dem-materials.GetOrderMaterials.sql"

	stmtOrderID := `SELECT idorders FROM dem_orders WHERE numorders = ? AND class_id = ?`

	var id int

	err := s.db.QueryRowContext(ctx, stmtOrderID, orderNum, 10).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка выполнения запроса для получения id который нужен для материалов %w", op, err)
	}

	stmt := `SELECT idorders, articul_mat, name_mat, width, height, count, pole, position FROM dem_klaes_materials 
            	WHERE idorders=? AND position=? AND TRIM(name_mat) IN ('импост', 'стойка-импост', 'профиль импостный',
            	'импост в дверь', 'Накладка на цилиндр Stublina', 'Створка Т-образная', 'Створка-коробка', 'Створка Т - образ.',
            	'Петля роликовая RDRH', 'Многозапорный замок Stublina с управлением от ручки', 'Петля роликовая для КП45',
            	'Петля Фурал дверная 2-част. с подшипником', 'Петля дверная трехсекционная с удлиненной базой', 'Притвор КП40',
            	'Петля двухсекционная 67мм', 'Накладка на цилиндр Stublina (под покраску)', 'Замок Elementis 1155 (D30) (для бугельных ручек)',
            	'Замок Elementis 1153 (D30) (под нажимной гарнитур)', 'Штульп', 'Створка оконная', 'Створка оконная усиленная прямоугольная',
            	'Фурнитурная тяга', 'Многозапорный замок KFV AS4350 с управлением от ручки', 'Многозапорный замок KFV AS2750 с управлением от ключа',
            	'Рама нижняя', 'Створка оконная усиленная', 'Створка верх/низ', 'Ригель облег. двухпол. КП40', 'Соединитель /сл.60-сл.60/', 'Набор вставок',
            	'Петля Фурал дверная 3-част. с подшипником', 'Створка', 'Притвор для ручки с защёлкой', 'Стойка ригель. глухарей', 'Стойка-импост 64мм',
    			'03524590N Фурнитурная тяга', 'Многозапорный замок Fuhr D30 с управлением от ключа', 'Многозапорный замок KFV AS2300 с управлением от ключа',
            	'Створка оконная прямоугольная', 'Поворотно-откидной комплект', 'Ручка дверная круглая Stublina')`

	rows, err := s.db.QueryContext(ctx, stmt, id, pos)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка выполнения запроса для получения материалов %w", op, err)
	}

	defer rows.Close()

	var materials []*model.KlaesMaterials

	for rows.Next() {
		var material model.KlaesMaterials

		err = rows.Scan(&material.OrderID, &material.ArticulMat, &material.NameMat, &material.Width, &material.Height, &material.Count, &material.Pole, &material.Position)
		if err != nil {
			return nil, fmt.Errorf("%s: ошибка сканирования строк материалов %w", op, err)
		}

		materials = append(materials, &material)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: ошибка сканирования строк для получения материалов %w", op, err)
	}

	return materials, nil
}

// TODO добавить в параметры позицию для более точного поиска материалов
func (s *Storage) GetDopInfoFromDemPrice(ctx context.Context, orderNum string) ([]*model.DopInfoDemPrice, error) {
	const op = "storage.order-dem-materials.GetDopInfoFromDemPrice.sql"

	stmt := `SELECT name_position, vendor, pos_k, kol_vo FROM dem_price WHERE numorders LIKE ?`

	rows, err := s.db.QueryContext(ctx, stmt, orderNum)
	if err != nil {
		return nil, fmt.Errorf("%s: ошибка выполнения запроса для получения доп инфы из dem_price %w", op, err)
	}

	defer rows.Close()

	var prices []*model.DopInfoDemPrice

	for rows.Next() {
		var price model.DopInfoDemPrice

		err := rows.Scan(&price.NamePosition, &price.ArticulMat, &price.Position, &price.Count)
		if err != nil {
			return nil, fmt.Errorf("%s: ошибка сканирования строк материалов %w", op, err)
		}

		prices = append(prices, &price)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: ошибка сканирования строк для получения доп инфы из dem_price %w", op, err)
	}

	return prices, nil
}
