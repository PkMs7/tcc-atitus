## Requisitos funcionais

**RF01 – Pesquisa por título ou palavra-chave**  
O sistema deve permitir que o usuário pesquise filmes e séries informando um título ou uma palavra-chave relacionada ao conteúdo.

**Critério de aceitação:**  
Dado que o usuário informe um título ou uma palavra-chave, quando realizar a pesquisa, o sistema deve apresentar os conteúdos correspondentes ou informar que nenhum resultado foi encontrado.

**RF02 – Filtro por gênero**  
O sistema deve permitir que o usuário filtre os conteúdos por um ou mais gêneros disponíveis.

**Critério de aceitação:**  
Dado que o usuário selecione um gênero, quando aplicar o filtro, o sistema deve exibir somente conteúdos classificados nesse gênero.

**RF03 – Filtro por ano de lançamento**  
O sistema deve permitir que o usuário filtre os conteúdos por ano de lançamento ou por intervalo de anos.

**Critério de aceitação:**  
Dado que o usuário informe um ano ou intervalo válido, quando aplicar o filtro, o sistema deve exibir somente conteúdos lançados no período selecionado.

**RF04 – Personalização pelo histórico de visualização**  
O sistema deve utilizar o histórico de visualização do usuário para recomendar conteúdos relacionados aos que ele assistiu.

**Critério de aceitação:**  
Dado que o usuário tenha conteúdos registrados no histórico, quando acessar as recomendações, o sistema deve apresentar conteúdos relacionados a pelo menos um item desse histórico, quando houver opções disponíveis.

**RF05 – Personalização pelas preferências de gênero**  
O sistema deve utilizar as preferências de gênero informadas pelo usuário para personalizar as recomendações de conteúdo.

**Critério de aceitação:**  
Dado que o usuário tenha selecionado um ou mais gêneros como preferidos, quando consultar as recomendações, o sistema deve priorizar conteúdos desses gêneros, se houver opções disponíveis.

**RF06 – Personalização por avaliações anteriores**  
O sistema deve utilizar as avaliações anteriores do usuário para ajustar as recomendações de conteúdo.

**Critério de aceitação:**  
Dado que o usuário tenha avaliado conteúdos, quando consultar as recomendações, o sistema deve considerar as avaliações e priorizar conteúdos semelhantes aos que receberam avaliações positivas, se houver opções disponíveis.

## Requisitos não funcionais

**RNF01 – Tempo de resposta**  
O sistema deve apresentar os resultados de uma pesquisa ou a lista de recomendações em até 3 segundos para, no mínimo, 95% das solicitações em condições normais de operação.

**Critério de aceitação:**  
Em um teste com solicitações válidas de pesquisa e consulta de recomendações, ao menos 95% das respostas devem ser entregues em até 3 segundos, considerando as condições normais de operação.

**RNF02 – Atendimento a requisições simultâneas**  
O sistema deve atender a pelo menos 500 requisições simultâneas de pesquisa ou consulta de recomendações sem interromper o serviço.

**Critério de aceitação:**  
Durante um teste com 500 requisições simultâneas, o sistema deve concluir as solicitações sem falhas e atender ao tempo de resposta definido em RNF01 para, no mínimo, 95% delas.