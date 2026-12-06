# Fase 6D — teste integrado

O teste TestIntegratedMCP em internal/mcp/integration_test.go integra a ponte MCP stdio (sessão JSON-RPC por pipes) à API real em um servidor HTTPS de teste. Usa um certificado de teste confiável apenas dentro da fixture, tokens de teste, diretórios temporários, FFmpeg/FFprobe e a fila real.

Fluxo: gerar vídeo sintético com áudio, importar pela REST, negociar MCP, listar dezessete ferramentas, consultar saúde e mídia, validar e submeter timeline vertical com legenda, consultar job até concluir, extrair JPEG e mosaico pelo MCP, consultar qualidade, comparar dois renders, consultar capacidades e exportação, verificar acesso somente leitura e download MP4 pela REST com FFprobe, gerar prévia. Não usa serviço externo nem altera a VPS. Executado pela suíte go test -race ./... no CI.

Para rodar isoladamente: go test -race ./internal/mcp -run '^TestIntegratedMCP$' -v

O teste não substitui interoperabilidade com um cliente MCP independente (por exemplo Inspector), teste do executável como subprocesso, benchmark de carga, isolamento de processos, quotas ou validação na VPS. A captura Playwright é a próxima fase.
