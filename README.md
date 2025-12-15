# IMBotCore Example

企业微信智能机器人示例项目，基于 [IMBotCore](https://github.com/IMBotPlatform/IMBotCore) 核心库。

## 快速开始

### 1. 环境要求

- Go 1.21+
- 企业微信自建应用凭证（Token、EncodingAESKey、CorpID）

### 2. 配置

设置必填环境变量：

```bash
export WECOM_TOKEN=your_token
export WECOM_ENCODING_AES_KEY=your_aes_key
export WECOM_CORP_ID=your_corp_id
```

可选：修改 `config.yaml` 配置 AI 模型。

### 3. 运行

```bash
go mod tidy
go run main.go
```

服务启动后监听 `:8080`，企业微信回调地址配置为：`http(s)://<your-domain>/callback/command`

## 支持的命令

| 命令 | 说明 |
|------|------|
| `/help` | 显示帮助信息 |
| `/demo [type]` | 企业微信交互演示（markdown, card_text, card_image, card_button, card_vote） |

## 项目结构

```
example/
├── main.go           # 入口
├── config.yaml       # AI 模型配置
├── app/
│   ├── adapter.go    # AI 适配器
│   ├── ai_handler.go # AI 处理器
│   └── pipeline.go   # 路由组装
└── commands/
    ├── help.go       # 帮助命令
    └── demo.go       # 演示命令
```

## 扩展

添加新命令：

1. 在 `commands/` 目录创建新文件
2. 在 `app/pipeline.go` 的 `cmdFactory` 中注册
