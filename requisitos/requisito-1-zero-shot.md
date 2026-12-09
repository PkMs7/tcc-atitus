# Requisitos de software — Pesquisa personalizada de filmes e séries

## 1. Objetivo

Permitir que o usuário pesquise filmes e séries e receba resultados relevantes tanto para a consulta informada quanto para seu perfil, respeitando suas preferências, restrições etárias e serviços disponíveis.

## 2. Premissas

- O sistema possui um catálogo de filmes e séries com metadados, como título, gênero, elenco, classificação indicativa e disponibilidade.
- O perfil pode conter preferências declaradas pelo usuário e, quando permitido, dados de uso, como avaliações e histórico de visualização.
- O usuário pode ter acesso a mais de um perfil, por exemplo, em uma conta familiar.
- A personalização complementa a busca: não deve impedir o usuário de encontrar títulos que não correspondam ao seu perfil.

## 3. Requisitos funcionais

### Busca

**RF-01 — Campo de pesquisa**  
O sistema deve disponibilizar um campo para buscar filmes e séries por título.

**RF-02 — Busca por metadados**  
O sistema deve permitir a busca por atributos do catálogo, incluindo, quando disponíveis: gênero, pessoa do elenco ou da equipe, ano de lançamento, idioma e palavras-chave.

**RF-03 — Tolerância a variações**  
O sistema deve considerar diferenças entre maiúsculas e minúsculas, acentuação e erros simples de digitação.

**RF-04 — Sugestões durante a digitação**  
O sistema deve apresentar sugestões de títulos ou termos relacionados enquanto o usuário digita, sem impedir que ele envie a consulta completa.

**RF-05 — Resultados sem correspondência**  
Se não houver resultados exatos, o sistema deve informar isso e, quando possível, apresentar resultados aproximados ou sugerir alterações na consulta.

### Personalização e perfil

**RF-06 — Uso do perfil selecionado**  
O sistema deve usar o perfil ativo para personalizar a ordem dos resultados. A personalização pode considerar preferências declaradas, gêneros favoritos, avaliações e histórico de visualização, conforme os dados disponíveis e as permissões concedidas.

**RF-07 — Prioridade da consulta**  
O sistema deve considerar primeiro a correspondência com a consulta e usar as preferências do perfil como fator adicional de ordenação. A personalização não deve ocultar completamente resultados relevantes para a consulta.

**RF-08 — Respeito a restrições etárias**  
O sistema deve respeitar a classificação etária definida para o perfil. Em perfis infantis ou restritos, títulos incompatíveis não devem ser exibidos, conforme as regras de controle parental do produto.

**RF-09 — Preferências de disponibilidade**  
Quando houver dados sobre os serviços acessíveis ao usuário, o sistema deve permitir priorizar ou filtrar títulos disponíveis nesses serviços.

**RF-10 — Explicação da personalização**  
Quando a ordenação for personalizada, o sistema deve indicar de forma simples o motivo da recomendação, por exemplo: “porque você gosta de ficção científica”.

**RF-11 — Controle da personalização**  
O sistema deve permitir que o usuário desative ou ajuste a personalização. A busca deve continuar funcionando sem esses dados.

**RF-12 — Separação entre perfis**  
O sistema deve aplicar somente os dados do perfil ativo e não deve usar o histórico de outro perfil da mesma conta para personalizar os resultados.

### Resultados e filtros

**RF-13 — Exibição de resultados**  
Cada resultado deve apresentar, conforme os dados disponíveis, título, imagem, tipo (filme ou série), ano, gêneros, classificação indicativa e disponibilidade.

**RF-14 — Filtros**  
O sistema deve permitir filtrar os resultados por critérios disponíveis no catálogo, como tipo, gênero, ano, idioma, classificação indicativa e serviço de streaming.

**RF-15 — Ordenação**  
O sistema deve permitir ordenar os resultados por relevância e, quando aplicável, por outros critérios, como ano de lançamento ou avaliação.

**RF-16 — Paginação ou carregamento incremental**  
O sistema deve permitir acessar mais resultados sem exigir uma nova consulta.

**RF-17 — Detalhes do título**  
Ao selecionar um resultado, o usuário deve poder acessar a página de detalhes do título ou iniciar a reprodução, quando disponível e autorizado.

## 4. Requisitos não funcionais

**RNF-01 — Desempenho**  
A busca deve apresentar resultados em até 2 segundos no percentil 95, para consultas comuns, sob condições normais de operação.

**RNF-02 — Segurança e privacidade**  
Os dados usados na personalização devem ser tratados de acordo com as políticas de privacidade e os requisitos legais aplicáveis. O acesso deve ser restrito ao perfil e à conta autorizados.

**RNF-03 — Transparência e controle**  
O produto deve informar quais categorias de dados podem ser usadas para personalização e oferecer uma forma acessível de revisar ou desativar esse uso.

**RNF-04 — Acessibilidade**  
O campo de busca, sugestões, filtros e resultados devem ser operáveis por teclado e compatíveis com tecnologias assistivas.

**RNF-05 — Disponibilidade**  
Se o componente de personalização estiver indisponível, a busca deve continuar funcionando com ordenação padrão, sem bloquear a consulta.

**RNF-06 — Consistência do catálogo**  
Os resultados e informações de disponibilidade devem refletir os dados mais recentes disponíveis no catálogo.

## 5. Critérios de aceitação

1. **Busca simples:** ao pesquisar um título existente, o sistema apresenta o título correspondente entre os resultados.
2. **Busca aproximada:** uma consulta com acento omitido ou erro simples de digitação ainda pode retornar o título correto.
3. **Personalização:** para a mesma consulta, dois perfis com preferências diferentes podem receber uma ordem diferente, sem que resultados relevantes sejam indevidamente ocultados.
4. **Perfil infantil:** um perfil com restrição etária não recebe títulos bloqueados pelas regras de controle parental.
5. **Desativação:** ao desativar a personalização, o sistema não usa preferências ou histórico para ordenar os resultados.
6. **Isolamento de perfis:** uma ação realizada em um perfil não altera a personalização de outro perfil da conta.
7. **Falha de personalização:** se os dados de perfil não puderem ser carregados, a pesquisa ainda retorna resultados pela relevância da consulta.

## 6. Dados mínimos necessários

- Catálogo: título, tipo, sinopse, gêneros, elenco e equipe, ano, idioma, classificação etária e disponibilidade.
- Perfil: identificador do perfil, restrições etárias e preferências configuradas.
- Dados de personalização, se autorizados: avaliações, títulos salvos, curtidas ou histórico de visualização.

A ausência de dados de perfil deve resultar em uma busca padrão, sem erro nem redução artificial da cobertura dos resultados.