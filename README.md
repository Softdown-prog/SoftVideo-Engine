# SoftVideo Engine

Motor audiovisual headless para agentes de IA. Sem editor gráfico: a edição manual permanece no CapCut.

## MVP
- Contrato JSON de linha do tempo e validação determinística.
- API local para validar projetos e consultar saúde.
- Importação de mídia por streaming, persistência local e análise FFprobe: [guia](docs/MEDIA.md).
- Renderização MP4 H.264 local: [guia](docs/RENDER.md).
- Fila persistente, status, cancelamento e download pela API local: [guia](docs/JOBS.md).
- Molduras coloridas e textos por clipe: [guia](docs/STYLE.md).
- Som original, volume e trilha opcional: [guia](docs/AUDIO.md).
- Fade-in, fade-out e passagem por preto: [guia](docs/TRANSITIONS.md).
- Dissolução cruzada de vídeo e áudio: [guia](docs/CROSSFADE.md).
- Zoom e movimentos de câmera digitais: [guia](docs/MOTION.md).
- Legendas temporizadas por clipe: [guia](docs/CAPTIONS.md).
- Revisão por quadros JPEG de renders concluídos: [guia](docs/REVIEW.md).
- Detecção de preto, congelamento e silêncio: [guia](docs/QUALITY.md).
- Mosaicos JPEG de até 12 quadros: [guia](docs/SHEET.md).
- Prévias MP4 compactas: [guia](docs/PREVIEW.md).
- Ponte MCP local via stdio: [guia](docs/MCP.md).
- MCP com imagens JPEG de quadros/mosaicos e análise de qualidade: [guia](docs/MCP.md).
- Autenticação por token e acesso REST HTTPS configurável: [guia](docs/SECURITY.md).
- Teste de ponta a ponta MCP + API HTTPS + FFmpeg: [guia](docs/INTEGRATION.md).
- Captura local de jogos com Playwright/Chromium: [guia](docs/CAPTURE.md).
- Captura com importação e submissão automática de render: [guia](docs/CAPTURE_PIPELINE.md).
- Captura experimental por relógio virtual a 30 FPS: [guia](docs/FIXED_CAPTURE.md).
- Preparação Docker do motor e captura independente: [guia para Dot/Painel](docs/DOCKER.md).
- Perfis de codificação econômico, padrão e alta qualidade: [guia](docs/ENCODING.md).
- Correção de brilho, contraste, saturação e gamma por clipe: [guia](docs/COLOR.md).
- Nitidez, redução de ruído e escala por clipe: [guia](docs/DETAIL.md).
- Catálogo de cinco presets de imagem via REST/MCP: [guia](docs/IMAGE_PRESETS.md).
- Métricas de imagem amostradas via REST/MCP: [guia](docs/IMAGE_METRICS.md).
- Catálogo de 16 transições de vídeo: [guia](docs/TRANSITION_CATALOG.md).
- Presets de duração e curvas de áudio de transições: [guia](docs/TRANSITION_AUDIO.md).
- Molduras com margens independentes, bordas e alinhamento: [guia](docs/FRAME_LAYOUT.md).
- Fundos em gradiente e desfoque animado: [guia](docs/BACKGROUNDS.md).
- Logos PNG transparentes e marcas d'água: [guia](docs/OVERLAYS.md).
- Assinatura espacial automática de baixa visibilidade e verificador local: [guia](docs/WATERMARK.md).
- Templates de divulgação vertical e quadrado via REST/MCP: [guia](docs/LAYOUT_TEMPLATES.md).
- Tipografia configurável com seis fontes DejaVu: [guia](docs/TYPOGRAPHY.md).
- Legendas com modo seguro, fades e importação SRT/VTT: [guia](docs/CAPTION_BATCH.md).
- Utilitário experimental de transcrição local (sem modelo instalado): [guia](docs/TRANSCRIPTION.md).
- Velocidade, curvas de zoom e recorte estático: [guia](docs/MOTION_BATCH.md).
- Equalização, redução de ruído, loudness, ducking e efeitos sonoros: [guia](docs/AUDIO_BATCH.md).
- Catálogo de capacidades, presets de exportação e comparação visual antes/depois: [guia](docs/AGENT_TOOLS.md).
- Benchmark local de perfis de codificação e verificação audiovisual: [guia](docs/BENCHMARK.md).
- Segunda etapa de edição avançada: [roadmap](docs/ADVANCED_EDITING.md).
- Pendências: deploy somente mediante autorização, quotas, isolamento adicional, validação nos jogos e interoperabilidade MCP.

## Desenvolvimento
Go 1.24 ou superior, FFmpeg/FFprobe e fonte DejaVu Sans. `go test ./...` e `go run ./cmd/softvideo`.

## Segurança
API somente em loopback; não publicar sem autenticação, isolamento e quotas de disco. Não executar comandos arbitrários enviados por agentes. Não instalar nem publicar na VPS sem autorização específica.

Projeto em desenvolvimento; áudio é opcional.
