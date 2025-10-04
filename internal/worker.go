package internal

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// StressWorker realiza a chamada HTTP para a URL fornecida e envia o resultado para o canal de Resultados.
//
// Parâmetros:
// - url: URL do serviço a ser testado.
// - done: Número de requisições concluidas.
// - requests: Número de chamadas a serem realizadas.
// - wg: WaitGroup para sincronização.
// - results: Canal para envio dos resultados.
func StressWorker(url string, done *int32, requests int, wg *sync.WaitGroup, results chan<- StressResult) {
	defer wg.Done()
	for range requests {
		start := time.Now()
		resp, err := http.Get(url)
		duration := time.Since(start)

		if err != nil {
			atomic.AddInt32(done, 1)
			results <- StressResult{StatusCode: 0, Duration: duration, Error: err}
			continue
		}

		atomic.AddInt32(done, 1)
		results <- StressResult{StatusCode: resp.StatusCode, Duration: duration, Error: nil}
		resp.Body.Close()
	}
}
