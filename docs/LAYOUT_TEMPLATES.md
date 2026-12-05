# Fase 11D — templates de divulgação

GET /v1/presets/layout ou MCP get_layout_templates (argumentos vazios) retorna catálogo versionado de três templates, fragmentos settings de projeto, safe_area, sugestões title/cta e image_preset_id. O catálogo não cria jobs e pode ser consultado com token somente leitura.

| ID | Resolução | Estilo | Safe area (x, y, largura, altura em px) |
| --- | --- | --- | --- |
| vertical_retro_720 | 720x1280 | Sólido, pixel art | 80, 144, 560, 880 |
| vertical_cinematic_1080 | 1080x1920 | Gradiente, alta qualidade | 120, 216, 840, 1320 |
| square_gameplay_1080 | 1080x1080 | Sólido, gameplay | 64, 64, 952, 936 |

Os modelos verticais são pontos de partida para Shorts, Reels, TikTok, Facebook Reels e Kwai; quadrado para feed. As áreas seguras são recomendações internas de composição, não medidas oficiais das plataformas nem garantia contra sobreposição da interface. Revise o resultado no dispositivo e plataforma de destino. O viewport e sua borda cabem dentro da área sugerida. Use textos curtos; fontes e textos longos podem exceder a área. Não há detecção automática de HUD ou ajuste automático de texto ainda.

O agente copia settings para o projeto, inclusive zeros que limpam configuração anterior, preserva version/clips/áudio e valida. Copie os controles de imagem do catálogo indicado por image_preset_id para os clipes apenas se desejado. Título e CTA são sugestões, não textos incorporados automaticamente: crie duas captions temporizadas de posições top/bottom, com os tamanhos sugeridos e intervalos válidos no clipe. Não combine com caption legada no mesmo clipe. Exemplo: {"text":"TERRANIA","start_ms":0,"end_ms":5000,"position":"top","size":32} e {"text":"Jogue no navegador","start_ms":0,"end_ms":5000,"position":"bottom","size":24}. Substitua textos e duração pelos reais. A CTA e o título seguem fades/transições como outras legendas.

Novos campos opcionais caption_top_inset e caption_bottom_inset em pixels de 0 a 1024 ajustam a posição vertical de todas as legendas no canvas. Zero/omitido preserva o recuo legado de 5%. Valores positivos precisam caber no canvas; recuos não são um mecanismo de medida de texto. A posição horizontal continua centralizada. Se alterar resolução, dimensões do logo, duração ou FPS, valide novamente todos os limites. O catálogo não resolve IDs de preset durante renderização. A composição é armazenada como valores concretos.

Testes verificam fragmentos JSON, áreas reservadas, parâmetros, autenticação REST/MCP e render de cada template com título e CTA, usando material sintético. Avaliação nos jogos reais, benchmark VPS, interfaces sociais atuais, fontes e quebra de texto avançadas permanecem pendentes. Nenhum deploy.
