package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

// This deterministic generator creates topic summaries only. It never creates review text or user data.
func main() {
	input, err := os.Open("data/restaurants.csv")
	if err != nil {
		panic(err)
	}
	defer input.Close()
	reader := csv.NewReader(input)
	if _, err := reader.Read(); err != nil {
		panic(err)
	}
	output, err := os.Create("data/review_summaries.csv")
	if err != nil {
		panic(err)
	}
	defer output.Close()
	writer := csv.NewWriter(output)
	writer.UseCRLF = true
	defer writer.Flush()
	if err := writer.Write([]string{"restaurant_name", "sentiment", "topic", "mention_count", "summary"}); err != nil {
		panic(err)
	}
	topics := [][]string{
		{"positive", "招牌菜品", "招牌菜品在演示汇总中获得较多正向提及。"},
		{"positive", "食材新鲜", "食材新鲜度是演示汇总中的常见好评主题。"},
		{"positive", "服务态度", "服务响应和待客态度获得了较多积极评价。"},
		{"positive", "环境氛围", "用餐环境与氛围在演示汇总中较受认可。"},
		{"neutral", "性价比", "人均与份量的评价较为分化，建议结合预算判断。"},
		{"neutral", "等位情况", "高峰时段可能需要等位，建议提前安排时间。"},
		{"neutral", "份量", "份量感受因点单组合不同而有差异。"},
		{"negative", "出餐速度", "个别演示样本提到繁忙时段出餐会变慢。"},
		{"negative", "座位空间", "部分演示样本认为高峰时段座位较紧凑。"},
		{"negative", "价格感受", "少数演示样本认为价格偏高，适合按预算选择。"},
	}
	for index := 0; ; index++ {
		row, err := reader.Read()
		if err != nil {
			break
		}
		for topicIndex, topic := range topics {
			count := 12 + ((index+1)*7+topicIndex*5)%38
			if err := writer.Write([]string{row[0], topic[0], topic[1], fmt.Sprint(count), topic[2]}); err != nil {
				panic(err)
			}
		}
	}
}
