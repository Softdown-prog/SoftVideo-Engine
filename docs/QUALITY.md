# Fase 5B — análise automática de qualidade

GET /v1/jobs/{id}/quality retorna JSON de um vídeo finalizado. Nenhum parâmetro de caminho ou filtro é aceito. Exemplo de resposta:

```json
{"scanned_ms":3000,"partial":false,"has_audio":true,"intervals":[{"kind":"black","start_ms":0,"end_ms":1000},{"kind":"freeze","start_ms":1000,"end_ms":3000,"end_inferred":true}]}
```

Critérios fixos iniciais: black = pelo menos 0,5 s com 98% dos pixels abaixo do limiar de preto 0,10; freeze = pelo menos 1 s com variação inferior ao limiar -60 dB do freezedetect; silence = pelo menos 0,5 s abaixo de -50 dB. A análise visual utiliza escala de até 320 pixels por lado. Se um evento não tiver fim emitido pelo FFmpeg, o fim é estimado pelo limite da faixa analisada, identificado por end_inferred.

Limite de 120 segundos a partir do início do vídeo, partial indica truncamento pelo limite; 90 s de timeout total, log limitado a 2 MiB e um thread de decodificação/filtro. Compartilha a vaga de revisão com extração de JPEG (429 se ocupada). Renderização continua em fila separada. Vídeo sem áudio retorna has_audio=false, não um alerta de silêncio.

Os intervalos são indicativos: fades, telas estáticas e silêncio intencional podem gerar alertas. Não há correção automática, identificação semântica de erros, análise do vídeo inteiro acima do limite, cache ou medição de desempenho na VPS. Não expor remotamente antes de autenticação e isolamento.
