# Fase 4B — áudio

Campos opcionais do projeto v1:

- audio_mode: original preserva o áudio de cada clipe; mute ou ausente mantém o comportamento antigo sem som original.
- original_volume: porcentagem de 1 a 200; 0/ausente usa 100%. Use mute para silenciar.
- soundtrack_id: ID de mídia de áudio previamente importada; a trilha começa no início do vídeo, sem repetição.
- soundtrack_volume: porcentagem de 1 a 200; 0/ausente usa 25%.

Clipes sem som recebem silêncio quando áudio está habilitado. O motor normaliza a saída para AAC estéreo 48 kHz e mistura a trilha com o som original, limitando picos na mistura. A trilha curta termina naturalmente; a longa é limitada à duração do áudio base. Projetos antigos sem configuração continuam sem faixa de áudio. Utilize trilhas autorizadas.

Limitações: volume global para clipes, sem fades, ducking, narração automática, looping, múltiplas trilhas, transições ou sincronização com batidas. A concatenação AAC pode introduzir pequenos desvios nos limites dos clipes. Validação de duração real e sincronização precisa ainda pendentes.

Tratamento e mixagem avançados opcionais: veja AUDIO_BATCH.md.
