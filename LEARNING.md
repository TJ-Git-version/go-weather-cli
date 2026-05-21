# 学习指南

通过这个项目，你可以学习以下 Go 语言核心知识点：

## 1. 命令行参数处理

```go
args := os.Args
if len(args) < 2 {
    fmt.Println("请提供城市名")
    return
}
city := args[1]
```

**学到点：**
- `os.Args` 是字符串切片，索引 0 是程序本身，索引 1 开始是传入的参数
- 通过切片下标访问用户输入

---

## 2. 字符串格式化

```go
url := fmt.Sprintf("https://wttr.in/%s?format=j1", city)
```

**学到点：**
- `fmt.Sprintf` 用于格式化字符串，类似 printf 但返回结果而非打印

---

## 3. HTTP 请求

```go
resp, err := http.Get(url)
```

**学到点：**
- Go 标准库 `net/http` 内置 HTTP 客户端
- `http.Get` 发送 GET 请求，返回 `*http.Response` 和 error

---

## 4. 错误处理模式

```go
if err != nil || resp.StatusCode != http.StatusOK {
    fmt.Println("接口调用失败：", err)
    return
}
```

**学到点：**
- Go 没有异常机制，错误通过返回值传递
- 习惯用法：先检查 error，再处理正常逻辑

---

## 5. defer 延迟执行

```go
defer func(Body io.ReadCloser) {
    err := Body.Close()
}(resp.Body)
```

**学到点：**
- `defer` 在函数退出前执行，常用于资源释放
- 多个 defer 按后进先出顺序执行

---

## 6. IO 流读取

```go
body, err := io.ReadAll(resp.Body)
```

**学到点：**
- `io.ReadAll` 读取整个响应体到字节切片
- 读取后记得关闭流释放资源

---

## 7. JSON 解析

```go
var weatherResponse WeatherResponse
err = json.Unmarshal(body, &weatherResponse)
```

**学到点：**
- `encoding/json` 包用于 JSON 和 Go 结构体互转
- 结构体标签（struct tag）如 `json:"temp_C"` 映射 JSON 字段

---

## 8. 结构体定义

```go
type WeatherResponse struct {
    CurrentCondition []struct {
        TempC       string `json:"temp_C"`
        Humidity    string `json:"humidity"`
        WeatherDesc []struct {
            Value string `json:"value"`
        } `json:"weatherDesc"`
    } `json:"current_condition"`
}
```

**学到点：**
- 结构体定义响应数据的类型
- 嵌套结构体处理复杂 JSON
- 切片处理 JSON 数组

---

## 9. 时间格式化

```go
time.Now().Format("2006-01-02 15:04:05")
```

**学到点：**
- Go 的时间格式化使用特定参考时间 `2006-01-02 15:04:05` 作为模板
- 常见格式：`.Unix()` 获取时间戳，`Format` 格式化输出

---

## 10. 切片和条件判断

```go
if len(conditions) == 0 {
    fmt.Println("未找到天气数据")
    return
}
```

**学到点：**
- `len()` 获取切片长度
- 防御性编程：使用前检查长度

---

## 进阶方向

完成这个项目后，可以尝试：

1. **添加参数解析** - 使用 `flag` 包支持 `-c city` 格式
2. **JSON 美化输出** - 使用 `json.MarshalIndent` 格式化
3. **错误分类** - 定义自定义错误类型区分不同错误
4. **添加缓存** - 将查询结果缓存到文件，避免频繁请求
5. **添加日志** - 使用 `log` 包记录程序运行状态
6. **添加测试** - 编写单元测试验证核心逻辑
7. **重构提取** - 将 API 调用、JSON 解析、输出格式分离为独立函数

---

通过这个入门项目，你掌握了 Go 的核心语法和数据结构，为后续学习更复杂的项目打下基础。