# Fase 5D — prévia MP4

GET /v1/jobs/{id}/preview?at_ms=0&duration_ms=10000&max_edge=360 retorna uma prévia de um vídeo já concluído. at_ms e duration_ms são obrigatórios. Duração solicitada de 250 a 30000 ms; max_edge par de 128 a 480 pixels (padrão 360). O trecho termina no fim do vídeo se a duração solicitada ultrapassar o material disponível.

O motor preserva a proporção, exporta H.264 yuv420p a 15 FPS com CRF 30, taxa de vídeo limitada pelo VBV a 700 kb/s, áudio AAC estéreo de 64 kb/s quando presente e faststart. O FPS reduzido serve apenas para revisão: não altera o arquivo original. A prévia usa um arquivo temporário removido ao terminar, limite de saída de 8 MiB (FFmpeg aplica limite aproximado, o motor rejeita arquivos acima dele), timeout de 60 segundos, e confere a duração do vídeo gerado. Não persiste a prévia nem recebe caminhos do cliente.

Compartilha uma vaga com miniaturas, mosaicos e análise de qualidade, mas pode coexistir com a fila de renderização. Respostas: 400 parâmetros inválidos, 404 job desconhecido, 409 job não concluído, 422 posição sem vídeo, 429 revisão ocupada, 500 falha interna. Trechos muito próximos do último quadro podem falhar devido à quantização de 15 FPS. Não há cache, streaming progressivo ou suporte a Range para essa rota. Desempenho na VPS ainda não medido.
