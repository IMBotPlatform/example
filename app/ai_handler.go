package app

import (
	"context"
	"fmt"
	"log"

	"github.com/IMBotPlatform/IMBotCore/pkg/ai"
	"github.com/IMBotPlatform/IMBotCore/pkg/botcore"
)

// AIHandler 实现了 botcore.PipelineInvoker 接口。
type AIHandler struct {
	service *ai.Service
	logger  *log.Logger
}

// NewAIHandler 创建一个新的 AI 处理器。
func NewAIHandler(service *ai.Service, logger *log.Logger) *AIHandler {
	return &AIHandler{
		service: service,
		logger:  logger,
	}
}

// Trigger 处理 AI 对话逻辑。
func (h *AIHandler) Trigger(update botcore.Update, streamID string) <-chan botcore.StreamChunk {
	if h.logger != nil {
		h.logger.Printf("[AIHandler] Processing message: %s", update.Text)
	}

	outCh := make(chan botcore.StreamChunk)

	go func() {
		defer close(outCh)

		sessionID := fmt.Sprintf("%s_%s", update.ChatType, update.ChatID)

		aiStream, err := h.service.Chat(context.Background(), sessionID, update.Text)
		if err != nil {
			if h.logger != nil {
				h.logger.Printf("[AIHandler] Service error: %v", err)
			}
			outCh <- botcore.StreamChunk{
				Content: "AI 服务暂时不可用，请稍后再试。",
				IsFinal: true,
			}
			return
		}

		for token := range aiStream {
			outCh <- botcore.StreamChunk{
				Content: token,
				IsFinal: false,
			}
		}

		outCh <- botcore.StreamChunk{
			Content: "",
			IsFinal: true,
		}
	}()

	return outCh
}
