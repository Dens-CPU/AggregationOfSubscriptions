package postgres_test

import (
	aggregationofsubscriptions "AggregationOfSubscriptions"
	"AggregationOfSubscriptions/pkg"
	"AggregationOfSubscriptions/pkg/postgres"
	"fmt"
	"os"
	"testing"
)

// Тестирование функции добавления записи, получения записи по id и названию сервиса, удаление записи
func TestPDB_AddSub(t *testing.T) {
	aggregationofsubscriptions.Load()
	//Подключение к БД
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Error("Ошибка подключения к БД:", err)
	}
	defer db.Db.Close()

	//Тело записи
	record := pkg.Sub{
		ServiceName: "Yandex Music",
		Price:       39,
		User_ID:     "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		Start_date:  "07-2025",
	}

	//Добавление записи
	_, err = db.AddSub(record)
	if err != nil {
		t.Error("Ошибка добавления записи в БД:", err)
	}

	//Получение записи из БД
	getRecord, err := db.GetSubsID(record.User_ID)
	if err != nil {
		t.Error("Ошибка получения записей из БД:", err)
	}
	//Проверка количества полученных записей
	if len(getRecord) != 1 {
		t.Errorf("Ошибка. Ожидали получить %d записей, получили %d записей.", 1, len(getRecord))
	}

	//Проверка полученных записей
	r := getRecord[0]
	if r.ServiceName != record.ServiceName || r.Price != record.Price || r.User_ID != record.User_ID || r.Start_date != record.Start_date {
		t.Error("Ошибка получения записи из БД. Неверное содержание записи. ", err)
	}

	//Удаление записи из БД
	err = db.DeleteSubs(record.ServiceName, record.User_ID)
	if err != nil {
		t.Error("Ошибка удаление записи из БД:", err)
	}
}

// Тестирования функции обновления записи
func TestPDB_UpdateRecord(t *testing.T) {
	aggregationofsubscriptions.Load()
	//Подключение к БД
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Error("Ошибка подключения к БД:", err)
	}
	defer db.Db.Close()

	//Тело записи
	record := pkg.Sub{
		ServiceName: "Yandex Music",
		Price:       39,
		User_ID:     "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		Start_date:  "07-2025",
	}

	//Добавление записи
	_, err = db.AddSub(record)
	if err != nil {
		t.Error("Ошибка добавления записи в БД:", err)
	}

	newRecord := pkg.Sub{
		ServiceName: "Yandex Music",
		Price:       420,
		User_ID:     "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		Start_date:  "08-2025",
	}

	_, err = db.UpdateSub(newRecord)
	if err != nil {
		t.Error("Ошибка обновления записи:", err)
	}

	//Получение записи из БД
	getRecords, err := db.GetSubs()
	if err != nil {
		t.Error("Ошибка получения записей из БД:", err)
	}

	//Проверка количества полученных записей
	if len(getRecords) != 1 {
		t.Errorf("Ошибка. Ожидали получить %d записей, получили %d записей.", 1, len(getRecords))
	}

	//Проверка полученных записей
	r := getRecords[0]
	if r.ServiceName != newRecord.ServiceName || r.Price != newRecord.Price || r.User_ID != newRecord.User_ID || r.Start_date != newRecord.Start_date {
		t.Error("Ошибка получения записи из БД. Неверное содержание записи. ", err)
	}

	//Удаление записи из БД
	err = db.DeleteSubs(newRecord.ServiceName, newRecord.User_ID)
	if err != nil {
		t.Error("Ошибка удаление записи из БД:", err)
	}
}

// Тестирование метода получения суммарной стоимости за все подписки по ID пользователя и названию подписки за период
func TestPDB_SumRecords(t *testing.T) {
	aggregationofsubscriptions.Load()
	//Подключение к БД
	dsn := os.Getenv("DB_DSN")
	db, err := postgres.New(dsn)
	if err != nil {
		t.Error("Ошибка подключения к БД:", err)
	}
	defer db.Db.Close()

	//Тело записи
	records := []pkg.Sub{
		{
			ServiceName: "Yandex Music",
			Price:       13,
			User_ID:     "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			Start_date:  "07-2025",
		},
		{
			ServiceName: "Yandex Music",
			Price:       27,
			User_ID:     "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			Start_date:  "07-2025",
		},
		{ServiceName: "Yandex Music",
			Price:      10,
			User_ID:    "60601fee-2bf1-4721-ae6f-7636e79a0cba",
			Start_date: "07-2025",
		},
	}

	var want int

	for _, r := range records {
		_, err = db.AddSub(r)
		if err != nil {
			t.Error("Ошибка добавления запсиси в БД:", err)
		}
		want += r.Price
	}
	servName := records[0].ServiceName
	userID := records[0].User_ID
	req := pkg.Sub{
		ServiceName: "Yandex Music",
		Start_date:  "07-2025",
		End_date:    "09-2025",
	}
	sum, err := db.SumPriceSubs(req)
	if err != nil {
		t.Error("Ошибка получения суммарной стоиммости:", err)
	}
	fmt.Println(want, sum)
	if want != sum {
		t.Errorf("Ошибка. Ожидалась суммма равная %d, получили сумму равную %d", want, sum)
	}
	err = db.DeleteSubs(servName, userID)
	if err != nil {
		t.Error("Ошибка удаления записей из БД:", err)
	}
}
