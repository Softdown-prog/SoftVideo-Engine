# Fase 12A — tipografia de títulos e legendas

Campos opcionais no projeto v1, compartilhados por legendas legadas e temporizadas de todos os clipes.

- caption_font: vazio (DejaVu Sans legado), sans, sans_bold, serif, serif_bold, mono, mono_bold. Arquivos DejaVu instalados pelo pacote fonts-dejavu-core no Docker Ubuntu 24.04 e CI Linux. Fontes DejaVu têm licença livre (Bitstream Vera e contribuições DejaVu); o pacote instalado contém os avisos de licença. Os seis IDs mapeiam para arquivos fixos em /usr/share/fonts/truetype/dejavu; não há download de fontes ou caminhos fornecidos pelo agente. Em instalação nativa, é necessário disponibilizar os mesmos arquivos.
- caption_color: RGB hexadecimal de seis dígitos sem #, branco por padrão.
- caption_stroke: contorno 0..8 px, 0 desativa; caption_stroke_color opcional (preto), exige contorno positivo.
- caption_shadow_x/y: deslocamentos inteiros -8..8 px; ambos zero desativam. caption_shadow_color opcional (preto), exige deslocamento.
- caption_box_mode: vazio/default mantém caixa preta a 65% e padding 4; none desativa; custom permite caption_box_color (preto por padrão), caption_box_opacity 1..100% (0/omitido usa 65%), caption_box_padding 0..32 px (omitido = 0).
- caption_align: vazio/center centraliza bloco; left/right posicionam o bloco com recuo horizontal de 5% do canvas. Não é alinhamento individual de cada linha.
- caption_top_inset / caption_bottom_inset continuam disponíveis.

Exemplo de fragmento de projeto:
{"caption_font":"sans_bold","caption_color":"FFE080","caption_stroke":2,"caption_stroke_color":"000000","caption_shadow_x":2,"caption_shadow_y":2,"caption_box_mode":"custom","caption_box_color":"152030","caption_box_opacity":70,"caption_box_padding":8,"caption_align":"center"}

Texto continua em arquivo temporário com expansion=none, sem expressões arbitrárias. Tamanho e posição dos cues continuam definidos por clipe. Estilo global nesta etapa; estilos por cue, quebra de linhas, limites de texto e regiões seguras serão tratados na fase 12B. Não garante que textos longos caibam no quadro. As cores são validadas antes do FFmpeg; não há fonte arbitrária. Sem os novos campos, o grafo legado é idêntico. Testes de esquema, validação e render com todas as seis fontes, cor, caixa e posição. Nenhuma dependência adicional no Docker, nenhuma alteração na VPS.
