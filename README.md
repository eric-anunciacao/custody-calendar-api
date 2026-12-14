# Custody Calendar API

API REST em Go (estruturada segundo **Clean Architecture**) para geração de planilha `.xlsx` com o cronograma de convivência e guarda a partir de um ano base, sem dependência de banco de dados.

## Arquitetura do Projeto

```text
custody-calendar-api/
├── cmd/
│   └── api/
│       └── main.go                     # Entrypoint, configuração de ambiente/fuso e inicialização
└── internal/
    ├── domain/                         # Entidades, enums e erros de domínio
    │   ├── custody.go
    │   └── errors.go
    ├── usecase/                        # Regras de aplicação e geração do cronograma
    │   └── generate_schedule.go
    ├── interfaceadapter/
    │   ├── http/
    │   │   ├── dto.go                  # Request/response HTTP e validação/conversão para o use case
    │   │   └── handler.go              # Endpoint POST e retorno do arquivo .xlsx
    │   └── exporter/
    │       └── excelize_exporter.go    # Geração da planilha (.xlsx) com excelize/v2
    └── infrastructure/
        └── server/
            └── http_server.go          # Servidor HTTP, timeouts, logging e graceful shutdown
````

## Regras de Negócio Aplicadas

* **Finais de semana:** alternância entre `PAI` e `MÃE`, iniciando na sexta-feira e indo até domingo. Quando há feriado ou ajuste pontual (como Dia das Mães ou Dia dos Pais) em algum dia do fim de semana, o bloco é quebrado em trechos contíguos para manter a ordenação cronológica exata na planilha. Após o encerramento das férias (em fevereiro e agosto), o primeiro final de semana fica com o genitor oposto ao que permaneceu no 2º período das férias.
* **Feriados (dentro e fora de finais de semana):** todos os feriados fora das férias e fora do período de Natal são exibidos explicitamente na planilha, avançando a fila de alternância (`PAI` / `MÃE`) na ordem cronológica válida do ano. Feriados que caem dentro dos períodos de férias são ignorados.
* **Dia das Mães e Dia dos Pais:** quando a data comemorativa não cai no final de semana do genitor correspondente, é gerado um ajuste pontual no dia para o genitor da data, quebrando o bloco do final de semana sem alterar os demais dias.
* **Férias (janeiro e julho):** períodos de **01 a 15** e **16 a 31** em janeiro e julho. Quem permanece no 2º período de janeiro (16 a 31) fica de **01 a 15 de julho**, e quem fica no 1º período de janeiro (01 a 15) fica de **16 a 31 de julho**. Quando há aniversários dentro do período de férias, o bloco é dividido em trechos contíguos para que os aniversários apareçam na ordem cronológica. Feriados nas férias são ignorados.
* **Aniversários (`owner`: `PAI`, `MÃE` ou `FILHO`):**
  * `PAI`: responsável `PAI`.
  * `MÃE`: responsável `MÃE`.
  * `FILHO`: alternância pela paridade do ano base (ajuste aqui conforme a sua regra atual: anos pares com `PAI` e anos ímpares com `MÃE`, ou vice-versa).
* **Natal (24 a 26/12):** segue a regra de paridade do ano base e sobrepõe as demais regras no período (incluindo o bloqueio de finais de semana e feriados que coincidam com o intervalo do Natal).
* **Formatação e ordenação da planilha:** os eventos são ordenados cronologicamente e os itens com destaque/sobreposição mantêm a mesma tipografia, tamanho de fonte e alinhamento das demais linhas da planilha, diferenciando-se apenas pela coloração de destaque. Para exportação em PDF/impressão em paisagem, o formato **Tabloide** (`11" × 17"`) oferece maior largura útil para as colunas da tabela.
    

> **Nota:** confira sempre as cláusulas do acordo/termo judicial vigente (horários de retirada e devolução, Réveillon, férias e exceções locais) antes de utilizar a planilha oficialmente.

## Pré-requisitos

-   **Go 1.22+** (utiliza roteamento nativo do `net/http`)
    
-   Dependência principal: `github.com/xuri/excelize/v2`
    
-   **GoLand** (opcional) ou terminal PowerShell / Bash e cliente HTTP (Postman, `curl`, HTTP Client do GoLand etc.)
    

## Como Executar

### 1. Inicializar o módulo e baixar dependências

Bash

```shell
go mod init custody-calendar-api
go get [github.com/xuri/excelize/v2](https://github.com/xuri/excelize/v2)
```

### 2. Executar via terminal (recomendado no Windows 11: compilar para `./bin`)

Em ambientes Windows 11 com políticas de controle de aplicativo (como Smart App Control, AppLocker ou WDAC), o `go run` pode ter executáveis temporários em `AppData\Local\go-build` bloqueados. Compilar para uma pasta fixa do projeto evita esse problema:

PowerShell

```powershell
go build -o .\bin\api.exe .\cmd\api
.\bin\api.exe
```

### 3. Executar pelo GoLand

1.  Abra **Run Configurations → Edit Configurations...**.
    
2.  Configure **Run kind** como **Package** e **Package path** como `./cmd/api` (já que o `main.go` fica em `cmd/api/main.go`).
    
3.  Garanta que **Working directory** aponte para a raiz do repositório. Opcionalmente, defina **Output directory** para a pasta `bin` do projeto.
    

### Variáveis de Ambiente

-   `SERVER_ADDR`: endereço de escuta do servidor HTTP (padrão: `:8080`).
    

## Endpoint

### `POST /api/v1/custody-schedules/spreadsheet`

Recebe os parâmetros do ano base, feriados e aniversários, retornando o arquivo `.xlsx` (`Content-Type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`).

#### Exemplo de Payload (`payload-2027.json`)

JSON

```json
{
  "year": 2027,
  "first_weekend_parent": "PAI",
  "first_holiday_parent": "PAI",
  "reveillon_parent": "PAI",
  "mothers_day_date": "2027-05-09",
  "fathers_day_date": "2027-08-08",
  "holidays": [
    { "date": "2027-01-01", "name": "Confraternização Universal" },
    { "date": "2027-01-25", "name": "Aniversário de São Paulo" },
    { "date": "2027-02-08", "name": "Carnaval" },
    { "date": "2027-03-26", "name": "Paixão de Cristo (Sexta-feira Santa)" },
    { "date": "2027-04-21", "name": "Tiradentes" },
    { "date": "2027-05-01", "name": "Dia Mundial do Trabalho" },
    { "date": "2027-05-27", "name": "Corpus Christi" },
    { "date": "2027-07-09", "name": "Revolução Constitucionalista de 1932" },
    { "date": "2027-09-07", "name": "Independência do Brasil" },
    { "date": "2027-10-12", "name": "Nossa Senhora Aparecida" },
    { "date": "2027-11-02", "name": "Finados" },
    { "date": "2027-11-15", "name": "Proclamação da República" },
    { "date": "2027-11-20", "name": "Dia Nacional de Zumbi e da Consciência Negra" },
    { "date": "2027-12-25", "name": "Natal" }
  ],
  "birthdays": [
    { "person": "Gabriel", "owner": "FILHO", "month": 5, "day": 27 },
    { "person": "Joana", "owner": "FILHA", "month": 9, "day": 28 },
    { "person": "João", "owner": "PAI", "month": 2, "day": 18 },
    { "person": "Maria", "owner": "MÃE", "month": 10, "day": 27 }
  ]
}
```

#### Exemplo com `curl`

Bash

```shell
curl -X POST http://localhost:8080/api/v1/custody-schedules/spreadsheet \
  -H "Content-Type: application/json" \
  -d @payload-2027.json \
  -o guarda-2027.xlsx
```

No **Postman**, você também pode usar a seta ao lado de **Send** e selecionar **Send and Download** para salvar o `.xlsx` diretamente no disco.

## Testes

Bash

```shell
go test -race ./...
```