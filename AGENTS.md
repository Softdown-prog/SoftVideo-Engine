# Regras de desenvolvimento
- Motor headless; não criar editor visual.
- Separar domínio, API, armazenamento e renderização; uma responsabilidade por arquivo, máximo 200 arquivos por pasta.
- Não executar shell ou argumentos FFmpeg arbitrários enviados por agentes.
- Commits diretos na main autorizados pelo responsável em 2026-12-05; manter testes e corrigir regressões. Não integrar mudanças de branches com CI vermelho.
- Não publicar nem instalar na VPS sem autorização. Não armazenar segredos ou mídia no Git.
