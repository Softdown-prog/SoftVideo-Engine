# Importação de mídia — fase 2

API local, sem autenticação pública. Requer FFprobe instalado.

```sh
curl --fail-with-body -X POST --data-binary @video.mp4 -H 'Content-Type: application/octet-stream' http://127.0.0.1:8080/v1/media
curl http://127.0.0.1:8080/v1/media/ID
```

O upload bruto é lido por streaming, com limite de 2 GiB e uma importação simultânea. A mídia recebe ID aleatório, não aceita caminho ou URL do usuário, e só fica disponível após o FFprobe validar áudio/vídeo. Metadados persistem no disco; falhas removem arquivos temporários. SOFTVIDEO_MEDIA_DIR configura a raiz (padrão data/media). FFprobe usa formatos e protocolo local permitidos, sem shell, prazo de 60 s e saída limitada.

Limitações: sem upload retomável, quota total de disco, limpeza de temporários após interrupção abrupta, sandbox de processo, autenticação remota, download ou renderização. Antes de disponibilizar externamente, implementar esses controles e isolar o FFprobe em container. Não enviar arquivos de vídeo ao Git.

Importação PNG para marcas d'água: POST /v1/media/png, veja OVERLAYS.md. Compartilha a vaga de importação, sem misturar IDs de imagem e vídeo.
