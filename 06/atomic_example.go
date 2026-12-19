package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

/*
Допустим при обработке входящего запроса нужно увеличить метрику.
Входящие запросы выполняются в отдельных горутинах.
Для потокобезопасного хранения и инкремента метрики хорошо подходят атомики.
*/

type MetricCounter struct {
	name    string
	counter atomic.Int64
}

func NewMetricCounter(name string) *MetricCounter {
	return &MetricCounter{
		name: name,
	}
}

func (m *MetricCounter) Inc() {
	m.counter.Add(1)
}

func (m *MetricCounter) Load() int64 {
	return m.counter.Load()
}

var (
	acceptedRequests = NewMetricCounter("accepted_requests")
	externalCalls    = NewMetricCounter("external_calls")
)

func externalCallWithMetric() {
	externalCalls.Inc()
}

func handleWithMetric() {
	acceptedRequests.Inc()

	for range 5 {
		externalCallWithMetric()
	}
}

func runAtomicExample() {
	wg := sync.WaitGroup{}

	for range 1000 {
		wg.Go(handleWithMetric)
	}

	wg.Wait()

	fmt.Println("acceptedRequests: ", acceptedRequests.Load())
	fmt.Println("externalCalls: ", externalCalls.Load())
}
