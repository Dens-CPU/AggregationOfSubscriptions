package postgres

import (
	"AggregationOfSubscriptions/pkg"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Структура БД
type PDB struct {
	Db *pgxpool.Pool
}

// Инициализация БД
func New(dsn string) (*PDB, error) {
	//Создание нового подлючения к БД по dsn
	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}
	return &PDB{Db: db}, nil
}

// Парсинг даты
func ParseDate(start, end string) (time.Time, time.Time, error) {
	var startDate, endDate time.Time

	//Парсинг даты подключения подписки
	startDate, err := time.Parse("01-2006", start)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	//Создание или парсинг даты окончания действия подписки в зависиости от наличия значения в переменной
	if end == "" {
		return startDate, startDate.AddDate(0, 1, 0), err
	}
	endDate, err = time.Parse("01-2006", end)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	return startDate, endDate, nil
}

// Добавление записи о подписке
func (p *PDB) AddSub(r pkg.Sub) (int, error) {
	var id int

	//Парсинг id пользователя из типа string в UUID
	userUUID, err := uuid.Parse(r.User_ID)
	if err != nil {
		return 0, err
	}

	//Парсинг даты
	startDate, endDate, err := ParseDate(r.Start_date, r.End_date)
	if err != nil {
		return 0, fmt.Errorf("ошибка парсинга даты:%w", err)
	}

	//Инициализация переменной контекста
	ctx := context.Background()

	//Инициализая транзакции
	tx, err := p.Db.Begin(ctx)
	if err != nil {
		return 0, err
	}

	//Добавление ID пользователя в таблицу users и получение id записи
	err = tx.QueryRow(ctx, `
	INSERT INTO users(user_id) VALUES ($1)
	ON CONFLICT (user_id) DO UPDATE
	SET user_id=users.user_id
	RETURNING id
	`, userUUID).Scan(&id)

	//Откат транзакции в случае ошибки
	if err != nil {
		tx.Rollback(ctx)
		return 0, err
	}

	//Добавление записи о подпике в таблицу sub_info с указанием ссылки на ID пользователя в таблице users
	err = tx.QueryRow(ctx, `
	INSERT INTO sub_info(service_name,price,user_id,start_date,end_date) VALUES($1,$2,$3,$4,$5) RETURNING id;
`, r.ServiceName, r.Price, id, startDate, endDate).Scan(&id)

	//Откат транзакции в случае ошибки
	if err != nil {
		tx.Rollback(ctx)
		return 0, err
	}

	//Фиксация транзакции
	tx.Commit(ctx)
	return id, nil
}

// Получение записей по ID пользователя
func (p *PDB) GetSubsID(id string) ([]pkg.Sub, error) {
	//Парсинг id пользователя из типа string в UUID
	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	//Полученеи записей удовлетворяющих запросу
	rows, err := p.Db.Query(context.Background(), `
	SELECT 
	service_name,
	price,
	users.user_id,
	start_date
	FROM sub_info
	JOIN users ON sub_info.user_id=users.id
	WHERE users.user_id=$1;
	`, userID)
	if err != nil {
		return nil, err
	}

	//Инициализая переменой subs для храния результатов выборки из БД
	var subs []pkg.Sub

	//Запись результатов выборки
	for rows.Next() {
		var r pkg.Sub
		var u uuid.UUID
		err = rows.Scan(
			&r.ServiceName,
			&r.Price,
			&u,
			&r.Start_date,
		)
		if err != nil {
			return nil, err
		}

		//Парсинг id полльзоваетля из UUID в string
		r.User_ID = u.String()
		subs = append(subs, r)
	}
	return subs, nil
}

// Получение записей о всех подписках
func (p PDB) GetSubs() ([]pkg.Sub, error) {
	//Получение записей удовлетворяющих запросу
	rows, err := p.Db.Query(context.Background(), `
	SELECT 
	service_name,
	price,
	users.user_id,
	start_date
	FROM sub_info
	JOIN users ON sub_info.user_id=users.id;
	`)
	if err != nil {
		return nil, err
	}
	//Инициализая переменой subs для храния результатов выборки из БД
	var subs []pkg.Sub

	//Запись результатов выборки
	for rows.Next() {
		var r pkg.Sub
		var u uuid.UUID
		err = rows.Scan(
			&r.ServiceName,
			&r.Price,
			&u,
			&r.Start_date,
		)
		if err != nil {
			return nil, err
		}

		//Парсинг id полльзоваетля из UUID в string
		r.User_ID = u.String()
		subs = append(subs, r)
	}
	return subs, nil
}

// Обновление записи о подписке
func (p *PDB) UpdateSub(r pkg.Sub) (int, error) {
	var id int
	//Парсинг id пользователя из типа string в UUID
	userUUID, err := uuid.Parse(r.User_ID)
	if err != nil {
		return 0, err
	}

	//Парсинг даты
	startDate, endDate, err := ParseDate(r.Start_date, r.End_date)
	if err != nil {
		return 0, fmt.Errorf("ошибка парсинга даты:%w", err)
	}

	//Обновление значений БД в соответсвующих полях
	err = p.Db.QueryRow(context.Background(), `
	UPDATE sub_info SET price=$1,start_date=$2,end_date=$3
	FROM users
	WHERE users.user_id=$4 AND sub_info.user_id = users.id AND service_name=$5
	RETURNING sub_info.id;
	`, r.Price, startDate, endDate, userUUID, r.ServiceName).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, err
}

// Удаление записи о подписке по ID пользователя и названию сервиса
func (p *PDB) DeleteSubs(servName, id string) error {
	//Парсинг id пользователя из типа string в UUID
	userID, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	//Удаление записей из БД
	_, err = p.Db.Exec(context.Background(), `
	DELETE FROM sub_info
	USING users 
	WHERE sub_info.service_name=$1 AND users.user_id=$2 AND sub_info.user_id=users.id
	`, servName, userID)
	if err != nil {
		return err
	}
	return nil
}

// Получение суммарной стоимости за подписки
func (p *PDB) SumPriceSubs(s pkg.Sub) (int, error) {
	//Парсинг дат промежутка времени
	startDate, err := time.Parse("01-2006", s.Start_date)
	if err != nil {
		return 0, fmt.Errorf("ошибка парсинга даты:%w", err)
	}
	endDate, err := time.Parse("01-2006", s.End_date)
	if err != nil {
		return 0, fmt.Errorf("ошибка парсинга даты:%w", err)
	}

	//Формирование динамичского запроса
	quary := "SELECT price FROM sub_info JOIN users ON users.id=sub_info.user_id WHERE start_date<=$1 AND end_date<=$2"

	//Аргументы запроса
	args := []interface{}{startDate, endDate}
	paramIndx := 3

	//Добавление в запрос параметров в зависимости от наличия полученных значений
	if s.ServiceName != "" {
		quary += fmt.Sprintf(" AND service_name=$%d", paramIndx)
		paramIndx++
		args = append(args, s.ServiceName)
	}
	if s.User_ID != "" {
		quary += fmt.Sprintf(" AND users.user_id=$%d", paramIndx)
		paramIndx++
		userUUID, err := uuid.Parse(s.User_ID)
		if err != nil {
			return 0, err
		}
		args = append(args, userUUID)
	}

	//Получение записей удовлетворяющих запросы
	rows, err := p.Db.Query(context.Background(), quary, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	//Подсчет итоговой суммы за подписеи из полученной выборки
	var sum int
	for rows.Next() {
		var p int
		err = rows.Scan(&p)
		if err != nil {
			return 0, err
		}
		sum += p
	}
	return sum, nil
}
