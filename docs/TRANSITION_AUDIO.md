# Fase 10C — curvas de áudio e duração

O campo opcional audio_curve pertence ao clipe de entrada e exige crossfade_ms positivo e audio_mode original. A ausência mantém exatamente o grafo legado. O efeito de vídeo é selecionado independentemente por transition_kind.

| ID | FFmpeg c1/c2 | Descrição |
| --- | --- | --- |
| linear (ou omitido) | tri | Ganho linear |
| equal_power | qsin | Quarto de seno; potência aproximadamente constante para sinais não correlacionados |
| smooth | hsin | Meio seno; suaviza a variação de ganho no início e fim |

Equal power pode elevar picos quando os sinais são correlacionados; não é normalização de volume nem garantia contra clipping. A trilha global continua sendo aplicada depois e não recebe essa curva. Sem som original, omitir audio_curve. Áudio de clipe ausente continua sendo substituído por silêncio quando necessário.

GET /v1/presets/transition ou MCP get_transition_presets (argumentos vazios) devolve catálogo versionado de sugestões: quick 200 ms/linear, smooth 400 ms/equal_power, cinematic 800 ms/smooth. O agente copia crossfade_ms e audio_curve para o clipe e escolhe transition_kind; em projetos mudos copia apenas a duração. Não há aplicação automática nem campo preset_id no projeto. As durações são compatíveis com 25, 30 e 60 FPS; outras taxas podem exigir ajustes para alinhamento a quadros inteiros. Limites de duração, sobreposição e orçamento hblur continuam obrigatórios. Valide o projeto após aplicar o preset.

Exemplo de clipe: {"media_id":"ID_IMPORTADO","duration_ms":5000,"crossfade_ms":400,"transition_kind":"fade","audio_curve":"equal_power"}.

Testes medem ganho RMS de áudio sintético, duração e contagem de quadros, compatibilidade linear legada e composição com molduras e legendas. O catálogo REST/MCP é somente leitura. Avaliação de material real e benchmark VPS pendentes. Nenhum deploy.
