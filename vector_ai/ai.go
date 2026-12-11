package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var systemPrompt string

func GenerateTextChatgpt(msg string) (string, error) {
	// Твой системный промпт

	// Собираем сообщения: сначала системный, потом пользовательский
	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: msg},
	}

	// Формируем запрос
	reqBody := ChatRequest{
		Model:    model,
		Messages: messages,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	// Создаём HTTP-запрос
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+OpenAIapiKey)

	// Выполняем запрос
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Читаем и парсим ответ
	respBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	fmt.Println(string(respBytes))
	var chatResp ChatResponse
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", err
	}

	// Выводим тело и первый ответ
	var respmodel string
	if len(chatResp.Choices) > 0 {
		respmodel = chatResp.Choices[0].Message.Content
	} else {
		return "", fmt.Errorf("empty response")
	}

	// Считаем стоимость
	promptTokens := chatResp.Usage.PromptTokens
	completionTokens := chatResp.Usage.CompletionTokens

	costPrompt := float64(promptTokens) / 1000.0 * pricePer1KPromptUSD
	costCompletion := float64(completionTokens) / 1000.0 * pricePer1KCompletionUSD
	totalCost := costPrompt + costCompletion
	err = billing_add(totalCost, costPrompt, costCompletion)
	if err != nil {
		fmt.Println(err.Error())
	}

	return respmodel, nil
}

func billing_add(totalCost, cost1, cost2 float64) error {

	f, err := os.ReadFile("openai_billing")
	if err != nil {
		return err
	}
	fS := string(f)

	fSplitted := strings.Split(fS, "\n")
	if len(fSplitted) < 4 {
		return fmt.Errorf("invalid formatting")
	}

	totalCostF, err := strconv.ParseFloat(fSplitted[0], 64)
	if err != nil {
		return err
	}
	cost1F, err := strconv.ParseFloat(fSplitted[1], 64)
	if err != nil {
		return err
	}
	cost2F, err := strconv.ParseFloat(fSplitted[2], 64)
	if err != nil {
		return err
	}
	count, err := strconv.Atoi(fSplitted[3])
	if err != nil {
		return err
	}

	totalCostNew := totalCostF + totalCost
	cost1New := cost1F + cost1
	cost2New := cost2F + cost2
	count++

	w := fmt.Sprintf("%.6f\n%.6f\n%.6f\n%d", totalCostNew, cost1New, cost2New, count)
	err = os.WriteFile("openai_billing", []byte(w), 0777)
	if err != nil {
		return err
	}
	return nil
}
