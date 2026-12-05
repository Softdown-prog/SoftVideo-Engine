# Renderização — fase 3A

Primeiro núcleo local, sem API de renderização nem fila persistente nesta etapa.

Importe os arquivos pela API de mídia; use os IDs em um projeto JSON v1. Execute:

`go run ./cmd/softvideo-render project.json output.mp4`

O motor corta e concatena clipes, preserva a proporção com barras pretas, normaliza FPS e exporta MP4 H.264. Exemplo vertical: width 1080, height 1920, fps 30. Usa até dois threads de codificação por processo, trabalha em arquivos temporários e publica o resultado ao concluir. Cancelamento por sinal e limite de duas horas.

Limitações: saída sem áudio, sem moldura personalizada ou legendas; não interpola quadros nem acelera captura real. Sem fila persistente, controle de concorrência entre processos, quota de disco, autenticação ou sandbox. Não expor remotamente. O caminho de saída é fornecido pelo operador local, não por uma API pública. Clipes fora da duração real ainda precisam de validação. A fase 3B deverá implementar fila, status e cancelamento pela API.
