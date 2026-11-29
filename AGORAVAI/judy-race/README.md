# Judy Race em Go

Versão com ranking único por participante, seguindo a lógica do Rate a Song fornecido:
- cada participante classifica as 6 músicas uma única vez;
- os 4 rankings secretos geram as 6 batalhas de uma vez;
- 3 rodadas, 2 batalhas por rodada;
- cada participante enfrenta as outras 3 uma vez;
- cada música é usada uma vez;
- menor soma de posições, depois mais primeiras escolhas;
- compensação de preferência nas rodadas seguintes;
- pontos acumulados e ordem de cadastro como desempates;
- brackets Nacional e Internacional independentes;
- pontuações de cada desafio salvas em lote por grupo.

Execute: `go run .`

## Acesso da equipe e dos participantes

Configure a variável de ambiente `JUDY_ADMIN_PASSWORD` com uma senha forte antes de abrir o painel. No Render, cadastre essa variável em **Environment**. O painel e as rotas de pontuação pedem autenticação; use o usuário `admin` e o valor configurado como senha.

Os links individuais do ranking aparecem na seção LaLaPaRUza do painel. Envie a cada participante somente o link com o nome dela. Os links usam códigos aleatórios; não compartilhe o link de outra pessoa.

Na seção **Links dos jurados**, há quatro links individuais para Diego, Sante, Pamela e Geórgia, nessa ordem. Nos desafios 1, 2 e 3, cada participante recebe nota de 1 a 10. Nos desafios 1 e 2, a melhor de cada grupo vai a um lipsync conjunto. No desafio 3, as duas melhores de cada grupo disputam lipsyncs separados. No desafio do drink, o admin monta duplas com uma participante de cada grupo; os jurados pontuam cada dupla de 1 a 10, e a dupla de maior média faz um lipsync entre as duas integrantes. Cada vitória em lipsync soma 1 ponto; as notas dos desafios só classificam para as etapas. As músicas são configuradas no painel. As notas individuais dos desafios permanecem salvas e servem de referência: após todos os quatro desafios, o admin registra uma eliminada por grupo. A LaLaPaRUza abre para as quatro restantes de cada grupo; essa eliminação não apaga as notas nem os pontos de lipsync já conquistados.

Na **LaLaPaRUZa**, cada bracket (Nacional e Internacional) tem seis batalhas, em três rodadas. Os quatro jurados votam em cada batalha; cada vitória vale 1 ponto. Empates 2 a 2 são decididos pelo admin. A líder de cada bracket disputa o lipsync final; os quatro jurados votam na vencedora, e um empate também é decidido pelo admin. Esses pontos são próprios da LaLaPaRUZa e não alteram os pontos da competição principal.

Depois de definida a campeã, as vice-líderes dos dois brackets disputam um lipsync separado pelo terceiro lugar. Os quatro jurados votam na vencedora; empate 2 a 2 fica para o admin. Se houver empate pelos pontos de vice-liderança, o admin escolhe quem representa o bracket.

## Cadastro em lote
O cadastro inicial possui 5 posições para Nacional e 5 para Internacional e um único botão **Adicionar todas as drags**. Posições sem nome são ignoradas.
