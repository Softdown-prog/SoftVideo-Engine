# Fase 5C — mosaico de revisão

GET /v1/jobs/{id}/sheet?at_ms=0,1000,2000,3000&max_edge=240&columns=2 retorna um JPEG com quadros de um vídeo concluído. Os valores de at_ms são obrigatórios, em ordem crescente, de 2 a 12 posições distintas. max_edge configura o lado da célula quadrada (64 a 320, padrão 240). columns configura 1 a 4 colunas, sem exceder o número de quadros (padrão 3 ou quantidade de quadros, se menor).

A ordem é esquerda para direita, de cima para baixo. Cada quadro mantém a proporção; células vazias e margens têm fundo escuro. Os cabeçalhos X-Frame-Timestamps-MS e X-Sheet-Columns identificam as posições solicitadas e o layout. Não são gravados rótulos na imagem. A seleção do quadro segue a mesma precisão da extração individual.

A extração é sequencial, com uma vaga compartilhada com os demais serviços de revisão, limite de 60 segundos no mosaico (20 segundos por quadro), JPEG final de até 2 MiB e sem persistência. Um quadro indisponível cancela todo o mosaico (422); 400 parâmetros inválidos, 404 job desconhecido, 409 não concluído, 429 revisão ocupada, 500 falha interna. Não aceita caminhos fornecidos pelo cliente. Não há amostragem automática ou cache. Veja PREVIEW.md para a prévia MP4. Desempenho na VPS ainda não medido.
