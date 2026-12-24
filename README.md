# Custody Calendar API

API e aplicação web autônoma em Go (estruturada segundo **Clean Architecture**) para geração de cronogramas de convivência e guarda a partir de um ano base, sem dependência de banco de dados, com interface web embutida (`GET /`), exportação em **Excel (`.xlsx`)** e **HTML interativo** (com filtros, contadores, rodapé dinâmico e alternância de modo claro/escuro sincronizada via `localStorage`).

## Arquitetura do Projeto

```text
custody-calendar-api/
├── cmd/
│   └── api/
│       └── main.go                              # Entrypoint, FooterInfo, wiring dos exporters/handler e inicialização HTTP
└── internal/
    ├── config/                                  # Configuração de ambiente (ex.: LoadFooterConfig)
    ├── domain/                                  # Entidades, enums e erros de domínio
    │   ├── custody.go
    │   └── errors.go
    ├── usecase/                                 # Orquestração: monta o Builder, executa as regras e despacha a exportação
    │   └── generate_schedule.go
    ├── rules/                                   # Regras de convivência isoladas (ponto de extensão do projeto)
    │   ├── rules.go                             # Interface Rule e Builder (estado compartilhado)
    │   ├── config.go                            # Parâmetros das regras (meses de férias, janela do Natal, início do fim de semana)
    │   ├── vacations.go                         # VacationRule
    │   ├── birthdays.go                         # BirthdayRule
    │   ├── christmas.go                         # ChristmasRule
    │   ├── weekends.go                          # WeekendHolidayRule (fins de semana e feriados)
    │   └── default.go                           # DefaultRules(): o acordo atual, na ordem de precedência
    ├── interfaceadapter/
    │   ├── http/
    │   │   ├── dto.go                           # Request/response HTTP, validação e conversão
    │   │   ├── handler.go                       # ScheduleHandler, RegisterRoutes, negociação de formato e UIHandler
    │   │   ├── ui.go                            # UIHandler com //go:embed index.html, sync.Once e FooterInfo
    │   │   └── index.html                       # UI autônoma com CRUD de feriados/aniversários e tema claro/escuro
    │   └── exporter/
    │       ├── excelize_exporter.go             # Exportação .xlsx via excelize/v2 (colunas A:G e rodapé)
    │       ├── html_exporter.go                 # Exportação HTML via html/template + go:embed
    │       └── templates/
    │           └── schedule.html.tmpl           # Template com modo claro/escuro (ícone SVG), filtros e rodapé
    └── infrastructure/
        └── server/
            └── http_server.go                   # Servidor HTTP, timeouts, logging, shutdown e RegisterRoutes
```

## Interface Web Embutida (`GET /`)

A aplicação registra as rotas de forma centralizada em `ScheduleHandler.RegisterRoutes(mux)`, invocada pelo `HTTPServer.Run`. A página inicial (`index.html`) replica o padrão visual e a chave de tema (`custody-theme`) do template gerado, dispensando o uso de Postman no dia a dia:

-   **Rodapé dinâmico compartilhado:** recebe o mesmo `FooterInfo` carregado por `config.LoadFooterConfig()` em `cmd/api/main.go` e repassado ao `ScheduleHandler` via `NewScheduleHandlerWithUI`, mantendo consistência entre `GET /`, HTML exportado e `.xlsx`.
    
-   **Sincronização explícita de ano:** botão **Ajustar datas para o ano** para atualizar o ano das datas especiais e dos feriados sem sobrescrever silenciosamente edições manuais.
    
-   **Tabelas editáveis (CRUD em memória):**
    
    -   **Feriados:** pré-carregados com o exemplo de 2027, exibidos em `dd/MM/yyyy` (normalizados para `yyyy-MM-dd` no payload da API), com **incluir**, **editar inline**, **remover**, **ordenar por data**, **restaurar 2027** e **limpar lista**.
        
    -   **Aniversários:** pré-carregados com o exemplo inicial, com **incluir**, **editar inline**, **remover**, **ordenar por mês/dia**, **restaurar exemplo** e **limpar lista**.
        
-   **Prévia e exportação:** inspeção recolhível do JSON do payload, **Visualizar HTML** (em nova aba) e **Baixar .xlsx**.
    
-   **Compatibilidade visual em controles nativos:** `color-scheme` por tema e ajuste de `::-webkit-calendar-picker-indicator` em `html[data-theme="dark"]` para manter o ícone de calendário legível no Edge/Chromium.
    

## Regras de Negócio Aplicadas

-   **Férias (janeiro e julho):** períodos de **01 a 15** e **16 a 31**. Julho repete janeiro: quem fica no **1º período de janeiro (01 a 15)** assume **01 a 15 de julho**, e quem fica no **2º período de janeiro (16 a 31)** assume **16 a 31 de julho**. Quando há aniversários dentro das férias, o bloco é fatiado em trechos contíguos para manter a ordem cronológica exata. Feriados nas férias são ignorados.
    
-   **Sincronização pós-férias:** o primeiro final de semana após o encerramento das férias (em fevereiro e agosto) é sincronizado para o genitor oposto ao que permaneceu na 2ª metade das férias, evitando avanço indevido da fila durante meses de férias ou Natal.
    
-   **Finais de semana:** alternância entre `PAI` e `MÃE`, de sexta a domingo. Quando há feriado ou ajuste pontual (como Dia das Mães ou Dia dos Pais) no intervalo, o bloco é quebrado em trechos contíguos para preservar a cronologia.
    
-   **Feriados (dentro e fora de finais de semana):** exibidos explicitamente fora das férias e fora do Natal, avançando a fila de alternância de feriados na ordem cronológica. **Feriados de vários dias** (ex.: Carnaval) entram com **uma entrada por dia**, todas com o **mesmo nome exato** e em datas consecutivas: assim, os dias ficam com o mesmo genitor e contam como **um único passo** da alternância. Se o nome diferir entre os dias (ex.: "Carnaval" e "Terça de Carnaval"), cada entrada conta como um feriado separado e a fila avança de novo, invertendo os feriados seguintes. Se um dia do feriado for omitido do payload, ele simplesmente não aparece no cronograma.
    
-   **Dia das Mães e Dia dos Pais:** quando não caem no fim de semana do genitor correspondente, geram ajuste pontual no dia e quebram o bloco do fim de semana sem alterar os demais dias. Na exportação HTML, assumem o badge **`FERIADO`** (mantendo o tipo de domínio `AJUSTE_DATA_ESPECIAL`).
    
-   **Aniversários (`owner`):** `PAI` fica com `PAI`, `MÃE` fica com `MÃE`, e filhos seguem a regra de paridade configurada no domínio/uso (conforme o ajuste vigente do acordo).
    
-   **Natal (24 a 26/12):** segue a paridade do ano base e sobrepõe as demais regras no intervalo.
    
-   **Layout e impressão em PDF:** ambas as saídas usam a mesma ordem de colunas (`Data Início`, `Data Fim`, `Responsável`, `Dia da Semana`, `Tipo`, `Descrição / Evento`, `Observações`). Para exportar `.xlsx` em PDF em paisagem, o formato **Tabloide** (`11" × 17"` / `279,4 mm × 431,8 mm`, papel `11` no `excelize` com `FitToWidth: 1` e `FitToHeight: 0`) entrega maior largura útil que Carta.
    

> **Nota:** confira sempre o termo judicial ou acordo vigente (horários de retirada/devolução, Réveillon e exceções locais) antes do uso oficial.

## Pacote de Regras (`internal/rules`)

As regras de convivência vivem isoladas no pacote `internal/rules`, para que quem reutilizar a API possa adaptar o cronograma à sua realidade sem mexer no orquestrador. O `GenerateScheduleUseCase` apenas monta um `Builder` com os dados de entrada, executa a lista de regras na ordem de precedência e exporta o resultado.

-   **`Rule`**: interface de uma regra isolada — `Name() string` e `Apply(ctx, *Builder) error`. Cada regra lê o estado compartilhado e acrescenta os eventos da sua responsabilidade com `b.Add(...)`. A **ordem da lista é a precedência**: regras posteriores podem sobrepor dias já cobertos (o Natal sobrepõe fins de semana; aniversários sobrepõem o dia nas férias).
    
-   **`Builder`**: estado compartilhado entre as regras — índices de feriados e aniversários, contadores de alternância de fins de semana e de feriados (incluindo o agrupamento de feriados consecutivos de mesmo nome, como o Carnaval) e consultas prontas (`VacationParentFor`, `IsChristmasPeriod`, `IsWeekendDay`, `HolidayOn`, `BirthdaysOn`).
    
-   **`Config`**: parâmetros algorítmicos simples das regras padrão — meses de férias e dia de corte, repetição do primeiro mês de férias nos seguintes, janela do Natal e dia de início do fim de semana. `DefaultConfig()` reproduz o acordo descrito acima.
    
-   **Regras padrão** (`DefaultRules()`), na ordem de precedência: `VacationRule` (blocos de férias), `BirthdayRule` (aniversários), `ChristmasRule` (Natal 24–26/12) e `WeekendHolidayRule` (fins de semana e feriados — juntos, porque interagem: feriado no fim de semana quebra o bloco e avança a alternância de feriados).
    

### Adaptando as regras

A adaptação acontece na montagem do caso de uso (em `cmd/api/main.go`), com as opções `WithRules(...)` e `WithRuleConfig(...)`. A API HTTP usa o conjunto padrão; quem forca o projeto troca o que precisar:

**Só parâmetros** — outra divisão de férias, sem código de regra novo:

```go
cfg := rules.DefaultConfig()
cfg.Vacations = []rules.VacationPeriod{
    {Month: time.January, SplitDay: 10},
    {Month: time.July, SplitDay: 10},
}
scheduleUC := usecase.NewGenerateScheduleUseCase(exporters, usecase.WithRuleConfig(cfg))
```

**Trocar ou adicionar uma regra** — por exemplo, Natal sempre com a Mãe:

```go
type NatalFixoMae struct{}

func (NatalFixoMae) Name() string { return "natal-fixo-mae" }

func (NatalFixoMae) Apply(ctx context.Context, b *rules.Builder) error {
    b.Add(domain.CalendarEvent{
        StartDate:  b.Date(12, 24),
        EndDate:    b.Date(12, 26),
        Type:       domain.EventTypeHoliday,
        Title:      "Natal",
        Assigned:   domain.ParentMother,
        Notes:      "Natal sempre com a Mãe (acordo da família)",
        IsOverride: true,
    })
    return nil
}

scheduleUC := usecase.NewGenerateScheduleUseCase(exporters, usecase.WithRules(
    rules.VacationRule{},
    rules.BirthdayRule{},
    NatalFixoMae{},
    rules.WeekendHolidayRule{},
))
```

Regras novas seguem o mesmo formato: implementar `Name` + `Apply`, usar as consultas do `Builder` e entrar na posição de precedência desejada. Nenhuma regra existente precisa mudar. Cada regra pode ser testada isolada, com um `Builder` mínimo — veja os exemplos em `internal/rules/rules_test.go`.

## Pré-requisitos

-   **Go 1.22+** (roteamento nativo do `net/http`)
    
-   Dependência principal: `github.com/xuri/excelize/v2`
    
-   Cliente HTTP (`curl`, Postman, HTTP Client do GoLand) ou navegador
   
## Como Executar

### 1. Inicializar e baixar dependências

```shell
go mod init custody-calendar-api
go get [github.com/xuri/excelize/v2](https://github.com/xuri/excelize/v2)
```

### 2. Compilar e executar (recomendado no Windows 11: `./bin`)

```powershell
go build -o .\bin\api.exe .\cmd\api
.\bin\api.exe
```

### 3. Executar pelo GoLand

1.  Abra **Run Configurations → Edit Configurations...**.
    
2.  Configure **Run kind** como **Package** e **Package path** como `./cmd/api`.
    
3.  Mantenha **Working directory** na raiz do repositório (e, se desejar, saída em `./bin`).
    

### 4. Acessar a interface web

Com o servidor em execução, abra `http://localhost:8080/` (ou o endereço configurado em `SERVER_ADDR`) no navegador para usar a interface web embutida — sem necessidade de Postman para o dia a dia. Por lá, você pode ajustar os parâmetros, gerenciar as tabelas de feriados (em `dd/MM/yyyy`) e aniversários, sincronizar o ano das datas, inspecionar o JSON e exportar em **HTML** ou **`.xlsx`**.
    

### Variáveis de Ambiente

-   `SERVER_ADDR`: endereço de escuta HTTP (padrão: `:8080`).
    
-   Variáveis consumidas por `config.LoadFooterConfig()`: autor, URL do autor, e-mail, nome do repositório e URL do repositório (para preencher `FooterInfo` em `GET /`, HTML e `.xlsx`).
    

## Endpoints e Negociação de Formato

### `GET /`

Serve a interface web embutida (`index.html`) com os dados do rodapé injetados via `html/template`.

### `POST /api/v1/custody-schedules/spreadsheet`

O `GenerateScheduleUseCase` recebe um mapa de `ScheduleExporter` (`xlsx` e `html`), mantendo o núcleo desacoplado de detalhes de transporte.

Precedência para resolver o formato:

1.  **Query `?format=`** (maior prioridade): aceita `xlsx` ou `html`. Qualquer valor inválido (ex.: `?format=pdf`) retorna **`400 Bad Request`**.
    
2.  **Header `X-Export-Format`**: usado se `?format=` for omitido; também valida estritamente (`xlsx` ou `html`).
    
3.  **Header `Accept`** (fallback): se pedir `text/html` com prioridade maior ou igual a `xlsx` (evitando falso positivo com `*/*`), retorna `html`; caso contrário, assume `xlsx`.
    

#### Exemplo de Payload (`payload-2027.json`)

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
    { "date": "2027-02-09", "name": "Carnaval" },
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

#### Exemplos com `curl`

```shell
# Excel (.xlsx - padrão)
curl -X POST http://localhost:8080/api/v1/custody-schedules/spreadsheet \
  -H "Content-Type: application/json" \
  -d @payload-2027.json \
  -o agenda-2027.xlsx

# HTML interativo (com modo claro/escuro e filtros)
curl -X POST "http://localhost:8080/api/v1/custody-schedules/spreadsheet?format=html" \
  -H "Content-Type: application/json" \
  -d @payload-2027.json \
  -o agenda-2027.html
```

## Testes

```shell
go test -race ./...
```

A suíte inclui o teste de fronteiras de 2027 (`TestGenerate2027Boundaries`, em `internal/usecase`), que garante que nenhum fim de semana do ano fica sem responsável, e testes unitários isolados das regras em `internal/rules/rules_test.go` (paridade do Natal e agrupamento de feriados de vários dias na alternância).