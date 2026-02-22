package main

import (
	"fmt"
	"sync"
	"time"
)

type Task func() error

func worker(id int, tasks <-chan Task, wg *sync.WaitGroup) {
	defer wg.Done()

	for task := range tasks {
		fmt.Printf("Worker %d 开始执行任务\n", id)
		err := task()
		if err != nil {
			fmt.Printf("Worker %d 任务失败: %v\n", id, err)
		}
		fmt.Printf("Worker %d 任务完成\n", id)
	}
}

func main() {
	const workerCount = 3

	tasks := make(chan Task, 10)
	var wg sync.WaitGroup

	// 启动 worker
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(i, tasks, &wg)
	}

	// 提交任务
	for i := 1; i <= 5; i++ {
		index := i // 避免闭包坑
		tasks <- func() error {
			fmt.Printf("处理任务 %d\n", index)
			time.Sleep(time.Second)
			return nil
		}
	}

	close(tasks)
	wg.Wait()
}
