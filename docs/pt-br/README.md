<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../brand/downshift-mark-darkbg.svg">
  <img src="../brand/downshift-mark-lightbg.svg" alt="Símbolo do Downshift" width="80">
</picture>

# Downshift

### Economize tokens no Claude Code, no Codex e em outros agentes de programação.

<p>
<img src="../brand/readme-media/readme-cover.webp" width="860" alt="Robô laranja de headset supervisionando de cima de um compactador. Uma picape preta traz caixas com saídas reais de comandos, 127 KB de go test e 96 KB de grep; caixas pequenas de 26 KB e 23 KB saem de empilhadeira para um caminhão">
</p>

Downshift é uma CLI open source que compacta a saída dos comandos suportados antes que o agente a leia, mantendo falhas e códigos de saída: 72,8% menos bytes num benchmark de 202 fixtures (corpus sintético, com a saída bruta guardada localmente; 57,6% sem isso). Também aplica o modelo e o esforço escolhidos para cada subagente, dentro da política que você declara. Um único binário Go.

```bash
curl -fsSL https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.sh | bash
```

<sub>macOS e Linux · [Windows e Homebrew](#comece-aqui)</sub>

**[Comece aqui](#comece-aqui)** · [Documentação](../guides/install.md) · [Suporte por harness](../reference/harness-matrix.md) · [Evidências](#o-que-as-evidências-mostram) · [Como contribuir](../../CONTRIBUTING.md) · [Site](https://downshift-ai.app/pt-br/)<br>
[English](../../README.md) · [Português (Brasil)](README.md)

<a href="https://github.com/tiagovilasboas/downshift-ai/releases"><img src="https://img.shields.io/github/v/release/tiagovilasboas/downshift-ai" alt="Release mais recente" align="absmiddle"></a>
Open source · [Apache 2.0](https://github.com/tiagovilasboas/downshift-ai/blob/main/LICENSE) · Maturidade do produto: beta
</div>

Agentes de programação com IA gastam boa parte do contexto com logs de teste, saída de build e status, e cada subagente roda no seu modelo principal, a menos que algo defina outro. Isso queima tokens e enche a janela de contexto.

Neutro em relação a fornecedores por design: Claude Code é suportado; Codex, OpenCode, KiroCrew e Kiro IDE estão em beta; Cursor e Antigravity são experimentais. Consulte a [matriz de suporte](../reference/harness-matrix.md) para recursos e limitações.

## Veja em ação

<p align="center">
<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="../brand/readme-media/demo-phone-pt-dark.svg">
  <source media="(max-width: 600px)" srcset="../brand/readme-media/demo-phone-pt-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="../brand/readme-media/demo-pt-dark.svg">
  <img src="../brand/readme-media/demo-pt-light.svg" width="860" alt="Aplicativo do Claude com a barra e o painel de agentes do Downshift, em quatro momentos: um pedido sendo digitado, uma rodada de testes com falha lida em 13 de 147 linhas, três subagentes rodando em três modelos e um diff de 185 linhas lido em 22">
</picture>
</p>

*Projeto de exemplo, inspirado no One Billion Row Challenge. Uma execução, gravada em 24/12/2026 com o Downshift 0.43.0 no Claude Code; o resultado varia. As saídas e os números são dessa execução, e a barra e o painel são desenhados pelo código do próprio Downshift. Quem escolhe o modelo de cada subagente é o agente principal; o Downshift aplica a escolha. A janela foi redesenhada; o pedido, a conversa, os títulos das tarefas e dos agentes e o ritmo são da animação. [Veja passo a passo no site](https://downshift-ai.app/pt-br/#action).*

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

Um teste que falha mantém os detalhes da falha e o código de saída, e `downshift retrieve <id>` devolve a saída original.

Se o Downshift economiza tokens para você, **dê uma estrela no repositório** (o botão ★ Star no topo da página) para que outros usuários de Claude Code e Codex o encontrem.

## Comece aqui

Instale um binário de release compatível, escolha seu harness, revise a configuração proposta e verifique a instalação.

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

Para o roteamento integrado, o harness compatível precisa estar instalado; o compactor também pode ser executado diretamente como CLI independente. O assistente interativo pode configurar hooks, MCP, skills e política de sessão conforme suas escolhas. Ele mostra as alterações propostas e pede confirmação antes de gravar. No Claude Code, o perfil *Complete* e o `--yes` também definem `"model": "opusplan"` e iniciam as sessões em modo de plano quando essas chaves não estão definidas; `--no-session-policy` pula as duas.

Os pacotes de release atendem macOS e Linux em arm64 e amd64, e Windows em amd64. A disponibilidade dos arquivos varia conforme o release; confira a página de releases para sua plataforma e os arquivos de verificação. Há suporte a Homebrew (`tiagovilasboas/tap`), instalador shell (`install.sh`) e Windows PowerShell (`install.ps1`).

[Releases](https://github.com/tiagovilasboas/downshift-ai/releases) · [Instalação](../guides/install.md) · [Início rápido](guias/inicio-rapido.md) · [Configuração](../guides/config.md) · [Atualizar](../reference/cli.md#downshift-update) · [Desfazer configuração](../reference/cli.md#downshift-setup) · [Desinstalar](../reference/cli.md#downshift-uninstall)

**O que mudou:** [Release mais recente](https://github.com/tiagovilasboas/downshift-ai/releases/latest) · [Changelog](../../CHANGELOG.md)

Os diagramas desta página ficam recolhidos. Abra um e selecione-o para vê-lo em tamanho maior. Os rótulos das artes estão em inglês; o texto da seção explica cada fluxo em português.

<details>
<summary>Diagrama: da configuração a uma sessão verificada</summary>

[![O assistente interativo detecta harnesses, permite escolher componentes e revisar alterações, grava após a confirmação e depois o usuário verifica a configuração](../brand/readme-media/setup-flow.svg)](../brand/readme-media/setup-flow.png)

</details>

## Por que o nome Downshift

Downshift é reduzir a marcha. Ninguém dirige o dia inteiro na mesma marcha. Com agente de código é igual.

**A marcha certa para a tarefa.** Para renomear uma variável, não preciso do modelo mais caro. E quando o teste passa, o agente não precisa ler o log inteiro para saber disso. Você define a política e o agente principal escolhe o modelo de cada subagente. O Downshift aplica essa escolha, encurta a saída dos comandos e conta os tokens.

**Para caber no plano de entrada.** Quem ganha em real pensa duas vezes antes de sair do Claude Pro para o Max, ou do ChatGPT Plus para o Pro: o preço sobe umas cinco vezes. O Claude Code e o Codex já vêm nesses planos de entrada, então o jeito é fazer o limite render. É para isso que o Downshift existe. Ele é grátis e de código aberto.

**Por que talvez você não conheça.** O Downshift ainda não é popular, e foi escolha minha. Eu queria primeiro ter algo que valesse a pena usar, que economizasse tokens, orquestrasse agentes e mostrasse as medições com as ressalvas. Agora é hora de divulgar.

<sub>Tiago Vilas Boas, autor do Downshift. Preços mensais vistos em 24/12/2026: Claude Pro US$ 20 e Max US$ 100; ChatGPT Plus R$ 99,90 e Pro a partir de R$ 525. [Preços do Claude](https://claude.com/pricing) · [Preços do ChatGPT](https://chatgpt.com/pricing)</sub>

## Otimização de tokens para agentes de programação

O Downshift atua em dois pontos: encurta a saída dos comandos suportados antes que o agente a leia e aplica o modelo e o esforço escolhidos para cada subagente dentro da sua política. Quanto isso economiza depende da carga de trabalho; veja [as evidências](#o-que-as-evidências-mostram).

| Capacidade | O que faz |
| --- | --- |
| **Compactação de contexto & saída** | Corta o ruído de comandos limpos e mantém os detalhes de falhas e os códigos de saída, com recuperação bruta por 24 h (`downshift retrieve <id>`). |
| **Compactação de leituras do desktop** | Encurta as leituras da árvore de acessibilidade do `agent-desktop` sem perder campo, e manda uma releitura da mesma janela só com as linhas que mudaram ([guia](../guides/agent-desktop.md)). |
| **Roteamento de modelo & esforço por subagente** | Aplica o tier do modelo e o nível de esforço de raciocínio na criação do subagente conforme a política, preservando capacidade de fronteira para decisões complexas. |
| **Relatórios locais & telemetria** | Mede tokens, estimativas relativas em unidades de cota, trabalho mecânico na sessão principal e cobertura sem enviar prompts, código ou caminhos para fora da máquina. |

[Quando usar o Downshift](../guides/when-to-use.md) · [Arquitetura](../design/architecture.md)

## Onde o Downshift atua

O Downshift participa em dois pontos distintos: a criação de um subagente pode ser verificada contra a política e os modelos conhecidos da sessão, e a saída de comandos suportados pode ser compactada antes de chegar ao agente. Integração e observação variam entre harnesses; a execução direta do compactor está disponível quando não há encapsulamento automático.

<details>
<summary>Diagrama: os dois pontos em que o Downshift atua</summary>

[![Um harness de programação acessa o Downshift por caminhos separados de roteamento de subagentes e execução de comandos; as observações dependem do harness](../brand/readme-media/operating-surfaces.svg)](../brand/readme-media/operating-surfaces.png)

</details>

## Reduza a saída dos comandos e mantenha os detalhes

Um comando suportado é executado normalmente. O Downshift mostra uma versão mais curta ao agente, preservando o código de saída e os detalhes de falhas. Com o **Command Context Recovery (CCR)** ativado, a saída bruta elegível pode ser armazenada localmente e recuperada depois; linhas repetidas podem ser agrupadas no resultado exibido. O encapsulamento depende do harness, e a execução direta do compactor está disponível. A redução da saída varia conforme o comando e o formato.

```bash
# Roda qualquer comando permitido pelo compactor:
downshift compact -- go test ./...
```

O Downshift reconhece formas específicas de comandos de teste, build, lint, Git e infraestrutura. Formatos reconhecidos podem ser compactados ou repassados conforme a família e a saída. Formatos de saída desconhecidos permanecem brutos; um comando fora da lista permitida é recusado pelo encapsulador e pode ser executado diretamente. Os detalhes de falhas e o código de saída são preservados. Consulte a referência de ferramentas para conhecer as formas exatas.

<details>
<summary>Diagrama: saída bruta, compactor e resultado mais curto</summary>

[![Um comando de desenvolvimento gera uma saída completa; o Downshift mostra uma versão menor ao agente, enquanto a saída bruta elegível pode ser armazenada localmente com CCR e recuperada depois](../brand/readme-media/compaction.svg)](../brand/readme-media/compaction.png)

</details>

<details>
<summary>Diagrama: famílias de comandos reconhecidas</summary>

[![As famílias reconhecidas incluem testes, builds e verificações, Git e infraestrutura; o comportamento depende do comando e do formato de saída](../brand/readme-media/command-families.svg)](../brand/readme-media/command-families.png)

</details>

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

## Roteie subagentes dentro da sua política

O orquestrador escolhe o trabalho a delegar. O Downshift aplica decisões de modelo na criação do subagente, sujeito à sua política e às informações de modelos conhecidas para aquele harness e sessão. Quando não consegue estabelecer uma escolha segura, mantém o modelo solicitado.

A profundidade da integração varia. Uma reescrita emitida pelo Downshift, por si só, não comprova que o harness a aplicou. O código de roteamento do Downshift não faz uma chamada adicional a LLM. A escolha se aplica à criação do subagente; o Downshift não altera o modelo da sessão principal no meio do turno.

<details>
<summary>Diagrama: roteamento de modelos dentro da sua política</summary>

[![O orquestrador delega o trabalho; o Downshift verifica a política, os modelos conhecidos da sessão e as capacidades do harness antes de aplicar uma escolha ou manter o modelo solicitado](../brand/readme-media/routing.svg)](../brand/readme-media/routing.png)

</details>

[Roteamento de modelos](guias/roteamento-de-modelos.md) · [Política](../guides/policy.md) · [Modelos da sessão](../reference/session-models.md)

## Veja seus agentes em ação

O Downshift inclui perfis de agentes e playbooks de orquestração para pesquisa, implementação, revisão, segurança, documentação e outras atividades. Um líder coordena o trabalho independente e reúne os resultados.

<a id="5-agent-orchestration-context-triggers"></a>
### Orquestração de agentes (gatilhos contextuais)

No chat do seu harness de programação, descreva sua tarefa e digite:
- `downshift full-power` (alias `potencia-total`): ativa os líderes de domínio respeitando o teto de capacidade da sessão.
- `downshift shift <squad>`: ativa um domínio específico (`core`, `quality`, `security`, `performance`, `support`, `leadership`).

[Guia de agentes](../guides/agents.md) · [Catálogo de agentes](../agents/README.md) · [Skills](../../skills/README.md)

### O painel de agentes

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../brand/readme-media/agents-panel-dark.png">
  <img src="../brand/readme-media/agents-panel-light.png" width="380" alt="Um robô orquestrador no opus-5-6 está no degrau de cima; uma linha azul desce até dois robôs agentes, os dois rodando no sonnet-5-6 depois que o Downshift trocou o modelo">
</picture>
</p>

*Desenho feito com linhas reais do painel de agentes do Downshift, que reproduz uma sessão gravada do Claude Code, com os nomes das tarefas traduzidos. `✓` indica que o modelo foi observado; `⇄` indica que o Downshift trocou o modelo pedido para o subagente. Não é um benchmark.*

## Funciona com seu harness de programação

O Downshift foi criado com Claude Code e oferece suporte a outros harnesses em diferentes estágios de verificação. **Suportado** significa que o `doctor` verificou o hook em uma sessão real; **Beta** significa que o hook rodou em uma sessão real e está documentado, mas o `doctor` ainda não o verificou; **Experimental** significa que o efeito não foi confirmado ou foi visto uma vez. Critérios e evidências: [níveis de suporte](../reference/harness-matrix.md#support-tiers).

| Harness | Nível | Evidência de roteamento |
| --- | --- | --- |
| Claude Code | Suportado | Reescrita observada em um subagente real; o `doctor` a lê de sessões reais. |
| Codex | Beta | Reescrita emitida; aplicação inferida, sem observação direta. Precisa da flag de hooks e da confiança via `/hooks`; o `doctor` lê a flag e indica a correção. |
| OpenCode | Beta | Roteamento e uso do subagente observados no OpenCode 2.2.5 pelo plugin ponte. |
| KiroCrew | Beta | Bloqueio por política e nova tentativa observados; sem reescrita de modelo no lugar. |
| Kiro IDE | Beta | Payload do hook capturado ao vivo; só observação, sem reescrita. |
| Cursor | Experimental | Reescrita emitida; aplicação pelo executor não confirmada. |
| Antigravity | Experimental | Um subagente observado em uma versão (2.21.1); troca de modelo não verificada no 2.38. |

Os modelos disponíveis para um harness ou sessão não são considerados disponíveis automaticamente em outro. Consulte a [matriz completa de harnesses](../reference/harness-matrix.md) para detalhes de integração, evidências e limites.

### Pilha completa

O Downshift recomenda quatro camadas, e cada uma corta um gasto diferente: o roteamento escolhe modelo e esforço por subagente (cota), o `downshift compact` corta a saída de comandos antes de o modelo vê-la (o original fica guardado para `downshift retrieve`), um indexador de grafo de código como o Graphify responde "onde está X?" pelo grafo, e o proxy Headroom comprime o que ainda chega à API. O Downshift é dono das duas primeiras e nunca instala as outras duas. A economia combinada ainda não foi medida; depende de um benchmark. [A pilha completa (EN)](../guides/companions.md#the-full-stack)

## O que as evidências mostram

São medições separadas, com unidades e cargas de trabalho diferentes. Os totais do corpus sintético incluem apenas fixtures processadas pelo compactor e excluem fixtures preservadas. O resultado de roteamento é evidência histórica; ele não estabelece o efeito da implementação após O8. A economia no uso cotidiano sem restrições ainda não foi estabelecida. Estimativas de tokens baseadas em bytes não são uma fatura nem uma medida dos limites do plano.

**Na máquina do autor:** 21,5 milhões de tokens economizados nos 30 dias até 24 de dezembro de 2026, na estimativa líquida do `downshift report`. Inclui o trabalho no próprio Downshift e não é uma promessa: rode `downshift report` para ver o seu número ([como ele conta](https://downshift-ai.app/pt-br/docs/report/)).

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

## AI FinOps para agentes de programação

O Downshift traz observabilidade local de custos de IA e engenharia de contexto para agentes de programação: acompanhe a economia líquida de tokens frente ao comportamento padrão do harness, inspecione o roteamento de modelos e esforço dos subagentes e encontre oportunidades de otimização com `downshift report`, `downshift stats` e `downshift discover`. Os relatórios distinguem compactação medida, estimativas e unidades relativas de cota; não são faturas nem uma plataforma corporativa centralizada de FinOps.

## Por que usar Downshift além de `/compact` e roteamento nativo?

- **Cache de prompt preservado por construção:** o Downshift não troca o modelo da sessão principal no meio do turno nem reescreve histórico já enviado. O roteamento atua na fronteira do subagente e a compactação ocorre na entrada da saída de ferramentas, enquanto `downshift stats` e `downshift report` expõem `cache hit %` e `cache write` por harness ([Segurança de prompt cache](../features/prompt-cache-safety.md)).
- **Compactação orientada a sinal com anti-loop ativo:** seis test runners preservam falhas linha a linha; quando uma saída não reconhecida falha duas vezes seguidas na mesma sessão (`anti_loop_bypass`), o corte com perda é desligado automaticamente para entregar o log bruto na terceira tentativa, e o `downshift report` mede o percentual recuperado via `downshift retrieve` (`% of cut`).
- **Independência de fornecedor:** integrações para vários harnesses em diferentes [níveis de suporte](#funciona-com-seu-harness-de-programação); `downshift compact -- <cmd>` funciona em qualquer shell.
- **FinOps local transparente e política nas suas mãos:** Fornecedores otimizam dentro de padrões opacos. O Downshift coloca pisos de tier e regras explícitas em `.downshift/policy.json` e mede localmente retrabalho por veredito, cobertura não compactada e saúde do cache, sem enviar prompts para fora da máquina.

## A pesquisa por trás do design

O design do Downshift parte dos trabalhos publicados pela Anthropic sobre orquestração. Um líder forte planeja e confere, workers mais baratos fazem trabalho delimitado, e cada agente a mais precisa pagar os tokens que gasta.

- [How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) (2025): um líder Opus com subagentes Sonnet superou um único agente Opus em 90,2% em pesquisa, com cerca de 15× os tokens de um chat. O mesmo texto observa que programação se paraleliza menos que pesquisa.
- [Patterns and problems in emerging multiagent systems](https://www.anthropic.com/research/multiagent-systems) (2026): um enxame coordenado encontrou 266 vulnerabilidades contra 21 dos agentes independentes, em boa parte por cobrir mais terreno; nos mesmos diretórios, os tokens por achado foram comparáveis.
- [Riemann zeta research with 60 subagents](https://www.anthropic.com/research/riemann-zeta) (2026): de 60 subagentes, 2 desenvolveram as ideias centrais, 30 tentaram e falharam, e 13 validaram os argumentos.

Como cada achado vira um princípio de design, e o que ele não mostra: [True north](../true-north.md) · [Reconciliação](../evidence/anthropic-references-benchmark-reconciliation-2026-11-07.md)

## Feito para inspeção e controle

- Hooks falham abertos: erros ou timeouts mantêm a criação do subagente solicitada sem alteração.
- O roteamento é local e não faz uma chamada adicional a LLM. A telemetria registra contagens, hashes e tempos, sem registrar prompts. O setup também pede para contar a instalação: um código aleatório, no máximo uma vez por dia de uso; `downshift setup --no-count` desliga ([detalhes](../features/telemetry.md#install-count)).
- O CCR pode armazenar saídas brutas de comandos localmente. A sanitização cobre formatos comuns de credenciais, mas segredos em formatos arbitrários podem permanecer; consulte as [limitações de saída bruta](../reference/known-limitations.md#raw-output-kept-by-ccr) e a configuração antes de usá-lo com saídas sensíveis.
- Workers com escrita exigem ativação explícita e usam worktrees separados. O Downshift não mescla suas branches nem oferece uma etapa de aprovação para deploys e outras ações de risco.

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

[Segurança](../features/safety.md) · [Telemetria](../features/telemetry.md) · [Limitações conhecidas](../reference/known-limitations.md)

## Perguntas frequentes

**Como reduzir o consumo de tokens no Claude Code, no Codex ou no Cursor?** Instale o Downshift e rode `downshift setup`. A saída dos comandos suportados é compactada antes de entrar na janela de contexto, e, onde o harness aplica a reescrita, cada subagente roda no modelo escolhido para ele, dentro da sua política. No Claude Code e no OpenCode, os comandos são reescritos automaticamente para a forma compacta (no Codex, no Cursor e no Antigravity, só comandos únicos somente leitura); nos outros, o agente roda `downshift compact -- <comando>`. Confira seus números com `downshift session` e `downshift report`. [Guia](https://downshift-ai.app/pt-br/guias/economizar-tokens-claude-code/)

**Subagentes do Claude Code gastam meu limite de uso mais rápido?** Podem gastar. Cada subagente começa com um contexto novo e faz as próprias requisições, que contam no mesmo limite da conversa principal, e roda no seu modelo principal, a menos que algo defina outro. Coloque os subagentes de rotina num modelo menor: `downshift policy init` grava um perfil `explore` que manda o Explore para o tier pequeno. [Guia](https://downshift-ai.app/pt-br/guias/subagentes-gastam-limite-claude-code/)

**O Downshift economiza meu limite de uso do Claude Code?** Ainda não foi medido. O Downshift mostra os tokens que rodaram abaixo do modelo da sessão e os bytes que a compactação removeu. Como um plano converte tokens nos limites de 5 horas e semanal não é público, então não afirmamos economia de limite. [Guia](https://downshift-ai.app/pt-br/guias/limite-de-uso-claude-code/)

**O roteamento de subagentes quebra o cache de prompt?** Não. A escolha vale para o subagente inteiro, não para turnos da sessão principal, que mantém um único modelo durante toda a conversa.

**Qual a diferença para o `/compact`?** O `/compact` resume o histórico que já está na janela de contexto. O Downshift encolhe a saída dos comandos antes que ela entre. Os dois se complementam.

**Qual a diferença para o `CLAUDE_CODE_SUBAGENT_MODEL`?** Essa variável define um modelo padrão para todo subagente que nada mais configura. O Downshift aplica o modelo escolhido para cada subagente dentro de uma política declarada, mantém o modelo pedido na dúvida, registra onde os tokens rodaram e tem integrações para Codex e OpenCode (Beta) e Cursor (Experimental).

## Documentação e comunidade

[Início rápido](guias/inicio-rapido.md) · [Referência de CLI](../reference/cli.md) · [Arquitetura](../design/architecture.md) · [English](../../README.md) · [Artigo: como economizar tokens no Claude Code](https://dev.to/tiagovilasboas/como-economizar-tokens-no-claude-code-conheca-o-downshift-4f0m)

Guias no site: [Limite de uso do Claude Code](https://downshift-ai.app/pt-br/guias/limite-de-uso-claude-code/) · [Limite semanal](https://downshift-ai.app/pt-br/guias/limite-semanal-claude-code/) · [Subagentes e o limite de uso](https://downshift-ai.app/pt-br/guias/subagentes-gastam-limite-claude-code/) · [Limite de uso do Codex](https://downshift-ai.app/pt-br/guias/limite-de-uso-codex/) · [Economizar tokens](https://downshift-ai.app/pt-br/guias/economizar-tokens-claude-code/) · [Todos os guias](https://downshift-ai.app/pt-br/guias/)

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
| [06 · Adapters de Harness](arquitetura/06-harnesses.md) | Integração | Especificidades de integração: Claude Code (Suportado); Codex, OpenCode, KiroCrew e Kiro IDE (Beta); Cursor e Antigravity (Experimental) |
| [07 · Boost semântico por hash](arquitetura/07-minilm.md) | Classificação | FNV em processo, centróides, condições de subida e privacidade; o nome do arquivo é histórico |
| [08 · Telemetria e Métricas](arquitetura/08-telemetria.md) | Observabilidade | Estrutura do `events.jsonl`, métricas normalizadas e auditoria sem vazamento de prompt |
| [09 · Decisões Técnicas e Trade-offs](arquitetura/09-decisoes.md) | Engenharia | Racional de arquitetura, compensações técnicas e próximos passos do projeto |
| [11 · Compressor Nativo de Contexto](../design/context-optimization.md) | Otimização | Compressor determinístico em Go e sensor de telemetria passiva |
| [13 · Plugin, skills e agente (EN)](../design/architecture.md#packaging-layers-what-an-agent-harness-loads) | Empacotamento | As cinco camadas que um harness carrega: memória (`AGENTS.md`), skills (`skills/`), hooks (binário; `hooks/hooks.json` no plugin), agente de exemplo (`agents/`) e o plugin do Claude Code (`/plugin install downshift --marketplace tiagovilasboas/downshift-ai`) |
| [14 · Companions (EN)](../guides/companions.md) | Ecossistema | Headroom como companion padrão (detectado e registrado, nunca instalado pelo Downshift), mods do Claude Code recomendados (You should know, Token Weather, Replay Theater, reflect-mod), padrões que o Downshift segue mas não empacota |

</details>

## Licença

[Apache License 2.0](../../LICENSE). Downshift por [Tiago Vilas Boas](https://github.com/tiagovilasboas).
