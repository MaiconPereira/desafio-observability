# Desafio OTEL - Clima por CEP

Desenvolver um sistema distribuído em Go composto por dois microsserviços (Serviço A e Serviço B) que cooperam para consultar o clima de uma cidade baseada no CEP. O diferencial deste desafio é a implementação de Observabilidade utilizando OpenTelemetry (OTEL) e Zipkin para realizar o rastreamento distribuído das requisições.

## Arquitetura

- Serviço A (Input): recebe a requisição do usuário, valida o CEP e encaminha para o Serviço B.
- Serviço B (Orquestração): recebe o CEP, identifica a cidade, consulta a temperatura e realiza as conversões.
- OTEL Collector + Zipkin: recebe os spans dos serviços e permite visualizar o trace distribuído.

## Requisitos Técnicos

### Serviço A

Endpoint via HTTP:

- `POST /temperatures`
- `POST /weather` também é aceito como alias.

Payload:

```json
{ "cep": "29902555" }
```

Validação:

- O CEP deve ser recebido como string.
- O CEP deve conter exatamente 8 dígitos.
- CEP inválido retorna HTTP `422` com a mensagem `invalid zipcode`.
- CEP válido é encaminhado para o Serviço B via HTTP em `GET /temperatures/{cep}`.

### Serviço B

- Recebe um CEP válido de 8 dígitos.
- Consulta o ViaCEP para obter a cidade.
- Consulta a WeatherAPI para obter a temperatura atual.
- Retorna Celsius, Fahrenheit e Kelvin.

Resposta de sucesso:

```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

Erros:

- HTTP `422`: `invalid zipcode`
- HTTP `404`: `can not find zipcode`

## Observabilidade

Os serviços usam OpenTelemetry com:

- Instrumentação automática das rotas HTTP com `otelhttp`.
- Propagação de contexto do Serviço A para o Serviço B.
- Instrumentação automática das chamadas HTTP externas.
- Spans manuais no Serviço B:
  - `Busca de CEP - ViaCEP`
  - `Busca de Temperatura - WeatherAPI`

O OTEL Collector recebe traces via OTLP/gRPC e exporta para o Zipkin.

## Como Executar

Crie uma conta gratuita na WeatherAPI, copie o exemplo de ambiente e preencha a chave no arquivo `app.env`:

```bash
cp app.env.example app.env
```

```env
WEATHER_API_KEY=sua_chave_weatherapi
```

Sem essa chave, a aplicação sobe normalmente, mas as consultas de temperatura retornam HTTP `500` porque o Serviço B não consegue chamar a WeatherAPI.

Suba o ambiente:

```bash
docker compose up --build
```

Se você alterar o `app.env` depois de já ter subido os containers, recrie o Serviço B:

```bash
docker compose up -d --force-recreate service-b
```

Faça uma requisição no Serviço A:

```bash
curl -X POST http://localhost:8080/temperatures \
  -H "Content-Type: application/json" \
  -d '{"cep":"29902555"}'
```

Teste um CEP inválido:

```bash
curl -X POST http://localhost:8080/temperatures \
  -H "Content-Type: application/json" \
  -d '{"cep":"123"}'
```

Também é possível testar o Serviço B diretamente:

```bash
curl http://localhost:8081/temperatures/29902555
```

Health checks:

```bash
curl http://localhost:8080/health-check
curl http://localhost:8081/health-check
```

O arquivo `test.http` contém exemplos prontos para executar no editor.

## Zipkin

Acesse:

```text
http://localhost:9411
```

No Zipkin:

1. Clique em `Run Query`.
2. Procure traces dos serviços `service-a` e `service-b`.
3. Abra um trace para visualizar o fluxo completo da requisição e os spans das chamadas externas.

## Desenvolvimento Local

Rodar testes:

```bash
go test ./...
```

Rodar os serviços fora do Docker exige um OTEL Collector acessível e a variável `WEATHER_API_KEY`.
