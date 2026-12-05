# Fase 7A — captura automatizada local

Módulo separado em capture/, Node.js 24 e Playwright 1.56.1. Instalação para desenvolvimento: entre em capture/, execute npm install --ignore-scripts e npx playwright install chromium. Em Linux, instale as dependências do navegador com npx playwright install --with-deps chromium. O CI instala dependências e executa os testes em runner GitHub.

Inicie um jogo local confiável (operador) e execute node cli.mjs scenario.json output.webm dentro de capture/. Exemplo:

```json
{"url":"http://127.0.0.1:8081/game","width":1280,"height":720,"duration_ms":30000,"steps":[{"type":"wait","ms":2000},{"type":"hold","key":"ArrowRight","ms":3000},{"type":"click","x":500,"y":300}]}
```

A captura aceita apenas origem HTTP IPv4 loopback com porta explícita; bloqueia requisições de outras origens via Playwright, service workers, downloads e WebSockets. Não aceita JS arbitrário, argumentos Chromium ou seletores. Até 60 segundos de ações, 100 passos, 921600 pixels; tipos wait, hold (teclas permitidas), click por coordenadas. O tempo restante é preenchido com espera. Saída WebM do recordVideo, sem sobrescrita, arquivo final de até 256 MiB; diretório temporário removido normalmente. O limite de tamanho é verificado após gravação, não é quota durante a gravação. Pode incluir carregamento e encerramento; duração e fluidez não são garantidas pelo FPS nominal. Não há áudio de captura. Modo experimental com relógio virtual em FIXED_CAPTURE.md. A integração automática com upload e fila está descrita em CAPTURE_PIPELINE.md.

O navegador usa configuração headless padrão do Playwright (não constitui sandbox de segurança), e os bloqueios de rede do Playwright não equivalem a firewall. Use somente aplicações próprias confiáveis locais, em ambiente isolado pelo operador. Não aceitar cenários remotos ou expor o módulo como serviço. Isolamento de processo/rede, quota de disco, acesso a jogos publicados, validação do modo fixo nos jogos e benchmark na VPS continuam pendentes. Dependência Playwright fixada; lockfile ainda pendente. Nenhuma instalação na VPS.
