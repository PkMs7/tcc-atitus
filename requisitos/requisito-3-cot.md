# Requisitos funcionais

### RF01 — Receber critérios de pesquisa
O sistema deve aceitar, para cada pesquisa, um texto de até 100 caracteres, opcionalmente um gênero e opcionalmente um ano de lançamento. A pesquisa deve estar associada ao perfil ativo na sessão do usuário. O texto pode ser omitido somente quando pelo menos um filtro for informado.

**Critério de aceitação:** Uma pesquisa com texto, com um ou ambos os filtros, ou somente com filtros é aceita. Uma pesquisa sem texto e sem filtros é rejeitada. Texto com mais de 100 caracteres é rejeitado.

### RF02 — Validar filtros
O sistema deve aceitar apenas gêneros existentes no catálogo e anos inteiros entre 1888 e o ano corrente. O filtro de ano deve corresponder a um ano específico. Cada pesquisa aceita no máximo um gênero e um ano.

**Critério de aceitação:** Gênero inexistente, ano fora do intervalo, ano não inteiro ou valores múltiplos para um mesmo filtro são rejeitados com indicação de entrada inválida.

### RF03 — Interpretar o texto de pesquisa
O sistema deve pesquisar o texto em títulos e palavras-chave do catálogo, ignorando diferenças entre maiúsculas e minúsculas, acentos e pontuação. Para consultas com mais de uma palavra, todos os termos devem corresponder ao título ou às palavras-chave do conteúdo.

**Critério de aceitação:** Um conteúdo cujo título ou palavras-chave correspondam a todos os termos da consulta, após a normalização definida, é considerado compatível; conteúdos sem correspondência a qualquer termo são excluídos.

### RF04 — Combinar critérios
O sistema deve combinar o texto, o gênero e o ano informados por meio de AND entre os critérios. Quando o gênero ou o ano não for informado, esse critério não deve restringir os resultados.

**Critério de aceitação:** Um conteúdo só é retornado se corresponder ao texto informado e a todos os filtros informados. Uma pesquisa apenas com filtros retorna conteúdos que atendam a todos eles.

### RF05 — Limitar resultados ao catálogo pesquisável
O sistema deve pesquisar filmes e séries registrados no catálogo e marcados como disponíveis para pesquisa. Filmes e séries devem poder aparecer juntos nos resultados; não deve haver filtro por tipo nesta funcionalidade.

**Critério de aceitação:** Conteúdos não marcados como disponíveis para pesquisa não aparecem. Conteúdos compatíveis dos dois tipos podem aparecer na mesma resposta.

### RF06 — Aplicar personalização ao perfil ativo
Quando os dados do perfil estiverem disponíveis, o sistema deve usar as preferências de gênero, o histórico de visualização e as avaliações anteriores para ordenar os resultados. A personalização não deve incluir conteúdos que não correspondam aos critérios nem excluir conteúdos compatíveis.

Para o cálculo da pontuação de personalização, o sistema deve aplicar, para cada gênero do conteúdo:
- **+3 pontos** se o gênero estiver entre as preferências declaradas do perfil;
- **+1 ponto** se houver no histórico do perfil ao menos um conteúdo daquele gênero assistido em pelo menos 80%;
- **+2 pontos** se a média das avaliações do perfil para conteúdos daquele gênero for igual ou superior a 4, numa escala de 1 a 5;
- **−2 pontos** se essa média for igual ou inferior a 2.

Nos demais casos, o sinal correspondente vale zero. A pontuação do conteúdo é a soma dos pontos de seus gêneros.

**Critério de aceitação:** Em resultados com a mesma relevância textual, conteúdos com maior pontuação de personalização aparecem antes. A presença de qualquer sinal de personalização não altera quais conteúdos correspondem aos critérios.

### RF07 — Tratar dados de perfil ausentes ou indisponíveis
Na ausência de perfil ou de um dos sinais de personalização, o sistema deve atribuir zero ao sinal ausente e processar a pesquisa com os demais dados disponíveis. Se o serviço de perfil estiver indisponível, o sistema deve executar a pesquisa sem personalização.

**Critério de aceitação:** A falta de preferências, histórico ou avaliações não impede a pesquisa. Se o serviço de perfil estiver indisponível, a resposta contém resultados ordenados sem pontuação de personalização.

### RF08 — Ordenar resultados
O sistema deve ordenar os resultados primeiro pela relevância textual e, dentro de cada nível de relevância, pela pontuação de personalização em ordem decrescente. A relevância textual deve seguir esta ordem: correspondência exata do texto normalizado com o título; título iniciado pelo texto normalizado; texto normalizado contido no título; correspondência somente em palavras-chave. Em empates, o sistema deve ordenar pelo título em ordem alfabética crescente e, persistindo o empate, pelo identificador do conteúdo em ordem crescente. Em pesquisas sem texto, todos os resultados devem ter a mesma relevância textual.

**Critério de aceitação:** Dadas correspondências de diferentes níveis, os resultados aparecem na ordem definida. Empates de relevância e pontuação seguem a ordenação por título e identificador.

### RF09 — Retornar resultados paginados
O sistema deve retornar os resultados em páginas, com 20 itens por padrão e aceitando um limite solicitado de até 50 itens por página. A resposta deve informar a página atual, os itens retornados e se há uma próxima página. Cada item deve conter, no mínimo, identificador, título, tipo (filme ou série), ano de lançamento e gêneros.

**Critério de aceitação:** Sem limite informado, a resposta contém no máximo 20 itens. Com limite válido, contém no máximo o limite solicitado. O indicador de próxima página corresponde à existência de mais resultados.

### RF10 — Informar ausência de resultados
Quando nenhum conteúdo corresponder aos critérios, o sistema deve retornar uma resposta bem-sucedida com uma lista vazia.

**Critério de aceitação:** Uma pesquisa válida sem correspondências retorna lista vazia, sem ser apresentada como erro de sistema.

### RF11 — Tratar entradas inválidas
O sistema deve rejeitar pesquisas com texto vazio ou composto apenas por espaços quando nenhum filtro tiver sido informado, critérios inválidos conforme RF02 ou parâmetros de paginação fora dos limites definidos em RF09.

**Critério de aceitação:** Cada entrada inválida produz uma resposta de validação que identifica o parâmetro inválido e não retorna resultados de uma pesquisa anterior.

### RF12 — Tratar falhas de serviços
Se o catálogo estiver indisponível ou a pesquisa exceder o tempo limite definido, o sistema deve informar que a pesquisa não pôde ser concluída. A indisponibilidade do serviço de perfil deve ser tratada conforme RF07.

**Critério de aceitação:** Uma falha do catálogo ou tempo limite resulta em resposta de erro, sem apresentar resultados como se fossem completos. Uma falha somente no serviço de perfil não impede a busca.

### RF13 — Isolar pesquisas e dados de perfil
O sistema deve associar cada resposta aos critérios e ao perfil que originaram a requisição. Se uma identificação de perfil for enviada na requisição, o sistema deve validar que ela corresponde a um perfil autorizado ao usuário autenticado; caso contrário, deve rejeitar a requisição.

**Critério de aceitação:** Requisições simultâneas com critérios ou perfis distintos retornam resultados correspondentes a cada requisição. Uma tentativa de consultar perfil não autorizado é rejeitada, sem retornar dados ou resultados personalizados desse perfil.

# Requisitos não funcionais

### RNF01 — Tempo de resposta
O tempo de resposta da pesquisa deve ser de até 2 segundos no percentil 95 e de até 4 segundos no percentil 99, medido do recebimento da requisição pelo serviço até o envio da resposta completa. Esses limites devem ser atendidos com catálogo de até 100.000 conteúdos, pesquisa personalizada e até 100 requisições simultâneas.

**Critério de aceitação:** Em teste de carga de 15 minutos nas condições definidas, pelo menos 95% das respostas são enviadas em até 2 segundos e pelo menos 99% em até 4 segundos.

### RNF02 — Capacidade de chamadas simultâneas
O sistema deve processar corretamente pelo menos 100 pesquisas simultâneas, sem misturar critérios, resultados ou dados de perfil.

**Critério de aceitação:** Um teste com 100 requisições simultâneas, incluindo pesquisas associadas a perfis diferentes, retorna para cada requisição resultados compatíveis com seus próprios critérios e perfil.

### RNF03 — Comportamento sob sobrecarga
Quando a capacidade de 100 pesquisas simultâneas for excedida, o sistema deve rejeitar as requisições excedentes com resposta de sobrecarga, sem comprometer as requisições já aceitas.

**Critério de aceitação:** Ao exceder a capacidade definida, as requisições excedentes recebem resposta HTTP 429, e as requisições aceitas continuam atendendo aos limites de isolamento de dados do RNF02.

### RNF04 — Integridade das respostas concorrentes
A resposta de uma pesquisa deve permanecer vinculada à requisição que a originou, ainda que outras pesquisas do mesmo usuário ou de outros usuários sejam iniciadas ou concluídas em paralelo.

**Critério de aceitação:** Em teste com requisições concorrentes e concluídas fora de ordem, cada resposta contém apenas resultados relativos aos parâmetros e ao perfil da respectiva requisição.

### RNF05 — Validação de desempenho
Os limites de desempenho definidos em RNF01 devem ser medidos em teste automatizado de carga, registrando o tempo de resposta individual e os percentis 95 e 99.

**Critério de aceitação:** O relatório do teste apresenta o volume de requisições, o tamanho do catálogo, a simultaneidade e os percentis de resposta necessários para verificar RNF01.