# Roadmap

1. Fundação: contrato versionado, validação, API local e CI.
2. Mídia: ingestão por upload, IDs, FFprobe e armazenamento isolado.
3. Renderização: composição tipada, fila persistente, cancelamento e MP4 H.264.
4. Edição: áudio, texto, transições, zoom e formatos verticais.
5. Revisão: miniaturas, prévias, detecção de quadros pretos/congelados e silêncio.
6. MCP: ferramentas tipadas para agentes, autenticação e autorização.
7. Captura: Playwright isolado, roteiros e capturas de jogos.
8. Docker e integração com Painel: limites configuráveis, observabilidade e recuperação.

Cada etapa requer testes e documentação. Fases 1–3 implementadas; fase 4 inicial implementada (molduras, texto, áudio, fades, dissolução, movimento e legendas temporizadas); fase 5 inicial implementada (extração de quadros, análise de qualidade, mosaicos e prévias MP4). Fase 6 inicial implementada (ponte MCP via stdio, ferramentas de revisão visual, autenticação REST por token e teste integrado; cliente independente ainda pendente). Fase 7 em andamento (captura local por roteiro tipado, integração com fila de edição e modo experimental de relógio virtual, sem serviço remoto). Fase 8A preparada (Dockerfiles, Compose, healthcheck e testes de container; deploy e quotas pendentes). A aprovação do CI é registrada por commit.

## Segunda etapa

Ver [ADVANCED_EDITING.md](ADVANCED_EDITING.md): fases 9–14 de qualidade, transições, composição, tipografia, movimento, áudio e ferramentas de agente. O desenvolvimento não autoriza deploy na VPS.
