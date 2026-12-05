# Fase 9C — nitidez, redução de ruído e escala

Campos opcionais por clipe na timeline v1:

- sharpness: inteiro de 0 a 100 (unsharp luma 5x5, intensidade até 0,8). Zero desativa.
- denoise: inteiro de 0 a 100 (hqdn3d com forças espacial/temporal de luma e chroma limitadas). Zero desativa.
- scale_mode: vazio/omitido (escala FFmpeg legada), bicubic, lanczos ou nearest (vizinho mais próximo).

Exemplo de pixel art: {"media_id":"ID_IMPORTADO","start_ms":0,"duration_ms":5000,"scale_mode":"nearest"}. Deixe nitidez e redução de ruído em zero inicialmente. A ampliação inteira tende a preservar melhor os pixels; o ajuste proporcional pode resultar em escala fracionária. A codificação H.264 yuv420p também pode alterar bordas e cores. Nearest não pode ser combinado com zoom/pan animado nesta versão, porque zoompan usa reamostragem interna própria. Bicubic/lanczos controlam a escala inicial, não a reamostragem interna de zoompan.

Exemplo de vídeo real: {"media_id":"ID_IMPORTADO","start_ms":0,"duration_ms":5000,"denoise":25,"sharpness":20,"scale_mode":"lanczos"}. Valores são intensidades relativas do filtro, não métricas de qualidade.

Ordem: correção de cores da fonte, escala para a área interna, redução de ruído, nitidez, preenchimento/moldura, zoom quando existente, legenda e transição. A redução de ruído atua sobre a imagem já ajustada ao tamanho de saída; não é restauração da fonte. O modo omitido e intensidades zero preservam o filtro legado. Novas opções limitadas a 2073600 pixels de saída; entrada e custo real de decodificação não são limitados por essa regra. Não são super-resolução neural nem garantia de recuperação de detalhes. Redução de ruído excessiva pode apagar textura e introduzir rastros; nitidez excessiva pode criar halos. REST, CLI e MCP anunciam/validam os mesmos campos. Testes com FFmpeg e pixels sintéticos cobrem escala, bordas e redução de ruído. Benchmark e avaliação nos jogos reais pendentes.
