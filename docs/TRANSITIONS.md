# Fase 4C — fades

Campos opcionais por clipe, em milissegundos:

- fade_in_ms: entrada a partir do preto e silêncio.
- fade_out_ms: saída para preto e silêncio.

Cada duração pode variar de 0 a 10000 ms. A soma não pode exceder duration_ms. Zero ou ausente desabilita o efeito. Os fades de vídeo são aplicados depois de molduras e textos. O som original acompanha o efeito quando habilitado; a trilha sonora global permanece contínua. A duração nominal não muda.

Para uma passagem por preto entre duas cenas, configure fade_out_ms na primeira e fade_in_ms na seguinte. Não há sobreposição de cenas (dissolução cruzada/xfade), transições de movimento ou fade da trilha global nesta etapa. Clipes com duração real menor que a solicitada podem não completar o fade de saída. Projetos sem esses campos preservam o comportamento anterior.
