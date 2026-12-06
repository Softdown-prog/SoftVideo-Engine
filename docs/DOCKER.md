# Fase 8A — preparação Docker (sem deploy)

## Entrega para o Dot / Painel

O repositório contém Dockerfile multiestágio para motor Go + FFmpeg + fontes + ponte MCP stdio, compose.yaml e capture/Dockerfile independente para Node 24 + Playwright + Chromium + FFmpeg. Não há publicação automática de imagem, workflow de deploy, credenciais reais ou alteração de infraestrutura. O CI apenas constrói e executa containers descartáveis em runner GitHub.

Quando o responsável autorizar o deploy, conferir primeiro os checks da main, espaço e memória disponíveis, a arquitetura amd64/arm64 e a porta escolhida. Gerar um token aleatório de controle com openssl rand -hex 32 e, se necessário, outro token somente leitura. Copiar .env.example para .env (permissão 0600), preencher os valores fora do Git. Nunca imprimir tokens, docker compose config completo ou docker inspect completo em logs. Usar o Painel para criar o serviço conforme compose.yaml, ou executar docker compose build e docker compose up -d --wait somente após autorização. O volume engine-data guarda mídias e jobs e deve ser preservado. Não usar down -v em produção. Se usar bind mount, preparar proprietário UID/GID 10001. Não compartilhar o volume entre múltiplos motores.

O serviço roda sem root, com filesystem raiz somente leitura, capabilities removidas, no-new-privileges, tmpfs /tmp de 128 MiB e healthcheck autenticado. Bind interno 0.0.0.0:8080 exige token; o Compose publica exclusivamente em 127.0.0.1:8080 do host por padrão (SOFTVIDEO_HOST_PORT permite mudar a porta). Não publicar 0.0.0.0 no host, criar domínio ou liberar firewall nesta etapa. A API fora do Docker mantém bind local. Limites iniciais ajustáveis de 2 CPUs, 1536 MiB RAM e 256 PIDs, com logs limitados a dois arquivos de 10 MiB. São valores conservadores, não benchmark. A API possui fila única, revisão e upload independentes. O volume persistente não possui quota automática; reservar espaço, monitorar consumo e definir quota do host antes de aceitar mídia real ou acesso externo. Containerização não torna FFmpeg invulnerável a mídia hostil; manter uso privado e confiável. Não usar --privileged nem montar socket Docker.

A ponte MCP pode ser executada no mesmo container via docker compose exec -T -e SOFTVIDEO_MCP_TOKEN engine softvideo-mcp (definir a variável no ambiente do operador, com o token escolhido). O executável fala stdio, não é endpoint MCP HTTP. Para acesso remoto futuro será necessária configuração HTTPS privada e autenticação conforme SECURITY.md; não expor a API diretamente.

## Captura opcional

Construir separadamente com docker build -f capture/Dockerfile -t softvideo-capture:local . Apenas quando necessário. O navegador não integra o serviço permanente, e a imagem roda como usuário node. Para validar em container descartável: docker run --rm --init --shm-size=256m --entrypoint node softvideo-capture:local --test. O teste integrado com motor Go é pulado nesse container e continua sendo executado no job de captura normal do CI.

Para captura operacional, montar somente o roteiro e um diretório de saída com permissões para UID 1000, disponibilizar o jogo confiável no loopback do namespace de rede do navegador (por exemplo um namespace de um container dedicado ao jogo). A política atual não permite URL externa nem serviço de outro hostname. Não usar rede do host para contornar isolamento, nem compartilhar namespace com serviços sensíveis. A integração capture/pipeline-cli exige a API no mesmo loopback; neste arranjo de imagens separadas, importar o WebM pela API depois da captura. Integração multi-container e isolamento de rede forte continuam pendentes. A imagem não é sandbox para páginas não confiáveis.

## Verificação e limitações

O job Docker do CI testa falha de inicialização sem token, build do Compose, healthcheck, upload, render com legenda, download, JPEG, prévia e recuperação após reiniciar o container preservando volume. Também constrói e testa o container de captura. Não é benchmark da VPS. As bases são tags de versão (não digests), a dependência Playwright é fixada sem lockfile e ainda não há quotas de disco, limpeza automática de histórico, autenticação multiusuário ou transporte MCP HTTP remoto. Não há deploy automático. O Dot deve confirmar os testes, o espaço, as permissões e as regras de acesso antes de iniciar o serviço real.

## Deploy contínuo privado: contrato de admissão

A publicação GHCR só roda após Go, captura e Docker aprovarem a mesma revisão
da main. A imagem é a mesma usada no smoke test, marcada com o SHA de origem.
A tag serve para descoberta; a VPS deve registrar e instalar o digest imutável.

Uma atualização de um engine rodando deve obter `POST /v1/operations/deploy-drain`
com o token de controle, sem corpo. O endpoint só existe com
`SOFTVIDEO_DEPLOY_DRAIN=1` e autenticação ativa. Resposta 409 significa adiar
a troca, não interromper o job. Resposta 200 bloqueia novas submissões por
90 segundos; a versão anterior deve ser parada dentro desse prazo.
Use o mesmo volume de mídias/jobs e a mesma porta loopback. Não apague o volume.
Valide a saúde autenticada e restaure o digest anterior se a candidata falhar.
Não use o mecanismo do CH Blender para gerenciar este serviço.

Benchmark de operador, sem instalação automática: veja BENCHMARK.md. Resultados fora da VPS não homologam o ambiente real.
