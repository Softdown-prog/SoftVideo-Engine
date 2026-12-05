# Fase 9B — correção de imagem por clipe

Campos opcionais inteiros na timeline v1, em pontos percentuais relativos ao estado neutro:

| Campo | Intervalo | Neutro | Conversão FFmpeg eq |
| --- | --- | --- | --- |
| brightness | -50 a 50 | 0 | valor/100 |
| contrast | -50 a 50 | 0 | 1 + valor/100 |
| saturation | -100 a 100 | 0 | 1 + valor/100 |
| gamma | -50 a 100 | 0 | 1 + valor/100 |

Exemplo de clipe: {"media_id":"ID_IMPORTADO","start_ms":0,"duration_ms":5000,"brightness":8,"contrast":12,"saturation":10,"gamma":5}.

Os ajustes são aplicados aos pixels da mídia antes de escala, zoom, moldura, legenda e transição. Todos os valores omitidos/zero desativam completamente o filtro e preservam o comportamento anterior. Saturation -100 produz imagem acromática; gamma positivo tende a clarear tons intermediários. Não são parâmetros absolutos de calibração de cor. O filtro eq trabalha sobre os planos de cor do vídeo e pode causar clipping ou perda de detalhes em valores extremos. Não é HDR, correção automática de exposição, super-resolução ou restauração de informação perdida.

REST, CLI e MCP compartilham validação. O esquema MCP anuncia limites e default neutro. Não há expressões arbitrárias nem dependências novas. Testes verificam limites, ordem de filtros, brilho, contraste, gamma, dessaturação e preservação da moldura em render real sintético. O perfil de exportação permanece independente. Comparação visual em gravações reais e benchmark na VPS continuam pendentes.
