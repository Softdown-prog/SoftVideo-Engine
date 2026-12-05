# Fase 10A — catálogo de transições

O campo opcional transition_kind pertence ao clipe que recebe a transição. Requer crossfade_ms positivo; não pode ser usado no primeiro clipe. Omitir transition_kind (ou usar string vazia) preserva a dissolução legada. Sem sobreposição, omita ambos os campos para corte direto.

| ID | Efeito |
| --- | --- |
| fade | Dissolução |
| fadeblack | Passagem gradual pelo preto |
| fadewhite | Passagem gradual pelo branco |
| wipeleft, wiperight | Revelação horizontal |
| wipeup, wipedown | Revelação vertical |
| slideleft, slideright | Deslizamento horizontal |
| slideup, slidedown | Deslizamento vertical |

Exemplo de segundo clipe: {"media_id":"ID_IMPORTADO","start_ms":0,"duration_ms":5000,"crossfade_ms":400,"transition_kind":"slideleft"}. A duração de saída é a soma das durações menos as sobreposições. O áudio continua usando acrossfade padrão para todos os efeitos; trilha global é aplicada depois. Molduras e legendas fazem parte da cena composta e também sofrem a transição.

Permanecem os limites da fase 4D: até oito clipes, 120 s de duração somada, 2073600 pixels, sobreposição positiva até 10 s menor que ambos os clipes, alinhamento a quadros inteiros e sem sobreposição integral de transições adjacentes. Nenhum filtro ou expressão arbitrária é permitido. API, CLI e MCP compartilham validação; MCP anuncia enum. Testes renderizam os 11 efeitos e o default legado, conferindo quadros, duração de áudio, extremos e pixels intermediários. Não altera o encoder nem adiciona dependências. Radiais, zoom, desfoque e curvas de áudio são etapas posteriores. Avaliação em vídeos reais e benchmark VPS pendentes; sem deploy.
