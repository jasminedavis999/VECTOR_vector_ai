package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"slices"
	"strings"
)

// "Рост: 178,  Вес: 60, Пол: Мужской, Возраст: 20, 100м: 15.5 сек, 1000м: 4 мин 20 сек, СКУ: 15 раз, направление: сила, срок: 6 недель"

type userRequestNewProgramm struct {
	Height         string `json:"height"`
	Weight         string `json:"weight"`
	Sex            string `json:"sex"`
	Age            string `json:"age"`
	Result100m     string `json:"result100m"`
	Result1000m    string `json:"result1000m"`
	Exercise       string `json:"exercise"`
	Programmtarget string `json:"target"`
	Time           string `json:"time"`
}

type userRequestEverydaymsgstruct struct {
	Height      string `json:"height"`
	Weight      string `json:"weight"`
	Sex         string `json:"sex"`
	Age         string `json:"age"`
	Result100m  string `json:"result100m"`
	Result1000m string `json:"result1000m"`
	Exercise    string `json:"exercise"`
	Programm    string `json:"programm"`
}

var masterapikey = os.Getenv("VECTOR_AI_API_KEY")

func main() {
	initSystemPrompts()

	http.HandleFunc("/reqnewprogramm", generateprogramm_endpoint)
	http.HandleFunc("/reqeverydaymsg", generateeverydaymsg_endpoint)
	http.HandleFunc("/reqeverydaymsgchill", generateeverydaymsgchill_endpoint)
	http.ListenAndServe(":60003", nil)
}

var prompt1template string = "Рост: %s см,  Вес: %s кг, Пол: %s, Возраст: %s, 100м: %s сек, 1000м: %s, %s: %s, направление: %s, срок: %s"
var prompt2template string = "Рост: %s см,  Вес: %s кг, Пол: %s, Возраст: %s, 100м: %s сек, 1000м: %s, %s: %s\n%s"

func generateeverydaymsgchill_endpoint(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if masterapikey == "" || key != masterapikey {
		return
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}
	if string(body) == "" {
		w.Write([]byte("ERR"))
		return
	}

	var struc userRequestEverydaymsgstruct
	err = json.Unmarshal(body, &struc)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}

	var exercise string
	if struc.Sex == "M" {
		exercise = "Подтягивания"
	} else {
		exercise = "СКУ"
	}

	var result1000m string
	if len(strings.Split(struc.Result1000m, ":")) != 2 {
		w.Write([]byte("ERR"))
		return
	}
	result1000m = fmt.Sprintf("%s мин %s сек", strings.Split(struc.Result1000m, ":")[0], strings.Split(struc.Result1000m, ":")[1])

	var sex string
	if struc.Sex == "M" {
		sex = "Мужской"
	} else {
		sex = "Женский"
	}

	prompt := fmt.Sprintf(prompt2template, struc.Height, struc.Weight, sex, struc.Age, struc.Result100m, result1000m, exercise, struc.Exercise, struc.Programm)
	fmt.Println(prompt)

	resp, err := GenerateEverydayMsgChill(prompt)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}

	w.Write([]byte(resp))
}

func generateeverydaymsg_endpoint(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if masterapikey == "" || key != masterapikey {
		return
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}
	if string(body) == "" {
		w.Write([]byte("ERR"))
		return
	}

	var struc userRequestEverydaymsgstruct
	err = json.Unmarshal(body, &struc)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}

	var exercise string
	if struc.Sex == "M" {
		exercise = "Подтягивания"
	} else {
		exercise = "СКУ"
	}

	var result1000m string
	if len(strings.Split(struc.Result1000m, ":")) != 2 {
		w.Write([]byte("ERR"))
		return
	}
	result1000m = fmt.Sprintf("%s мин %s сек", strings.Split(struc.Result1000m, ":")[0], strings.Split(struc.Result1000m, ":")[1])

	var sex string
	if struc.Sex == "M" {
		sex = "Мужской"
	} else {
		sex = "Женский"
	}

	prompt := fmt.Sprintf(prompt2template, struc.Height, struc.Weight, sex, struc.Age, struc.Result100m, result1000m, exercise, struc.Exercise, struc.Programm)
	fmt.Println(prompt)

	resp, err := GenerateEverydayMsg(prompt)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}

	w.Write([]byte(resp))
}

func generateprogramm_endpoint(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if masterapikey == "" || key != masterapikey {
		return
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}
	if string(body) == "" {
		w.Write([]byte("ERR"))
		return
	}

	var struc userRequestNewProgramm
	err = json.Unmarshal(body, &struc)
	if err != nil {
		w.Write([]byte("ERR"))
		return
	}

	var exercise string
	if struc.Sex == "M" {
		exercise = "Подтягивания"
	} else {
		exercise = "СКУ"
	}

	var result1000m string
	if len(strings.Split(struc.Result1000m, ":")) != 2 {
		w.Write([]byte("ERR"))
		return
	}
	result1000m = fmt.Sprintf("%s мин %s сек", strings.Split(struc.Result1000m, ":")[0], strings.Split(struc.Result1000m, ":")[1])

	var sex string
	if struc.Sex == "M" {
		sex = "Мужской"
	} else {
		sex = "Женский"
	}

	prompt := fmt.Sprintf(prompt1template, struc.Height, struc.Weight, sex, struc.Age, struc.Result100m, result1000m, exercise, struc.Exercise, struc.Programmtarget, struc.Time)
	fmt.Println(prompt)

again:
	resp, err := GenerateTable(prompt)
	if err != nil {
		w.Write([]byte("ERR"))
	}

	var timeperiodint int
	if struc.Time == "3 недели" {
		timeperiodint = 1
	} else {
		timeperiodint = 2
	}

	valid := validateresp(string(resp), timeperiodint)
	if !valid {
		fmt.Println("non valid AI response")
		goto again
	}

	w.Write([]byte(resp))
}

func validateresp(table string, period int) bool {
	var y int
	switch period {
	case 1:
		y = 3
	case 2:
		y = 6
	}

	var validatestr []string
	for i := 0; i < y; i++ {
		for k := 0; k < 3; k++ {
			validatestr = append(validatestr, fmt.Sprintf("\"Неделя %d День %d\"", i+1, k+1))
		}
	}

	validatelen := len(validatestr)
	truelen := 0
	table_linesplitted := strings.Split(table, "\n")
	for i := 0; i < len(table_linesplitted); i++ {
		firstcolumn := strings.Split(table_linesplitted[i], ",")[0]
		if slices.Contains(validatestr, firstcolumn) {
			truelen++
			validatestr = removefromarr(validatestr, firstcolumn)
		}
	}
	if truelen != validatelen {
		fmt.Println("invalid first column")
		return false
	}

	for i := 0; i < len(table_linesplitted); i++ {
		if len(strings.Split(table_linesplitted[i], "\",\"")) != 7 {
			fmt.Println("invalid line")
			return false
		}
	}

	return true
}

func removefromarr(arr []string, toremove string) []string {
	var newarr []string
	for i := 0; i < len(arr); i++ {
		if arr[i] != toremove {
			newarr = append(newarr, arr[i])
		}
	}

	return newarr
}

func listmodels() {
	req, err := http.NewRequest("GET", "https://api.openai.com/v1/models", nil)
	if err != nil {
		panic(err.Error())
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+OpenAIapiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err.Error())
	}

	respb, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err.Error())
	}

	fmt.Println(string(respb))
}
