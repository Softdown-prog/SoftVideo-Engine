# SoftVideo Engine

Motor audiovisual headless para agentes de IA. Sem editor gráfico: a edição manual permanece no CapCut.

## MVP
- Contrato JSON de linha do tempo e validação determinística.
- API local para validar projetos e consultar saúde.
- Importação de mídia por streaming, persistência local e análise FFprobe: [guia](docs/MEDIA.md).
- Próximos passos: fila persistente, renderização MP4, edição, captura Playwright e MCP.

## Desenvolvimento
Go 1.24 ou superior, FFmpeg/FFprobe. `go test ./...` e `go run ./cmd/softvideo`.

## Segurança
API somente em loopback; não publicar sem autenticação, isolamento e quotas de disco. Não executar comandos arbitrários enviados por agentes. Não instalar nem publicar na VPS sem autorização específica.

Projeto em desenvolvimento; ainda não renderiza vídeos.
