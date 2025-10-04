# Stress Tester Go

CLI de Stress Test para Serviços Web.

## Descrição

Este projeto é uma aplicação CLI escrita em Go para realizar Stress Tests em serviços web. Permite definir a URL do serviço, o número total de requisições e o nível de concorrência (chamadas simultâneas). Ao final, gera um relatório detalhado com as estatísticas do teste.

## Parâmetros de Execução

- `--url`: URL do serviço a ser testado (ex: http://google.com)
- `--requests`: Número total de requisições a serem feitas
- `--concurrency`: Número de chamadas simultâneas

## Como Executar

### 1. Rodando Localmente (Go instalado)

```sh
go run cmd/main.go --url=http://google.com --requests=1000 --concurrency=10
```

### 2. Usando Makefile

```sh
make stress
```

> **Obs:** Por default serão executadas 1000 requests em 10 threads para a URL `http://google.com`. Para alterar esses valores, basta alterar as variáveis `REQUESTS`, `CONCURRENCY` e `URL` no arquivo `Makefile`.

### 3. Usando Docker

1. **Build da imagem:**
   ```sh
   docker build -t stresstester .
   ```
2. **Executando o teste:**
   ```sh
   docker run stresstester --url=http://google.com --requests=1000 --concurrency=10
   ```

> **Obs:** Caso receba erro de permissão, execute o Docker com `sudo` ou adicione seu usuário ao grupo `docker`.

## Exemplo de Saída

```
CLI - Sistema de Stress Test para Serviços Web.
Iniciando Stress Test para URL http://google.com às 11:59:20
Realizando 1000 requests em 10 threads...
[################################################################################] 1000/1000 (100%)

==== Relatório do Stress Test ====
URL Testada: http://google.com
Tempo Total Gasto (segundos): 71.37
Total de Requests Realizadas: 1000
Requests com Status 200: 0
Distribuição dos códigos de status:
  429: 1000
```
