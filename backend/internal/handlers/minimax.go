package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"slidesAi/internal/prompts"
)

const (
	deepseekBaseURL = "https://api.deepseek.com/chat/completions"
	minimaxBaseURL  = "https://api.minimax.chat/v1/text/chatcompletion_v2"
)

type ChatRequest struct {
	PromptKey    string    `json:"promptKey"`            // 提示词模板 key
	SystemPrompt string    `json:"systemPrompt"`         // 自定义提示词
	Messages     []Message `json:"messages" binding:"required"`
	Temperature  float64   `json:"temperature"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Stream      bool      `json:"stream"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type AIChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// @Summary AI 对话
// @Description 调用 AI 模型进行 SSE 流式对话，支持 DeepSeek 和 MiniMax，通过 AI_PROVIDER 环境变量配置
// @Tags ai
// @Accept json
// @Produce text/event-stream
// @Param request body ChatRequest true "对话请求"
// @Success 200 {string} string "SSE 流式响应"
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/ai/chat [post]
func Chat(c *gin.Context) {
	var req ChatRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Chat request bind error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	var allMessages []Message
	var systemPrompt string

	if req.SystemPrompt != "" {
		systemPrompt = req.SystemPrompt
	} else if req.PromptKey != "" {
		systemPrompt = prompts.GetPrompt(req.PromptKey)
	}

	if systemPrompt != "" {
		allMessages = append(allMessages, Message{
			Role:    "system",
			Content: systemPrompt,
		})
	}
	allMessages = append(allMessages, req.Messages...)

	temp := req.Temperature
	if temp <= 0 {
		temp = 0.7
	}

	provider := os.Getenv("AI_PROVIDER")
	switch provider {
	case "minimax":
		chatWithMiniMax(c, allMessages, temp)
	default:
		chatWithDeepSeek(c, allMessages, temp)
	}
}

func chatWithDeepSeek(c *gin.Context, allMessages []Message, temp float64) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "DEEPSEEK_API_KEY not set"})
		return
	}

	ar := AIRequest{
		Model:       "deepseek-chat",
		Messages:    allMessages,
		Stream:      true,
		Temperature: temp,
		MaxTokens:   8192,
	}

	body, err := json.Marshal(ar)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal request"})
		return
	}

	httpReq, err := http.NewRequest(http.MethodPost, deepseekBaseURL, bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to call DeepSeek API: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		c.JSON(resp.StatusCode, gin.H{"error": "DeepSeek API error: " + string(respBody)})
		return
	}

	streamSSE(c, resp.Body)
}

func chatWithMiniMax(c *gin.Context, allMessages []Message, temp float64) {
	apiKey := os.Getenv("MINIMAX_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "MINIMAX_API_KEY not set"})
		return
	}

	groupID := os.Getenv("MINIMAX_GROUP_ID")
	if groupID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "MINIMAX_GROUP_ID not set"})
		return
	}

	ar := AIRequest{
		Model:       "MiniMax-M2.7",
		Messages:    allMessages,
		Stream:      true,
		Temperature: temp,
	}

	body, err := json.Marshal(ar)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal request"})
		return
	}

	httpReq, err := http.NewRequest(http.MethodPost, minimaxBaseURL, bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("GroupId", groupID)

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to call MiniMax API: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		c.JSON(resp.StatusCode, gin.H{"error": "MiniMax API error: " + string(respBody)})
		return
	}

	streamSSE(c, resp.Body)
}

func streamSSE(c *gin.Context, reader io.Reader) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")
	c.Status(http.StatusOK)

	buf := make([]byte, 0, 4096)
	chunkBuf := make([]byte, 4096)
	const maxBufSize = 10 * 1024 * 1024 // 10MB buffer limit

	for {
		n, err := reader.Read(chunkBuf)
		if n > 0 {
			// 如果缓冲区接近上限，丢弃旧数据
			if len(buf)+n > maxBufSize {
				// 保留最后一半数据
				keepLen := maxBufSize / 2
				if len(buf) > keepLen {
					buf = buf[len(buf)-keepLen:]
				}
			}

			buf = append(buf, chunkBuf[:n]...)

			for {
				lineEnd := bytes.Index(buf, []byte("\n"))
				if lineEnd < 0 {
					break
				}

				line := buf[:lineEnd]
				buf = buf[lineEnd+1:]

				lineStr := strings.TrimSpace(string(line))
				if strings.HasPrefix(lineStr, "data: ") {
					dataStr := strings.TrimPrefix(lineStr, "data: ")

					if dataStr == "[DONE]" {
						c.SSEvent("", gin.H{"done": true})
						c.Writer.Flush()
						return
					}

					var chunk AIChunk
					if err := json.Unmarshal([]byte(dataStr), &chunk); err != nil {
						continue
					}

					if len(chunk.Choices) > 0 && chunk.Choices[0].FinishReason == "stop" {
						c.SSEvent("", gin.H{"done": true})
						c.Writer.Flush()
						return
					}

					content := ""
					if len(chunk.Choices) > 0 {
						content = chunk.Choices[0].Delta.Content
					}

					if content != "" {
						c.SSEvent("", gin.H{"content": content})
						c.Writer.Flush()
					}
				}
			}
		}

		if err != nil {
			if err == io.EOF {
				c.SSEvent("", gin.H{"done": true})
				c.Writer.Flush()
			}
			break
		}
	}
}
