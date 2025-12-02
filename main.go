package main

import (
	"fmt"
	"time"
)

func newCatStrings2(strs []string, pauses time.Duration) func(in, out chan interface{}) {
	return func(in, out chan interface{}) {
		for _, email := range strs {
			out <- email
			fmt.Println(email)
			if pauses != 0 {
				time.Sleep(pauses)
			}

		}
		//defer close(out)
	}
}
func newCollectStrings2(strs *[]string) func(in, out chan interface{}) {
	return func(in, out chan interface{}) {
		for dataRaw := range in {
			data := fmt.Sprintf("%v", dataRaw)
			*strs = append(*strs, data)
			fmt.Println("!", data)
		}
	}
}

func main() {

	inputData := make([]string, 100)
	for i := range inputData {
		inputData[i] = fmt.Sprintf("bruce.wayne%d@mail.ru", i/10)
		//fmt.Println(inputData[i])
	}

	testResult := []string{}
	//stat = Stat{}
	RunPipeline(
		cmd(newCatStrings2(inputData, 0)),
		cmd(SelectUsers),
		cmd(newCollectStrings2(&testResult)),
	)
	//<-time.Tick(time.Second * 3)
	fmt.Println(len(inputData), len(testResult))
}
