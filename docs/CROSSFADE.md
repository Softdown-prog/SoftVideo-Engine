# Fase 4D — dissolução cruzada

Campo opcional crossfade_ms em cada clipe a partir do segundo: sobrepõe o final da cena anterior ao início da cena atual. Zero significa corte direto. Os fades individuais continuam disponíveis.

Exemplo: dois clipes de 5000 ms com crossfade_ms=500 no segundo resultam em 9500 ms de vídeo, com 500 ms de mistura visual e sonora. A trilha global é aplicada depois da composição e não sofre crossfade.

Limites iniciais conservadores: até oito clipes, 120 segundos somados antes das sobreposições, 2073600 pixels (1080x1920 ou 1920x1080), transições de até 10 s estritamente menores que ambos os clipes. Sobreposições adjacentes não podem ocupar a cena inteira. Duração de clipes e transições devem equivaler a números inteiros de quadros (a 30 FPS, use múltiplos de 100 ms). A contagem de quadros de cada intermediário e do resultado é conferida; fontes curtas são rejeitadas.

A composição usa decodificação limitada por entrada, dois threads de filtro e codificação e uma fila serial. Há uma segunda codificação do vídeo e uso de arquivos temporários; desempenho em Full HD na VPS ainda não medido. Projetos sem crossfade mantêm o caminho original por concatenação. A fase 10A amplia os efeitos de vídeo: veja TRANSITION_CATALOG.md. Zoom de transição permanece pendente.
