package api

import (
	"AggregationOfSubscriptions/pkg"
	"AggregationOfSubscriptions/pkg/postgres"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type API struct {
	Db *postgres.PDB
	r  *mux.Router
}

func New(db postgres.PDB) *API {
	api := API{}
	api.Db = &db
	api.r = mux.NewRouter()
	api.endpoints()
	return &api
}

func (api *API) Router() *mux.Router {
	return api.r
}

func (api *API) endpoints() {
	api.r.HandleFunc("/user/subs", api.newSubhandler).Methods(http.MethodPost, http.MethodOptions)           //Добавление новой подписки
	api.r.HandleFunc("/users/{user_id}/subs", api.subsIdHandler).Methods(http.MethodGet, http.MethodOptions) //Получение информации о  всех подписок одного пользователя
	api.r.HandleFunc("/subs", api.subsHandler).Methods(http.MethodGet, http.MethodOptions)                   //Полученеи информации о всех подписках
	api.r.HandleFunc("/user/sub", api.subUpdateHandler).Methods(http.MethodPatch, http.MethodOptions)        //Обновление информации о подписке
	api.r.HandleFunc("/user/sub", api.deleteSubHandler).Methods(http.MethodDelete, http.MethodOptions)       //Удаление подписки
	api.r.HandleFunc("/users/subs/sum", api.sumHandler).Methods(http.MethodPost, http.MethodOptions)         //Подсчет суммы за выбранный перио
}

// newSubhandler godoc
// @Summary      Create new subscription
// @Description  Creates a new subscription for a user
// @Tags         Subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body  pkg.Sub  true  "Subscription data"
// @Success      201  {object}  map[string]interface{}  "ID of created subscription"
// @Failure      400  {object}  map[string]string       "Invalid request"
// @Failure      500  {object}  map[string]string       "Internal server error"
// @Router       /user/subs [post]
func (api *API) newSubhandler(w http.ResponseWriter, r *http.Request) { // Обработчик запроса добавления новой записи о подписке
	//Декодирование тела запроса в переменную
	var sub pkg.Sub
	err := json.NewDecoder(r.Body).Decode(&sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Println("Ошибка декодирования тела запроса:", err)
		return
	}

	//Добавление записи о новой подписке
	id, err := api.Db.AddSub(sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Println("Ошибка добавление новой записи в БД:", err)
		return
	}

	//Отправка ответа клиенту
	resp := fmt.Sprintf("Подписка успешно добаленна. Номер подписки: %d", id)
	w.Write([]byte(resp))
	log.Println("Подписка успешно добаленна. Номер подписки:", id)
}

// subsIdHandler godoc
// @Summary      Get subscriptions of a specific user
// @Description  Returns all subscriptions for a specific user by UUID
// @Tags         Subscriptions
// @Produce      json
// @Param        user_id  path   string  true  "User UUID"
// @Success      200  {array}  pkg.Sub
// @Failure      400  {object}  map[string]string   "Invalid user ID"
// @Failure      404  {object}  map[string]string   "No subscriptions found"
// @Failure      502  {object}  map[string]string   "Database error"
// @Router       /users/{user_id}/subs [get]
func (api *API) subsIdHandler(w http.ResponseWriter, r *http.Request) { // Обработчик запроса получения ифнормации о подписках одного пользователя
	//Извлечение параметра запроса
	s := mux.Vars(r)["user_id"]

	//Получение подписок одного пользователя
	subs, err := api.Db.GetSubsID(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Printf("Ошибка получения информации о подписках пользователя с id:%s. Ошибка:%v\n", s, err)
		return
	}

	//Отправка ответа клиенту
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
	log.Printf("Информация о подписках по id %s отправлена.\n", s)
}

// subsHandler godoc
// @Summary      Get all subscriptions
// @Description  Returns all subscriptions in the system
// @Tags         Subscriptions
// @Produce      json
// @Success      200 {array} pkg.Sub
// @Failure      502 {object} map[string]string "Database error"
// @Router       /subs [get]
func (api *API) subsHandler(w http.ResponseWriter, r *http.Request) { // Обработчик запроса получения информации о всех подписках
	//Получение всех подписок из БД
	subs, err := api.Db.GetSubs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	//Отправка резульата клиенту
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

// subUpdateHandler godoc
// @Summary      Update subscription
// @Description  Updates subscription data by user_id + service_name
// @Tags         Subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body  pkg.Sub  true  "Subscription update data"
// @Success      200  {string}  string  "Subscription successfully updated"
// @Failure      400  {object}  map[string]string  "Invalid request body"
// @Failure      502  {object}  map[string]string  "Database error"
// @Router       /user/sub [patch]
func (api *API) subUpdateHandler(w http.ResponseWriter, r *http.Request) { // Обработчик запроса обновления информации о подписке
	//Декодирование тела запроса в переменную
	var updateSub pkg.Sub
	err := json.NewDecoder(r.Body).Decode(&updateSub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Fatal(err)
	}

	//Обновлие данных соответсвующей подписки
	id, err := api.Db.UpdateSub(updateSub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Fatal(err)
	}

	//Отправка ответа клиенту
	w.Header().Set("Content-Type", "application/json")
	resp := map[string]string{"total_sum": fmt.Sprintf("Подписка под номером %d обновлена.", id)}
	json.NewEncoder(w).Encode(resp)
}

// deleteSubHandler godoc
// @Summary      Delete subscription
// @Description  Removes subscription for user by service_name and user_id
// @Tags         Subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body  pkg.Sub  true  "Subscription delete data"
// @Success      200  {string} string "Subscription deleted"
// @Failure      400  {object} map[string]string "Invalid request body"
// @Failure      502  {object} map[string]string "Database error"
// @Router       /user/sub [delete]
func (api *API) deleteSubHandler(w http.ResponseWriter, r *http.Request) { // Обработчик запроса удаления подписки
	//Декодирование тела запроса в переменную
	var sub pkg.Sub
	err := json.NewDecoder(r.Body).Decode(&sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Println("Ошибка декодированяи тела запроса:", err)
	}

	//Удаление записи о соответствующей подписке
	err = api.Db.DeleteSubs(sub.ServiceName, sub.User_ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Println("Ошибка удаления записи о подписке из БД:", err)
		return
	}
	log.Println("Подписка успешно удалена")
}

// sumHandler godoc
// @Summary      Calculate total subscription cost
// @Description  Calculates total cost for the selected period.
// @Description  Optional filters: user_id, service_name.
// @Tags         Subscriptions
// @Accept       json
// @Produce      json
// @Param        filters  body  pkg.Sub  true  "Filtering options"
// @Success      200  {integer}  int  "Total sum"
// @Failure      400  {object}  map[string]string  "Bad request"
// @Failure      502  {object}  map[string]string  "Database error"
// @Router       /users/subs [post]
func (api *API) sumHandler(w http.ResponseWriter, r *http.Request) { // Обработчик запроса подсчета суммы за выбранный период
	//Декодирование тела запроса в переменную
	var sub pkg.Sub
	err := json.NewDecoder(r.Body).Decode(&sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//Полученеи итоговой суммы
	sum, err := api.Db.SumPriceSubs(sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		log.Println("Ошибка получения итоговой суммы:", err)
		return
	}

	//Отправка суммы клиенту
	w.Header().Set("Content-Type", "application/json")
	resp := map[string]int{"total_sum": sum}
	json.NewEncoder(w).Encode(resp)
}
