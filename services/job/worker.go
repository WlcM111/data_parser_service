package job

import (
	"context"
	"data_parser/services/parser"
	model "data_parser/services/structures"
	"fmt"
	"sync"
)

func RunNewJob(job *model.Job, cfg parser.Config) {
	job.Mu.Lock()
	job.Status = model.StatusRunning
	job.Mu.Unlock()

	ctx, cnc := context.WithTimeout(context.Background(), 60*1e9) // общий таймаут на задачу
	defer cnc()

	rsl := make(map[string]string)

	var mu sync.Mutex
	var wg sync.WaitGroup

	urlCh := make(chan string)

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for url := range urlCh {
				val, err := parser.GetData(ctx, url, job.Selector, cfg)
				mu.Lock()

				if err != nil {
					rsl[url] = fmt.Sprintf("error: %v", err)

				} else {
					rsl[url] = val
				}

				mu.Unlock()
			}
		}()
	}

	go func() {
		for url := range job.Results {
			urlCh <- url
		}

		close(urlCh)
	}()

	wg.Wait()

	job.Mu.Lock()
	job.Results = rsl
	job.Status = model.StatusDone
	job.Mu.Unlock()
}
