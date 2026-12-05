# SoftVideo Engine

Motor audiovisual headless para agentes de IA. Sem editor gráfico: a edição manual permanece no CapCut.

## Objetivo
Produzir vídeos reproduzíveis a partir de mídia real e projetos JSON, com API REST, futura interface MCP, prévias e renderização FFmpeg.

## MVP
- Contrato JSON de linha do tempo e validação determinística.
- API local para validar projetos e consultar saúde.
- Próxima etapa: armazenamento de mídia, fila persistente, FFprobe e renderização MP4.
- Captura Playwright e MCP em etapas posteriores.

## Segurança
Não executar comandos arbitrários fornecidos por agentes. Usar argumentos FFmpeg tipados, mídia local identificada por ID, diretórios isolados e limites de recursos. Não expor a API sem autenticação. Não instalar nem publicar na VPS sem autorização específica.

## Desenvolvimento
Go 1.24 ou superior. `go test ./...` e `go run ./cmd/softvideo`.

Projeto em desenvolvimento; nenhuma capacidade de renderização está disponível nesta primeira etapa.
