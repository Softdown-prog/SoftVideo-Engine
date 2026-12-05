# Fase 6A — ponte MCP local

Inicie a API SoftVideo Engine (go run ./cmd/softvideo) e compile a ponte com go build -o softvideo-mcp ./cmd/softvideo-mcp. Configure o cliente MCP local para executar o binário softvideo-mcp via stdio. Exemplo de configuração genérica (ajuste o caminho absoluto):

```json
{"mcpServers":{"softvideo":{"command":"/caminho/softvideo-mcp","args":[]}}}
```

A ponte negocia explicitamente a revisão MCP 2025-06-18, usa JSON-RPC delimitado por linhas e implementa initialize, notifications/initialized, ping, tools/list e tools/call. O cliente precisa aceitar essa revisão. Ferramentas: health, validate_project, submit_render, get_render, cancel_render, get_media. Projetos usam o mesmo contrato Go v1, validação semântica e fila REST. Os resultados JSON da API são devolvidos como conteúdo textual MCP; erros de execução usam isError.

A ponte não executa FFmpeg diretamente, não cria uma segunda fila, não aceita URLs, caminhos ou comandos arbitrários. Destino fixo 127.0.0.1:8080, sem proxy de ambiente ou redirecionamentos HTTP, timeout de 10 segundos por requisição, limite de 2 MiB por mensagem/retorno da API e processamento sequencial. IDs de consulta devem ser 32 dígitos hexadecimais minúsculos. Mídia deve ser importada pela REST previamente.

Escopo inicial: somente stdio para cliente local confiável; não é servidor MCP remoto, não inclui autenticação, autorização multiusuário, recursos MCP, notificações de progresso, cancelamento concorrente de chamadas RPC ou transferência de mídia. O cancelamento de jobs é uma ferramenta explícita. Não expor a API na rede. Testes cobrem o protocolo e encaminhamento HTTP com backend de teste; interoperabilidade com clientes reais/Inspector e integração de imagens de revisão ainda pendentes. Referência: https://modelcontextprotocol.io/specification/2025-06-18
