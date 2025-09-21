# Go Rate Limiter

Este rate limiter fornece uma opção para limitar as requisições recebidas de uma fonte durante uma determinada janela de tempo.

O limiter possui dois modos de operação:

- Limitação por IP
- Limitação por Token (enviado via header API_KEY)

As limitações e janelas de tempo são configuradas separadamente para cada tipo de rate limit.

As configurações estão no arquivo `.env.example`, e para a execução do projeto, siga os passos, executando os comandos na pasta raiz do projeto:

- Copiar os valores de `.env.example` para `.env`, utilizando o comando `cp .env.example .env`;
- Executar os containeres por meio do comando `docker compose up -d`.

O servidor responderá no endereço `http://localhost:8080`.

Utilize a rota de exemplo `http://localhost:8080/ping` para realizar os testes de limite, dadas as configurações escolhidas no arquivo `.env`.

### Modos de operação

A variável de ambiente `LIMIT_CONFIGURATION` é a que define a escolha no modo de operação, sendo:

- `LIMIT_CONFIGURATION=0` - utilização do limiter apenas por IP;
- `LIMIT_CONFIGURATION=1` - utilização do limiter por token (enviado pelo header `API_KEY`)

Note que há um fallback para a execução por token, dado que, mesmo que seja escolhida esta opção, a limitação de requisições será feita por IP caso o header `API_KEY` não seja fornecido ou esteja vazio.
