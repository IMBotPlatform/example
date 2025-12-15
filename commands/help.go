package commands

import (
	"github.com/spf13/cobra"
)

// NewHelpCommand 创建帮助命令。
func NewHelpCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "help",
		Short: "显示帮助信息",
		Run: func(cmd *cobra.Command, args []string) {
			root := cmd.Parent()
			if root == nil {
				return
			}

			// 如果有参数（例如 /help demo），尝试查找子命令并显示其详细帮助
			if len(args) > 0 {
				subCmd, _, err := root.Find(args)
				if err == nil && subCmd != nil && subCmd != root {
					_ = subCmd.Help()
					return
				}
			}

			// 默认显示全局 Usage
			_ = root.Usage()
		},
	}
	return cmd
}
