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
	"regexp"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/net/html/charset"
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
		return Answer, fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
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

func FetchURLToolsSchema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name": "fetch_url",
			"description": "Fetches a URL via HTTP GET and returns the response body as text" +
				"(HTML, JSON, XML, or plain text). Use for reading web pages or APIs.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{
						"type":        "string",
						"description": "Absolute URL starting with http:// or https://",
					},
					"limit": map[string]any{
						"type": "integer",
						"description": "Maximum number of characters of cleaned text to return." +
							" Defaults to 4000. Use 0 for default.",
					},
				},
				"required": []string{"url"},
			},
		},
	}
}

func buildTools() []map[string]any {
	return []map[string]any{
		ReadFilesToolsSchema(),
		ListDirToolsSchema(),
		FetchURLToolsSchema(),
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
		return "", err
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

var (
	//reLinks  = regexp.MustCompile(`(?is)<a[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	reScript = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reStyle  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reTags   = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpaces = regexp.MustCompile(`\s+`)
)

func stripHTML(s string) string {
	s = reScript.ReplaceAllString(s, " ")
	s = reStyle.ReplaceAllString(s, " ")
	//s = reLinks.ReplaceAllString(s, "$2 ($1)")
	s = reTags.ReplaceAllString(s, " ")
	s = reSpaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func FetchURL(url string, limit int) (string, error) {
	const maxBytes = 256 << 10

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create request error: %v", err)
	}

	//ANSWER BLOCK
	req.Header.Set("User-Agent", "miniagent/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("do request error: %v", err)
	}
	defer func() {
		if deferErr := resp.Body.Close(); deferErr != nil {
			log.Println("resp close error: ", deferErr)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}

	//Получаем Content-Type
	ct := resp.Header.Get("Content-Type")
	isHTML := strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml")
	if !strings.HasPrefix(ct, "text/") &&
		!strings.Contains(ct, "json") &&
		!strings.Contains(ct, "xml") {
		return "", fmt.Errorf("unsupported content-type: %s", ct)
	}

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		return "", fmt.Errorf("error read all resp body: %v", err)
	}

	// после io.ReadAll:
	r, err := charset.NewReader(bytes.NewReader(respBody), ct)
	if err == nil {
		if decoded, decErr := io.ReadAll(r); decErr == nil {
			respBody = decoded
		}
	}

	text := string(respBody)
	if isHTML {
		text = stripHTML(text)
	}

	//set default limit value
	if limit <= 0 {
		limit = 10000
	}
	//limit check
	runes := []rune(text)
	if len(runes) > limit {
		text = string(runes[:limit]) + "\n[truncated]"
	}

	return text, nil
}

func main() {
	text, err2 := FetchURL("https://www.russianfood.com/recipes/bytype/?fid=611", 0)
	if err2 != nil {
		log.Println("error2: ", err2)
	}
	fmt.Println(text)

	LastMessagesCount := 10
	Model := "deepseek/deepseek-v4.1-flash-1214"

	_ = godotenv.Load()

	apiKEY := os.Getenv("API_KEY")
	apiURL := os.Getenv("API_URL")
	scanner := bufio.NewScanner(os.Stdin)

	//system prompt
	Messages := []map[string]any{
		{
			"role": "system",
			"content": "Ты: ИИ-агент\nКРИТИЧЕСКОЕ ПРАВИЛО: если fetch_url вернул ошибку или текст без нужной информации — " +
				"НЕ ПРОБУЙ другие сайты/прокси. Сделай максимум 5 вызовов fetch_url на один запрос." +
				"После 5 неудач — остановись и скажи пользователю: «Не смог найти, вот что попробовал: ...»." +
				"Не перебирай сайты. Не используй duck duck go и поисковики. Не используй прокси.",
		},
	}

	timer := time.Now()

	systemMsg := Messages[0]
	var totalTokens int
	QuestionFlag := true
	var Question string

	//LOOP BLOCK
	for step := 0; step < 10; step++ {
		//Question block
		if QuestionFlag {

			fmt.Printf("Введите запрос: ")
			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					log.Fatal(err)
				}
				return
			}
			Question = scanner.Text()
			Messages = append(Messages, map[string]any{
				"role":    "user",
				"content": Question,
			})
			step = 0
			QuestionFlag = false
			continue
		}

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

		//final answer
		if len(choice.Message.ToolCalls) == 0 {
			fmt.Printf("\nОтвет пользователю: \n%s\n", choice.Message.Content)
			fmt.Printf("\nВсего токенов потрачено: %d", totalTokens)
			fmt.Printf("\nМодель: %s\n\n", Answer.Model)

			//len of context.
			if len(Messages) > LastMessagesCount {
				since := len(Messages) - LastMessagesCount
				Messages2 := []map[string]any{systemMsg}
				for _, msg := range Messages[since:] {
					if msg["role"] == "tool" {
						continue
					}
					//delete not empty tool call
					if msg["role"] == "assistant" {
						if tc, ok := msg["tool_calls"]; ok && tc != nil {
							continue
						}
					}
					Messages2 = append(Messages2, msg)
				}
				Messages = Messages2
			}

			QuestionFlag = true
			continue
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
				if args.Path == "" {
					Messages = append(Messages, map[string]any{
						"role":         "tool",
						"content":      "bad arguments, path is empty",
						"tool_call_id": tc.ID,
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
				if args.Path == "" {
					Messages = append(Messages, map[string]any{
						"role":         "tool",
						"tool_call_id": tc.ID,
						"content":      "bad arguments, path is empty",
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
			case "fetch_url":
				var args models.FetchURLArgs
				if err = json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
					Messages = append(Messages, map[string]any{
						"role":         "tool",
						"tool_call_id": tc.ID,
						"content":      fmt.Sprintf("bad arguments: %v", err),
					})
					continue
				}
				//CHECKS
				if args.URL == "" {
					Messages = append(Messages, map[string]any{
						"role":         "tool",
						"tool_call_id": tc.ID,
						"content":      "bad arguments, url is empty",
					})
					continue
				}
				if args.Limit < 0 {
					Messages = append(Messages, map[string]any{
						"role":         "tool",
						"tool_call_id": tc.ID,
						"content":      "bad arguments, limit < 0",
					})
					continue
				}
				result, err := FetchURL(args.URL, args.Limit)
				content := result
				if err != nil {
					content += fmt.Sprintf("fetch url function error\n%v", err)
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
