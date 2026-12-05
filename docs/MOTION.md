# Fase 4E — zoom e movimento

Campos opcionais por clipe:
- zoom_from: escala inicial de 100 a 200%; zero/ausente = 100%.
- zoom_to: escala final de 100 a 200%; zero/ausente = escala inicial.
- pan_x e pan_y: de -100 a 100, deslocamento final a partir do centro. Valores positivos movem a janela de visualização para direita/baixo; negativos para esquerda/cima.

Exemplo: zoom_from=100, zoom_to=150, pan_x=40, pan_y=-20. O movimento é linear ao longo do clipe e limitado à área disponível. Para movimento lateral com zoom fixo, use zoom_from=150, zoom_to=150. Pan sem zoom é rejeitado.

A imagem interna já ajustada à proporção é ampliada, incluindo eventual preenchimento interno. A margem externa e as legendas permanecem estáveis. Um vídeo horizontal em formato vertical pode ampliar primeiro parte do preenchimento, sem alterar a proporção. A ampliação recorta a imagem e pode reduzir nitidez; não é super-resolução nem movimento real da câmera do jogo.

O motor limita projetos com movimento a 2073600 pixels, usa o FPS configurado e um quadro por quadro de entrada normalizado. Projetos sem movimento mantêm o filtro anterior. Curvas de aceleração, recorte estático e reenquadramento disponíveis no lote 2 (MOTION_BATCH.md). Não há keyframes múltiplos, tracking ou interpolação óptica. Desempenho Full HD na VPS ainda não medido.
