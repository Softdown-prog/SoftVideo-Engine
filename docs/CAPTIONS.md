# Fase 4F — legendas temporizadas

Use clips[].captions para definir textos em intervalos locais ao clipe, após o corte da fonte.

Exemplo de clipe de 5 segundos:

```json
{"media_id":"ID","start_ms":2000,"duration_ms":5000,"captions":[{"text":"TERRANIA","start_ms":0,"end_ms":2000,"position":"top","size":48},{"text":"Jogue agora\n rpg.analysepro.com","start_ms":2000,"end_ms":5000,"position":"bottom","size":32}]}
```

Início inclusivo, fim exclusivo; renderização quantizada aos quadros do FPS de saída. Posição top ou bottom (padrão). Tamanho 8 a 128 pixels, ou zero para automático, respeitando o limite de um terço da altura. Até 16 legendas por clipe e 256 por projeto. Até 200 caracteres Unicode e três linhas explícitas por texto. Sobreposições na mesma posição não são permitidas; topo e rodapé podem coexistir. Não misture caption legado com captions no mesmo clipe.

Os textos são gravados em arquivos temporários gerados pelo motor, com expansão desabilitada. Projetos antigos continuam funcionando. Os textos acompanham fades e dissoluções, mas não o zoom da imagem interna. Não há reconhecimento de fala, quebra automática, importação SRT, ajuste automático de tamanho ou garantia de encaixe de textos longos. A fila mantém cópias independentes de todas as legendas.

Tipografia global configurável na fase 12A: veja TYPOGRAPHY.md.
