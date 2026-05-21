package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	// 通过os获取参数
	args := os.Args
	if len(args) < 2 {
		fmt.Println("请提供城市名，例如：go run main.go 上海")
		return
	}
	// 取出参数，例如：上海
	city := args[1]
	// 拼接请求路径
	//strings.Replace("https://wttr.in/{city}?format=j1", "{city}", city, 1)
	url := fmt.Sprintf("https://wttr.in/%s?format=j1", city)
	// 发起请求
	resp, err := http.Get(url)
	// 判断是否调用失败
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Println("接口调用失败：", err)
		return
	}
	// 延迟关闭响应流
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println("关闭resp流异常：", err)
		}
	}(resp.Body)

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("读取信息失败：", err)
		return
	}
	// 声明对象接收对象
	var weatherResponse WeatherResponse
	// 将字节数组转为对象
	err = json.Unmarshal(body, &weatherResponse)
	// 解析json异常
	if err != nil {
		fmt.Printf("解析json异常：%s\n", err)
		return
	}
	// 打印结果
	conditions := weatherResponse.CurrentCondition
	if len(conditions) == 0 {
		fmt.Println("未找到天气数据")
		return
	}
	cond := conditions[0]
	desc := ""
	if len(cond.WeatherDesc) > 0 {
		desc = cond.WeatherDesc[0].Value
	}
	fmt.Println("===== 天气报告 =====")
	fmt.Printf("城市: %s\n", city)
	fmt.Printf("时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("天气: %s\n", desc)
	fmt.Printf("温度: %s°C\n", cond.TempC)
	fmt.Printf("湿度: %s%%\n", cond.Humidity)
}

type WeatherResponse struct {
	CurrentCondition []struct {
		TempC       string `json:"temp_C"`
		Humidity    string `json:"humidity"`
		WeatherDesc []struct {
			Value string `json:"value"`
		} `json:"weatherDesc"`
	} `json:"current_condition"`
}
