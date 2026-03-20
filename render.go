package main

import (
	"os"

	"github.com/charmbracelet/glamour"
)

func renderMarkdown(content string) string {
	//自动检测终端宽度，使用暗色主题
	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(0), // 0 自动适配终端宽度
	)
	if err != nil {
		return content //渲染失败，返回原文
	}
	rendered, err := renderer.Render(content)
	if err != nil {
		return content
	}
	return rendered
}

func printResult(content string, raw bool) {
	if raw {
		// raw 模式已经在streaming 时输出到 stderr了
		// 这里再输出一次到stdout
		os.Stdout.WriteString(content)
		return
	}

	// 清理 stderr 的流式进度，用渲染后的版本覆盖
	os.Stdout.WriteString("\033[2K\r") //清当前行
	os.Stdout.WriteString(renderMarkdown(content))
}
