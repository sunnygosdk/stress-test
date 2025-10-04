package main

import (
	"flag"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sunnygosdk/stress-test/internal"
)

// main realiza o Stress Test para a URL fornecida, realizando o número de requests e concorrência fornecidos.
func main() {
	fmt.Println("CLI - Sistema de Stress Test para Serviços Web.")
	url := flag.String("url", "", "Indique a URL a ser Testada")
	totalRequests := flag.Int("requests", 1, "Número Total de Requests")
	concurrency := flag.Int("concurrency", 1, "Número de Chamadas Simultâneas")
	flag.Parse()

	if *url == "" || *totalRequests < 1 || *concurrency < 1 {
		fmt.Println("Erro: Todos os parâmetros devem ser fornecidos.")
		fmt.Println("Uso: --url=<url> --requests=<n> --concurrency=<n>")
		return
	}

	requestsPerWorker := *totalRequests / *concurrency
	extra := *totalRequests % *concurrency

	results := make(chan internal.StressResult, *totalRequests)
	var wg sync.WaitGroup

	startAll := time.Now()
	fmt.Printf(
		"Iniciando Stress Test para URL %s às %s\nRealizando %d requests em %d threads...\n",
		*url,
		startAll.Format("15:04:05"),
		*totalRequests,
		*concurrency,
	)

	var done int32 = 0
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			current := atomic.LoadInt32(&done)
			internal.PrintProgress(current, int32(*totalRequests))
			if current >= int32(*totalRequests) {
				break
			}
		}
	}()

	for i := 0; i < *concurrency; i++ {
		reqs := requestsPerWorker
		if i < extra {
			reqs++
		}

		wg.Add(1)
		go internal.StressWorker(*url, &done, reqs, &wg, results)
	}

	wg.Wait()
	close(results)

	internal.PrintProgress(int32(*totalRequests), int32(*totalRequests))
	fmt.Println()

	totalDuration := math.Round(time.Since(startAll).Seconds()*100) / 100

	statusCount := make(map[int]int)
	total := 0
	success200 := 0
	for r := range results {
		total++
		if r.StatusCode == 200 {
			success200++
		}
		statusCount[r.StatusCode]++
	}

	fmt.Println("\n==== Relatório do Stress Test ====")
	fmt.Printf("URL Testada: %s\n", *url)
	fmt.Printf("Tempo Total Gasto (segundos): %v\n", totalDuration)
	fmt.Printf("Total de Requests Realizadas: %d\n", total)
	fmt.Printf("Requests com Status 200: %d\n", success200)
	fmt.Println("Distribuição dos códigos de status:")
	for code, count := range statusCount {
		if code == 0 {
			fmt.Printf("  Falhas (erros de conexão): %d\n", count)
		} else {
			fmt.Printf("  %d: %d\n", code, count)
		}
	}
}
