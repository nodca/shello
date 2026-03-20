# shello

终端 AI 助手。基于本地小模型（Ollama），帮你查命令用法、快捷键、工具参数，支持管道输入和多轮对话。

## 依赖

- [Ollama](https://ollama.com) — 本地模型推理
- 模型：`qwen3.5:2b`（或其他 Ollama 支持的模型）

```bash
ollama pull qwen3.5:2b
```

## 安装

```bash
# 方式一：go install（推荐）
go install github.com/nodca/shello@latest

# 方式二：从源码编译
git clone https://github.com/nodca/shello.git
cd shello
go build -o shello .
sudo cp shello /usr/local/bin/
```

## 用法

### 基本问答

```bash
shello 怎么找占用8080端口的进程
shello fd怎么按大小搜文件
shello helix怎么多光标编辑
```

### 管道输入

把命令输出或文件内容作为上下文：

```bash
cat error.log | shello 这个报错什么意思
ls -la | shello 哪个文件最大
```

### 启用深度思考

复杂问题开启模型推理链：

```bash
shello --think 解释iptables的PREROUTING和POSTROUTING链的区别
```

### 原始输出（不渲染 Markdown）

```bash
shello --raw fd怎么用
```

### 交互模式（多轮对话）

支持追问，保留最近 10 轮上下文：

```bash
shello -c
> helix怎么分屏
> 分屏后怎么切换窗口
> 怎么关闭当前面板
> exit
```

## Cheatsheet 知识库

shello 会自动匹配并注入相关工具的速查表，大幅减少小模型幻觉。

速查表存放在 `~/.config/shello/cheatsheets/`，格式为 Markdown。

### 列出已有速查表

```bash
shello --list
```

### 手动创建

用 `$EDITOR` 打开模板文件编辑：

```bash
shello add docker
shello add lazygit
```

### 从 tldr-pages 自动生成

自动拉取 [tldr-pages](https://github.com/tldr-pages/tldr) 社区速查表，打开编辑器供审核后保存：

```bash
shello gen git
shello gen curl
shello gen rsync
```

tldr 未收录的工具会提示使用 `shello add` 手动创建。

## 内置速查表（初始）

| 工具 | 说明 |
|------|------|
| helix | Helix 编辑器快捷键 |
| yazi | Yazi 终端文件管理器 |
| fd | fd 文件搜索 |
| rg | ripgrep 内容搜索 |
| tmux | tmux 终端复用 |
| fish | Fish shell 语法与快捷键 |

## 参数速查

| 参数 | 说明 |
|------|------|
| `--think` / `-t` | 启用模型深度思考 |
| `--raw` / `-r` | 原始输出，不渲染 Markdown |
| `--list` / `-l` | 列出所有 cheatsheet |
| `-c` | 进入交互模式 |
| `add <name>` | 手动创建 cheatsheet |
| `gen <name>` | 从 tldr-pages 生成 cheatsheet |

## 项目结构

```
shello/
├── main.go          # 入口、参数解析、主流程
├── ollama.go        # Ollama HTTP 客户端，流式调用
├── cheatsheet.go    # cheatsheet 加载、匹配、创建
├── gen.go           # tldr-pages 拉取生成
├── interactive.go   # 交互模式（多轮对话）
├── render.go        # Markdown 渲染（glamour）
└── ~/.config/shello/
    └── cheatsheets/ # 速查表目录
```

## 配置

| 项目 | 位置 | 说明 |
|------|------|------|
| 速查表 | `~/.config/shello/cheatsheets/` | Markdown 文件，手动或 gen 生成 |
| 模型 | `main.go: defaultModel` | 修改后重新编译 |
| 编辑器 | `$EDITOR` 环境变量 | 默认 `helix` |

## 开发计划

- [ ] 大模型 API 兜底（tldr 未收录时自动生成）
- [ ] 历史记录（`shello history`）
- [ ] 去 Ollama 依赖（嵌入式 llama.cpp 推理）
- [ ] `shello gen` 支持大模型 API（DeepSeek / Claude）
