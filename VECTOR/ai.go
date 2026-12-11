package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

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

func requesteverydaymsg(struc userRequestEverydaymsgstruct) (string, error) {
	body, err := json.Marshal(struc)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("GET", "http://95.140.153.180:60003/reqeverydaymsg?key=5ytrtlhkgerklgm43kelrTTTTTTGFdGEE7856785785HER", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	body, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if string(body) == "ERR" || string(body) == "" {
		return "", fmt.Errorf("internal error")
	}

	return string(body), nil
}

func requesteverydaymsgchill(struc userRequestEverydaymsgstruct) (string, error) {
	body, err := json.Marshal(struc)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("GET", "http://95.140.153.180:60003/reqeverydaymsgchill?key=5ytrtlhkgerklgm43kelrTTTTTTGFdGEE7856785785HER", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	body, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if string(body) == "ERR" || string(body) == "" {
		return "", fmt.Errorf("internal error")
	}

	return string(body), nil
}

func requestnewprogramm(struc userRequestNewProgramm) (string, error) {
	body, err := json.Marshal(struc)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("GET", "http://95.140.153.180:60003/reqnewprogramm?key=5ytrtlhkgerklgm43kelrTTTTTTGFdGEE7856785785HER", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	body, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if string(body) == "ERR" || string(body) == "" {
		return "", fmt.Errorf("internal error")
	}

	programmid := FNVHashString(string(body))

	err = os.WriteFile(fmt.Sprintf("programms/%d.csv", programmid), body, 0777)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%d", programmid), nil
}
