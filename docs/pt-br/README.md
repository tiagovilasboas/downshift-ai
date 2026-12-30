<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../brand/downshift-mark-darkbg.svg">
  <img src="../brand/downshift-mark-lightbg.svg" alt="Símbolo do Downshift" width="80">
</picture>

# Downshift

Economize tokens no Claude Code, no Codex e em outros agentes de programação.

**[Instalar](#comece-aqui)** · [Documentação](#documentação-e-comunidade) · [Benchmarks](#o-que-as-evidências-mostram) · [Agentes compatíveis](#funciona-com-seu-harness-de-programação) · [Site](https://downshift-ai.app/pt-br/) · [English](../../README.md)

<a href="https://downshift-ai.app/pt-br/#action">
<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="../brand/readme-media/hero-phone-pt-dark.webp">
  <source media="(max-width: 600px)" srcset="../brand/readme-media/hero-phone-pt-light.webp">
  <source media="(prefers-color-scheme: dark)" srcset="../brand/readme-media/hero-pt-dark.webp">
  <img src="../brand/readme-media/hero-pt-light.webp" width="100%" alt="Veja a sessão gravada no Claude Code. O Downshift mostra a falha de um teste ao lado de três subagentes trabalhando com Haiku, Sonnet e Opus.">
</picture>
</a>

[Ver a sessão gravada](https://downshift-ai.app/pt-br/#action) · [Beta](https://github.com/tiagovilasboas/downshift-ai/releases) · [Apache 2.0](../../LICENSE)

</div>

**A marcha certa para cada tarefa.** Em inglês, *downshift* é reduzir a marcha do carro. Aqui é a mesma ideia: a tarefa simples vai para um modelo de IA mais leve, a difícil fica com o mais forte, e o agente não gasta tokens lendo o log inteiro de um teste que passou. Assim, o limite do seu plano rende mais.

O Downshift é uma CLI (um programa de terminal) gratuita e de código aberto para quem usa agentes de programação, como o Claude Code e o Codex. Ele encurta a saída dos comandos antes que o agente a leia. Nas integrações compatíveis, também aplica o modelo escolhido para cada subagente, o ajudante que cuida de uma parte do trabalho. Se um teste falha, o agente ainda recebe o erro e o código de saída. [Por que esse nome](#por-que-o-nome-downshift)

<a id="onde-o-downshift-atua"></a>
<a id="otimização-de-tokens-para-agentes-de-programação"></a>
## O que o Downshift faz

| Recurso | O que acontece na sessão |
| --- | --- |
| [Compactação](guias/compactacao-e-ccr.md) | O Downshift resume os testes que passaram e agrupa linhas repetidas nas saídas compatíveis. |
| [Recuperação](../guides/ccr.md) | O Command Context Recovery (CCR) guarda as saídas permitidas na sua máquina. Use `downshift retrieve <id>` para recuperar o original. |
| [Roteamento](guias/roteamento-de-modelos.md) | O agente principal escolhe o modelo e o esforço de cada subagente. Nas integrações compatíveis, o Downshift aplica essa escolha dentro da sua política. |
| [Relatórios locais](../guides/report.md) | `downshift report` mostra quais modelos rodaram e estima quantos tokens a compactação poupou. |

[Quando usar o Downshift](../guides/when-to-use.md) · [Matriz de suporte](../reference/harness-matrix.md)

## Comece aqui

Escolha uma das opções de instalação. O compactador também funciona sozinho, sem um agente de programação.

**macOS e Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.sh | bash
```

**Windows (PowerShell, amd64)**

```powershell
irm https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.ps1 | iex
```

Homebrew: `brew install tiagovilasboas/tap/downshift` (o tap pode ficar atrás da release mais recente)

**Depois, no seu repositório**

```bash
downshift setup --dry-run   # mostra o diff padrão completo, não grava nada
downshift setup             # assistente; pergunta antes de gravar
downshift doctor
```

Abra uma nova sessão do harness, deixe-a criar um subagente e rode `downshift session`.

O assistente mostra as mudanças em hooks, MCP, skills e política de sessão antes de pedir confirmação. No Claude Code, o perfil *Complete* e a opção `--yes` também definem `"model": "opusplan"` e ativam o modo de plano para novas sessões quando essas opções ainda não têm valor. Use `--no-session-policy` para pular as duas mudanças.

[Releases](https://github.com/tiagovilasboas/downshift-ai/releases) · [Instalação](../guides/install.md) · [Início rápido](guias/inicio-rapido.md) · [Configuração](../guides/config.md) · [Atualizar](../reference/cli.md#downshift-update) · [Desfazer configuração](../reference/cli.md#downshift-setup) · [Desinstalar](../reference/cli.md#downshift-uninstall)

**O que mudou:** [Release mais recente](https://github.com/tiagovilasboas/downshift-ai/releases/latest) · [Changelog](../../CHANGELOG.md)

## Veja em ação

<p align="center">
<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="../brand/readme-media/demo-phone-pt-dark.svg">
  <source media="(max-width: 600px)" srcset="../brand/readme-media/demo-phone-pt-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="../brand/readme-media/demo-pt-dark.svg">
  <img src="../brand/readme-media/demo-pt-light.svg" width="860" alt="Aplicativo do Claude com a barra e o painel de agentes do Downshift, em quatro momentos: um pedido sendo digitado, uma rodada de testes com falha lida em 13 de 147 linhas, três subagentes rodando em três modelos e um diff de 185 linhas lido em 22">
</picture>
</p>

Nesta [sessão gravada](https://downshift-ai.app/pt-br/#action), o Claude Code leu 13 das 147 linhas dos testes, incluindo a falha. Três subagentes trabalharam em paralelo. Em seguida, o agente leu 22 linhas de um diff de 185.

As saídas e as contagens vêm de uma execução com o Downshift 0.43.0 em 24 de dezembro de 2026, num projeto de exemplo inspirado no One Billion Row Challenge. A animação recria a conversa, os títulos das tarefas, a janela e o ritmo. O código do próprio Downshift desenha a barra e o painel. Os resultados variam.

## Veja em um comando

`go test -v` em um pacote deste repositório, do jeito que o agente leria, puro e pelo Downshift:

```text
$ go test -v ./internal/docscheck/                          # 1.655 bytes
$ downshift compact -- go test -v ./internal/docscheck/     # 163 bytes
Go test -v: PASS (19 passed, 0 failed, 0 skipped) in (cached)
Package: github.com/tiagovilasboas/downshift-ai/internal/docscheck
[downshift retrieve 8d11f1554dcf]
```

Mais comandos, dos arquivos de teste públicos deste repositório, rodados na v0.44.0:

| Comando | Antes | Depois | O que fica |
| --- | --- | --- | --- |
| `go test -v` | 127 KB | 9 KB | O resultado de 244 testes e o que foi pulado |
| `git show` | 37 KB | 3 KB | O commit e seus 15 arquivos, com as linhas somadas e removidas |
| `pytest` | 8,1 KB | 3,1 KB | Os 12 testes que falharam, com arquivo e linha |
| `npm test` | 958 bytes | 736 bytes | A falha inteira: saída curta tem pouco para cortar |

[Veja cada um antes e depois](https://downshift-ai.app/pt-br/#compare)

<details>
<summary>Compactação, recuperação e apps de desktop</summary>

## Reduza a saída dos comandos e mantenha os detalhes

Um comando suportado é executado normalmente. O Downshift mostra uma versão mais curta ao agente, preservando o código de saída e os detalhes de falhas. Com o **Command Context Recovery (CCR)** ativado, a saída bruta elegível pode ser armazenada localmente e recuperada depois; linhas repetidas podem ser agrupadas no resultado exibido. O encapsulamento depende do harness, e a execução direta do compactor está disponível. A redução da saída varia conforme o comando e o formato.

```bash
# Roda qualquer comando permitido pelo compactor:
downshift compact -- go test ./...
```

O Downshift reconhece formas específicas de comandos de teste, build, lint, Git e infraestrutura. Formatos reconhecidos podem ser compactados ou repassados conforme a família e a saída. Formatos de saída desconhecidos permanecem brutos; um comando fora da lista permitida é recusado pelo encapsulador e pode ser executado diretamente. Os detalhes de falhas e o código de saída são preservados. Consulte a referência de ferramentas para conhecer as formas exatas.

[Compactação](guias/compactacao-e-ccr.md) · [Ferramentas suportadas](../reference/supported-tools.md) · [CCR](../guides/ccr.md)

### Apps do desktop: computer use com menos tokens

Um agente que controla apps do desktop com o `agent-desktop` lê a árvore de acessibilidade do app em JSON depois de cada ação. O Downshift compacta essas leituras também:

- **Primeira leitura de uma janela:** uma linha por elemento, sem perder campo (um teste decodifica de volta para o mesmo JSON).
- **Releitura da mesma janela:** só as linhas que mudaram, com a leitura completa a um `downshift retrieve` de distância.
- **Todo harness:** automático no Claude Code fora do modo auto (e em reescritas pré-execução somente leitura onde suportado); nos outros, por `downshift compact -- agent-desktop snapshot ...`.

Em fixtures sintéticos, a primeira leitura teve de 53% a 60% menos bytes, uma releitura depois de uma ação 97% menos, e um ciclo ler, agir, conferir de três leituras 84,9% menos. Ainda não foi medido num desktop real.

```bash
downshift compact -- agent-desktop snapshot --app Files -i
```

[Guia do agent-desktop](guias/agent-desktop.md)

</details>

## O que as evidências mostram

Com o CCR ativo, a saída dos comandos e das leituras de desktop ocupou **72,8% menos bytes num benchmark de 202 fixtures**. A medição considera o tamanho da saída em um corpus sintético. [Benchmark e metodologia](referencia/benchmarks.md)

São medições separadas, com unidades e cargas de trabalho diferentes. Os totais do corpus sintético incluem apenas fixtures processadas pelo compactor e excluem fixtures preservadas. O resultado de roteamento é evidência histórica; ele não estabelece o efeito da implementação após O8. A economia no uso cotidiano sem restrições ainda não foi estabelecida. Estimativas de tokens baseadas em bytes não são uma fatura nem uma medida dos limites do plano.

**Na máquina do autor:** 21,5 milhões de tokens economizados nos 30 dias até 24 de dezembro de 2026, na estimativa líquida do `downshift report`. Inclui o trabalho no próprio Downshift e não é uma promessa. Veja [como o relatório conta](https://downshift-ai.app/pt-br/docs/report/) e rode `downshift report` para ver o seu número.

**Estudos controlados no Claude Code**

| Medição e resultado | Escopo |
| --- | --- |
| Compactação na sessão inteira<br>**4,9% [1,6%, 8,3%] menos tokens faturáveis** | Estudo controlado no Claude Code, 90 execuções em três tarefas com muita saída, mesma aceitação (29 de 45 em cada braço). Uma tarefa concentra a maior parte do efeito, e o teste de aceitação dela falhou em todas as execuções; só nas execuções aceitas o resultado é 0,8% [-3,3%, 4,9%], sem economia demonstrada ([estudo](../evidence/compaction-token-study-v2-2026-12-09.md)). |
| Negar ferramentas nativas sem uso<br>**32,8% [25,8%, 39,3%] menos leituras de cache**; tokens faturáveis sem mudança | Estudo controlado no Claude Code em duas tarefas, com 20 ferramentas negadas e a mesma aceitação (40 de 40 em cada braço). Só conta onde o plano contabiliza leituras de cache ([estudo](../evidence/tools-deny-study-2026-12-09.md)). |
| Effort `low` contra `medium`<br>**8,2% [3,1%, 12,8%] menos tokens faturáveis** | Estudo controlado no Claude Code em duas tarefas, mesma aceitação (40 de 40). Uma tarefa concentra a maior parte. É evidência para o effort que o usuário ou o orquestrador escolhe; o Downshift não o define ([estudo](../evidence/effort-study-2026-12-10.md)). |
| Roteamento de subagentes<br>**24,1% menos tokens por execução aceita** | Estudo controlado com 46 execuções no Claude Code para tarefas mecânicas, realizado antes da decisão O8. |

**Compactação de saída, medida em bytes**

| Medição e resultado | Escopo |
| --- | --- |
| Compactação de saída sem perda<br>**57,5% menos bytes** | 131 fixtures sem perda em um corpus sintético. |
| Compactação de saída com CCR<br>**72,8% menos bytes** | Corpus sintético de 202 fixtures (57,6% com CCR desligado), saída de comandos e leituras do agent-desktop; repetições exibidas podem ser agrupadas e a saída bruta pode ser recuperada, menos a de `curl`, `wget`, `glab`, `ps` e `env`, que nunca é guardada. |
| Compactação balanced, saídas grandes<br>**80,9% menos bytes** | 4 saídas reais deste repositório acima de 16 KB (`go test -v`, `git show`, `git log -p`, `grep -rn`); 45,2% só com o compressor sem perda. As linhas cortadas voltam com `downshift retrieve`. |

[Benchmark de compactação](referencia/benchmarks.md) · [Estudo de roteamento](../evidence/four-arm-mechanical-2026-10-21.md) · [Guia de evidências](../guides/evidence.md)

### Reproduza você mesmo

A partir de um clone deste repositório, com Go e Python 3: valide compactação, recuperação sem perdas no CCR, preservação de falhas em testes, bypass automático anti-loop e invariância de cache de prompt direto no binário compilado, sem gastar tokens de API:

```bash
make bench-proof
```

Para rodar testes pareados **Off vs. Downshift** ao vivo no Claude Code ou no Codex (medindo taxa de aceitação objetiva com `go test` oculto além de tokens faturáveis e `cache hit %`), use o kit em [como reproduzir o benchmark](../guides/reproduce-benchmark.md).

O projeto também publica estudos com resultado negativo ao lado dos positivos: dois lotes controlados pré-v0.20 no Claude Code não mostraram queda nos tokens faturáveis quando os comandos já vinham curtos ou encadeados ([estudo de compactação](../evidence/compaction-token-study-2026-11-16.md), [estudo pós-O8](../evidence/post-o8-mechanical-study-2026-11-16.md)), o que motivou as expansões de corte pós-execução (4 KiB), pipes/cadeias e saída não classificada na `v0.18`–`v0.20`.

## Funciona com seu harness de programação

O Downshift foi criado com Claude Code e oferece suporte a outros harnesses em diferentes estágios de verificação. **Suportado** significa que o `doctor` verificou o hook em uma sessão real; **Beta** significa que o hook rodou em uma sessão real e está documentado, mas o `doctor` ainda não o verificou; **Experimental** significa que o efeito não foi confirmado ou foi visto uma vez. Critérios e evidências: [níveis de suporte](../reference/harness-matrix.md#support-tiers).

| Harness | Nível | Evidência de roteamento |
| --- | --- | --- |
| Claude Code | Suportado | Reescrita observada em um subagente real; o `doctor` a lê de sessões reais. |
| Codex | Beta | Reescrita emitida; aplicação inferida, sem observação direta. Precisa da flag de hooks e da confiança via `/hooks`; o `doctor` lê a flag e indica a correção. |
| OpenCode | Beta | Roteamento e uso do subagente observados no OpenCode 2.2.5 pelo plugin ponte. |
| KiroCrew | Beta | Bloqueio por política e nova tentativa observados; sem reescrita de modelo no lugar. |
| Kiro IDE | Beta | Payload do hook capturado ao vivo; só observação, sem reescrita. |
| Grok Build (antes Cursor) | Experimental | Reescrita emitida; aplicação pelo executor não confirmada. |
| Antigravity | Experimental | Um subagente observado em uma versão (2.21.1); troca de modelo não verificada no 2.38. |

Os modelos disponíveis para um harness ou sessão não são considerados disponíveis automaticamente em outro. Consulte a [matriz completa de harnesses](../reference/harness-matrix.md) para detalhes de integração, evidências e limites.

## Veja seus agentes em ação

O Downshift inclui perfis de agentes e playbooks de orquestração para pesquisa, implementação, revisão, segurança, documentação e outras atividades. Um líder coordena o trabalho independente e reúne os resultados.

<a id="5-agent-orchestration-context-triggers"></a>
### Orquestração de agentes (gatilhos contextuais)

No chat do seu harness de programação, descreva sua tarefa e digite:
- `downshift full-power` (alias `potencia-total`): ativa os líderes de domínio respeitando o teto de capacidade da sessão.
- `downshift shift <squad>`: ativa um domínio específico (`core`, `quality`, `security`, `performance`, `support`, `leadership`).

[Guia de agentes](../guides/agents.md) · [Catálogo de agentes](../agents/README.md) · [Skills](../../skills/README.md)

### O painel de agentes

No Claude Code, abra `/ds-agents` para acompanhar as tarefas. O símbolo ✓ indica um modelo observado. O símbolo ⇄ indica que o Downshift trocou o modelo ao criar o subagente. O painel apenas acompanha a sessão. [Guia do painel](../../mods/downshift-agents/README.md)

<details>
<summary>Como o Downshift aplica sua política de modelos</summary>

## Roteie subagentes dentro da sua política

O orquestrador escolhe o trabalho a delegar. O Downshift aplica decisões de modelo na criação do subagente, sujeito à sua política e às informações de modelos conhecidas para aquele harness e sessão. Quando não consegue estabelecer uma escolha segura, mantém o modelo solicitado.

A profundidade da integração varia. Uma reescrita emitida pelo Downshift, por si só, não comprova que o harness a aplicou. O código de roteamento do Downshift não faz uma chamada adicional a LLM. A escolha se aplica à criação do subagente; o Downshift não altera o modelo da sessão principal no meio do turno.

[Roteamento de modelos](guias/roteamento-de-modelos.md) · [Política](../guides/policy.md) · [Modelos da sessão](../reference/session-models.md)

### Pilha completa

O Downshift recomenda quatro camadas, e cada uma corta um gasto diferente: o roteamento escolhe modelo e esforço por subagente (cota), o `downshift compact` corta a saída de comandos antes de o modelo vê-la (o original fica guardado para `downshift retrieve`), um indexador de grafo de código como o Graphify responde "onde está X?" pelo grafo, e o proxy Headroom comprime o que ainda chega à API. O Downshift é dono das duas primeiras e nunca instala as outras duas. A economia combinada ainda não foi medida; depende de um benchmark. [A pilha completa (EN)](../guides/companions.md#the-full-stack)

</details>

## Feito para inspeção e controle

- Hooks falham abertos: erros ou timeouts mantêm a criação do subagente solicitada sem alteração.
- O roteamento é local e não faz uma chamada adicional a LLM. A telemetria registra contagens, hashes e tempos, sem registrar prompts. O setup também pede para contar a instalação: um código aleatório, no máximo uma vez por dia de uso; `downshift setup --no-count` desliga ([detalhes](../features/telemetry.md#install-count)).
- O CCR pode armazenar saídas brutas de comandos localmente. A sanitização cobre formatos comuns de credenciais, mas segredos em formatos arbitrários podem permanecer; consulte as [limitações de saída bruta](../reference/known-limitations.md#raw-output-kept-by-ccr) e a configuração antes de usá-lo com saídas sensíveis.
- Workers com escrita exigem ativação explícita e usam worktrees separados. O Downshift não mescla suas branches nem oferece uma etapa de aprovação para deploys e outras ações de risco.

[Segurança](../features/safety.md) · [Telemetria](../features/telemetry.md) · [Limitações conhecidas](../reference/known-limitations.md)

<details>
<summary>Relatórios locais, comandos e cache de prompts</summary>

## AI FinOps para agentes de programação

O Downshift traz observabilidade local de custos de IA e engenharia de contexto para agentes de programação: acompanhe a economia líquida de tokens frente ao comportamento padrão do harness, inspecione o roteamento de modelos e esforço dos subagentes e encontre oportunidades de otimização com `downshift report`, `downshift stats` e `downshift discover`. Os relatórios distinguem compactação medida, estimativas e unidades relativas de cota; não são faturas nem uma plataforma corporativa centralizada de FinOps.

## Por que usar Downshift além de `/compact` e roteamento nativo?

- **Cache de prompt preservado por construção:** o Downshift não troca o modelo da sessão principal no meio do turno nem reescreve histórico já enviado. O roteamento atua na fronteira do subagente e a compactação ocorre na entrada da saída de ferramentas, enquanto `downshift stats --detail` e `downshift report --full` expõem `cache hit %` e `cache write` por harness ([Segurança de prompt cache](../features/prompt-cache-safety.md)).
- **Compactação orientada a sinal com anti-loop ativo:** seis test runners preservam falhas linha a linha; quando uma saída não reconhecida falha duas vezes seguidas na mesma sessão (`anti_loop_bypass`), o corte com perda é desligado automaticamente para entregar o log bruto na terceira tentativa, e o `downshift report` mede o percentual recuperado via `downshift retrieve` (`% of cut`).
- **Independência de fornecedor:** integrações para vários harnesses em diferentes [níveis de suporte](#funciona-com-seu-harness-de-programação); `downshift compact -- <cmd>` funciona em qualquer shell.
- **FinOps local transparente e política nas suas mãos:** Fornecedores otimizam dentro de padrões opacos. O Downshift coloca pisos de tier e regras explícitas em `.downshift/policy.json` e mede localmente retrabalho por veredito, cobertura não compactada e saúde do cache, sem enviar prompts para fora da máquina.

| Comando | Descrição e Finalidade |
|---|---|
| `downshift setup [--dry-run]` | Configura hooks nos harnesses detectados com prévia |
| `downshift doctor` | Diagnóstico de integridade do ambiente; cada verificação com falha traz a correção sugerida (`fix`) |
| `downshift compact -- <cmd>` | Executa comando permitido com compactação de saída limpa |
| `downshift retrieve <id>` | Recupera saída bruta mantida no buffer seguro do CCR |
| `downshift session [--why]` | Exibe a árvore de subagentes da sessão e a justificativa das decisões |
| `downshift stats` | Resumo de decisões de roteamento e estimativa de tokens economizados |
| `downshift report` | Relatório consolidado de tokens direcionados por tarefa concluída |
| `downshift policy check` | Valida sintaxe e semântica do `policy.json` |
| `downshift quota` | Diagnóstico de cotas e janelas de consumo dos provedores |
| `downshift mcp serve` | Inicia servidor MCP local via stdio (13 ferramentas nativas) |

</details>

## Perguntas frequentes

<details>
<summary>Como reduzir o consumo de tokens no Claude Code, no Codex ou no Grok Build (antes Cursor)?</summary>

Instale o Downshift e rode `downshift setup`. A saída dos comandos suportados é compactada antes de entrar na janela de contexto, e, onde o harness aplica a reescrita, cada subagente roda no modelo escolhido para ele, dentro da sua política. No Claude Code e no OpenCode, os comandos são reescritos automaticamente para a forma compacta (no Codex, no Cursor e no Antigravity, só comandos únicos somente leitura); nos outros, o agente roda `downshift compact -- <comando>`. Confira seus números com `downshift session` e `downshift report`. [Guia](https://downshift-ai.app/pt-br/guias/economizar-tokens-claude-code/)

</details>

<details>
<summary>Subagentes do Claude Code gastam meu limite de uso mais rápido?</summary>

Podem gastar. Cada subagente começa com um contexto novo e faz as próprias requisições, que contam no mesmo limite da conversa principal, e roda no seu modelo principal, a menos que algo defina outro. Coloque os subagentes de rotina num modelo menor: `downshift policy init` grava um perfil `explore` que manda o Explore para o tier pequeno. [Guia](https://downshift-ai.app/pt-br/guias/subagentes-gastam-limite-claude-code/)

</details>

<details>
<summary>O Downshift economiza meu limite de uso do Claude Code?</summary>

Ainda não foi medido. O Downshift mostra os tokens que rodaram abaixo do modelo da sessão e os bytes que a compactação removeu. Como um plano converte tokens nos limites de 5 horas e semanal não é público, então não afirmamos economia de limite. [Guia](https://downshift-ai.app/pt-br/guias/limite-de-uso-claude-code/)

</details>

<details>
<summary>O roteamento de subagentes quebra o cache de prompt?</summary>

Não. A escolha vale para o subagente inteiro, não para turnos da sessão principal, que mantém um único modelo durante toda a conversa.

</details>

<details>
<summary>Qual a diferença para o /compact?</summary>

O `/compact` resume o histórico que já está na janela de contexto. O Downshift encolhe a saída dos comandos antes que ela entre. Os dois se complementam.

</details>

<details>
<summary>Qual a diferença para o CLAUDE_CODE_SUBAGENT_MODEL?</summary>

Essa variável define um modelo padrão para todo subagente que nada mais configura. O Downshift aplica o modelo escolhido para cada subagente dentro de uma política declarada, mantém o modelo pedido na dúvida, registra onde os tokens rodaram e tem integrações para Codex e OpenCode (Beta) e Grok Build (Experimental).

</details>

## Por que o nome Downshift

Em inglês, *downshift* é reduzir a marcha do carro. Ninguém dirige o dia inteiro na mesma marcha: ela muda com a estrada. Com agentes de programação é igual: renomear um arquivo pede pouco, e um bug difícil pede muito.

**A marcha certa para cada tarefa**

| A tarefa | A marcha | No Claude Code, por exemplo |
| --- | --- | --- |
| Procurar um trecho, renomear, rodar um comando | Pequena | Haiku |
| Implementar ou corrigir com um teste claro | Média | Sonnet |
| Arquitetura, ou um bug com várias causas possíveis | Máxima | Opus |

Reduzir não é usar sempre o mais barato. Na dúvida, o Downshift mantém o modelo que o agente pediu.

- **Cada tarefa no modelo certo.** O agente principal divide o trabalho com ajudantes, os subagentes, e escolhe um modelo para cada um. Você define os limites, e o Downshift aplica a escolha onde a ferramenta permite.
- **Menos texto para ler.** Testes e outros comandos imprimem muito texto, e ler tudo gasta tokens. O Downshift encurta a saída dos comandos compatíveis antes de o agente ler. Se um teste falha, o agente ainda recebe o erro.
- **Grátis e de código aberto.** Você pode ler o código e conferir o que medimos e o que ainda não provamos.

<details>
<summary>Por que criei o Downshift e a pesquisa por trás do projeto</summary>

**Para caber no plano de entrada.** Quem ganha em real pensa duas vezes antes de sair do Claude Pro para o Max, ou do ChatGPT Plus para o Pro: o preço sobe umas cinco vezes. O Claude Code e o Codex já vêm nesses planos de entrada, então o jeito é fazer o limite render. É para isso que o Downshift existe. Ele é grátis e de código aberto.

**Por que talvez você não conheça.** O Downshift ainda não é popular, e foi escolha minha. Eu queria primeiro ter algo que valesse a pena usar, que economizasse tokens, orquestrasse agentes e mostrasse as medições com as ressalvas. Agora é hora de divulgar.

<sub>Tiago Vilas Boas, autor do Downshift. Preços mensais vistos em 24/12/2026: Claude Pro US$ 20 e Max US$ 100; ChatGPT Plus R$ 99,90 e Pro a partir de R$ 525. [Preços do Claude](https://claude.com/pricing) · [Preços do ChatGPT](https://chatgpt.com/pricing)</sub>

## A pesquisa por trás do design

O design do Downshift parte dos trabalhos publicados pela Anthropic sobre orquestração. Um líder forte planeja e confere, workers mais baratos fazem trabalho delimitado, e cada agente a mais precisa pagar os tokens que gasta.

- [How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) (2025): um líder Opus com subagentes Sonnet superou um único agente Opus em 90,2% em pesquisa, com cerca de 15× os tokens de um chat. O mesmo texto observa que programação se paraleliza menos que pesquisa.
- [Patterns and problems in emerging multiagent systems](https://www.anthropic.com/research/multiagent-systems) (2026): um enxame coordenado encontrou 266 vulnerabilidades contra 21 dos agentes independentes, em boa parte por cobrir mais terreno; nos mesmos diretórios, os tokens por achado foram comparáveis.
- [Riemann zeta research with 60 subagents](https://www.anthropic.com/research/riemann-zeta) (2026): de 60 subagentes, 2 desenvolveram as ideias centrais, 30 tentaram e falharam, e 13 validaram os argumentos.

Como cada achado vira um princípio de design, e o que ele não mostra: [True north](../true-north.md) · [Reconciliação](../evidence/anthropic-references-benchmark-reconciliation-2026-11-07.md)

</details>

## Documentação e comunidade

[Início rápido](guias/inicio-rapido.md) · [Referência de CLI](../reference/cli.md) · [Arquitetura](../design/architecture.md) · [English](../../README.md) · [Artigo: como economizar tokens no Claude Code](https://dev.to/tiagovilasboas/como-economizar-tokens-no-claude-code-conheca-o-downshift-4f0m)

Guias no site: [Limite de uso do Claude Code](https://downshift-ai.app/pt-br/guias/limite-de-uso-claude-code/) · [Limite semanal](https://downshift-ai.app/pt-br/guias/limite-semanal-claude-code/) · [Subagentes e o limite de uso](https://downshift-ai.app/pt-br/guias/subagentes-gastam-limite-claude-code/) · [Limite de uso do Codex](https://downshift-ai.app/pt-br/guias/limite-de-uso-codex/) · [Limite de uso do Cursor](https://downshift-ai.app/pt-br/guias/limite-de-uso-cursor/) · [Effort e tokens de raciocínio](https://downshift-ai.app/pt-br/guias/effort-e-tokens-de-raciocinio-claude-code/) · [Economizar tokens](https://downshift-ai.app/pt-br/guias/economizar-tokens-claude-code/) · [Todos os guias](https://downshift-ai.app/pt-br/guias/)

Encontrou um problema ou quer contribuir? Leia o [guia de contribuição](../../CONTRIBUTING.md) ou [abra uma issue](https://github.com/tiagovilasboas/downshift-ai/issues).

<a id="navegação-da-documentação"></a>
<details>
<summary>Arquitetura em português, documento por documento</summary>

A estrutura abaixo detalha cada etapa do ciclo de vida da requisição, combinando os objetivos de arquitetura de produto com os respectivos pontos de código:

| Documento | Foco | O que cobre |
|---|---|---|
| [01 · Entrada do Fluxo](arquitetura/01-entrada.md) | Ciclo de Vida | O que o Downshift intercepta no stdin, limites de payload e o que é ignorado |
| [02 · Classificador](arquitetura/02-classificador.md) | Decisão | Heurísticas de regex, matriz de sinais ponderados e o limiar de confiança |
| [Visão BDI e fluxo completo (EN)](../design/architecture.md#read-the-decision-then-the-execution) | Arquitetura | Primeiro a lente conceitual, depois o caminho executado e os limites de observação |
| [03 · Gestão de Marchas](arquitetura/03-marcha.md) | Política | As faixas de capacidade (Small/Mid/Frontier), regras de downshift e upshift seguro |
| [04 · Fallbacks e Tolerância](arquitetura/04-fallbacks.md) | Resiliência | O contrato fail-open: como o sistema reage a erros sem quebrar o fluxo do dev |
| [05 · Catálogo e Sessão](arquitetura/05-catalogo-e-sessao.md) | Permissões | Preço de lista versus modelos realmente autorizados na sessão ativa (`session-models.json`) e, desde `downshift models discover`, os modelos que o próprio harness informa ([session-discovery](../reference/session-discovery.md), em inglês) |
| [06 · Adapters de Harness](arquitetura/06-harnesses.md) | Integração | Especificidades de integração: Claude Code (Suportado); Codex, OpenCode, KiroCrew e Kiro IDE (Beta); Grok Build (antes Cursor) e Antigravity (Experimental) |
| [07 · Boost semântico por hash](arquitetura/07-minilm.md) | Classificação | FNV em processo, centróides, condições de subida e privacidade; o nome do arquivo é histórico |
| [08 · Telemetria e Métricas](arquitetura/08-telemetria.md) | Observabilidade | Estrutura do `events.jsonl`, métricas normalizadas e auditoria sem vazamento de prompt |
| [09 · Decisões Técnicas e Trade-offs](arquitetura/09-decisoes.md) | Engenharia | Racional de arquitetura, compensações técnicas e próximos passos do projeto |
| [11 · Compressor Nativo de Contexto](../design/context-optimization.md) | Otimização | Compressor determinístico em Go e sensor de telemetria passiva |
| [13 · Plugin, skills e agente (EN)](../design/architecture.md#packaging-layers-what-an-agent-harness-loads) | Empacotamento | As cinco camadas que um harness carrega: memória (`AGENTS.md`), skills (`skills/`), hooks (binário; `hooks/hooks.json` no plugin), agente de exemplo (`agents/`) e o plugin do Claude Code (`/plugin install downshift --marketplace tiagovilasboas/downshift-ai`) |
| [14 · Companions (EN)](../guides/companions.md) | Ecossistema | Headroom como companion padrão (detectado e registrado, nunca instalado pelo Downshift), mods do Claude Code recomendados (You should know, Token Weather, Replay Theater, reflect-mod), padrões que o Downshift segue mas não empacota |

</details>

## Licença

[Apache License 2.0](../../LICENSE). [Downshift by Tiago Vilas Boas](https://github.com/tiagovilasboas/downshift-ai).
