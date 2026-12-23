# Assinatura espacial SoftVideo v1

A exportação MP4 do motor (API, ponte MCP, CLI de render e fila de captura que
submete renders) recebe automaticamente uma marca de baixa intensidade **nos
quadros**, depois da composição, legendas, transições, logo e áudio. Não adiciona
logotipo visível. A marca usa um padrão espacial balanceado e versionado
(32 × 32 células, ajuste máximo de cerca de 4 níveis de luminância em 8 bits,
reduzido perto do preto e do branco; crominância intacta). O vídeo é recodificado com o perfil já
selecionado e o áudio é copiado. Há custo adicional de CPU. Uma indicação
redundante no comentário MP4 não é utilizada pelo detector.
Exportações com dimensões inferiores a 64 px em qualquer eixo recebem
somente o comentário, pois não comportam as células independentes.
Isso não altera vídeos anteriores, fontes importadas, capturas brutas WebM
nem arquivos produzidos fora do render do motor.

## Verificar um vídeo

```bash
go run ./cmd/softvideo-watermark /caminho/video.mp4
# ou o binário local:
go build -o softvideo-watermark ./cmd/softvideo-watermark
./softvideo-watermark /caminho/video.mp4
```

O binário também está incluído na imagem Docker. Aceita arquivos locais em
contêineres MP4/MOV, MKV/WebM, AVI e MPEG-TS. Analisa até 120 amostras
(uma por segundo, a partir do início), sem enviar o vídeo para serviços externos.
Retorna JSON: versão, estado, quantidade de quadros examinados, amplitude de
sinal e escore de correlação. O escore não é uma porcentagem de confiança.

- `detected`: sinal compatível com a assinatura usada.
- `not_detected`: o sinal não atingiu o limiar de detecção.
- `inconclusive`: amostras insuficientes ou sinal intermediário.
- Erro e código 2: arquivo inválido, não decodificável ou tempo limite.

## Chave privada (opcional, recomendada para identificação própria)

Sem configuração, a assinatura v1 é pública e reproduzível; não autentica
autoria. Uma chave secreta aleatória de alta entropia, configurada no ambiente
local do motor por `SOFTVIDEO_WATERMARK_KEY`, seleciona um padrão privado.
O verificador precisa receber a mesma variável de ambiente. A chave não é
escrita no vídeo, na saída JSON nem no Git. Guarde-a privadamente e faça backup:
trocar a chave exige preservar a anterior para verificar os vídeos passados.
A configuração Docker Compose aceita a variável; não faça commit de arquivos
.env com segredos. Sem a chave, o verificador procura somente o padrão público.

## Limites e teste

O teste de integração renderiza um vídeo sintético, detecta a marca original,
reduz de 640×360 para 320×180, recodifica H.264 CRF 30, remove os metadados e
verifica a marca novamente. Testa também o original não marcado e uma chave
incorreta. Há também testes verticais com áudio nos três perfis de codificação.
Os limiares são heurísticos e ainda não foram calibrados
em um corpus representativo; não são uma garantia de ausência de falsos
positivos. Recorte, redimensionamento com bordas, sobreposição de elementos,
compressão severa ou edição podem afetar ou remover a marca. A baixa
intensidade pode ser perceptível em áreas uniformes ou sob ampliação. Quadros
completamente pretos/brancos podem não carregar sinal detectável.
Um resultado positivo é um indício técnico, não uma prova isolada de
autoria nem de processamento exclusivo pelo motor. Para evidência de
integridade, guarde o original e seu SHA-256 separadamente.
