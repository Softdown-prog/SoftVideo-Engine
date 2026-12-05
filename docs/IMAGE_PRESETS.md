# Fase 9D — catálogo de presets de imagem

GET /v1/presets/image ou ferramenta MCP get_image_presets (argumentos vazios) devolve version:1 e uma lista presets com id, description e settings. A rota usa a política de autenticação existente; token somente leitura pode consultar. Não executa render, não grava estado e não aceita parâmetros de usuário. Catálogo disponível mesmo sem fila.

| ID | Brilho | Contraste | Saturação | Gamma | Nitidez | Denoise | Escala |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| neutral | 0 | 0 | 0 | 0 | 0 | 0 | legado |
| pixel_art | 0 | 0 | 0 | 0 | 0 | 0 | nearest |
| gameplay | 0 | 6 | 8 | 0 | 20 | 0 | bicubic |
| live_video | 0 | 0 | 0 | 0 | 15 | 25 | lanczos |
| cinematic | 0 | 12 | -12 | 5 | 0 | 0 | bicubic |

O agente copia os sete campos de settings para o clipe, depois ajusta os valores desejados (inclusive zero) e envia a timeline normal à validação e renderização. Não envie o ID do preset como campo da timeline: ele não é um parâmetro de renderização. A escolha fica materializada no JSON persistido; não há resolução implícita, e mudanças futuras no catálogo não alteram projetos antigos. Exemplo: para gameplay, copie settings e substitua saturation por 0 se quiser manter a saturação original. O preset neutral redefine todos os controles. Nenhum preset é aplicado automaticamente. O encoding_profile é independente.

Pixel art usa nearest sem nitidez nem denoise; não combina com zoom animado. Os limites de 2073600 pixels das opções de escala/detalhe continuam valendo. Gameplay é destinado a jogos não pixelados. Cinematic é uma sugestão estética, não LUT ou correção HDR. São pontos de partida conservadores, ainda sem avaliação estética nos jogos reais ou benchmark VPS. Testes verificam os fragmentos, validação, acesso autenticado via REST/MCP e render FFmpeg de cada preset. Nenhum deploy.
