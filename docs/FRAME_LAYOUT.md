# Fase 11A — molduras e posicionamento

Campos opcionais no projeto v1, compartilhados por todos os clipes:
- margin_top, margin_right, margin_bottom, margin_left: pixels pares de 0 a 1024.
- border_width: espessura uniforme par de 0 a 64 pixels, dentro da composição mas fora da área de vídeo.
- border_color: RGB hexadecimal de seis dígitos sem #; exige border_width positivo. Branco por padrão.
- align_x: left, center, right; omitido/ vazio = center.
- align_y: top, center, bottom; omitido/ vazio = center.
- background: cor do canvas e do preenchimento interno, como na fase 4A.

Não combine o campo margin legado com os campos de layout avançado. Quando todos os novos campos estiverem omitidos/zero/vazios, o filtro antigo é mantido. Os quatro lados reservam espaço exterior à borda, e a borda envolve o viewport retangular (incluindo eventual letterbox), não necessariamente o contorno exato do vídeo. A área interna precisa ter ao menos 2x2 pixels. A imagem é ajustada proporcionalmente sem crop por padrão, e alinhada no viewport. O zoom existente continua opcional, pode recortar a composição interna, mas nunca move a borda. Legendas mantêm sua posição no canvas e não possuem garantia de área segura nesta fase.

Exemplo vertical: {"version":1,"width":1080,"height":1920,"fps":30,"background":"152030","margin_top":360,"margin_bottom":480,"margin_left":24,"margin_right":24,"border_width":4,"border_color":"E6C070","align_y":"center","clips":[{"media_id":"ID_IMPORTADO","duration_ms":5000}]}.

REST, CLI e MCP compartilham validação. Testes de geometria, parâmetros, compatibilidade, filtros e render FFmpeg verificam alinhamento, borda, fundo e zoom. A fase 11B oferece gradiente e blur exterior ao viewport: veja BACKGROUNDS.md. Overlays e áreas seguras automáticas permanecem pendentes. Avaliação com HUD real e benchmark VPS pendentes; nenhum deploy.
