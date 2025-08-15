# Rate Limiter em Go

Um rate limiter simples e eficiente desenvolvido em Go, capaz de limitar requisições baseado em endereço IP ou token de acesso.

## Funcionalidades

- **Rate Limiting por IP**: Limita requisições por endereço IP
- **Rate Limiting por Token**: Limita requisições por token de acesso (header `API_KEY`)
- **Prioridade de Token**: Configurações de token se sobrepõem às de IP
- **Middleware Chi**: Fácil integração com servidores web
- **Storage Redis**: Persistência de dados de rate limiting
- **Configurável**: Todas as configurações via variáveis de ambiente

## Como Funciona

### Rate Limiting por IP

1. Cada requisição é identificada pelo endereço IP do cliente
2. O sistema conta as requisições por IP em janelas de 1 segundo
3. Quando o limite é excedido, o IP é bloqueado pelo tempo configurado
4. Durante o bloqueio, todas as requisições retornam HTTP 429

### Rate Limiting por Token

1. Tokens são extraídos do header `API_KEY`
2. Suporta formato `API_KEY: <token>` ou apenas `<token>`
3. Tokens têm limites independentes dos IPs
4. Quando um token é fornecido, ele se sobrepõe à limitação por IP

### Prioridade

- Se um token é fornecido, suas configurações são usadas
- Se não há token, as configurações de IP são aplicadas
- Tokens permitem bypass de limitações de IP mais restritivas

## Configuração

### Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto:

```bash
# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Rate Limiter Configuration
RATE_LIMIT_IP_REQUESTS_PER_SECOND=5
RATE_LIMIT_IP_BLOCK_DURATION_SECONDS=300
RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND=100
RATE_LIMIT_TOKEN_BLOCK_DURATION_SECONDS=300

# Server Configuration
SERVER_PORT=8080
```

### Configurações Padrão

- **IP**: 5 requisições por segundo, bloqueio por 5 minutos
- **Token**: 100 requisições por segundo, bloqueio por 5 minutos
- **Porta**: 8080

## Uso

### 1. Iniciar Redis

```bash
docker-compose up -d
```

### 2. Executar a Aplicação

```bash
go run cmd/server/main.go
```

### 3. Testar Endpoints

#### Health Check (sem rate limiting)

```bash
curl http://localhost:8080/health
```

#### Teste com Rate Limiting

```bash
# Teste por IP (5 req/s)
curl http://localhost:8080/test

# Teste com token (100 req/s)
curl -H "API_KEY: your-token-here" http://localhost:8080/test
```

## Headers de Resposta

### Sucesso (200)

```
X-RateLimit-Remaining: 4
X-RateLimit-Reset: 2024-01-01T12:00:01Z
```

### Rate Limit Excedido (429)

```json
{
  "error": "Rate limit exceeded",
  "message": "you have reached the maximum number of requests or actions allowed within a certain time frame",
  "retry_after": 300
}
```

## Estrutura do Projeto

```
rate-limiter/
├── cmd/server/          # Ponto de entrada da aplicação
├── config/              # Configuração e variáveis de ambiente
├── internal/
│   ├── handlers/        # Handlers HTTP
│   ├── limiter/         # Lógica principal do rate limiter
│   ├── middleware/      # Middleware para Chi
│   └── storage/         # Interface e implementação Redis
├── tests/               # Testes automatizados
├── docker-compose.yml   # Redis para desenvolvimento
└── README.md
```

## Testes

Execute os testes automatizados:

```bash
go test ./tests/...
```

### Cobertura dos Testes

- Limitação por IP
- Limitação por Token
- Prioridade de Token sobre IP
- Duração de bloqueio
- Extração de IP de diferentes headers
- Extração de API Key

## Desenvolvimento

### Dependências

```bash
go mod tidy
go mod download
```

### Build

```bash
go build -o bin/server cmd/server/main.go
```

## Docker

### Desenvolvimento

```bash
# Subir Redis
docker-compose up -d

# Executar aplicação
go run cmd/server/main.go
```

## Exemplos de Uso

### Limitação por IP

- Configuração: 5 requisições por segundo por IP
- Se o IP 192.168.1.1 enviar 6 requisições em 1 segundo, a 6ª será bloqueada
- Bloqueio dura 5 minutos (configurável)

### Limitação por Token

- Configuração: 100 requisições por segundo por token
- Se um token abc123 enviar 101 requisições em 1 segundo, a 101ª será bloqueada
- Bloqueio dura 5 minutos (configurável)

### Prioridade de Token

- IP limitado a 5 req/s, token permite 100 req/s
- Com token válido, o cliente pode fazer 100 req/s mesmo que o IP esteja limitado

## Headers Suportados

### IP Address

- `X-Forwarded-For`: Para proxies
- `X-Real-IP`: Para load balancers
- `RemoteAddr`: Endereço direto do cliente

### API Key

- `API_KEY: <token>`: Formato com prefixo
- `API_KEY: <token>`: Formato direto

## Performance

- **Latência**: < 1ms para verificações de rate limit
- **Throughput**: Suporta milhares de requisições por segundo
- **Memória**: Uso eficiente com limpeza automática de chaves expiradas
- **Concorrência**: Thread-safe para múltiplas goroutines

## Licença

MIT License
