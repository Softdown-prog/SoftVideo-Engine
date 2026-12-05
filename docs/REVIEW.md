# Fase 5A — revisão por quadros

GET /v1/jobs/{id}/frame?at_ms=5000&max_edge=480 retorna um JPEG de um vídeo concluído. at_ms é obrigatório, em milissegundos a partir do início do resultado final; max_edge é opcional (480 por padrão, entre 64 e 640). A proporção é preservada com dimensões pares. O quadro retornado é o primeiro disponível na posição de busca ou depois dela, limitado à precisão do vídeo.

Somente IDs de jobs concluídos são aceitos; nenhum caminho de arquivo é recebido do cliente. Respostas: 400 parâmetros inválidos, 404 job inexistente, 409 job não concluído, 422 nenhum quadro na posição, 429 outra extração ativa, 500 falha interna. A extração usa um thread de decodificação/filtro/codificação, tempo máximo de 20 segundos e saída em memória limitada a 2 MiB. Não grava imagens no disco.

Uma extração simultânea por instância, independente da fila de renderização; pode coexistir com uma renderização. A análise de quadros pretos/congelados e silêncio está descrita em QUALITY.md e compartilha a vaga de revisão. Mosaicos de quadros estão descritos em SHEET.md e compartilham a mesma vaga. Prévias MP4 estão descritas em PREVIEW.md e compartilham a mesma vaga. Ainda não há cache. Não expor a API remotamente antes de autenticação e isolamento. Desempenho na VPS ainda não medido.
