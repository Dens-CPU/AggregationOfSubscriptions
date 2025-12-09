package pkg

// Модель данных подписки
type Sub struct {
	ID          int
	ServiceName string `json:"service_name"` //
	Price       int    `json:"price"`
	User_ID     string `json:"user_id"`
	Start_date  string `json:"start_date"`
	End_date    string `json:"end_date"`
}

// Контракт
type Contract interface {
	AddSub(Sub) (int, error)                  //Добавление записи о подписке
	GetSubsID(string) ([]Sub, error)          //Получение записей по ID пользователя и названиб сервиса
	GetSubs() ([]Sub, error)                  //Получение записей о всех подписках
	UpdateSub(Sub) (int, error)               //Обновление записи о подписке
	DeleteSubs(string, string) error          //Удаление записи о подписке
	SumPriceSubs(string, string) (int, error) //Полчение суммарной стоимоти за все подписки по ID пользователя и названию подписки
}
