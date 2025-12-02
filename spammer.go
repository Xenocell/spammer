package main

import (
	"fmt"
	"sort"
	"sync"
)

func RunPipeline(cmds ...cmd) {
	out := make([]chan interface{}, len(cmds))

	for i := 0; i < len(cmds); i++ {
		out[i] = make(chan interface{}, 10)
	}

	var wg sync.WaitGroup
	wg.Add(len(cmds))

	go func() {
		defer wg.Done()
		defer close(out[0])
		cmds[0](nil, out[0])
	}()

	for i := 1; i < len(cmds); i++ {
		go func() {
			defer wg.Done()
			defer close(out[i])

			cmds[i](out[i-1], out[i])
		}()
	}
	wg.Wait()
}

func SelectUsers(in, out chan interface{}) {
	var counters sync.Map
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for m := range in {
				u := GetUser(m.(string))
				if _, ok := counters.Load(u.ID); !ok {
					out <- u
				}
				counters.Store(u.ID, true)
			}
		}()
	}

	wg.Wait()
}

func SelectMessages(in, out chan interface{}) {
	var wg sync.WaitGroup

	batch := make(map[int][]User)
	count := 0

	for u := range in {
		batch[(count / 2)] = append(batch[(count/2)], u.(User))
		count++
	}

	for i := 0; i < len(batch); i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			msgs, _ := GetMessages(batch[i]...)
			for _, msg := range msgs {
				out <- msg
			}
		}(i)
	}

	wg.Wait()
}

func CheckSpam(in, out chan interface{}) {
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for id := range in {
				res, err := HasSpam(id.(MsgID))
				if err != nil {
					fmt.Println("SPAM SPAM")
				}
				out <- MsgData{
					ID:      id.(MsgID),
					HasSpam: res,
				}
			}
		}()
	}

	wg.Wait()
}

func CombineResults(in, out chan interface{}) {
	trueList := make([]MsgData, 0, 20)
	falseList := make([]MsgData, 0, 20)

	for m := range in {
		v := m.(MsgData)
		if v.HasSpam {
			trueList = append(trueList, v)
		} else {
			falseList = append(falseList, v)
		}
	}

	sort.Slice(trueList, func(i, j int) bool {
		return trueList[i].ID < trueList[j].ID
	})
	sort.Slice(falseList, func(i, j int) bool {
		return falseList[i].ID < falseList[j].ID
	})

	for _, v := range trueList {
		out <- fmt.Sprintf("%t %d", v.HasSpam, v.ID)
	}
	for _, v := range falseList {
		out <- fmt.Sprintf("%t %d", v.HasSpam, v.ID)
	}
}
