# Avaliação de estratégias de Engenharia de Prompt na qualidade percebida de requisitos de software

Materiais suplementares do Trabalho de Conclusão de Curso de Patrick Marques — Ciência da Computação, Atitus Educação, 2026.

## Objetivo

Investigar a qualidade percebida de requisitos de software gerados por IA generativa mediante três estratégias de engenharia de prompt: Zero-Shot, Few-Shot e Chain-of-Thought (CoT). O cenário simulado consiste na pesquisa e filtragem de filmes e séries em uma plataforma de streaming, considerando o perfil do usuário. Não foi implementada a funcionalidade de streaming.

## Aplicação de chat

A aplicação foi desenvolvida para centralizar a comunicação com modelos de IA e registrar métricas de execução. A documentação técnica histórica descreve um backend em Go, frontend HTML/CSS/JavaScript e execução em Docker, com suporte a múltiplos provedores. No experimento foi utilizado exclusivamente o modelo identificado nos registros como `gpt-6-luna`, do provedor OpenAI, mantendo o modelo constante entre as condições.

O pesquisador envia o prompt pelo chat; o backend encaminha a solicitação à API do provedor, recebe a resposta e a disponibiliza na interface. Os registros de geração no Langfuse contêm entrada, saída, modelo, provedor, tokens e latência. Os arquivos exportados em formato OTLP foram utilizados na análise. O custo foi estimado a partir dos tokens e dos preços adotados no artigo, não correspondendo necessariamente à cobrança efetiva.

```mermaid
flowchart LR
    A[Pesquisador] --> B[Chat]
    B --> C[Backend Go]
    C --> D[API OpenAI]
    D --> C
    C --> B
    C --> E[Langfuse]
    E --> F[Logs OTLP]
    B --> G[Requisitos gerados]
    G --> H[Questionário]
    H --> I[Análise em Python]
    F --> I
```

O diagrama representa o fluxo lógico da pesquisa, não a topologia física de implantação.

## Delineamento experimental

Os mesmos 20 participantes avaliaram três versões de requisitos, sem identificação da técnica empregada. Foram analisadas oito dimensões de qualidade e prontidão para implementação, além de categorias de requirement smells percebidos. A análise utilizou estatística descritiva, Friedman, Wilcoxon pareado com ajuste de Bonferroni e correlação de Spearman.

## Materiais suplementares

| Diretório | Conteúdo |
|---|---|
| [artigo](artigo/) | Artigo TCC e Apresentação. |
| [codigo-fonte](codigo-go-chat/) | Codigo da aplicação utilizada para coletar logs. |
| [dados](dados/) | Respostas anonimizadas. |
| [logs](logs/) | Três registros originais selecionados. |
| [prompts](prompts/) | Instruções completas das três condições. |
| [questionario](questionario/) | Destino da cópia do instrumento aplicado. |
| [requisitos](requisitos/) | Saídas originais registradas no Langfuse. |
