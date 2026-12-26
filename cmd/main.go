package main

import (
	"bufio"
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

func CallToModel(model string, messages []map[string]any, tools bool,
	apiKEY string, apiURL string, ctx context.Context) (models.LLMAnswer, error) {

	var Answer models.LLMAnswer
	payload := map[string]any{
		"model":    model,
		"messages": messages,
	}
	if tools {
		payload["tools"] = buildTools()
	}

	//request data
	data, err := json.Marshal(payload)
	if err != nil {
		log.Println("ошибка json: ", err)
		return Answer, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(data))
	if err != nil {
		log.Println("request create error: ", err)
		return Answer, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKEY)

	//ANSWER BLOCK
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("resp error: ", err)
		return Answer, err
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			log.Println("resp close error: ", err)
		}
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("error read all: ", err)
		return Answer, err
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("status %d: %s", resp.StatusCode, string(respBody))
		return Answer, err
	}
	err = json.Unmarshal(respBody, &Answer)
	if err != nil {
		log.Println("error unmarshal: ", err)
		return Answer, err
	}
	return Answer, nil

}

func ReadFilesToolsSchema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "read_file",
			"description": "Reads a text file by path and returns its contents",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file to read",
					},
				},
				"required": []string{"path"},
			},
		},
	}
}

func ListDirToolsSchema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "list_dir",
			"description": "Reads list of files and directories by path and returns that list",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file to read",
					},
				},
				"required": []string{"path"},
			},
		},
	}
}

func buildTools() []map[string]any {
	return []map[string]any{
		ReadFilesToolsSchema(),
		ListDirToolsSchema(),
	}
}

//TOOLS

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func listDir(Path string) (string, error) {
	dirs, err := os.ReadDir(Path)
	if err != nil {
		return "read dir error", err
	}
	var result string
	for _, elem := range dirs {
		kind := "file"
		if elem.IsDir() {
			kind = "dir"
		}
		result += fmt.Sprintf("%s\t%s\n", kind, elem)
	}
	return result, nil
}

func main() {
	Model := "deepseek/deepseek-v4.1-flash-1017"

	_ = godotenv.Load()

	apiKEY := os.Getenv("API_KEY")
	apiURL := os.Getenv("API_URL")

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Введите запрос: ")
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
		return
	}
	Question := scanner.Text()

	//answer structure
	Messages := []map[string]any{
		{
			"role":    "user",
			"content": Question,
		},
	}
	timer := time.Now()

	var totalTokens int
	for step := 0; step < 10; step++ {
		//ctx create
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		//get the answer
		Answer, err := CallToModel(Model, Messages, true, apiKEY, apiURL, ctx)
		//сразу после запроса освобождаем ресурсы
		cancel()
		if err != nil {
			log.Println("call model error: ", err)
			return
		}
		if len(Answer.Choices) == 0 {
			log.Println("no choices")
			return
		}
		choice := Answer.Choices[0]

		//tokens counting
		totalTokens += Answer.Usage.TotalTokens

		//log block
		timer2 := time.Since(timer)
		var ToolsArrayString string
		ArgsArray := "\n"
		for i, tool := range Answer.Choices[0].Message.ToolCalls {
			if i == (len(Answer.Choices[0].Message.ToolCalls) - 1) {
				ToolsArrayString += fmt.Sprintf("%s", tool.Function.Name)
				ArgsArray += fmt.Sprintf("%s", tool.Function.Arguments)
			} else {
				ToolsArrayString += fmt.Sprintf("%s, ", tool.Function.Name)
				ArgsArray += fmt.Sprintf("%s\n", tool.Function.Arguments)
			}
		}
		fmt.Printf("\nModel answer #%d\nВремя: %v\nИнструменты: %v\nАргументы: %s\nТокенов использовано: %d\n",
			step+1, timer2, ToolsArrayString, ArgsArray, Answer.Usage.TotalTokens)

		//one time answer
		if len(choice.Message.ToolCalls) == 0 {
			fmt.Printf("\nОтвет пользователю: \n%s", choice.Message.Content)
			formatted, err := json.MarshalIndent(Answer, "", "  ")
			if err != nil {
				log.Println("marshal error: ", err)
				return
			}
			err = os.WriteFile("answer.json", formatted, 0644)
			if err != nil {
				log.Println("write_file error: ", err)
				return
			}
			fmt.Printf("\n\nВсего токенов потрачено: %d", totalTokens)
			fmt.Printf("\nМодель: %s", Answer.Model)
			break
		}
		//need cycle (tool need)
		Messages = append(Messages, map[string]any{
			"role":       "assistant",
			"content":    Answer.Choices[0].Message.Content,
			"tool_calls": Answer.Choices[0].Message.ToolCalls,
		})
		for _, tc := range Answer.Choices[0].Message.ToolCalls {
			switch tc.Function.Name {
			case "read_file":
				var args models.ReadFileArgs
				if err = json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
					Messages = append(Messages, map[string]any{
						"role":         "tool",
						"tool_call_id": tc.ID,
						"content":      fmt.Sprintf("bad arguments: %v", err),
					})
					continue
				}
				result, readErr := readFile(args.Path)
				content := result
				if readErr != nil {
					content = fmt.Sprintf("error: %v", readErr)
				}
				//let's back our result to LLM
				Messages = append(Messages, map[string]any{
					"role":         "tool",
					"content":      content,
					"tool_call_id": tc.ID,
				})

			case "list_dir":
				var args models.ListDirArgs
				if err = json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
					Messages = append(Messages, map[string]any{
						"role":         "tool",
						"tool_call_id": tc.ID,
						"content":      fmt.Sprintf("bad arguments: %v", err),
					})
					continue
				}
				result, err := listDir(args.Path)
				content := result
				if err != nil {
					content += fmt.Sprintf("\nlist_dir error: %v", err)
				}
				Messages = append(Messages, map[string]any{
					"role":         "tool",
					"tool_call_id": tc.ID,
					"content":      content,
				})

			default:
				Messages = append(Messages, map[string]any{
					"role":         "tool",
					"tool_call_id": tc.ID,
					"content":      fmt.Sprintf("unknown tool: %s", tc.Function.Name),
				})
			}
		}
	}

}
