# Custody Calendar API

API REST em Go (seguindo **Clean Architecture**) para geração de planilha `.xlsx` com o cronograma de convivência e guarda de finais de semana, feriados, férias e aniversários a partir de um ano base, sem dependência de banco de dados.

## Arquitetura do Projeto

```text
custody-calendar-api/
├── cmd/
│   └── api/
│       └── main.go                     # Entrypoint, servidor HTTP, timeouts e graceful shutdown
└── internal/
    ├── domain/                         # Entidades, tipos e erros de domínio
    │   ├── custody.go
    │   └── errors.go
    ├── usecase/                        # Regras de aplicação e geração do cronograma
    │   └── generate_schedule.go
    ├── interfaceadapter/
    │   ├── http/
    │   │   ├── dto.go                  # Request/response HTTP e conversão para o use case
    │   │   └── handler.go              # Endpoint POST e retorno do arquivo .xlsx
    │   └── exporter/
    │       └── excelize_exporter.go    # Geração da planilha (.xlsx) com excelize/v2
    └── infrastructure/
        └── server/
            └── http_server.go          # Configuração do servidor/router (se separado do main)