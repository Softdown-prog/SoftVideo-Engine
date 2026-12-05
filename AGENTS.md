# Regras de desenvolvimento
- Motor headless; não criar editor visual.
- Separar domínio, API, armazenamento e renderização; uma responsabilidade por arquivo, máximo 200 arquivos por pasta.
- Não executar shell ou argumentos FFmpeg arbitrários enviados por agentes.
- Usar branches e testes; não integrar CI vermelho.
- Não publicar nem instalar na VPS sem autorização. Não armazenar segredos ou mídia no Git.
