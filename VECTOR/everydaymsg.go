package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

var programids_actuality map[string]bool
var programmids_actuality_mu sync.Mutex

func getdayprogramm(programmid string, day int) (string, error) {
	day--

	programm, err := os.ReadFile("programms/" + programmid + ".csv")
	if err != nil {
		return "", err
	}

	tableSpl := strings.Split(string(programm), "\n")
	if len(tableSpl) == 0 {
		return "", fmt.Errorf("???")
	}

	targetLines := fmt.Sprintf("\"Неделя %d День %d\"", day/3+1, day%3+1)
	var retSpl []string
	for i := 0; i < len(tableSpl); i++ {
		lineSpl := strings.Split(tableSpl[i], ",")
		if lineSpl[0] == targetLines {
			retSpl = append(retSpl, tableSpl[i])
		}
	}

	if len(retSpl) == 0 {
		return "", fmt.Errorf("NF")
	}

	return strings.Join(retSpl, "\n"), nil
}

func geneverydaymsgforuser(user_data [6]string, best_physical_results [3]string, current_programmid string, day int) (string, error) {
	var struc userRequestEverydaymsgstruct

	struc.Age = user_data[3]
	struc.Exercise = best_physical_results[2]
	struc.Height = user_data[1]
	struc.Result1000m = best_physical_results[1]
	struc.Result100m = best_physical_results[0]
	struc.Sex = user_data[4]
	struc.Weight = user_data[2]

	dayprogramm, err := getdayprogramm(current_programmid, day)
	if err != nil {
		return "", err
	}

	struc.Programm = dayprogramm

	resp, err := requesteverydaymsg(struc)
	if err != nil {
		return "", err
	}

	return resp, nil
}

func geneverydaymsgchillforuser(user_data [6]string, best_physical_results [3]string, current_programmid string, day int) (string, error) {
	var struc userRequestEverydaymsgstruct

	struc.Age = user_data[3]
	struc.Exercise = best_physical_results[2]
	struc.Height = user_data[1]
	struc.Result1000m = best_physical_results[1]
	struc.Result100m = best_physical_results[0]
	struc.Sex = user_data[4]
	struc.Weight = user_data[2]

	dayprogramm, err := getdayprogramm(current_programmid, day)
	if err != nil {
		return "", err
	}

	struc.Programm = dayprogramm

	resp, err := requesteverydaymsgchill(struc)
	if err != nil {
		return "", err
	}

	return resp, nil
}

var programmsenderdatamap_mu sync.Mutex
var programmsenderdatamap map[string][2]int

func programmsender(s *UserSession, user_data [6]string, best_physical_results [3]string, programmid string, period int, startnow bool, current_i int, trainingday_number int) {
	var trainingdaynumber int
	var numberoftotaldays int
	var training_days = []int{1, 4, 7, 8, 11, 14}

	switch period {
	case 1:
		numberoftotaldays = 7
	case 2:
		numberoftotaldays = 14
	default:
		return
	}

	trainingdaynumber = 1
	if trainingday_number > 1 {
		trainingdaynumber = trainingday_number
	}

	for i := current_i; i < numberoftotaldays; i++ {
		var programmsenderdata [2]int

		programmsenderdata[0] = trainingdaynumber
		programmsenderdata[1] = i

		programmsenderdatamap_mu.Lock()
		programmsenderdatamap[programmid] = programmsenderdata
		programmsenderdatamap_mu.Unlock()

		if startnow == false {
			fmt.Println(">>>", i, trainingdaynumber)
			sleepUntilNext8AM()
		} else {
			fmt.Println("starting now...")
			startnow = false
		}

		programmids_actuality_mu.Lock()
		if programids_actuality[programmid] != true {
			programmids_actuality_mu.Unlock()
			return
		}
		programmids_actuality_mu.Unlock()

		if slices.Contains(training_days, i+1) {
			fmt.Println("training day")
			msg, err := geneverydaymsgforuser(user_data, best_physical_results, programmid, trainingdaynumber)
			trainingdaynumber++
			if err != nil {
				logerr(err, "error generating everyday msg", "programmsender")
				return
			}

			err = sendMessage(s.client, s.userID, msg)
			if err != nil {
				logerr(err, "error sending message", "programmsender")
				return
			}
		} else {
			fmt.Println("chill day")
			msg, err := geneverydaymsgchillforuser(user_data, best_physical_results, programmid, trainingdaynumber-1)
			if err != nil {
				logerr(err, "error generating everyday msg", "programmsender")
				return
			}

			err = sendMessage(s.client, s.userID, msg)
			if err != nil {
				logerr(err, "error sending message", "programmsender")
				return
			}
		}
	}

	programmids_actuality_mu.Lock()
	programids_actuality[programmid] = false
	programmids_actuality_mu.Unlock()
}

func sleepUntilNext8AM() {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		// Обработка ошибки: например, использовать локальную зону
		panic(err) // или log.Fatal, или fallback на time.UTC
	}

	now := time.Now().In(loc) // получаем текущее время в нужной зоне

	target := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, loc)

	if !now.Before(target) {
		target = target.Add(24 * time.Hour)
	}

	duration := target.Sub(now)

	time.Sleep(duration)
}

// 1 - train
// 2 - chill
// 3 - chill
// 4 - train
// 5 - chill
// 6 - chill
// 7 - train
// 8 - train
// 9 - chill
// 10 - chill
// 11 - train
// 12 - chill
// 13 - chill
// 14 - train
