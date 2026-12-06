# Benchmark reproduzível de renderização

Operador Linux confiável, binário softvideo-render compilado da revisão que se deseja medir, FFmpeg/FFprobe disponíveis e projeto JSON v1 com IDs de mídia já importados em armazenamento de teste dedicado. Não é ferramenta REST/MCP nem serviço remoto. Não use armazenamento de produção ou credenciais em testes. Não instale nem execute na VPS sem autorização operacional específica.

Exemplo de execução:

```sh
python3 scripts/benchmark_render.py --binary ./softvideo-render --media ./dados-teste/media --project ./projeto-teste.json --work-dir ./scratch --timeout 180 > benchmark.json
```

As duas renderizações usam o mesmo projeto e mídia, mudando somente encoding_profile de standard para high. São sequenciais, em diretórios temporários separados, removidos ao terminar. Sem upload de mídia, sem alterações em jobs ou histórico; saída JSON não inclui caminhos, IDs ou conteúdo de mídia. Máximo de oito clipes, 120 s acumulados, 2073600 pixels, timeout de 1..600 s por execução. Exige 512 MiB livres inicialmente; **isso não é quota nem garantia contra falta de disco**. Use diretório scratch com quota externa. O processo de render é encerrado como grupo no timeout; use também limites externos de CPU/RAM/PIDs/disco.

Métricas: tempo de parede, CPU acumulada dos processos filhos via getrusage, núcleos médios utilizados, RSS somado do grupo isolado de processos (incluindo FFmpeg) amostrado a cada 200 ms, bytes lógicos temporários observados na pasta de trabalho, tamanho do MP4, fator tempo de render/tempo de vídeo. RSS pode contar páginas compartilhadas em duplicidade e perder picos entre amostras. Disco não inclui mídia de entrada, cache do sistema, consumo real de blocos nem outros serviços. A CPU não inclui FFprobe de validação. Validação de H.264, dimensões, contagem nominal de quadros, presença AAC e horários de início/fim das faixas, tolerância de um quadro ou dois quadros AAC para sincronismo. Projetos com tempo fracionário de quadro não são elegíveis para comparação estrita. Isso não comprova sincronismo semântico de fala ou qualidade visual.

Na VPS de 4 vCPU/4 GB, executar somente em janela autorizada, ambiente isolado (começar com os limites 2 CPU/1536 MiB do Compose), sem captura/QA concorrentes. Registrar versão FFmpeg, SHA/digest, limites cgroup, CPU/RAM disponível e repetir pelo menos três vezes por perfil; variar resolução e duração, observar memória do cgroup e eventos OOM, espaço livre e consumo dos outros serviços. Um resultado local ou em runner GitHub não homologa a VPS. Comparar visualmente HUD, texto, pixel art e movimentos usando compare_renders e frames, sem inferir qualidade pelo tamanho do arquivo. Testes unitários dos medidores e validação FFprobe real: python3 -m unittest discover -s scripts -p 'test_benchmark_render.py'. Quotas e validação real de carga continuam pendentes.
