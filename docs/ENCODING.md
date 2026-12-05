# Fase 9A — perfis de codificação

Campo opcional encoding_profile no projeto JSON v1. Valores permitidos:

| Valor | Preset libx264 | CRF |
| --- | --- | --- |
| economy | veryfast | 28 |
| standard ou omitido/vazio | veryfast | 23 |
| high | fast | 18 |

Todos mantêm H.264, yuv420p e dois threads por codificador, sem alterar resolução, FPS, áudio, efeitos ou prévias. O perfil é usado tanto na codificação dos clipes quanto na codificação final de transições; concatenação simples e mixagem de trilha preservam o vídeo sem recodificar. O perfil high aceita até 2073600 pixels (inclui 1080x1920 e 1920x1080). Os limites anteriores continuam válidos nos demais perfis. REST, CLI e MCP usam o mesmo contrato; o esquema MCP anuncia os valores permitidos.

Exemplo: {"version":1,"width":1080,"height":1920,"fps":30,"encoding_profile":"high","clips":[{"media_id":"ID_IMPORTADO","start_ms":0,"duration_ms":30000}]}

CRF menor tende a preservar mais detalhes e aumentar o tamanho; não é bitrate nem garantia de qualidade ou tamanho. High tende a consumir mais CPU/tempo. Não restaura informação ausente, não melhora a fluidez original, e não é codificação sem perdas. Os clipes com transições ainda passam por duas codificações. Ainda faltam benchmark e comparação visual com gravações reais dos jogos. Nenhum deploy foi realizado.
