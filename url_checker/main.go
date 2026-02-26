package main

import (
	"fmt"
	"net/http"
	"sync"
)

// Job 和 Result 结构体保持不变
type Job struct{ URL string }
type Result struct {
	URL    string
	status int
	err    error
}

// worker 函数签名
func worker(id int, jobs <-chan Job, results chan<- Result) {
	// 你的实现...
	client := &http.Client{}

	for job := range jobs {
		// 模拟处理任务
		resp, err := client.Get(job.URL)
		if err != nil {
			results <- Result{
				URL:    job.URL,
				status: 0,
				err:    err,
			}
			continue
		}
		resp.Body.Close()
		results <- Result{
			URL:    job.URL,
			status: resp.StatusCode,
			err:    nil,
		}
	}

}

// 为了方便测试，建议把核心逻辑封装在这里
func RunWorkPool(numWorkers int, numJobs int) []Result {
	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)

	wg := sync.WaitGroup{}
	// 1. 启动 worker
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(workerID, jobs, results)
		}(i)
	}
	// 2. 发送任务并关闭 jobs
	for i := 1; i <= numJobs-1; i++ {
		url := fmt.Sprintf("https://httpbin.org/get?page=%d", i)
		jobs <- Job{URL: url}
	}
	jobs <- Job{URL: "https://httpbin.org/status/404"}
	close(jobs)

	wg.Wait()
	// 3. 收集结果并返回 slice
	close(results)

	// 示例占位逻辑
	var finalResults []Result

	for r := range results {
		finalResults = append(finalResults, r)
	}

	return finalResults
}

func main() {
	// 调用 RunWorkPool 并打印
	results := RunWorkPool(3, 7)
	for _, r := range results {
		println(r.URL, r.status, r.err)
	}
}
