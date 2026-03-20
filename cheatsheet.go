package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func cheatsheetDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "shello", "cheatsheets")
}

// 所有可用的cheatsheet
func listCheatSheets() []string {
	dir := cheatsheetDir()
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var name []string
	for _, e := range entries {
		if !e.Type().IsDir() && strings.HasSuffix(e.Name(), ".md") {
			name = append(name, strings.TrimSuffix(e.Name(), ".md"))
		}
	}
	return name
}

// 查询中包含 cheatsheet 名称就匹配
func matchCheatsheet(query string) string {
	query = strings.ToLower(query)
	sheets := listCheatSheets()

	for _, name := range sheets {
		if strings.Contains(query, strings.ToLower(name)) {
			return name
		}
	}
	return ""
}

// 读取指定 cheatsheet 内容
func loadCheatsheet(name string) string {
	dir := cheatsheetDir()
	if dir == "" {
		return ""
	}
	path := filepath.Join(dir, name+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	content := string(data)
	if len(content) > 4000 {
		content = content[:4000] + "\n 内容过长已截断"
	}
	return content
}

func addCheatSheet(name string) {
	dir := cheatsheetDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建目录失败：%v\n", err)
		os.Exit(1)
	}

	path := filepath.Join(dir, name+".md")
	//如果文件不存在，写入模板
	if _, err := os.Stat(path); os.IsNotExist(err) {
		template := fmt.Sprintf("# %s 速查\n\n## 基本用法\n- `cmd` - 说明\n", name)
		os.WriteFile(path, []byte(template), 0644)
	}
	openEditor(path)
}

// 从 cheatsheet 第一个 # 标题提取描述
func sheetDescription(name string) string {
	dir := cheatsheetDir()
	if dir == "" {
		return name
	}

	f, err := os.Open(filepath.Join(dir, name+".md"))
	if err != nil {
		return name
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return name
}

func cheatsheetPath(name string) string {
	return filepath.Join(cheatsheetDir(), name+".md")
}

func openEditor(path string) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "helix"
	}
	cmd := exec.Command(editor, path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "编辑器退出异常: %v\n", err)
	}
}
