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

const (
	apiURL = "https://api.openai.com/v1/chat/completions"
	// Цена Gpt-4.1-mini (пример, $0.15 за 1M токенов вход, $0.60 за 1M токенов выход)
	pricePer1KPromptUSD     = /* /0.25  / 1000 */ 1.75 / 1000
	pricePer1KCompletionUSD = /* 2.00 / 1000 */ 14.0 / 1000
	model                   = /*"gpt-5-mini"*/ "gpt-5.2"
)

var OpenAIapiKey = os.Getenv("OPENAI_API_KEY")

// Message представляет одно сообщение в чат-запросе
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest — тело запроса к OpenAI Chat API
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Choice — одно из возможных ответов в ответе API
type Choice struct {
	Message Message `json:"message"`
}

// Usage — токены из ответа API
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatResponse — структура для разбора ответа OpenAI
type ChatResponse struct {
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

func GenerateTable(req string) (string, error) {
	return OpenAIGenerate(req, system_prompt_1)
}

func GenerateEverydayMsg(req string) (string, error) {
	return OpenAIGenerate(req, system_prompt_2)
}

func GenerateEverydayMsgChill(req string) (string, error) {
	return OpenAIGenerate(req, system_prompt_3)
}

var system_prompt_1, system_prompt_2, system_prompt_3 string

func initSystemPrompts() {
	systemPromptB1, err := ioutil.ReadFile("system_prompt_1")
	if err != nil {
		panic(err.Error())
	}
	system_prompt_1 = string(systemPromptB1)

	systemPromptB2, err := ioutil.ReadFile("system_prompt_2")
	if err != nil {
		panic(err.Error())
	}
	system_prompt_2 = string(systemPromptB2)

	systemPromptB3, err := ioutil.ReadFile("system_prompt_3")
	if err != nil {
		panic(err.Error())
	}
	system_prompt_3 = string(systemPromptB3)
}

func OpenAIGenerate(msg, sysprompt string) (string, error) {
	// Твой системный промпт

	// Собираем сообщения: сначала системный, потом пользовательский
	messages := []Message{
		{Role: "system", Content: sysprompt},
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
