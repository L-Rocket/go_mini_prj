package main

import (
	"sort"
	"testing"
	"time"
)

func TestRunWorkPool(t *testing.T) {
	numWorkers := 3
	numJobs := 6

	start := time.Now()
	results := RunWorkPool(numWorkers, numJobs)
	duration := time.Since(start)

	// 1. 检查结果数量
	if len(results) != numJobs {
		t.Errorf("期望得到 %d 个结果，实际得到 %d 个", numJobs, len(results))
	}

	// 2. 检查结果内容 (排序后校验)
	sort.Slice(results, func(i, j int) bool {
		return results[i].JobID < results[j].JobID
	})

	for i, res := range results {
		expectedID := i + 1
		expectedValue := expectedID * expectedID
		if res.JobID != expectedID || res.Value != expectedValue {
			t.Errorf("任务 %d 错误：期望值 %d, 实际值 %d", expectedID, expectedValue, res.Value)
		}
	}

	// 3. 检查是否并发执行
	// 每个任务假定耗时 500ms，6个任务用3个worker，理想时间应该是 1s 左右
	// 如果是串行执行，则需要 3s
	if duration > 2*time.Second {
		t.Errorf("执行太慢了 (%v)，看起来不像是在并发运行！", duration)
	}
}
