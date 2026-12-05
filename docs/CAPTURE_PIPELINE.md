# Fase 7B — integração captura e renderização

Com a API local iniciada e o jogo local confiável disponível, execute dentro de capture/:

    node pipeline-cli.mjs scenario.json output.webm

Se a API exige token de controle, forneça SOFTVIDEO_API_TOKEN no ambiente do processo de captura. Não coloque tokens no cenário. A integração usa exclusivamente http://127.0.0.1:8080, sem redirecionamentos, com upload WebM por streaming após o navegador terminar. O arquivo bruto permanece no caminho escolhido pelo operador e não é sobrescrito. A API importa a mídia e mede sua duração por FFprobe; o pipeline cria um projeto vertical 720x1280 a 30 FPS, sem áudio, com duração limitada ao material medido e ao tempo solicitado, e o envia à fila de renderização. O projeto inicial usa o início da gravação, que pode conter carregamento. Não garante que todos os quadros correspondam ao período de ações.

O comando retorna JSON com media_id, job_id, status, projeto e dados da captura. O job é assíncrono; consulte pela API ou MCP. O ID importado também é escrito em stderr antes de submeter o render para recuperação caso o envio falhe. Não há repetição automática de POST (evita duplicar jobs em falhas ambíguas), transação entre upload e fila, nem seleção de melhores cenas; mídias importadas podem permanecer se a submissão falhar. A edição pode ser personalizada posteriormente com o ID e a timeline REST/MCP.

O CI compila o motor Go e roda o teste Chromium -> upload autenticado -> renderização -> download -> FFprobe. Para rodar o teste integrado localmente, disponibilize o executável via SOFTVIDEO_TEST_ENGINE (caminho absoluto) e deixe a porta 8080 livre; sem essa variável o teste integrado é pulado. A captura permanece um utilitário local de operador, sem exposição remota e sem isolamento forte de navegador. Nenhuma instalação na VPS.
