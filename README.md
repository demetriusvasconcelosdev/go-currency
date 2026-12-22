# Conversor de Moedas (BRL para Outras Moedas) - CLI

Convert reais into 29 currencies using fixed reference rates.

## Run locally

With Go 1.25 or newer, run `go test -race ./...` and `go run .`.

Supply arguments, e.g. `go run . 10 USD` prints 1.51. Rates are from 2025-04-14.

## Project structure

The internal currency package owns exchange rates and amount validation. The CLI parses arguments and formats output.

## Verification

Run `go test -race ./...` and `go vet ./...`.

<!-- fluxo -->
## Exemplo de execução

Informe o valor em reais seguido do código de destino. A tabela fixa de exemplo converte R$ 10,00 em US$ 1,51 e R$ 50,00 em US$ 7,55.

![Duas conversões com a mesma taxa](docs/fluxo/1.png)
<!-- /fluxo -->
