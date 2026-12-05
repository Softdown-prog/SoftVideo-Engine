# Fase 3B — fila local de renderização

POST /v1/jobs recebe diretamente o projeto JSON v1 e devolve 202 e ID.
GET /v1/jobs/{id} consulta estado (queued, running, succeeded, failed, cancelled).
POST /v1/jobs/{id}/cancel cancela tarefas pendentes ou em execução.
GET /v1/jobs/{id}/output baixa MP4 concluído, com suporte a Range.

Um worker FIFO por processo, no máximo 16 tarefas ativas e 128 registros totais. Estados são persistidos em arquivos JSON com substituição atômica. Tarefas enfileiradas sobrevivem ao reinício; tarefas em execução interrompidas são marcadas failed, não retomadas automaticamente. Use uma única instância por diretório. SOFTVIDEO_JOBS_DIR configura a raiz (data/jobs por padrão).

Limitações: sem percentual de progresso, áudio, quotas de disco, limpeza de jobs históricos, lock entre processos, recuperação de temporários após encerramento abrupto ou autenticação. API somente local; não publicar antes do isolamento e segurança. A CLI direta não participa da fila. A persistência não garante recuperação após perda física de disco ou energia. Testes de API e fila usam renderer de teste; o motor real mantém teste FFmpeg independente.
