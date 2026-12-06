# Lote 3 — tratamento e mixagem sonora

## 13C — tratamento
Campos opcionais no projeto v1. Todos neutros por padrão.
- eq_bass, eq_mid, eq_treble: ganhos em dB de -12 a +12 em bandas de 120, 1000 e 6000 Hz, Q=1. Aplicados ao áudio original real de cada clipe depois da velocidade e resampling, antes do volume e fades. Exigem audio_mode original.
- audio_denoise: 0 desativa, 6..24 dB de redução espectral (afftdn com piso fixo de -40 dB). Pode afetar voz e efeitos do jogo; revise o resultado.
- ducking: 0 desativa, 1..100 ajusta compressão da trilha com sidechain do áudio original, razão 1.09..10, threshold 0.025, ataque 20 ms, release 250 ms. Exige áudio original e soundtrack_id. Detecta intensidade do áudio, não identifica fala; também reage ao gameplay. Não atenua o áudio original.
- loudness_lufs: 0 desativa; alvo inteiro -24..-14 LUFS. Normalização EBU R128 em uma passagem com TP=-2 e LRA=7, após mixagem de todos os sons. Não é garantia de loudness ou true peak exatos após AAC; valide conteúdo final. Exige áudio e duração de pelo menos 400 ms.

## 13D — efeitos
sound_effects: lista de até oito objetos. media_id resolve mídia importada com áudio (não PNG); at_ms é posição no resultado final após crossfades; start_ms é posição na fonte; duration_ms 100..10000; volume 1..200%, zero/omitido = 100%; fade_in_ms/fade_out_ms 0..2000, soma <= duration_ms. Exemplo:
{"sound_effects":[{"media_id":"ID_IMPORTADO","at_ms":1200,"start_ms":0,"duration_ms":500,"volume":70,"fade_in_ms":50,"fade_out_ms":100}]}
Intervalo deve caber na composição. Efeitos podem sobrepor-se, não repetem automaticamente; fonte curta pode produzir som mais curto. Mídia inexistente ou sem áudio falha no render. Funciona inclusive sem som original ou trilha.

Projetos com recursos avançados: até oito clipes, 120 s acumulados de fonte e saída antes de crossfades, duração de cada clipe alinhada a quadros inteiros. Mixagem final usa estéreo 48 kHz, limitador e AAC, sem recodificar vídeo. A base recebe silêncio quando necessário; o vídeo final tem contagem de quadros verificada antes de publicação. Nenhum filtro arbitrário, arquivo/URL fornecido pelo agente ou dependência nova. Projetos antigos sem campos avançados mantêm o caminho anterior. Testes sintéticos medem atenuação de trilha, preservação do original, posição/fades/ganho de efeitos, duração e loudness. Benchmark, qualidade em fala/gameplay real e revisão auditiva pendentes. Nenhum deploy.
