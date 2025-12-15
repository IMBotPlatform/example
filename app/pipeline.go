package app

import (
	"fmt"
	"log"
	"os"

	"github.com/IMBotPlatform/example/commands"
	"github.com/IMBotPlatform/IMBotCore/pkg/ai"
	"github.com/IMBotPlatform/IMBotCore/pkg/botcore"
	"github.com/IMBotPlatform/IMBotCore/pkg/command"
	"github.com/IMBotPlatform/IMBotCore/pkg/platform/wecom"
	"github.com/spf13/cobra"
)

// PipelineOptions 定义流水线配置选项。
type PipelineOptions struct {
	Logger *log.Logger
}

// NewAppRouter 构建并返回应用层路由器（实现 PipelineInvoker）。
func NewAppRouter(store command.ConversationStore, opts PipelineOptions) botcore.PipelineInvoker {
	// 1. 初始化 AI 服务
	aiConfig, err := ai.LoadConfig("config.yaml")
	if err != nil {
		if opts.Logger != nil {
			opts.Logger.Printf("Critical: failed to load config.yaml: %v", err)
		}
		panic(fmt.Errorf("failed to load required configuration 'config.yaml': %w", err))
	}

	historyDir := os.Getenv("BOT_HISTORY_DIR")
	if historyDir == "" {
		historyDir = "./history"
	}
	aiStore, err := ai.NewFileStore(historyDir)
	if err != nil {
		panic(err)
	}
	aiService := ai.NewService(aiConfig, aiStore)

	// 2. 创建 AI 适配器
	aiAdapter := NewAIAdapter(aiService)

	// 3. 创建主动回复客户端
	wecomClient := wecom.NewClient()

	// 4. 定义命令工厂：只包含 help 和 demo
	cmdFactory := func() *cobra.Command {
		root := &cobra.Command{
			Use:           "",
			Short:         "IMBot - 企业微信智能助手",
			SilenceUsage:  true,
			SilenceErrors: true,
		}

		helpCmd := commands.NewHelpCommand()

		root.AddCommand(
			commands.NewDemoCommand(),
		)

		root.SetHelpCommand(helpCmd)

		return root
	}

	// 5. 创建命令管理器
	mgrOpts := []command.ManagerOption{}
	if opts.Logger != nil {
		mgrOpts = append(mgrOpts, command.WithLogger(opts.Logger))
	}
	mgrOpts = append(mgrOpts, command.WithLLM(aiAdapter))
	mgrOpts = append(mgrOpts, command.WithResponder(wecomClient))

	cmdManager := command.NewManager(cmdFactory, store, mgrOpts...)

	// 6. 组装责任链路由器
	aiHandler := NewAIHandler(aiService, opts.Logger)
	chain := botcore.NewChain(aiHandler)

	// 规则：以 "/" 开头的消息 -> 交给 CommandManager
	chain.AddRoute("command", botcore.MatchPrefix("/"), cmdManager)

	return chain
}
