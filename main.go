package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const defaultModel = "qwen3.5:2b"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法：shello <你的问题>")
		fmt.Fprintln(os.Stderr, "  shello --think <问题>    启用深度思考")
		fmt.Fprintln(os.Stderr, "  shello --list           列出 cheatsheet")
		fmt.Fprintln(os.Stderr, "  shello add <name>       创建 cheatsheet")
		fmt.Fprintln(os.Stderr, " shello --raw <问题>    原始输出（不渲染）")
		fmt.Fprintln(os.Stderr, "  shello -c               交互模式（多轮对话）")
		fmt.Fprintln(os.Stderr, " shello gen <name>     从 tldr 生成cheatsheet")
		os.Exit(1)
	}
	think := false
	raw := false
	var filtered []string
	for _, a := range args {
		switch a {
		case "--think", "-t":
			think = true
		case "--raw", "-r":
			raw = true
		case "--chat", "-c":
			filtered = append([]string{"--chat"}, filtered...)
		default:
			filtered = append(filtered, a)
		}
	}
	if len(filtered) == 0 {
		fmt.Fprintln(os.Stderr, "请提供问题")
		os.Exit(1)
	}
	query := strings.Join(filtered, " ")

	switch {
	case query == "--list" || query == "-l":
		sheets := listCheatSheets()
		if len(sheets) == 0 {
			fmt.Println("暂无 cheatsheet")
			fmt.Println("使用 shello add <name> 创建")
		} else {
			fmt.Println("可用 cheatsheet: ")
			for _, s := range sheets {
				fmt.Printf(" - %s\n", s)
			}
		}
		return
	case strings.HasPrefix(query, "add "):
		name := strings.TrimPrefix(query, "add ")
		name = strings.TrimSpace(name)
		if name == "" {
			fmt.Fprintln(os.Stderr, "用法: shello add <name>")
			os.Exit(1)
		}
		addCheatSheet(name)
		return
	case strings.HasPrefix(query, "gen "):
		name := strings.TrimPrefix(query, "gen ")
		if name == "" {
			fmt.Fprintln(os.Stderr, "用法：shello gen <name>")
			os.Exit(1)
		}
		genCheatsheet(name)
		return
	case query == "--chat" || query == "-c" || strings.HasPrefix(query, "--chat"):
		runInteractive(defaultModel, think, raw)
		return
	}

	pipeInput := readPipe()

	userContent := query
	if pipeInput != "" {
		userContent = fmt.Sprintf("用户问题：%s\n\n以下是用户提供的上下文内容：\n```\n%s\n```", query, pipeInput)
	}
	shell := detectShell()
	systemPrompt := buildSystemPrompt(shell)
	sheetName := matchCheatsheet(query)
	if sheetName != "" {
		sheetContent := loadCheatsheet(sheetName)
		if sheetContent != "" {
			systemPrompt += fmt.Sprintf("\n\n以下是 %s 的参考资料，请基于此回答：\n%s", sheetName, sheetContent)
		}
	}
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: systemPrompt,
		},
		{
			Role:    "user",
			Content: userContent,
		},
	}
	fmt.Fprintf(os.Stderr, "思考中...")
	result, err := StreamChat(defaultModel, messages, think)
	// 清掉提示（\r 回到行首，\033[2K 清整行）
	fmt.Fprint(os.Stderr, "\r\033[2K")
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}
	if !raw {
		fmt.Print(renderMarkdown(result))
	} else {
		fmt.Print(result)
	}
}

// 检测管道输入
func readPipe() string {
	info, err := os.Stdin.Stat()
	if err != nil {
		return ""
	}
	if (info.Mode() & os.ModeCharDevice) != 0 {
		return ""
	}

	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	maxLines := 200
	for scanner.Scan() && maxLines > 0 {
		lines = append(lines, scanner.Text())
		maxLines--
	}
	return strings.Join(lines, "\n")
}

// 检测shell类型
func detectShell() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		return "bash"
	}
	parts := strings.Split(shell, "/")
	return parts[len(parts)-1]
}

func buildSystemPrompt(shell string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`你是一个终端命令专家。用户使用 %s shell，操作系统为 Linux

  规则：
  1. 只给出你确定存在且正确的命令，放在代码块里
  2. 每个命令简短解释关键参数的含义
  3. 如果命令有风险（如 rm -rf），务必警告
  4. 只给最佳的 1-2 个方案，不要罗列一大堆
  5. 如果你不确定某个命令或参数是否存在，明确说"我不确定"，不要编造
  6. 禁止编造不存在的命令或 flag
  7. 回答简洁，不要重复`, shell))

	sheets := listCheatSheets()
	if len(sheets) > 0 {
		sb.WriteString("\n\n用户已安装以下工具的速查表，如果用户问题与这些工具相关，请推荐对应工具:")
		for _, s := range sheets {
			desc := sheetDescription(s)
			sb.WriteString(fmt.Sprintf("\n- %s: %s", s, desc))
		}
	}
	return sb.String()
}
