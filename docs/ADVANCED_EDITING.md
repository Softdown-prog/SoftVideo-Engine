# Segunda etapa — edição audiovisual avançada

## Diretrizes

Manter Go como orquestrador e FFmpeg como motor principal. Python é opcional para processamento especializado (reconhecimento de fala, segmentação e restauração), em processo/container separado, somente depois de benchmark. Não introduzir GPU ou modelos pesados como requisito da VPS de 4 vCPU/4 GB. A captura e a codificação permanecem separadas quando possível. Sem publicação ou alteração da VPS nesta etapa.

Preservar o contrato JSON v1 e o comportamento de projetos existentes: campos novos opcionais, defaults neutros, validação semântica e limites de custo. Nenhum agente pode fornecer expressões FFmpeg, comandos shell, fontes/caminhos arbitrários ou URLs. Catálogos fechados, parâmetros numéricos limitados e testes com imagens/vídeos reais sintéticos. Manter uma responsabilidade por arquivo, até 200 arquivos por pasta. Cada microtarefa tem teste de regressão, documentação, CI verde e atualização do catálogo.

## 9 — qualidade de imagem e codificação

- [x] 9A: perfis de codificação (econômico, padrão, alta qualidade), CRF e preset controlados; comportamento legado intacto, inclusive composição com transições. Implementado em ENCODING.md; aprovação do CI registrada por commit.
- [x] 9B: ajustes de brilho, contraste, saturação e gamma por clipe; filtros antes de molduras e legendas; testes de luminância e cor. Implementado em COLOR.md; aprovação do CI registrada por commit.
- [x] 9C: nitidez moderada, redução de ruído e métodos de escala (bicúbico, Lanczos, vizinho mais próximo para pixel art); comparar resultados sem prometer recuperar detalhes perdidos. Implementado em DETAIL.md; aprovação do CI registrada por commit.
- [x] 9D: presets neutro, gameplay/pixel art, vídeo real e cinematográfico; permitir ajustes controlados, não aplicar automaticamente. Implementado em IMAGE_PRESETS.md; aprovação do CI registrada por commit.
- [x] 9E: análise de nitidez, exposição e métricas de qualidade; amostragem limitada e comparação de antes/depois por consultas equivalentes. Implementado em IMAGE_METRICS.md; aprovação do CI registrada por commit.

## 10 — catálogo de transições

- [x] 10A: xfade com lista fechada de fade, fadeblack, fadewhite, wipeleft/right/up/down, slideleft/right/up/down. Implementado em TRANSITION_CATALOG.md; aprovação do CI registrada por commit.
- [x] 10B: transições radiais, zoom e desfoque somente se suportadas pela versão FFmpeg do Docker; limites de resolução, duração e custo. Cinco efeitos adicionais, orçamento de desfoque e smoke test Docker em TRANSITION_CATALOG.md; aprovação do CI registrada por commit.
- [x] 10C: presets de duração, curvas de áudio, testes de contagem de quadros, continuidade e composição com legendas. Implementado em TRANSITION_AUDIO.md; aprovação do CI registrada por commit.

## 11 — molduras e composição

- [x] 11A: margens independentes, bordas, paleta e posicionamento do vídeo; não encobrir o HUD por padrão. Implementado em FRAME_LAYOUT.md; aprovação do CI registrada por commit.
- [x] 11B: fundo desfocado, gradientes, layout vertical com margens reservadas para título e rodapé. Implementado em BACKGROUNDS.md; aprovação do CI registrada por commit. Ajuste automático de texto permanece na fase 12.
- [x] 11C: overlays e logos PNG importados por ID, opacidade e posição; validar tamanho, transparência e limites. Um PNG global normalizado, aplicado após transições; implementado em OVERLAYS.md; aprovação do CI registrada por commit.
- [x] 11D: templates reutilizáveis de divulgação de jogos, chamadas para ação e áreas seguras indicativas. Três modelos e recuos configuráveis para legendas em LAYOUT_TEMPLATES.md; aprovação do CI registrada por commit. Validação de interfaces reais permanece pendente.

## 12 — tipografia e legendas

- [x] 12A: catálogo de fontes instaladas/licenciadas, cor, contorno, sombra, fundo e alinhamento. Implementado em TYPOGRAPHY.md; aprovação do CI registrada por commit.
- [x] 12B: modo seguro conservador, quebra de linhas, três regiões e rejeição de textos fora do orçamento. Ver CAPTION_BATCH.md.
- [ ] 12C: implementados fades de texto, cor individual por cue (palavra isolada) e parser SRT/VTT simples. Ver CAPTION_BATCH.md. Realce de palavra dentro da frase e animações de movimento ainda pendentes.
- [ ] 12D: módulo experimental local de transcrição e testes sem modelo implementados (TRANSCRIPTION.md); benchmark, inferência real e escolha definitiva pendentes.

## 13 — movimento e áudio

- [x] 13A: velocidade por clipe, câmera lenta/aceleração, sincronização audiovisual e limites. Implementado em MOTION_BATCH.md; aprovação do CI por commit.
- [x] 13B: curvas de zoom, recorte e reenquadramento; estabilização como opção posterior. Curvas de movimento e recorte estático implementados em MOTION_BATCH.md; tracking e estabilização não implementados.
- [x] 13C: normalização de loudness, equalização, redução de ruído e ducking de trilha. Implementado em AUDIO_BATCH.md; ducking baseado em intensidade, não reconhecimento de fala. Aprovação do CI por commit.
- [x] 13D: efeitos sonoros por ID, posicionamento temporal e fades de volume. Até oito efeitos sobrepostos; ver AUDIO_BATCH.md.

## 14 — ferramentas de agente e validação

- [x] Catálogo de capacidades via REST/MCP e exemplo de timeline; ver AGENT_TOOLS.md.
- [x] Comparação visual antes/depois e seis presets de exportação 9:16/16:9/1:1, 720/1080; ver AGENT_TOOLS.md. Benchmark e homologação reais pendentes.
- [ ] Testes de trailers de Terrania e Lan House Simulator em ambiente autorizado, sem modificar gameplay; validar legibilidade de pixel art e HUD.
- [ ] Benchmark CPU/RAM/disco: procedimento reproduzível e script de operador em BENCHMARK.md; homologação da VPS, quotas, limpeza de histórico, isolamento e interoperabilidade MCP independente permanecem pendentes.

Ordem inicial: corrigir CI Docker, perfis de exportação, ajustes de imagem e catálogo de transições. Depois molduras e legendas. Recursos pesados (interpolação, super-resolução neural, restauração) são experimentais e não devem ser ativados por padrão. Aumento de resolução ou FPS não cria detalhes ou movimento reais ausentes no material original.
