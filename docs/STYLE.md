# Fase 4A — moldura e texto

Campos opcionais no projeto v1, compatíveis com projetos antigos:

- background: cor RGB hexadecimal de seis dígitos, sem # (padrão preto).
- margin: margem mínima par em pixels, de 0 a 256, limitada pelas dimensões.
- clips[].caption: texto literal de até 200 caracteres Unicode, sem controles.
- clips[].caption_position: top ou bottom (padrão bottom).
- clips[].caption_size: 8 a 128 px, limitado a um terço da altura; 0 usa tamanho automático.

Exemplo (substitua o ID pelo retornado no upload):

```json
{"version":1,"width":1080,"height":1920,"fps":30,"background":"162820","margin":24,"clips":[{"media_id":"ID","start_ms":0,"duration_ms":5000,"caption":"TERRANIA — Jogue no navegador","caption_position":"top","caption_size":48}]}
```

O texto aparece durante todo o clipe. Para alterar a legenda sem dividir o clipe, use os campos descritos em CAPTIONS.md. O motor usa DejaVu Sans, texto branco com caixa preta translúcida, centralização e margem vertical fixa. Não há quebra automática, ajuste de texto longo, emojis garantidos, legendas SRT ou sobreposição de imagens nesta etapa. Texto muito longo pode ser cortado. Instale FFmpeg com drawtext e fonts-dejavu-core no ambiente Linux. A API continua local.

A fase 11A adiciona margens independentes, borda e alinhamento: veja FRAME_LAYOUT.md.
