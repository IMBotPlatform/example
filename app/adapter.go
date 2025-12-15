package app

import (
	"context"

	"github.com/IMBotPlatform/IMBotCore/pkg/ai"
	"github.com/IMBotPlatform/IMBotCore/pkg/command"
)

// AIAdapter 适配 command.LLMProvider 接口到 ai.Service。
type AIAdapter struct {
	service *ai.Service
}

// NewAIAdapter 创建一个新的适配器。
func NewAIAdapter(service *ai.Service) *AIAdapter {
	return &AIAdapter{service: service}
}

// Chat 实现 command.LLMProvider 接口。
func (a *AIAdapter) Chat(ctx context.Context, sessionID, prompt string, opts ...command.ChatOption) (<-chan string, error) {
	var cmdOpts command.ChatOptions
	for _, o := range opts {
		o(&cmdOpts)
	}

	var aiOpts []ai.ChatOption
	if cmdOpts.Model != "" {
		aiOpts = append(aiOpts, ai.WithModel(cmdOpts.Model))
	}

	return a.service.Chat(ctx, sessionID, prompt, aiOpts...)
}
