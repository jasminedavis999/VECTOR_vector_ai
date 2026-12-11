package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type UserSession struct {
	userID       int64
	messageChan  chan string
	lastActivity time.Time
	client       *tgClient
	User         telegramUser
}

func newUserSession(uid int64, c *tgClient) *UserSession {
	return &UserSession{
		userID:       uid,
		messageChan:  make(chan string, 10),
		lastActivity: time.Now(),
		client:       c,
	}
}

const startmsg_id = -8698010726903288946
const aboutbotreq_id = 4850938653108673369

const letsstartreq_id = 4850941951643558002
const namereq_id = 1012
const heightreq_id = 1013
const weightreq_id = 1014
const agereq_id = 1015
const sexreq_id = 1016
const facultyreq_id = 1017
const submitdata1_id = 1018
const letsstart2req_id = 4850941951643557992
const physical100mreq_id = 1022
const physical1000mreq_id = 1023
const physicalstrengthreq_id = 1024
const submitdata2_id = 1025
const finalinittrain = 1026

const getnewplan = -7481009508713529923
const choosexcercise = 1210
const initnewplan = 1211
const gonext = 1212

const myprogramm_id = 4661391549778827702
const newprogramm_id = -7845492703239514252

const resultschangedyes_id = 4850941951643557511
const resultschangedno_id = 4850938653108672878
const videotrainingrequest_id = -333806178546335044

var aboutbot = "Я — цифровой помощник преподавателя. Моя задача — стать вашим персональным навигатором по физической подготовке😊:\n\n• *****Создам***** индивидуальный план тренировок на основе ваших данных и нормативов.🏋️‍♂️\n• *****Помогу***** контролировать питание и восстановление.🍎\n• *****Предоставлю***** доступ к методическим материалам от ваших преподавателей.📚\n• *****Отслежу***** ваш прогресс и дам рекомендации для его ускорения.📈\n\nВся работа строится на одобренных методиках кафедры.✅\n\n*****Готовы начать?*****💪"

func startUserSession(wg *sync.WaitGroup, s *UserSession) {
	defer wg.Done()
	log.Printf("[session %d] started", s.userID)
	var state = 0
	var response_awaiters [32]int64
	var input_req bool = false
	// response awaiters: 0 - aboutbotreq awaiter

	// user data: 0 - name, 1 - height, 2 - weight, 3 - age, 4 - sex, 5 - faculty
	var user_data [6]string
	// best_physical_results: 0 - 100m, 1 - 1000m, 2 - strength
	var best_physical_results [3]string
	// user notion
	var user_notion string

	var current_programmid = ""
	var current_programmid_period = 0

	// newprogramm: 1 - target, 2 - deadline
	var newprogramm [2]string

	// try reading userdata
	userdatastruc, err := readuserdata(s.userID)
	if err == nil {
		fmt.Println("success reading userdata")
		fmt.Println(userdatastruc)

		state = userdatastruc.State
		user_data = userdatastruc.User_data
		best_physical_results = userdatastruc.BestPhysicalResults
		user_notion = userdatastruc.User_notion
		current_programmid = userdatastruc.Current_programmid
		current_programmid_period = userdatastruc.Current_programmid_peroid
		input_req = userdatastruc.Inputreq
		programmsenderdata := userdatastruc.Programmsenderdata

		programmids_actuality_mu.Lock()
		programids_actuality[current_programmid] = userdatastruc.Programmidactuality
		programmids_actuality_mu.Unlock()

		if userdatastruc.Programmidactuality == true {
			go programmsender(s, user_data, best_physical_results, current_programmid, current_programmid_period, false, programmsenderdata[1], programmsenderdata[0])
		}
	}

	for msg := range s.messageChan {
	startagain:
		var msg_hashed int64
		if input_req == false {
			msg_hashed = FNVHashString(msg) - int64(state)
		} else {
			msg_hashed = int64(1000 + state)
		}
		fmt.Println(msg_hashed)
		var err error

		if msg == "Начать заново" {
			sendMessageWithRemoveKeyboard(s.client, s.userID, "Начинаем заново...", "")

			if msg_hashed >= namereq_id && msg_hashed <= submitdata1_id {
				msg_hashed = letsstartreq_id
			}

			if msg_hashed >= physical100mreq_id && msg_hashed <= submitdata2_id {
				msg_hashed = letsstart2req_id
			}
		}

		switch msg_hashed {

		case myprogramm_id:
			{
				if current_programmid == "" {
					err = sendMessage(s.client, s.userID, "???")
					logerr(err, "logic error", "startUserSession")
					continue
				}
				programmids_actuality_mu.Lock()
				actuality := programids_actuality[current_programmid]
				programmids_actuality_mu.Unlock()

				if actuality == false {
					sendMessage(s.client, s.userID, "У вас нет активных программ тренировок")
					continue
				}

				err = sendFile(s.userID, fmt.Sprintf("programms/%s.csv", current_programmid), "Ваша текущая программа тренировок")
				if err != nil {
					logerr(err, "error sending file", "startUserSession")
				}
			}

		case newprogramm_id: // state 501
			{

				programmids_actuality_mu.Lock()
				programids_actuality[current_programmid] = false
				programmids_actuality_mu.Unlock()

				err = sendMessageWithRemoveKeyboard(s.client, s.userID, "...", "")
				if err != nil {
					logerr(err, "error sending message with remove keyboard", "startUserSession")
					continue
				}

				err = sendMessageWithInlineButtons(s.client, s.userID, "Изменились ли ваши результаты с прошлого раза?", []string{"Да", "Нет"}, []string{"var1", "var2"}, 2, -1)
				if err != nil {
					logerr(err, "error sending message with inline buttons", "startUserSession")
					continue
				}

				state = 502
				input_req = false
			}

		case resultschangedyes_id:
			{
				state = letsstart2req_id - 1000
				input_req = true
				goto startagain
			}

		case resultschangedno_id:
			{
				state = getnewplan - 1000
				input_req = true
				goto startagain
			}

		case getnewplan:
			{
				var exercise string
				if user_data[4] == "M" {
					exercise = "Подтягивания"
				} else {
					exercise = "СКУ"
				}
				err = sendMessageWithInlineButtons(s.client, s.userID, "Отлично, вижу ваши текущие результаты! Давайте определим главную цель на ближайший период 😊\nВ каком нормативе вы хотите улучшить свои результаты? 🔥", []string{exercise, "Бег 100 метров", "Бег 1000 метров", "Комплексно улучшить все показатели"}, []string{"var1", "var2", "var3", "var4"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning inline message", "startUserSession")
					continue
				}

				state = 210
				input_req = true
			}
		case videotrainingrequest_id:
			{
				err = sendMessageMarkdown(s.client, s.userID, "[ссылка](https://крду.мвд.рф/Obrazovatelnaya_deyatelnost/%D1%83%D1%87%D0%B5%D0%B1%D0%BD%D1%8B%D0%B9-%D0%BF%D1%80%D0%BE%D1%86%D0%B5%D1%81%D1%81/%D0%B4%D0%B8%D1%81%D1%82%D0%B0%D0%BD%D1%86%D0%B8%D0%BE%D0%BD%D0%BD%D0%BE%D0%B5-%D0%BE%D0%B1%D1%83%D1%87%D0%B5%D0%BD%D0%B8%D0%B5/%D0%BF%D0%BE%D0%B4%D0%B4%D0%B5%D1%80%D0%B6%D0%B8%D0%B2%D0%B0%D0%B5%D0%BC-%D1%84%D0%B8%D0%B7%D0%B8%D1%87%D0%B5%D1%81%D0%BA%D1%83%D1%8E-%D1%84%D0%BE%D1%80%D0%BC%D1%83)")
				if err != nil {
					logerr(err, "error sending message", "startUserSession")
				}
			}
		case choosexcercise:
			{
				if msg != "var1" && msg != "var2" && msg != "var3" && msg != "var4" {
					err = sendMessageWithButtons(s.client, s.userID, "Выберите направление подготовки используя кнопки", []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
					}
					continue
				}

				newprogramm[0] = msg
				err = sendMessageWithInlineButtons(s.client, s.userID, "Супер, базовые настройки приняты! 🔥 Теперь важный шаг — давайте определимся со сроками, на которые будем строить программу 👇 Жду ваш выбор! 😊👌", []string{"3 недели", "6 недель"}, []string{"var1", "var2"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with buttons", "startUserSession")
					continue
				}

				state = 211
				input_req = true
			}

		case initnewplan:
			{
				if msg != "var1" && msg != "var2" {
					err = sendMessageWithButtons(s.client, s.userID, "Выберите срок подготовки используя кнопки", []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
					}
					continue
				}

				err = sendMessage(s.client, s.userID, "Погнали! Уже вовсю генерируем вашу новую программу ⚡🔥 Ещё чуть-чуть — и всё будет готово! ✅😊")
				if err != nil {
					logerr(err, "Error sending message", "startUserSession")
				}

				newprogramm[1] = msg

				fmt.Println(user_data)
				_ = user_notion
				fmt.Println(best_physical_results)
				fmt.Println(newprogramm)

				var programmtarget, programmtime string

				switch newprogramm[0] {
				case "var1":
					programmtarget = "Увеличение силы"
				case "var2":
					programmtarget = "Улучшение результата бега на 100 метров"
				case "var3":
					programmtarget = "Улучшение результата бега на 1000 метров"
				case "var4":
					programmtarget = "Комплексная программа"
				}
				switch newprogramm[1] {
				case "var1":
					programmtime = "3 недели"
				case "var2":
					programmtime = "6 недель"
				}

				var struc userRequestNewProgramm
				struc.Age = user_data[3]
				struc.Exercise = best_physical_results[2]
				struc.Height = user_data[1]
				struc.Programmtarget = programmtarget
				struc.Result1000m = best_physical_results[1]
				struc.Result100m = best_physical_results[0]
				struc.Sex = user_data[4]
				struc.Time = programmtime
				struc.Weight = user_data[2]

				programmid, err := requestnewprogramm(struc)
				if err != nil {
					sendMessage(s.client, s.userID, "что-то пошло не так")
					logerr(err, "error getting new programm", "startUserSession")
				}
				current_programmid = programmid

				if err != nil {
					sendMessage(s.client, s.userID, "что-то пошло не так")
					logerr(err, "error getting new programm", "startUserSession")
				}

				err = sendMessageWithInlineButtons(s.client, s.userID, "Ваша персональная программа уже здесь ⚡\n\n(если нажать \"Начать завтра\", то отправим программу завтра)", []string{"Начать сегодня", "Начать завтра"}, []string{"var1", "var2"}, 1, -1)
				if err != nil {
					logerr(err, "error sending message with inline buttons", "startUserSession")
					continue
				}

				state = 212
				input_req = true
			}

		case gonext:
			{
				if msg != "var1" && msg != "var2" {
					err = sendMessageWithButtons(s.client, s.userID, "Воспользуйтесь кнопками для выбора дальнейшего действия", []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
					}
					continue
				}

				switch msg {
				/*	case "var1":
					{
						msg = newprogramm[1]
						state = 211
						input_req = true

						programmids_actuality_mu.Lock()
						programids_actuality[current_programmid] = false
						programmids_actuality_mu.Unlock()

						goto startagain
					}
				*/
				case "var1":
					{
						programmids_actuality_mu.Lock()
						programids_actuality[current_programmid] = true
						programmids_actuality_mu.Unlock()

						var programmtime int
						switch newprogramm[1] {
						case "var1":
							programmtime = 1
						case "var2":
							programmtime = 2
						}

						current_programmid_period = programmtime
						go programmsender(s, user_data, best_physical_results, current_programmid, programmtime, true, 0, -1)
					}
				case "var2":
					{
						programmids_actuality_mu.Lock()
						programids_actuality[current_programmid] = true
						programmids_actuality_mu.Unlock()

						var programmtime int
						switch newprogramm[1] {
						case "var1":
							programmtime = 1
						case "var2":
							programmtime = 2
						}

						current_programmid_period = programmtime
						go programmsender(s, user_data, best_physical_results, current_programmid, programmtime, false, 0, -1)
					}
				default:
					continue
				}

				state = 501
				input_req = false
				err = sendMessageWithButtons(s.client, s.userID, "Отлично, всё готово! 🔥 Теперь каждый день в 8 утра будет приходить напоминание и полезный совет — чтобы держать вас в тонусе и не пропускать тренировки 😊👌\nПогнали! 💪", []string{"Моя программа", "Создать новую программу", "Видео-тренинг от преподавателей"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sending message with buttons", "startUserSession")
				}
			}

			// init userdata and physical data
		case startmsg_id: // state 0
			{
				err = sendMessageWithInlineButtons(s.client, s.userID, "Добро пожаловать в систему «ВЕКТОР».\nЯ помогу вам вывести вашу физическую подготовку на новый уровень.\n\n*****Начнём с анализа ваших данных?*****", []string{"Начнём", "Расскажи о себе"}, []string{"var1", "var2"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning inline message", "startUserSession")
					continue
				}
				state = 11
				input_req = false
			}
		case letsstartreq_id: // state 11
			{
				if response_awaiters[0] != 0 {
					var response_awaiter_id = response_awaiters[0]
					response_awaiter_mu.Lock()
					response_awaiter_map[response_awaiter_id] = false
					response_awaiter_mu.Unlock()
					response_awaiters[0] = 0
				}

				err = sendMessage(s.client, s.userID, "😊 Для составления вашего персонального плана тренировок и точного расчёта нагрузок мне необходимо знать ваши базовые антропометрические данные. 📏 Это основа для любых профессиональных расчётов в физической подготовке. 💪\n\nВсе данные конфиденциальны и используются строго в рамках учебного процесса! 🔒📚")
				if err != nil {
					logerr(err, "error sedning inline message", "startUserSession")
					continue
				}
				sendMessage(s.client, s.userID, "👋 Давайте начнём. Как мне к вам обращаться? (Укажите имя или ваш никнейм в системе) 🧑")
				state = 12
				input_req = true
			}
		case aboutbotreq_id: // state 11
			{
				err = sendMessageWithInlineButtons(s.client, s.userID, aboutbot, []string{"Начнём"}, []string{"var1"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning inline message", "startUserSession")
					continue
				}

				var response_awaiter_id = FNVHashString(time.Now().String()) - s.userID
				response_awaiters[0] = response_awaiter_id

				response_awaiter_mu.Lock()
				response_awaiter_map[response_awaiter_id] = true
				response_awaiter_mu.Unlock()

				go response_awaiter(s, 60, 1, response_awaiter_id)

				state = 11
				input_req = false
			}

		case namereq_id: // state 12
			{
				user_data[0] = msg
				err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("Отлично, %s. 😊 Теперь укажите, пожалуйста, ваш рост в сантиметрах. 📏", user_data[0]), []string{"Начать заново"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with buttons", "startUserSession")
					continue
				}

				state = 13
				input_req = true
			}
		case heightreq_id: // state 13
			{
				_, err = strconv.Atoi(msg)
				if err != nil {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, укажите пожалуйста ваш рост в сантиметрах используя только цифры! Например \"170\"", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}
					state = 13
					input_req = true
					continue
				}

				user_data[1] = msg
				err = sendMessageWithButtons(s.client, s.userID, "Теперь укажите, пожалуйста, ваш вес в килограмах. ⚖️", []string{"Начать заново"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with buttons", "startUserSession")
					continue
				}

				input_req = true
				state = 14
			}
		case weightreq_id: // state 14
			{
				_, err = strconv.Atoi(msg)
				if err != nil {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, укажите пожалуйста ваш вес в киллограмах используя только цифры! Например \"70\"", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}
					state = 14
					input_req = true
					continue
				}

				user_data[2] = msg

				err = sendMessageWithButtons(s.client, s.userID, "Теперь укажите, пожалуйста, ваш возраст. 🎂", []string{"Начать заново"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with buttons", "startUserSession")
					continue
				}

				input_req = true
				state = 15
			}
		case agereq_id: // state 15
			{
				_, err = strconv.Atoi(msg)
				if err != nil {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, укажите пожалуйста ваш возраст используя только цифры! Например \"20\"", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}
					state = 15
					input_req = true
					continue
				}

				user_data[3] = msg

				err = sendMessageWithInlineButtons(s.client, s.userID, "Теперь выберите, пожалуйста, ваш пол 👤", []string{"Мужской", "Женский"}, []string{"M", "F"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning inline message", "startUserSession")
					continue
				}

				input_req = true
				state = 16
			}
		case sexreq_id: // state 16
			{
				if msg != "M" && msg != "F" {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, используйте кнопки для выбора пола.", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}

					state = 16
					input_req = true
					continue
				}

				user_data[4] = msg

				err = sendMessageWithButtons(s.client, s.userID, "Теперь введите, пожалуйста, ваш взвод (например 1225) 👥", []string{"Начать заново"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sedning inline message", "startUserSession")
					continue
				}

				input_req = true
				state = 17
			}
		case facultyreq_id: // state 17
			{
				_, err = strconv.Atoi(msg)
				if err != nil {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, укажите ваш взвод только цифрами (например 1225). Это поможет в формировании статистики и рейтинга по взводам", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}

					state = 17
					input_req = true
					continue
				}

				user_data[5] = msg

				var user_sex string
				if user_data[4] == "F" {
					user_sex = "Женский"
				} else {
					user_sex = "Мужской"
				}

				text := fmt.Sprintf("Имя: %s\nПол: %s\nРост: %s см\nВес: %s кг\nВозраст: %s\nВзвод: %s", user_data[0], user_sex, user_data[1], user_data[2], user_data[3], user_data[5])
				err = sendMessageWithRemoveKeyboard(s.client, s.userID, text, "")
				if err != nil {
					logerr(err, "error sedning message with remove keyboard", "startUserSession")
					continue
				}
				err = sendMessageWithInlineButtons(s.client, s.userID, "Проверьте, всё ли верно ✅", []string{"Верно", "Начать заново"}, []string{"Верно", "Начать заново"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with remove keyboard", "startUserSession")
					continue
				}

				input_req = true
				state = 18
			}
		case submitdata1_id:
			{
				err = sendMessageWithInlineButtons(s.client, s.userID, "🏋️ Следующий шаг - оценка вашего уровня физической подготовки.\n\n*****Готовы?!***** 💪🔥", []string{"Начнём"}, []string{"var1"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning inline message", "startUserSession")
					continue
				}

				input_req = false
				state = 21
			}
		case letsstart2req_id:
			{
				err = sendMessageWithButtons(s.client, s.userID, "Введите свои результаты бега на 100 метров (например, 12,1) 🏃", []string{"Начать заново"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with buttons", "startUserSession")
					continue
				}

				input_req = true
				state = 22
			}
		case physical100mreq_id:
			{
				msg = strings.Replace(msg, ",", ".", -1)
				_, err = strconv.ParseFloat(msg, 32)
				if err != nil {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, введите свои результаты в формате 00,00", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}

					input_req = true
					state = 22
					continue
				}

				best_physical_results[0] = msg

				err = sendMessageWithButtons(s.client, s.userID, "Введите свои результаты бега на 1000 метров (например, 3:32) 🏃⏱️", []string{"Начать заново"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with buttons", "startUserSession")
					continue
				}

				input_req = true
				state = 23
			}

		case physical1000mreq_id:
			{
				parts := strings.Split(msg, ":")
				if len(parts) != 2 {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, введите свои результаты в формате 00:00", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}

					input_req = true
					state = 23
					continue
				}

				_, err1 := strconv.Atoi(parts[0])
				_, err2 := strconv.Atoi(parts[1])
				if err1 != nil || err2 != nil {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, введите свои результаты в формате 00:00", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}

					input_req = true
					state = 23
					continue
				}

				best_physical_results[1] = msg

				var exercise string
				if user_data[4] == "M" {
					exercise = "подтягиваний"
				} else {
					exercise = "СКУ (отжимания + наклоны)"
				}

				err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("Введите свои результаты %s в виде количества повторений (например 12) 💪", exercise), []string{"Начать заново"}, true, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with buttons", "startUserSession")
					continue
				}

				input_req = true
				state = 24
			}
		case physicalstrengthreq_id:
			{
				_, err = strconv.Atoi(msg)
				if err != nil {
					err = sendMessageWithButtons(s.client, s.userID, fmt.Sprintf("%s, введите свои результаты в формате 00", user_data[0]), []string{"Начать заново"}, true, 1, -1)
					if err != nil {
						logerr(err, "error sedning message with buttons", "startUserSession")
						continue
					}

					input_req = true
					state = 24
					continue
				}

				best_physical_results[2] = msg

				var exercise string
				if user_data[4] == "M" {
					exercise = "Подтягивания"
				} else {
					exercise = "СКУ (отжимания + наклоны)"
				}
				text := fmt.Sprintf("Бег 100м: %s\nБег 1000м: %s\n%s: %s повторений", best_physical_results[0], best_physical_results[1], exercise, best_physical_results[2])
				err = sendMessageWithRemoveKeyboard(s.client, s.userID, text, "")
				if err != nil {
					logerr(err, "error sedning message with remove keyboard", "startUserSession")
					continue
				}
				err = sendMessageWithInlineButtons(s.client, s.userID, "Проверьте, всё ли верно ✅👌", []string{"Верно", "Начать заново"}, []string{"Верно", "Начать заново"}, 1, -1)
				if err != nil {
					logerr(err, "error sedning message with remove keyboard", "startUserSession")
					continue
				}

				input_req = true
				state = 25
			}
		case submitdata2_id:
			{
				err = sendMessage(s.client, s.userID, "Последний вопрос: оцените ваше текущее физическое состояние. 😊 Есть ли недавние травмы 🤕 или ощущения дискомфорта 😣, которые нужно учесть при составлении плана тренировок? 🩺⚠️\n\nНапример: \"Всё хорошо\" 👍 или \"Потянул плечо на прошлой тренировке\" 💪😓")
				if err != nil {
					logerr(err, "error sending message", "startUserSession")
					continue
				}

				input_req = true
				state = 26
			}
		case finalinittrain:
			{
				user_notion = msg

				state = 101
				input_req = false
				msg = "Составить новый план"
				goto startagain
			}
		}
	}

	var programmidactuality bool
	var programmsenderdata [2]int

	if current_programmid != "" {
		programmids_actuality_mu.Lock()
		programmidactuality = programids_actuality[current_programmid]
		programmids_actuality_mu.Unlock()

		programmsenderdatamap_mu.Lock()
		programmsenderdata = programmsenderdatamap[current_programmid]
		programmsenderdatamap_mu.Unlock()
	} else {
		programmidactuality = false
	}

	saveuserdata(state, user_data, best_physical_results, user_notion, current_programmid, current_programmid_period, programmidactuality, input_req, programmsenderdata, s.userID)

	log.Printf("[session %d] stopped", s.userID)
}

type userDataSave struct {
	State                     int       `json:"state"`
	User_data                 [6]string `json:"user_data"`
	BestPhysicalResults       [3]string `json:"best_physical_results"`
	User_notion               string    `json:"user_notion"`
	Current_programmid        string    `json:"current_programm_id"`
	Programmidactuality       bool      `json:"current_programmid_actuality"`
	Current_programmid_peroid int       `json:"current_programmid_peroid"`
	Programmsenderdata        [2]int    `json:"programmsenderdata"`
	Inputreq                  bool      `json:"inputreq"`
}

func saveuserdata(state int, user_data [6]string, best_physical_results [3]string, user_notion string, current_programmid string, current_programmid_period int, current_programmid_actuality bool, input_req bool, programmsenderdata [2]int, userid int64) error {
	var struc userDataSave

	struc.BestPhysicalResults = best_physical_results
	struc.Current_programmid = current_programmid
	struc.State = state
	struc.User_data = user_data
	struc.User_notion = user_notion
	struc.Inputreq = input_req
	struc.Programmidactuality = current_programmid_actuality
	struc.Current_programmid_peroid = current_programmid_period
	struc.Programmsenderdata = programmsenderdata

	jsn, err := json.Marshal(struc)
	if err != nil {
		return err
	}

	err = os.WriteFile(fmt.Sprintf("db/%d", userid), jsn, 0777)
	return err
}

func readuserdata(userid int64) (userDataSave, error) {
	var ret userDataSave
	data, err := os.ReadFile(fmt.Sprintf("db/%d", userid))
	if err != nil {
		return ret, err
	}

	err = json.Unmarshal(data, &ret)
	if err != nil {
		return ret, err
	}

	return ret, nil
}

var response_awaiter_map = map[int64]bool{}
var response_awaiter_mu sync.Mutex

func response_awaiter(s *UserSession, time_second int, quanity_of_reminds int, awaiter_id int64) {
	for i := 0; i < quanity_of_reminds; i++ {
		time.Sleep(time.Duration(time_second) * time.Second)
		var state bool
		response_awaiter_mu.Lock()
		state = response_awaiter_map[awaiter_id]
		response_awaiter_mu.Unlock()
		if state {
			err := sendMessageWithInlineButtons(s.client, s.userID, "Жду вашего решения, чтобы начать работу над вашей физической формой", []string{"Начнём"}, []string{"var1"}, 1, -1)
			if err != nil {
				logerr(err, "error sedning inline message", "response_awaiter")
			}
		}
	}
}

type sessionsStore struct {
	mu   sync.Mutex
	data map[int64]*UserSession
}

func newSessionsStore() *sessionsStore { return &sessionsStore{data: make(map[int64]*UserSession)} }

func processMessage(wg *sync.WaitGroup, st *sessionsStore, uid int64, text string, c *tgClient) {
	st.mu.Lock()
	sess, ok := st.data[uid]
	if !ok {
		sess = newUserSession(uid, c)
		st.data[uid] = sess
		wg.Add(1)
		go startUserSession(wg, sess)
	}
	st.mu.Unlock()

	sess.messageChan <- text
}

func closeAllSessions(st *sessionsStore) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for id, s := range st.data {
		log.Printf("closing session %d", id)
		close(s.messageChan)
		delete(st.data, id)
	}
}

func main() {
	chatid_to_user = make(map[int64]telegramUser)
	response_awaiter_map = make(map[int64]bool)
	programids_actuality = make(map[string]bool)
	programmsenderdatamap = make(map[string][2]int)
	prodToken, _ := loadTokens(keysFile)

	botToken = prodToken // pochinit' nado bi
	client := newTGClient(prodToken)

	msgCh /* inlineCh*/, _, _, stopPoll := startUpdatePolling(client)
	store := newSessionsStore()
	var wg sync.WaitGroup

	/* --- обработка приходящих событий --- */

	go func() {
		for m := range msgCh {
			processMessage(&wg, store, m.UserID, m.Text, client)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	log.Println("shutting down…")
	close(stopPoll)
	closeAllSessions(store)
	wg.Wait()
	log.Println("bye")
}
