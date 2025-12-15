package commands

import (
	"fmt"
	"time"

	"github.com/IMBotPlatform/IMBotCore/pkg/command"
	"github.com/IMBotPlatform/IMBotCore/pkg/platform/wecom"
	"github.com/spf13/cobra"
)

// NewDemoCommand 创建演示命令，涵盖展示和交互。
func NewDemoCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "demo [type]",
		Short: "企业微信交互能力演示",
		Long: `演示各类消息发送与交互能力。
支持的类型:
  markdown       - 发送 Markdown 消息
  card_text      - 文本通知卡片
  card_image     - 图文展示卡片
  card_button    - 按钮交互卡片 (支持点击回调)
  card_vote      - 投票卡片 (支持点击回调)
  
交互回调演示:
  按钮点击后，将触发 /demo callback 指令，并在原卡片上更新状态。`,
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				cmd.Help()
				return
			}

			action := args[0]

			// 处理回调交互
			if action == "callback" {
				handleCallback(cmd, args)
				return
			}

			// 处理主动发送演示
			handleSendDemo(cmd, action)
		},
	}

	return cmd
}

func handleSendDemo(cmd *cobra.Command, msgType string) {
	ctx := command.FromContext(cmd.Context())
	responder := ctx.Responder()
	respURL := ctx.Update.Metadata["response_url"]

	if respURL == "" {
		cmd.Println("⚠️ 当前上下文不支持主动回复 (需要 response_url)")
		return
	}

	// 标记为静默执行
	ctx.SetNoResponse()

	var err error
	timestamp := time.Now().Format("15:04:05")
	switch msgType {
	case "markdown":
		err = responder.SendMarkdown(respURL, fmt.Sprintf("# Markdown 演示\n\n> 生成时间: %s\n\n**特性列表**:\n- <font color=\"info\">富文本支持</font>\n- 链接跳转\n- 引用格式", timestamp))

	case "card_text":
		card := &wecom.TemplateCard{
			CardType: "text_notice",
			MainTitle: &wecom.MainTitle{
				Title: "任务提醒",
				Desc:  "系统检测到新异常",
			},
			EmphasisContent: &wecom.EmphasisContent{
				Title: "CRITICAL",
				Desc:  "错误级别",
			},
			SubTitleText: "请相关人员尽快处理",
			HorizontalContentList: []wecom.HorizontalContent{
				{KeyName: "服务", Value: "PaymentService"},
				{KeyName: "时间", Value: timestamp},
			},
			CardAction: &wecom.CardAction{Type: 1, URL: "https://work.weixin.qq.com"},
		}
		err = responder.SendTemplateCard(respURL, card)

	case "card_image":
		card := &wecom.TemplateCard{
			CardType: "news_notice",
			MainTitle: &wecom.MainTitle{
				Title: "每日早报",
				Desc:  timestamp + " 更新",
			},
			CardImage: &wecom.CardImage{
				URL:         "https://wework.qpic.cn/wwpic/354393_4zpkKXd7SrGMvfg_1629280616/0",
				AspectRatio: 1.3,
			},
			ImageTextArea: &wecom.ImageTextArea{
				Type:     1,
				URL:      "https://work.weixin.qq.com",
				Title:    "点击查看详情",
				Desc:     "包含今日科技热点与股市行情",
				ImageURL: "https://wework.qpic.cn/wwpic/354393_4zpkKXd7SrGMvfg_1629280616/0",
			},
			CardAction: &wecom.CardAction{Type: 1, URL: "https://work.weixin.qq.com"},
		}
		err = responder.SendTemplateCard(respURL, card)

	case "card_button":
		taskID := "task_" + timestamp
		card := &wecom.TemplateCard{
			CardType: "button_interaction",
			MainTitle: &wecom.MainTitle{
				Title: "请假申请审批",
				Desc:  "申请人: 张三",
			},
			SubTitleText: "申请时长: 3天\n事由: 旅游",
			ButtonList: []wecom.Button{
				{Text: "同意", Style: 3, Key: "/demo callback approve"},
				{Text: "驳回", Style: 2, Key: "/demo callback reject"},
			},
			TaskID: taskID,
		}
		err = responder.SendTemplateCard(respURL, card)

	case "card_vote":
		taskID := "vote_" + timestamp
		card := &wecom.TemplateCard{
			CardType: "vote_interaction",
			MainTitle: &wecom.MainTitle{
				Title: "团建目的地投票",
				Desc:  "截止时间: 18:00",
			},
			Checkbox: &wecom.Checkbox{
				QuestionKey: "dest",
				Mode:        0,
				OptionList: []wecom.CheckboxOption{
					{ID: "yunnan", Text: "云南大理"},
					{ID: "sanya", Text: "三亚海边"},
				},
			},
			SubmitButton: &wecom.SubmitButton{
				Text: "提交选择",
				Key:  "/demo callback vote_submit",
			},
			TaskID: taskID,
		}
		err = responder.SendTemplateCard(respURL, card)

	default:
		cmd.Printf("未知的类型: %s\n支持: markdown, card_text, card_image, card_button, card_vote\n", msgType)
		return
	}

	if err != nil {
		cmd.PrintErrln("发送失败:", err)
	}
}

func handleCallback(cmd *cobra.Command, args []string) {
	if len(args) < 2 {
		return
	}
	subAction := args[1]

	ctx := command.FromContext(cmd.Context())
	meta := ctx.Update.Metadata
	taskID := meta["task_id"]

	updateMsg := &wecom.UpdateTemplateCardMessage{
		ResponseType: "update_template_card",
		TemplateCard: &wecom.TemplateCard{
			TaskID: taskID,
		},
	}

	switch subAction {
	case "approve":
		updateMsg.TemplateCard.CardType = "text_notice"
		updateMsg.TemplateCard.MainTitle = &wecom.MainTitle{
			Title: "已同意",
			Desc:  "操作成功",
		}
		updateMsg.TemplateCard.SubTitleText = "审批人: " + ctx.Update.SenderID
		updateMsg.TemplateCard.EmphasisContent = &wecom.EmphasisContent{
			Title: "PASS",
			Desc:  "状态",
		}

	case "reject":
		updateMsg.TemplateCard.CardType = "text_notice"
		updateMsg.TemplateCard.MainTitle = &wecom.MainTitle{
			Title: "已驳回",
			Desc:  "操作成功",
		}
		updateMsg.TemplateCard.SubTitleText = "审批人: " + ctx.Update.SenderID
		updateMsg.TemplateCard.Source = &wecom.Source{Desc: "已结束", DescColor: 2}

	case "vote_submit":
		updateMsg.TemplateCard.CardType = "text_notice"
		updateMsg.TemplateCard.MainTitle = &wecom.MainTitle{
			Title: "投票成功",
			Desc:  "感谢参与",
		}
		updateMsg.TemplateCard.SubTitleText = "您已完成投票"

	default:
		cmd.Println("未知的回调动作")
		return
	}

	ctx.SetResponsePayload(updateMsg)
}
