# go-weather-cli

一个简单的 Go 语言天气查询命令行工具。

## 功能

通过 wttr.in API 查询指定城市的当前天气信息，包括：
- 天气状况
- 温度
- 湿度

## 环境要求

- Go 1.x

## 安装

```bash
git clone <仓库地址>
cd go-weather-cli
go mod tidy
```

## 使用方法

```bash
go run main.go <城市名>
```

### 示例

```bash
go run main.go 上海
go run main.go Beijing
go run main.go Tokyo
```

### 输出示例

```
===== 天气报告 =====
城市: 上海
时间: 2026-05-21 16:10:00
天气: Partly cloudy
温度: 25°C
湿度: 65%
```

## 项目结构

```
go-weather-cli/
├── main.go          # 主程序入口
├── go.mod           # Go 模块文件
└── README.md        # 使用说明
```

## API

使用 [wttr.in](https://wttr.in/) 天气 API，无需 API Key。