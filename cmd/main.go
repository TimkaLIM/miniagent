package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"miniagent/internal/models"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	apiKEY := os.Getenv("API_KEY")
	apiURL := os.Getenv("API_URL")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	payload := map[string]any{
		"model": "deepseek/deepseek-v4.1-flash-1214",
		"messages": []map[string]string{
			{"role": "user", "content": "Скажи привет, одним словом"},
		},
	}

	//request data
	data, err := json.Marshal(payload)
	if err != nil {
		log.Println("ошибка json: ", err)
		return
	}

	fmt.Println("request body:", string(data))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(data))
	if err != nil {
		log.Println("request create error: ", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKEY)

	//ANSWER BLOCK
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("resp error: ", err)
		return
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			log.Println("resp close error: ", err)
		}
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("error readall: ", err)
		return
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("status %d: %s", resp.StatusCode, string(respBody))
		return
	}

	var AnswerJSON models.LLMAnswer
	err = json.Unmarshal(respBody, &AnswerJSON)
	if err != nil {
		log.Println("error unmarshal: ", err)
		return
	}
	formatted, err := json.MarshalIndent(AnswerJSON, "", "  ")
	if err != nil {
		log.Println("marshal error: ", err)
		return
	}
	err = os.WriteFile("answer.json", formatted, 0644)
	if err != nil {
		log.Println("write_file error: ", err)
		return
	}
}
