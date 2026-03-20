package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// tldr 按优先级尝试的页面分类
var tldrCategories = []string{"common", "linux"}

func fetchTldr(name string) (string, error) {
	for _, category := range tldrCategories {
		url := fmt.Sprintf(
			"https://raw.githubusercontent.com/tldr-pages/tldr/main/pages/%s/%s.md",
			category, name,
		)

		resp, err := http.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			data, err := io.ReadAll(resp.Body)
			if err != nil {
				continue
			}
			return string(data), nil
		}
	}
	return "", fmt.Errorf("tldr 未收录 '%s' (可用 shello add %s 手动创建)", name, name)
}

func genCheatsheet(name string) {
	fmt.Printf("正在从 tldr-pages 获取 %s ...\n", name)

	content, err := fetchTldr(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	//检查是否已存在
	dir := cheatsheetDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建目录失败：%v\n", err)
		os.Exit(1)
	}

	path := cheatsheetPath(name)
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("%s 已存在，是否覆盖？[y/N]", path)
		var answer string
		fmt.Scanln(&answer)
		if !strings.EqualFold(answer, "y") {
			fmt.Println("已取消。")
			return
		}
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "写入失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ 已保存到 %s\n", path)
	fmt.Println("正在打开编辑器供审核...")

	openEditor(path)
}
