package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func runInteractive(model string, think bool, raw bool) {
	shell := detectShell()
	systemPrompt := buildSystemPrompt(shell)

	messages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
	}

	fmt.Println("shello 交互模式 (输入 exit 或 Ctrl+C 退出)")
	fmt.Println(strings.Repeat("─", 40))

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "exit" || input == "quit" {
			fmt.Println("再见。")
			break
		}

		// 注入 cheatsheet
		prompt := buildSystemPrompt(shell)
		sheetName := matchCheatsheet(input)
		if sheetName != "" {
			content := loadCheatsheet(sheetName)
			if content != "" {
				prompt += fmt.Sprintf("\n\n以下是 %s 的参考资料，请基于此回答：\n%s", sheetName, content)
			}
		}
		// 更新 system prompt
		messages[0] = ChatMessage{Role: "system", Content: prompt}

		messages = append(messages, ChatMessage{Role: "user", Content: input})

		fmt.Fprint(os.Stderr, "思考中...")
		result, err := StreamChat(model, messages, think)
		fmt.Fprint(os.Stderr, "\r\033[2K")

		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			continue
		}

		if raw {
			fmt.Println(result)
		} else {
			fmt.Print(renderMarkdown(result))
		}

		// 把 assistant 回复加入历史，保持多轮上下文
		messages = append(messages, ChatMessage{Role: "assistant", Content: result})

		// 限制历史长度，防止 context 撑爆（保留 system + 最近 10 轮）
		if len(messages) > 21 {
			messages = append(messages[:1], messages[len(messages)-20:]...)
		}
	}
}
