# Fase 6A — ponte MCP local

Inicie a API SoftVideo Engine (go run ./cmd/softvideo) e compile a ponte com go build -o softvideo-mcp ./cmd/softvideo-mcp. Configure o cliente MCP local para executar o binário softvideo-mcp via stdio. Exemplo de configuração genérica (ajuste o caminho absoluto):

```json
{"mcpServers":{"softvideo":{"command":"/caminho/softvideo-mcp","args":[]}}}
```

A ponte negocia explicitamente a revisão MCP 2025-06-18, usa JSON-RPC delimitado por linhas e implementa initialize, notifications/initialized, ping, tools/list e tools/call. O cliente precisa aceitar essa revisão. Ferramentas: health, validate_project, submit_render, get_render, cancel_render, get_media, get_frame, get_sheet, get_quality, get_image_presets, get_image_metrics, get_transition_presets, get_layout_templates, parse_subtitles, get_capabilities, get_export_presets, compare_renders. Projetos usam o mesmo contrato Go v1, validação semântica e fila REST. Os resultados JSON da API são devolvidos como conteúdo textual MCP; erros de execução usam isError.

A ponte não executa FFmpeg diretamente, não cria uma segunda fila, não aceita URLs, caminhos ou comandos arbitrários. Destino padrão 127.0.0.1:8080 ou origem HTTPS configurada pelo operador (veja SECURITY.md), sem proxy de ambiente ou redirecionamentos HTTP, timeout de 10 segundos para operações comuns e de 25/65/100 segundos para quadro/mosaico/qualidade, limite de 2 MiB por mensagem de entrada e retorno bruto da API e processamento sequencial. IDs de consulta devem ser 32 dígitos hexadecimais minúsculos. Mídia deve ser importada pela REST previamente.

Escopo inicial: somente stdio para cliente local confiável; não é servidor MCP remoto, inclui autenticação REST opcional por token, mas não autorização multiusuário, recursos MCP, notificações de progresso, cancelamento concorrente de chamadas RPC ou transferência de vídeos completos. O cancelamento de jobs é uma ferramenta explícita. Não expor a API na rede antes dos requisitos de SECURITY.md. Testes cobrem o protocolo, encaminhamento HTTP e integração com o motor real via HTTPS de teste (veja INTEGRATION.md); interoperabilidade com clientes reais/Inspector ainda pendente. Referência: https://modelcontextprotocol.io/specification/2025-06-18

## Fase 6B — revisão visual

get_frame aceita id, at_ms obrigatório (inclusive zero), max_edge opcional de 64 a 640. get_sheet aceita id, at_ms (lista de 2 a 12 tempos estritamente crescentes), max_edge de 64 a 320 e columns de 1 a 4. Ambas retornam conteúdo MCP do tipo image (JPEG em base64), acompanhado de texto com as posições solicitadas. O mosaico segue ordem de leitura por linhas. O limite de 2 MiB do JPEG bruto implica até aproximadamente 2,67 MiB em base64. get_quality aceita id e devolve relatório JSON textual. Os recursos compartilham a vaga de revisão da API. Não há upload ou download de MP4 pelo MCP; utilize a API REST. Testes de encaminhamento, validação, imagens e limites de resposta foram adicionados.

## Fase 9D — presets de imagem

get_image_presets recebe argumentos vazios e consulta o catálogo REST; copie settings para um clipe e ajuste antes de enviar. Veja IMAGE_PRESETS.md. Não cria jobs.

## Fase 9E — métricas de imagem

get_image_metrics aceita id e at_ms (1–8 tempos crescentes), retorna JSON de luma, contraste e gradiente. Timeout MCP 65 s. Veja IMAGE_METRICS.md; compare renders equivalentes, sem score universal.

## Fase 10C — transições sonoras

get_transition_presets recebe argumentos vazios e retorna sugestões de duração e curva de áudio. Veja TRANSITION_AUDIO.md.

## Fase 11D — templates de divulgação

get_layout_templates recebe argumentos vazios e retorna três modelos com settings editáveis, sugestões de título/CTA e áreas seguras indicativas. Veja LAYOUT_TEMPLATES.md.

parse_subtitles: texto SRT/VTT simples, retorna cues editáveis; requer token de escrita. Veja CAPTION_BATCH.md.

## Fase 14

get_capabilities, get_export_presets e compare_renders: veja AGENT_TOOLS.md.
