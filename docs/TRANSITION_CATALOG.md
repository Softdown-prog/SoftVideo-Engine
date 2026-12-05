# Fases 10A–10B — catálogo de transições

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
| radial | Revelação angular |
| circleopen, circleclose | Abertura e fechamento circular |
| zoomin | Aproximação durante a transição |
| hblur | Desfoque horizontal durante a transição |

Exemplo de segundo clipe: {"media_id":"ID_IMPORTADO","start_ms":0,"duration_ms":5000,"crossfade_ms":400,"transition_kind":"slideleft"}. A duração de saída é a soma das durações menos as sobreposições. O áudio usa acrossfade, linear por padrão ou curva opcional (TRANSITION_AUDIO.md); trilha global é aplicada depois. Molduras e legendas fazem parte da cena composta e também sofrem a transição.

Permanecem os limites da fase 4D: até oito clipes, 120 s de duração somada, 2073600 pixels, sobreposição positiva até 10 s menor que ambos os clipes, alinhamento a quadros inteiros e sem sobreposição integral de transições adjacentes. Nenhum filtro ou expressão arbitrária é permitido. API, CLI e MCP compartilham validação; MCP anuncia enum. Testes renderizam os 16 efeitos e o default legado, conferindo quadros, duração de áudio, extremos e pixels intermediários. Não altera o encoder nem adiciona dependências. O desfoque horizontal tem orçamento adicional: no máximo 2 s de sobreposição somados por projeto, 30 FPS, 1280 pixels por lado e 921600 pixels por quadro (720p horizontal ou vertical). Os outros efeitos mantêm o orçamento anterior. A compatibilidade dos cinco novos efeitos consta no código FFmpeg 6.1 (https://ffmpeg.org/doxygen/6.1/vf__xfade_8c_source.html); o smoke test do Docker executa os cinco efeitos na imagem real antes da publicação. Comparações com padrões sintéticos verificam diferenças em relação à dissolução simples. Curvas de áudio e presets de duração: TRANSITION_AUDIO.md. Avaliação em vídeos reais e benchmark VPS pendentes; sem deploy.
