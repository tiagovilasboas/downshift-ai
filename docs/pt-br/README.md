<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../brand/downshift-mark-darkbg.svg">
  <img src="../brand/downshift-mark-lightbg.svg" alt="Símbolo do Downshift" width="90">
</picture>

# Downshift

### Economize tokens no Claude Code, no Codex e em outros agentes de programação.

[![Latest release](https://img.shields.io/github/v/release/tiagovilasboas/downshift-ai)](https://github.com/tiagovilasboas/downshift-ai/releases) [![License: Apache 2.0](https://img.shields.io/badge/license-Apache_2.0-blue)](https://github.com/tiagovilasboas/downshift-ai/blob/main/LICENSE)

Agentes de programação com IA gastam boa parte do contexto com logs de teste, saída de build e status, e cada subagente roda no seu modelo principal, a menos que algo defina outro. Isso queima tokens e enche a janela de contexto. Downshift é uma CLI open source que compacta a saída dos comandos suportados antes que o agente a leia, mantendo falhas e códigos de saída: 72,8% menos bytes num benchmark de 202 fixtures. Também aplica o modelo e o esforço escolhidos para cada subagente, dentro da política que você declara. Um único binário Go.

O Downshift é neutro em relação a fornecedores e projetado para vários harnesses, incluindo Claude Code e Codex CLI. O orquestrador escolhe o modelo e, onde a integração permite, o Downshift aplica sua política localmente. Claude Code é suportado; Codex, OpenCode, KiroCrew e Kiro IDE estão em beta; Cursor e Antigravity são experimentais. Consulte a [matriz de suporte](../reference/harness-matrix.md) para recursos e limitações.

[Comece aqui](#comece-aqui) · [Documentação](../guides/install.md) · [Suporte por harness](../reference/harness-matrix.md) · [Evidências](#o-que-as-evidências-mostram) · [Como contribuir](../../CONTRIBUTING.md) · [Site](https://downshift-ai.app/pt-br/)

[English](../../README.md) · [Português (Brasil)](README.md)

**Open source · Apache 2.0 · Maturidade do produto: beta**
</div>

![Agentes do Downshift trabalhando juntos sobre um fundo escuro](../brand/readme-media/hero.png)

## Veja em um comando

`go test -v` em um pacote deste repositório, do jeito que o agente leria, puro e pelo Downshift:

```text
$ go test -v ./internal/docscheck/                          # 1.655 bytes
$ downshift compact -- go test -v ./internal/docscheck/     # 163 bytes
Go test -v: PASS (19 passed, 0 failed, 0 skipped) in (cached)
Package: github.com/tiagovilasboas/downshift-ai/internal/docscheck
[downshift retrieve 8d11f1554dcf]
```

Um teste que falha mantém os detalhes da falha e o código de saída, e `downshift retrieve <id>` devolve a saída original.

Se o Downshift economiza tokens para você, **dê uma estrela no repositório** (o botão ★ Star no topo da página) para que outros usuários de Claude Code e Codex o encontrem.

## AI FinOps para agentes de programação

O Downshift traz observabilidade local de custos de IA e engenharia de contexto para agentes de programação: acompanhe a economia líquida de tokens frente ao comportamento padrão do harness, inspecione o roteamento de modelos e esforço dos subagentes e encontre oportunidades de otimização com `downshift report`, `downshift stats` e `downshift discover`. O orquestrador escolhe o modelo; o Downshift aplica a escolha dentro da sua política, sem chamada adicional a LLM. Os relatórios distinguem compactação medida, estimativas e unidades relativas de cota; não são faturas nem uma plataforma corporativa centralizada de FinOps. A economia depende da carga de trabalho e do harness. Veja [as evidências](#o-que-as-evidências-mostram).

## Comece aqui

Instale um binário de release compatível, escolha seu harness, revise a configuração proposta e verifique a instalação. Para o roteamento integrado, o harness compatível precisa estar instalado; o compactor também pode ser executado diretamente como CLI independente. O assistente interativo pode configurar hooks, MCP, skills e política de sessão conforme suas escolhas. Ele mostra as alterações propostas e pede confirmação antes de gravar.

Os pacotes de release atendem macOS e Linux em arm64 e amd64, e Windows em amd64. A disponibilidade dos arquivos varia conforme o release; confira a página de releases para sua plataforma e os arquivos de verificação. Há suporte a Homebrew (`tiagovilasboas/tap`), instalador shell (`install.sh`) e Windows PowerShell (`install.ps1`).

[Releases](https://github.com/tiagovilasboas/downshift-ai/releases) · [Instalação](../guides/install.md) · [Início rápido](../guides/quickstart.md) · [Configuração](../guides/config.md) · [Atualizar](../reference/cli.md#downshift-update) · [Desfazer configuração](../reference/cli.md#downshift-setup) · [Desinstalar](../reference/cli.md#downshift-uninstall)

```bash
# macOS & Linux (Homebrew)
brew install tiagovilasboas/tap/downshift

# macOS & Linux (arm64 / amd64)
curl -fsSL https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.sh | bash

# Windows (PowerShell, amd64)
irm https://raw.githubusercontent.com/tiagovilasboas/downshift-ai/main/install.ps1 | iex

# No seu repositório:
downshift setup
downshift doctor

# Autocompletar opcional no shell (bash, zsh, fish, powershell):
downshift completion zsh > "${fpath[1]}/_downshift"

# Depois, em qualquer sistema: instala a próxima release e atualiza cada harness
downshift update
```

[![O assistente interativo detecta harnesses, permite escolher componentes e revisar alterações, grava após a confirmação e depois o usuário verifica a configuração](../brand/readme-media/setup-flow.svg)](../brand/readme-media/setup-flow.png)

## Novo na v0.42.5

- **`downshift doctor` com seções isoladas e `last decision` limpo (`#580`)**: cada harness exibe o próprio `<harness> mcp registered` na própria seção (incluindo OpenCode), e linhas de ciclo de vida (`resolved`/`child_ended`) não mascaram mais a última decisão real de roteamento.
- **Tiers Gemini no catálogo do OpenCode e `models list` determinístico (`#581`)**: adiciona `gemini-helium` (`mid`) e `gemini-4-neon` (`frontier`) para `opencode` e ordena `models list` de forma determinística por harness, tier e ID do modelo.
- **Rechecagem segura de modelos `unranked` em cache (`#582`)**: `models.Resolve` reconsulta o catálogo embutido para modelos `unranked` em cache preservando bloqueios para `gateway: true`, `tier` explícito e `explicit_only`/`shadow`.

- **Steering sempre carregado 47,8% menor (`#578`)**: `compact-steering.md` e `agent-triggers.md` caem de `3.497 B` para `1.825 B`, corrigindo o texto desatualizado sobre hook de reescrita e preservando todos os invariantes.
- **Suporte a `go -C <dir>` e `go -C=<dir>` (`#578`)**: o `execwrap` passa a compactar e checar comandos `go -C` somente leitura (`version`, `doc`, `env`, `list`), rejeitando formas malformadas, repetidas ou inseguras.
- **`gh api` GET somente leitura em modo *fail-closed* (`#578`)**: *allowlist* estrita de flags seguras e validação de um único endpoint REST permitem compactar GETs com segurança, bloqueando flags desconhecidas, `--cache`, `-H`/`--header`, `--hostname`, `--`, métodos não-GET, GraphQL e URLs completas.

- **A aba do Codex mostra só a própria conversa (`#576`)**: ela lista os agentes de uma conversa retomada semanas depois e avisa quando os números são antigos, em vez de continuar `AO VIVO`.
- **O `downshift doctor --verify` comprova o hook (`#576`)**: um comando compactado à mão não vale mais como prova do hook de shell, nos harnesses que têm um.

- **Menos espaço entre os agentes na aba do Codex (`#574`)**: cabem mais agentes no painel sem rolar.

- **Um só painel para o app do Codex, com as cores do Claude Code (`#572`)**: a aba usa o mesmo verde e laranja do painel do Claude Code, legível também no tema claro, e substitui o painel flutuante e o resumo na barra de menus do macOS.

- **O painel dentro do app do Codex (`#570`)**: agentes, tarefas e tokens economizados abrem como uma aba da conversa, atualizada a cada 3 segundos. Ela vem com o servidor MCP que o `downshift setup` registra, sem custo de contexto.

- **Painel flutuante do Codex acompanha atualizações (`#567`)**: migra para o binário recém-instalado após um update e invalida caches de release mais antigos que a versão instalada.
- **Endurecimento de segurança e roteamento (`#568`)**: `claudeBin` exige `trustedBinaryFn` e `/bin/ps` usa env mínimo + timeout; downshifts `StrictModelName` no Antigravity funcionam em contas mistas Claude + Gemini; `sameProvider` no OpenCode segura provedores não listados; `internal/discovery/` entrou no `test-os` cross-OS.
- **Contexto, `childend`, pane e `capsule` (`#568`)**: `ContextTokens()` do Codex bloqueia FIFOs/symlinks, `childend.Record` deduplica `SourceTranscript` + `SourcePayload` por `agentHash`, `mods/downshift-agents` impede `spawnDenied` de apagar agentes aceitos e `capsule` checa TTL/existência e rejeita args posicionais.
- **`playbook`, `evalrun`, `contextbudget`, `setup`, `doctor` e CLI (`#568`)**: `review-loop` resolve por ID sem duplicatas em `playbook list`, `evalrun` corrige race/limpeza/cancelamento no Windows, `contextbudget` trata comentários `#` e literais YAML vazios, `setup`/`doctor` exigem `PreInvocation` plano, `AgentTypeHints` respeitam `[tier=...]` explícito e subcomandos sem argumento de `models`/`context`/`learning` rejeitam extras.

- **O `downshift doctor` encontra eventos mais antigos (`#565`)**: um harness que você usa pouco não aparece mais como se o hook nunca tivesse rodado, e um período sem troca de modelo deixou de ser aviso.

- **Uso do subagente contado uma vez só (`#561`)**: quando dois hooks avisam ao mesmo tempo que o mesmo subagente terminou, os tokens dele não são mais registrados em dobro.

- **O Antigravity só recebe nomes que aceita (`#559`)**: um id de modelo Claude nunca é escrito num subagente, o que o Antigravity recusaria.
- **Uma lista de modelos por versão do Claude Code (`#559`)**: o app e o terminal não substituem mais os modelos detectados um do outro.
- **O `downshift eval` não toca mais no seu repositório (`#554`)**: cada execução ganha um repositório descartável próprio; antes, o `git config`, as branches e os commits do agente podiam chegar ao seu.
- **A sessão certa (`#554`)**: quando o ambiente indica duas sessões, `capsule`, `session`, `panel` e `watch` pedem `--session` em vez de escolher uma.
- **Tamanho do contexto (`#554`)**: o aviso de 200 mil tokens não se perde mais no Antigravity, e o tamanho volta ao real depois de uma compactação no Claude Code e no Codex.

- **Modelos detectados mesmo com o CLI fora do PATH (`#556`)**: a descoberta procura também dentro do app do OpenCode e nas pastas padrão de instalação de OpenCode, Cursor, Antigravity e Claude Code.
- **Claude e GPT via GitHub Copilot no OpenCode**: esses modelos agora têm tier, inclusive versões novas. Fable e Astra continuam só por escolha manual.
- **O spawn fica no próprio provedor**: a escolha de tier nunca o leva para a conta de outro provedor.
- **Saída agrupada no `downshift doctor` (`#555`)**: agrupa todos os checks globais no topo, exibe cada título de harness uma única vez e omite seções órfãs de `security skill` para harnesses inativos ou não detectados.

- **Modelos do Claude Code detectados sem chave de API (`#552`)**: a descoberta pergunta ao `claude` que roda a sessão, então um modelo novo aparece com o tier da sua linha, sem atualizar o Downshift.
- **Sessão com modelo mais novo, lista renovada (`#552`)**: quando a sessão roda um modelo mais novo que a lista detectada, ela é renovada naquele spawn, e não só após 24 h.
- **O piso de tier passa a valer no Claude Code (`#552`)**: com a lista detectada, um `min_tier` declarado pode subir o spawn, no máximo até o Opus. `only.claude-code` em `session-models.json` continua filtrando a lista.

- **Assistente de setup respeita o harness passado na CLI (`#550`)**: `downshift setup antigravity` filtra o assistente apenas para o(s) harness(es) pedido(s), pula o passo 1 (`step 1/5`) e esconde componentes exclusivos do Claude Code (`plugin`, `mods`, `session-policy`, `you-should-know`) quando `claude-code` não está selecionado.
- **Rejeição explícita de argumentos posicionais inesperados na CLI (`#550`)**: `context-budget`, `models available`, `models discover`, `plan`, `eval-outcome` e `panel` agora saem com código `2` e dicas claras no stderr em vez de ignorar argumentos ou falhar silenciosamente.
- **Texto de uso do `retrieve` (`#550`)**: atualizado de `[--context N]` para `[-C|--context N]` para refletir as flags aceitas.

- **`AgentTypeHints` no Antigravity (só em dúvida)**: roteia spawns incertos de `research` / `downshift-economy` para `flash_lite`, preservando `downshift-strong`, modelos explícitos e prompts `COMPLEX`.
- **Aviso de 200 mil tokens via `PreInvocation` no Antigravity**: emite o payload estrito `injectSteps[].systemMessage.systemMessage` uma vez por faixa de 200 mil tokens por sessão, conectado ao `downshift setup` e ao `downshift doctor`.
- **`downshift panel --harness antigravity`**: lê `~/.gemini/antigravity/brain` (`DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR`) para exibir a conversa raiz, árvore de subagentes, modelos, status e `PeakContext` verificado com proteção contra symlink e traversal.
- **Isolamento de sessão no `downshift capsule` (`#547`)**: resolve a sessão pela variável de ambiente do harness antes de cair na sessão mais recente da máquina.

- **Pico de contexto verificado no pane do Claude Code**: `downshift session --panel` exporta `peak_context_tokens` (medido do transcript) e `context_peak_threshold`, e o pane `downshift-agents` exibe `ctx 212.4k` (`!` acima do limite) no terminal, desktop e Details sem depender de estimativas do mod.
- **Tamanho do contexto no Antigravity e `context-budget`**: o Downshift lê o tamanho do contexto do orquestrador em `transcript.jsonl` (o aviso sobre ele chega ao Antigravity a partir da v0.41.0), e o `context-budget` passa a incluir `~/.gemini/config/GEMINI.md` junto com `~/.gemini/AGENTS.md`.
- **Recomendações da stack complementar, checagem de proxy e economia do Headroom (`#546`)**: `setup` recomenda Headroom e indexador de código (somente texto), `doctor` verifica o proxy local do Headroom e indexadores no PATH, e `context status` mostra a economia própria do Headroom separada.

- **Pico de contexto por agente**: os subagentes do Claude Code informam o pico de contexto, e o orquestrador recebe um aviso quando o próprio contexto passa de 200 mil tokens (ajustável): no próximo spawn ou, no Antigravity, antes da próxima chamada ao modelo. O pico aparece no painel de agentes do Claude Code e no `downshift panel` para Codex e Antigravity.
- **Playbook `review-loop`**: implementador, portão executável, revisor em contexto limpo, no máximo 3 rodadas, nunca faz merge.
- **`context-budget`, cápsula pós-compactação e `eval` (experimentais)**: contexto fixo de cada harness contra um orçamento, saídas do CCR devolvidas ao modelo depois de uma compactação do Claude Code e avaliação determinística de agentes sem LLM como juiz.


- **Teto estrito de downshift, versões futuras com esforço e cobertura de pool por prefixo**: aplica `maxTier` no fallback não-catálogo de `leastSessionModelAtOrAbove`, remove sufixos de esforço em `lookupVersionEntry` para modelos futuros passarem em `HarnessOwnsID`, condiciona `appendCatalogWireModels` ao provedor reportado e `native_name` descoberto, adiciona `ModelPrefixes` e variantes de `EffortMap` às janelas de cota do Antigravity e elimina a corrida TOCTOU no `.reclaim` via rename atômico.
- **Correções em `IsWrapped`, `StoreReads`, pré-run do Cursor, `missedsavings`, compactação, roster, painel e `devcheck`**: troca a checagem por substring em `IsWrapped` por parsing de segmentos com aspas (`UnwrapCommand`), trata escapes `\"`, redirecionamentos com fd (`2>`, `&>`, `2>&1`, `>|`, `<`) e `sed -ni`/`-Ei`/`-ri`, elimina contagem dupla no Cursor, ignora `tools.apply_patch(` em strings/comentários JS e limita `reopenTracker`, reserva budget para `FAIL`/`ERROR` no `CutDelimitedTable`, restringe `isJiraExpand` a listas estritamente Jira, evicta entradas mais antigas por mtime no `metaCache`/`scanCache` do Codex, limita `Ended` futuro no `agentpanel` e endurece wrappers `.cmd`/`.bat` e `cmd/devcheck`.

- **Tier `small` no Antigravity, teto seguro de downshift e catálogo sem mistura de pool (`#541`)**: restaura `flash_lite` (`TierSmall`) a partir dos metadados wire do catálogo (`appendCatalogWireModels`) sem IDs hardcoded em Go, bloqueia trocas laterais/ascendentes (`tier >= current.Tier`) e remove `native_name` Gemini (`"flash"` / `"pro"`) das entradas Claude no Antigravity.
- **Cota por pool real no Antigravity e reclaim atômico de lock (`#541`)**: mapeia os grupos reais de `agy -p /usage` (`"Gemini Models"`, `"Claude and GPT models"`) para janelas `Scope: "models"` com sufixos de esforço, avalia janelas por modelo quando `quota status` roda sem `--model` e protege a limpeza de `quota.json.lock` expirado com guarda `.reclaim` e `os.Rename` atômico.
- **Correções de `StoreReads`, `missedsavings`, compactação, painel e ambiente Windows (`#541`, `#540`)**: coalesce `>>` e trata flags longas de busca / `-e`/`-f` colados em `execwrap.StoreReads`, aceita caminho entre aspas e `.exe` em `IsWrapped`, pula tracking de pré-run quando avisado ou com pós-execução desligada, muda `missedsavings` para `StoreReads` com suporte a múltiplos comandos por `call_id` e varredura completa de `tools.apply_patch(`, preserva a ordem no corte de tabela por budget, restringe a poda de `expand` ao formato Jira, evicta metade do `metaCache` do Codex no limite, ignora `Ended` futuro e para o timer em agente finalizado sem `Ended` no `agentpanel`, endurece a allowlist de ambiente Windows/`AGY_` no `cli_exec` e roda os gates locais uma vez por cache compartilhado.

- **Pipelines `| sed -n` / `| nl` exatos e correção de segurança no `git grep` (`#537`)**: para de reescrever só o produtor em pipelines com `sed`/`nl` para preservar numeração e conteúdo exatos, e recusa prefixos abreviados de `--open-files-in-pager`, `--output`, `--ext-diff` e `--textconv` na checagem somente leitura do `git grep`.
- **Correções de catálogo, pós-execução, `missedsavings`, painel e `retrieve` (`#537`, `#538`)**: impede versão antiga não listada de herdar tier mais novo, propaga `explicit_only` para novas versões não listadas, atualiza a checagem de reexecução em chamadas de subagente/shell mutante com trava cross-OS e gate `postRunOn()`, unifica o desconto de leitura CCR (`execwrap.StoreReads`, `postrun.StoreReadsAfterRun`), reconhece `apply_patch` em `exec` no Codex e deduplica turnos em sessões retomadas, exclui agentes parados de `Active` e zera `-C` sem `--grep` no `retrieve`.
- **Endurecimento do Antigravity, compactação e CLI (`#538`)**: executa `agy -p /usage` com allowlist de ambiente e `WaitDelay` de 2 s, remove aliases sintéticos da descoberta, escopa pools de cota por modelo, expira `quota.json.lock` antigo, preserva linhas de erro/não-tabela no corte de tabelas, restringe poda de `expand` ao formato Jira, varre 30 dias no `doctor` (teto 64 MiB), limita refresh completo do `panel` e atualiza docs do `codex-monitor`/orquestrador.
- **Correções na descoberta (`#530`, `#532`)**: recupera a descoberta automática após entradas de cache com data futura e inicializa a descoberta de modelos do Kiro sem cache prévio do KiroCrew.

- **Roteamento flat de subagentes no Antigravity e `doctor` ativo (`#527`)**: trata payloads flat de `invoke_subagent` / `spawn_agent` junto ao formato legado `Subagents[]` (recusando ferramentas que não são spawn via `isSubagentTool`), lê `modelName` do pai (`inherit`), `TypeName` e `transcriptPath`, e consulta a cauda limitada de `exec-events.jsonl` para não marcar harnesses ativos como `inactive`.
- **Descoberta automática via `agy` e catálogo Antigravity atualizado (`#527`, `#528`)**: descobre modelos ao vivo via `agy --output-format json models` (validação de binário confiável + colapso de variantes de esforço) e adiciona `gemini-4-neon`, `gemini-helium`, `gemini-pro-orchestrator`, `claude-sonnet-5-5`, `claude-opus-5-5`, mapeamentos `native_name`, alias `gemini-3.5-flash-lite` e esforços de `gemini-4-carbon`.
- **Coleta automática de cota do `agy` e status fiel (`#527`, `#528`)**: analisa `agy -p /usage --output-format json` (`antigravity-usage`), ignora janelas `0%` ainda não iniciadas sem `reset_time` quando há janelas ativas, conecta `quota collect --harness antigravity` e adiciona refresh em background fail-open nos hooks.
- **Calibração de tokens pelos transcripts do Antigravity (`#527`)**: adiciona `antigravity.ReadTokenSteps` (`antigravity-jsonl`) com atribuição de `Model`, marcação off-chain em troca de modelo e deduplicação de `transcript_full.jsonl`, além de ligar `ParseShellEvent` e atualizar a matriz de paridade.

- **Poda, deduplicação e elisão base64 em `WebFetch`/`Fetch` (`#525`)**: `compressor.PruneFetch` e `VerboseKindFetch` (`postrun/verbose.go`, unificados via `dedupVerbose`) compactam semanticamente e deduplicam saídas de fetch em HTML, Markdown, JSON e texto puro preservando a estrutura, enquanto `elideBase64` (`>= minBase64Run`) omite blobs base64 em `fetch_prune.go` e payloads MCP genéricos (`mcp_prune_generic.go`).
- **Auditoria de contexto fixo para MCPs raros (`#525`)**: `fixedcontext.RareMCP` e `StepRareMCP` (`internal/accounting/next_steps.go`, conectados em `cmd/downshift/next_steps_*.go`) apontam servidores MCP com definições pesadas raramente chamados entre sessões, compartilhando `collectMCPUsage` e `sortMCPByChars` com `UnusedMCP` (`MCPServerUsage.Calls` sem uso removido).
- **Orçamento de busca menor e dedup de `Grep` (`#525`)**: `SearchBudget` cai de `12 KiB` para `8 KiB` em `internal/postrun/search.go`, e saídas repetidas sem truncamento de `Grep`/busca são deduplicadas na sessão via `seenReadWith`.

- **Globs de pathspec seguros no `git` (`#523`)**: comandos de inspeção `git` somente leitura (`git status`, `git diff`, `git log --`, `git show --`, `git ls-files`, `git grep`) aceitam globs seguros no último segmento do pathspec em `execwrap.Decide` e `execwrap.ReadOnly` em todos os harnesses (`git log` e `git show` exigem curingas estritamente após `--`; `git add`, globs em `-C` e flags de escrita `--output`, `--ext-diff`, `--textconv` continuam recusados).
- **Estágios de pipe `sed -n` e `nl` seguros (`#523`)**: estágios de filtro em pipe somente via stdin `sed -n <range>p` e `nl` (`ValidSedPipeRange`, `ValidNlPipeArgs`) são aceitos em `execwrap` e `postrun/piped_family.go`, mantendo recusados operandos de arquivo, scripts in-place ou de substituição, `-w 0` e estilos com regex.
- **Dicas mais enxutas no corte intermediário de `Read` grandes (`#523`)**: `buildReadCut` agora abre com `downshift retrieve <arg> --grep RE -C 3 (or --lines A:B)` e limita o `Read(offset=..., limit=...)` sugerido a `min(omitted, 120)` em vez de sugerir todas as linhas omitidas de uma vez.

- **Cortes menores em Read grandes e TTL de dedup de 1h (`#521`)**: `readHeadBudget` e `readTailBudget` caem de `8+8 KiB` para `4+4 KiB` (poupando até `8 KiB` a mais por leitura grande e mantendo início e fim literais para edições), e `readDedupTTL` (compartilhado com `seenRead`) sobe de `10m` para `1h` (ainda verificado por mtime, tamanho e hash de conteúdo).
- **Mais compactação de MCP entre harnesses (`#519`, `#521`)**: `PruneMCPPayload` poda saídas MCP sem exigir o prefixo `mcp__`, remove metadados seguros de API (`expand`, `_expandable`, `avatar_urls`, `iconurl`, `gravatar_url`, `selflink`), aceita reduções `>=8%` em payloads JSON `>=2 KiB` e amplia `mcpDocAllowlist` com 25 ferramentas estáticas/somente leitura de documentação, arquivos e metadados (exigindo hash de conteúdo idêntico).
- **Linhas de contexto e dicas no `retrieve` (`#519`)**: `downshift retrieve` aceita `--context N` / `-C N` (e o `retrieve` do MCP aceita `context`) para retornar linhas ao redor de ocorrências do `grep` sem duplicar janelas sobrepostas; recuperações sem filtro acima de 16 KiB (MCP) ou 32 KiB (`stderr` da CLI) incluem uma dica curta de refinamento.

- **Roteamento só nos modelos que você escolhe (`#500`)**: a chave `only` no `session-models.json` diz, por harness, quais modelos o roteamento pode usar, por id exato ou padrão (`"codex": ["gpt-6*-sol"]`). Ela restringe a lista que a sessão oferece, em todo harness, nunca acrescenta modelo, segura o roteamento quando nada coincide, e o `models available` nomeia os que ficaram de fora.
- **Modelos novos roteados antes de entrarem no catálogo (`#497`, `#498`)**: o `models discover` dá a um modelo que o harness oferece e o catálogo ainda não lista o tier do modelo que ele sucede, aquele que o harness diz que ele substitui (o campo `upgrade` do Codex) ou a linha mais nova do catálogo na mesma linha de versão, e o roteamento chega aos modelos mais novos em vez dos antigos que o catálogo conhece. O `models available` marca cada tier herdado e o `doctor` conta quantos são; linhas `explicit_only` nunca são herdadas.
- **Chamadas ao advisor contadas, tabelas inteiras (`#492`-`#495`)**: o advisor do Claude Code (`/advisor`) relê a conversa no modelo do advisor, e os totais da mensagem deixam esses tokens de fora. O `downshift discover` agora conta as chamadas e os tokens do advisor da sessão principal por modelo, o registro de uso de um subagente guarda as dele, e o `report` e o `stats` os somam ao custo do subagente sem mexer na economia estimada. Uma tabela delimitada que nenhuma família de comando cobre não é mais cortada no meio, `git show REV:path` é cortado como leitura de arquivo, e o `stats` diz quantas leituras de arquivo passaram pelo shell.
- **Band e pane de agentes para o Codex, economia por harness e modelo (`#490`)**: o `downshift panel` dá ao Codex, que não tem API de mods, a mesma band e o mesmo pane do mod `downshift-agents` do Claude Code (árvore de subagentes, plano, tokens poupados, eficiência), no terminal ou, no macOS, na barra de menus com um pane flutuante ao lado do app do Codex (`mods/codex-monitor`). A calibração de tokens do Claude não escala mais as linhas do Codex, e a economia do Compactador sai por harness e modelo.
- **Turnos verificados e tamanho da mudança por turno (`#483`, `#485`)**: o `downshift discover` diz como terminaram os turnos da sessão principal que editaram código (o último teste, lint ou type check depois da última edição passou, falhou, não rodou ou não tem resultado no transcript) e dá a mediana e o percentil 90 das linhas adicionadas por turno com edição, para Claude Code e Codex, offline e só com contagens.
- **Cobertura da contabilidade fechada, mais saída cortada (`#480`, `#481`)**: em uma semana de dados reais o líquido foi de 2,0M para 3,1M tokens e os cortes conferidos no transcript de 72% para 95%: sessões do Claude Desktop são conferidas, `compact --harness=<nome>` conta para o seu harness e sessão, as ferramentas de informação do MCP do Downshift deixam de contar como economia e a janela de todo o período mostra sua cobertura. Resultados do Read são cortados a partir de 32 KiB, o progresso do `git push` é dobrado e logs com patch não ficam mais crus por uma palavra de perigo na mensagem de um commit posterior.
- **Saldo honesto para uma segunda conta do Claude Code, sem steering em dobro nos filhos do Codex (`#473`, `#474`, `#475`)**: a conferência no transcript e o `discover` também leem as transcrições em `CLAUDE_CONFIG_DIR`, e um veredicto "honored" posterior substitui um "not found" guardado; num dia de dados reais o saldo foi de -128k para +289k tokens, com 98% dos cortes verificados em vez de 28%. O steering do Codex passa a usar `CODEX_SESSION_ID`, e um agente filho não o cobra uma segunda vez.
- **Buscas por erro compactadas, checagem do plugin honesta (`#470`, `#471`)**: um `grep` por `error`, `fail` ou `panic` é agrupado por arquivo como qualquer busca, com cada linha inteira (antes passava sem corte); o `doctor` não diz mais que o plugin está atrás quando ele já tem a release do binário.
- **Resultados do `providers` medidos, steering do Codex por thread (`#468`)**: cada resultado do `providers` é registrado com o tamanho real e só as chamadas sem medida são estimadas (antes as medidas eram contadas duas vezes); o Codex paga o steering uma vez por thread via `CODEX_THREAD_ID`, sem precisar de `--session`; o `exec` do modo de código do Codex fica documentado como limite que nenhum hook reescreve.
- **Cinco correções de contabilidade vindas de uma revisão medida (`#460`)**: o MCP do Claude Code é cobrado pelo que ele de fato carrega (instruções e nomes das ferramentas, não os esquemas completos); linhas sem harness conhecido deixam de ser gravadas; o steering é cobrado uma vez por sessão nos harnesses sem hook; a estimativa de custo próprio inclui os resultados do `providers`; imagens em base64 saem das faixas de tamanho dos resultados lidos e ganham linha própria.
- **Mesma data de conferência em toda parte, cobrança mais segura na compactação (`#458`)**: o `report` data a conferência no transcript pelos veredictos que manteve, igual a `stats`, `session` e `export`; após uma compactação, as instruções do MCP são cobradas de novo só pelo carimbo da própria sessão, nunca pelo de outra.
- **Listagem 40% menor (`#456`)**: as descrições das skills, agentes e comandos do Downshift, que o Claude Code lista em toda sessão e de novo após `/clear`, caíram de 5.268 para 3.134 bytes, com todas as frases de gatilho mantidas.
- **`doctor` aponta servidores MCP antigos (`#456`)**: um servidor ainda em uso iniciado por um Downshift antigo não registra seus resultados; o `doctor` o nomeia e pede para reiniciar as sessões. A estimativa de custo faltante agora inclui os resultados do MCP.
- **Uma linha de líquido no topo do `report` (`#454`)**: tokens líquidos da janela, a parcela dos cortes conferida no transcript e a estimativa de custo próprio ainda não descontada. `--days 7` e `--since 2w` agora funcionam com espaço.
- **Next steps honestos (`#454`)**: o passo de delegação diz que o ganho é cota, não token; os passos de ferramentas e MCP dizem como desfazer; a nota de custo faltante diz quando vem de sessões gravadas por um Downshift antigo, e o aviso "No row yet" nomeia a harness.
- **Contexto fixo cobrado de novo após `/clear` e compactação (`#451`)**: no Claude Code, quando o SessionStart dispara com `clear` ou `compact`, o steering, a listagem de skills e agentes e as instruções do MCP do Downshift são cobrados mais uma vez, nunca duas se o id da sessão mudou.
- **Corte só conta quando entregue (`#449`)**: o corte do pós-execução só vai para o log quando a resposta do hook chega ao harness; uma substituição que o harness não recebeu conta como nenhum corte.
- **Custo próprio estimado por sessão (`#448`)**: cada sessão só é coberta pela própria linha de contexto fixo, e a listagem das skills e agentes entra na conta. O teste de MCP do `doctor` não grava mais custos, e o `doctor` mostra o uso de disco do Downshift.
- **"Steps you followed" e nome do programa mais robustos (`#448`)**: nenhum ganho a partir de um "antes" velho ou de uma semana calma; scripts do usuário e valores de opções de wrappers não chegam ao log.
- **Passos seguidos são medidos (`#446`)**: o `report` grava a métrica de cada próximo passo quando ele aparece e, quando o passo deixa de se aplicar, compara uma janela igual depois, por sessão ou por turno, em "Steps you followed". Diz "too little data" ou "not attributable" quando não dá para saber.
- **Programas sem compressor ganham nome (`#446`)**: as linhas de shell guardam o nome do programa (sem argumentos nem caminhos), e o passo de saídas não cortadas quebra o grupo sem compressor por programa.
- **Saída de grep e rg com contexto agrupada (`#446`)**: a saída de `grep -n`/`rg -n` com linhas de contexto é agrupada por arquivo; o original fica no CCR.
- **Armazenamento com propósito (`#444`)**: todo arquivo que o Downshift grava tem política de expurgo, e uma limpeza de hora em hora a aplica mesmo quando nada novo é gravado. Os logs têm tetos menores (20 MB × 3 na telemetria), e as sobras de versões antigas (binários velhos em `backups/`) saem.
- **Mais do contexto do próprio Downshift descontado (`#442`, `#443`)**: no Claude Code os subagentes pagam as instruções do MCP do Downshift, e as linhas de nome e descrição das skills, agentes e comandos do Downshift são cobradas uma vez por sessão.
- **Custo sem linha ganha teto (`#442`)**: quando os custos próprios ainda não têm linha (binário antigo nos hooks), o `report` mostra ao lado do líquido um teto estimado do que falta.
- **Nenhum harness medido contra a saída inteira (`#443`)**: Cursor, Kiro, KiroCrew, Antigravity e as linhas de MCP usam o limite de saída mais restrito conhecido, e a economia deles não sai inflada.
- **Próximos passos e rótulos honestos (`#442`)**: execuções sem compressor não contam como família de comando, e as linhas somadas dizem que juntam todo harness e as execuções diretas.
- **Steering dos subagentes contado (`#439`)**: no Claude Code cada subagente disparado desconta o bloco de steering que ele carrega de novo; antes era cobrado só uma vez por sessão.
- **Próximos passos dizem o que são (`#440`)**: os que economizam tokens vêm primeiro e os demais ficam sob "Not a token saving (quota or unmeasured)"; um passo novo mostra as famílias de comando que mais passaram saída sem corte.
- **Binário antigo nos hooks é avisado (`#440`)**: cada linha guarda a versão do Downshift que a gravou, e o `report` e o `stats` dizem quando os hooks rodam um binário mais antigo que o do relatório.
- **Steering contado uma vez, em todo harness (`#437`)**: o bloco de steering instalado sai da economia uma vez por harness e sessão, não a cada disparo do SessionStart, e harnesses sem hook de SessionStart (Codex, OpenCode, Antigravity, KiroCrew) registram no primeiro evento de hook da sessão.
- **Custo sem linha é avisado (`#437`)**: o `report` e o `stats` dizem quando o MCP do Downshift foi usado e nenhum custo de resultado de MCP ou de contexto fixo foi registrado, e a fatia de releitura é sobre o corte que a linha do líquido usa.
- **Contexto fixo contado (`#435`)**: as instruções e definições de ferramentas do servidor MCP do Downshift e o bloco de steering que o setup instala saem da economia líquida, uma vez por sessão.
- **Execuções em script medidas como uma chamada (`#432`)**: execuções diretas de um harness no mesmo segundo são uma saída de shell sob o limite do harness, não um limite por execução; no log do autor o líquido das execuções diretas foi de 1.098.806 B para 362.451 B.
- **Contexto acima do padrão descontado (`#428`-`#431`)**: uma execução que pôs no contexto mais do que o padrão do harness mostraria é descontada; execuções diretas entram no total; o relatório diz desde quando cada custo é registrado.
- **Go 1.27.5**: correções da biblioteca padrão em `net/http` e `encoding/json`.
- **Economia contra o padrão do harness (`#423`)**: um corte é medido contra o que o harness mostraria ao modelo, não contra a saída bruta inteira (o Claude Code mostra uma prévia de 2.000 caracteres de um resultado de Bash acima de 30.000). No registro de 30 dias do autor a manchete foi de 14,8M para 7,3M tokens; o número sem esse teto aparece ao lado.
- **Próximos passos (`#424`, `#426`)**: o `downshift report` e o `downshift session` listam até cinco ações que mais economizariam aqui, cada uma com o comando e um ganho marcado como medido, estimado ou evidência de estudo.
- **O mesmo líquido checado em todo lugar (`#424`, `#426`)**: `stats`, `session`, o painel e o `export` mostram o mesmo líquido do `report` e dizem se ele foi checado contra as sessões.
- **O custo do próprio Downshift é contado (`#422`, `#424`, `#425`, `#426`)**: os resultados das suas ferramentas MCP, releituras de arquivo cortado, texto de roteamento dos hooks e as notas do próprio compactador são descontados da economia líquida.
- **Bloqueie as ferramentas que você nunca usa (`#415`, `#417`)**: o `downshift tools deny-unused` lista as ferramentas embutidas que as suas sessões carregam mas nunca chamam, com os tokens por turno, e só as põe na lista de bloqueio do Claude Code depois de um sim. O `downshift doctor` avisa quando há alguma. Num estudo pré-registrado, bloquear 20 ferramentas não usadas cortou 32,8% [25,8%, 39,3%] das leituras de cache com a mesma aceitação; os tokens faturáveis não mudaram ([estudo](../evidence/tools-deny-study-2026-12-09.md)).
- **Economia do bloqueio no relatório (`#419`)**: o `downshift report` mostra as leituras de cache que as ferramentas bloqueadas evitaram, marcadas como estimativa e fora dos totais medidos.
- **Effort respeita o orquestrador (`#414`)**: no Claude Code, o Downshift aplica o effort que o orquestrador pediu e nunca o sobe. Um estudo mediu quanto se economiza ao escolher `low` em vez de `medium` (8,2% [3,1%, 12,8%] menos tokens faturáveis com a mesma aceitação em duas tarefas); é evidência para essa escolha, não uma economia do Downshift ([estudo](../evidence/effort-study-2026-12-10.md)).
- **Só conta corte comprovado (`#405`)**: o `downshift report` deixa fora da economia líquida o corte pós-execução que o transcript do harness não mostra ter chegado ao modelo, e mostra o resto à parte com o motivo: sem chave (registros antigos) ou sem transcript (sessão fora desta máquina). Num log de 30 dias isso tirou 408 KB (cerca de 1,7%) da economia líquida.
- **Leituras grandes de arquivo cortadas (`#403`)**: um `cat`, `sed -n` ou `git show <rev>:<path>` grande rodado via `downshift compact` é cortado depois que o CCR guardou o original, e o `downshift retrieve` devolve o arquivo idêntico byte a byte. Uma leitura de 121 KB caiu para 3,6 KB, contada em `file-read` no `downshift report`.
- **Report mostra a versão (`#401`)**: o `downshift report` diz qual build o gerou, com `version` e `commit` no `--json`.
- **Economia líquida confiável (`#397`, `#398`)**: `downshift report` desconta o texto que o próprio Downshift acrescenta ao contexto e todo corte que o harness não usou, checado no transcript do harness em todo o período. No log de 30 dias de um operador, cortes acima do limite de ~30 KB do Claude Code foram trocados pela prévia em arquivo do próprio Claude Code, então 2,4 MB de cortes deixam de contar como economia.
- **Tokens calibrados nas suas sessões (`#392`, `#394`)**: o `downshift doctor` mede quantos bytes de saída de ferramenta viram um token de entrada nos seus próprios logs de sessão, e todo número de tokens usa essa razão em vez de 4, com um rótulo que diz isso. Num log real de 30 dias a razão medida foi 2,3 bytes por token e o ledger do compactador passou de 4,8M para 8,4M tokens; os números em bytes não mudam.
- **Uso real** ([estudos](../evidence/real-usage-studies-2026-12-06.md), [correção](../evidence/real-usage-2026-12-06.md)): no uso do próprio autor no Claude Code ao longo de 30 dias, o compactor cortou cerca de metade da saída das execuções que compactou (50,5%, já descontada a releitura), 16% de toda a saída de comandos; o agente releu 4% do que foi cortado. No contexto, é uma fatia pequena: menos de 1% dos tokens de entrada da sessão principal e cerca de 1,5% a 2,3% nos subagentes (duas análises independentes). O Downshift reescreveu 157 de 682 spawns de subagentes (23%). Um único operador, não um estudo controlado; um número anterior de 37% incluía tráfego de benchmark e foi aposentado. Rode `downshift stats` para ver o seu.
- **Contexto fixo por turno (`#389`)**: o `downshift doctor` mostra quantos tokens de system prompt e definições de ferramentas são reenviados a cada turno e que fatia da entrada isso representa, medidos no log de sessão do Claude Code e calibrados nas suas próprias sessões.
- **Totais do compactador honestos (`#387`, `#388`)**: execuções diretas sem sessão saem do número principal para uma linha própria, todo byte relido é descontado, e um subagente não recebe mais o ponteiro "já lido" de um arquivo que só o pai leu.
- **`setup --undo` desfaz uma execução (`#386`)**: `--all` mantém a restauração completa.
- **Papéis no plano e agentes por tier (`#377`, `#378`, `#379`)**: papéis opcionais de planner, executor e verifier por parte do plano, arquivos de agente econômico e forte para o Antigravity, e aviso de re-planejamento quando uma tarefa falha duas vezes.
- **Mais compactação (`#359`, `#365`, `#366`)**: mais formas seguras de shell são envolvidas (comandos só de leitura, `cd ~/...`, globs seguros em `ls`/`grep`/`rg`/`head`/`tail`, pipes `cat`/`tr` só de stdin); depois da execução, um `Read` repetido do mesmo conteúdo é aparado, recortes de `sed -n`/`grep`/`rg` e `git log`/`diff`/`show`/`status` em pipe viram resumo, e um `git show <sha>` grande imprime um resumo do patch por arquivo.
- **Falhas de `go test -v` mantêm suas linhas (`#364`)**: o corte balanceado não descarta mais as linhas `file.go:N:` que o `go test -v` imprime acima do `--- FAIL:`. Resultados de MCP continuam passando pela poda de JSON a partir de 512 B e resultados de documentação repetidos são deduplicados, mas o corte balanceado só entra acima de 64 KiB, onde o agente raramente os relê.
- **Uma janela de tempo para `report`, `stats` e `discover` (`#358`)**: os três aceitam `--days=N` ou `--since=D` (`24h`, `7d`, `2w`); os dois juntos saem com código 2.
- **Aviso na sessão principal, nota de cota e fallback do catálogo (`#361`, `#362`, `#360`)**: uma sessão principal de fronteira que repete trabalho mecânico sem subagente recebe uma dica por sessão (`DOWNSHIFT_MAINWORK_NUDGE=0` desliga); `downshift stats --detail` diz por que a cota segue desconhecida; modelos com prefixo que não são de gateway, como `opencode/big-pickle`, passam a ser resolvidos pelo catálogo em vez de ficarem `unknown`.
- **Cota do Codex e doctor (`#363`)**: leituras do transcript do Codex ficam em `quota.json`, o `downshift quota collect --harness codex` encontra sozinho o transcript mais recente, e um snapshot de cota abandonado não gera mais aviso.
- **Apps de desktop pelo `agent-desktop` (`#354`)**: o setup instala a skill `agent-desktop`, que orienta todo harness a ler a árvore de acessibilidade de um app nativo via `downshift compact` e agir com comandos `agent-desktop` simples, caindo no computer use do harness só quando a CLI não está instalada; o `downshift doctor` informa se o `agent-desktop` está no PATH. O Downshift não instala a CLI.

[Notas da v0.42.5](../releases/v0.42.5.md)

<details>
<summary>Versões anteriores</summary>

## Novo na v0.25.0

- **Mais compactação em bash e `Read` (`#245`, `#246`, `#247`)**: compacta saídas multilinha sem `\n` final, trata `--harness=<nome>` como não-interativo mesmo sob PTY de agentes, reduz o piso do `Read` para `8 KiB` em arquivos somente-leitura (os lockfiles `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `Cargo.lock`, `composer.lock`, `poetry.lock`, `uv.lock`, `go.sum`, `Gemfile.lock`, `flake.lock`, `bun.lock`, `bun.lockb` pelo nome exato, não qualquer `*.lock`, e os arquivos terminados em `.jsonl`, `.log`, `.min.js`, `.min.css` ou `.map`) com dedup de sub-faixas verificado por hash de linha, e expande regras `read-only` seguras (`git -C`, `git tag -l`, `git config --list`, `git grep`, `docker ps`/`images`/`logs`).
- **Aviso de plugin defasado e atribuição fiel (`#244`)**: `doctor` alerta quando o commit do plugin instalado está atrás do binário e `downshift compact` infere o harness via `core.AllHarnessCaps()` apenas quando há correspondência única.

[Notas da v0.25.0](../releases/v0.25.0.md)

## Novo na v0.24.1

- **Refresh automático em background do cache de atualização (`#241`)**: `session --panel` atualiza `latest_release.json` via processo *detached* com cooldown (`DOWNSHIFT_NO_NETWORK=1` desativa), mantendo o aviso `↑ vX.Y.Z` na barra atualizado automaticamente.
- **Pipes sem espaço após `2>&1`/`2>/dev/null`, `/dev/null` em cadeias e `|| :` (`#242`)**: suporta `2>&1|tail` / `2>/dev/null|grep`, segmentos não guardados com descarte `/dev/null` em cadeias e `|| :` junto com `|| true`.

[Notas da v0.24.1](../releases/v0.24.1.md)

## Novo na v0.24.0

- **Mais reescritas pré-execução e pipes seguros (`#235`, `#238`)**: divisão de cadeias respeitando aspas até 32 segmentos, `git -C <dir>` seguro, pipes sem espaço e de dois estágios (`cmd|grep|tail`), `cat -n` / `sed -n 'A,$p'`, famílias read-only com guardas (`wc`, `find`, `grep`, `rg`, `cat`, `git fetch`) e `quoted_rules` por binário.
- **Maior cobertura pós-execução e MCP (`#233`, `#234`, `#239`)**: podador genérico de payloads MCP, `search_cap` sem número de linha, compactação de stderr (`git fetch`/`pull`/`push`), fallback escalado para saídas verbosas, piso de `512` B no dedup de `Read` e `BalanceFailed` para falhas `FamilyNone`.
- **Versão ao vivo e aviso de atualização no `downshift-agents` (`#236`, `#237`)**: a barra exibe `Downshift - vX.Y.Z` (com `↑ vY.Z.W` quando o cache `latest_release.json` tiver versão mais nova), além do aviso no pane e no `/ds-agents summary`; `discover` também corrige vazamento de timestamp zero e ignora `run_in_background` (`#232`).

[Notas da v0.24.0](../releases/v0.24.0.md)

## Novo na v0.23.0

- **Poda MCP, dedup e `providers` enxuto (`#222`, `#226`, `#230`)**: podadores semânticos para Sentry (`search_issues`, `search_events`) e Datadog (`execute_code`) reduzem fixtures de `4.682 -> 2.497` bytes (`-46,7%`), leituras repetidas de docs MCP na mesma sessão viram ponteiro curto do CCR e `providers` cai de `1.089 -> 176` bytes (`-83,8%`) por padrão.
- **Sem recompactar `retrieve` e `discover` fiel (`#223`, `#224`)**: `downshift retrieve` (CLI e MCP) nunca é recompactado, e `downshift discover` contabiliza a compactação pós-execução de bash e MCP.
- **Telemetria, `report`, `stats` e `doctor` unificados (`#225`, `#227`, `#228`, `#229`)**: economia real + rotação em `context-compactions`, `exec-retrievals` na mesma janela com tool/família, propagação de effort/complexity no `childend`, classificação de comandos compostos e checagem de `scores.json` parado e harnesses inativos no `doctor`.

[Notas da v0.23.0](../releases/v0.23.0.md)

## Novo na v0.22.0

- **Guardas contra travamento e prompt interativo (`#219`)**: `DOWNSHIFT_EXEC_TIMEOUT` limita a execução no `downshift compact` (saindo com `124` no timeout) e chamadas sem TTY injetam `GIT_TERMINAL_PROMPT=0` e `GH_PROMPT_DISABLED=1` para `git`/`gh` em background falharem rápido em vez de pendurarem.
- **Separação de telemetria e wiring explícito (`#218`)**: os read-outs de `internal/telemetry` passaram para `internal/telemetry/readout` e o registro implícito por `init()` foi substituído por `wireRuntime()` explícito em `cmd/downshift`.

[Notas da v0.22.0](../releases/v0.22.0.md)

## Novo na v0.21.0

- **Bypass ativo anti-loop (`#211`)**: após duas falhas idênticas consecutivas de mesmo digest no CCR na mesma sessão dentro de 30 minutos, a compactação com perda sai do caminho (`anti_loop_bypass`) e entrega a saída bruta de falha literalmente até o comando passar.
- **Saúde do cache de prompt e taxa de recuperação no CCR (`#212`)**: `downshift report` e `downshift stats` exibem `cache hit %` por harness (`cache_read`, `cache_write`, `input`) junto com o percentual recuperado via CCR (`% of cut`).
- **Benchmark offline em 1 comando e kit A/B público (`#213`)**: `make bench-proof` verifica 89,2% de corte de bytes (`324,913 -> 35,113` bytes), recuperação exata 4/4 com `downshift retrieve`, `anti_loop_bypass`, invariância de cache de prompt e pisos de risco em `.downshift/policy.json`; `scripts/bench-ab/` adiciona o kit pareado A/B ao vivo.
- **Documentação de segurança de cache e posicionamento neutro (`#214`)**: adicionados [Segurança de cache de prompt](../features/prompt-cache-safety.md), [Reproduzindo benchmarks](../guides/reproduce-benchmark.md) e notas de coexistência com `/compact`.

[Notas da v0.21.0](../releases/v0.21.0.md)

</details>

## Otimização de tokens para agentes de programação

Para desenvolvedores que utilizam agentes de código com IA, suítes longas de testes e saídas verbosas de build não apenas gastam tokens — elas diluem a janela de contexto. À medida que o histórico de terminal se acumula, a capacidade do modelo de reter instruções anteriores, invariantes de arquitetura e regras de negócio se degrada. O Downshift compacta a saída de comandos suportados antes de ela chegar ao agente, preservando o foco da memória de trabalho, códigos de saída e detalhes de falhas intactos. Saídas menores protegem a capacidade do contexto e reduzem o consumo de tokens a cada turno.

O Downshift também aplica escolhas de modelo e nível de esforço de raciocínio ao trabalho delegado, dentro da política que você declara. Modelos de fronteira com alto esforço permanecem dedicados a decisões de arquitetura, auditorias de segurança e investigação de bugs complexos, enquanto subagentes mecânicos rodam em modelos menores e mais ágeis, sem invalidar o cache de prompt da sessão principal.

| Capacidade | O que faz |
| --- | --- |
| **Compactação de contexto & saída** | Evita a degradação do contexto ao encurtar o ruído de comandos limpos, preservando logs de falha, com recuperação bruta por 24 h (`downshift retrieve <id>`). |
| **Compactação de leituras do desktop** | Encurta as leituras da árvore de acessibilidade do `agent-desktop` sem perder campo, e manda uma releitura da mesma janela só com as linhas que mudaram ([guia](../guides/agent-desktop.md)). |
| **Roteamento de modelo & esforço por subagente** | Aplica o tier do modelo e o nível de esforço de raciocínio na criação do subagente conforme a política, preservando capacidade de fronteira para decisões complexas. |
| **Relatórios locais & telemetria** | Mede tokens, estimativas relativas em unidades de cota, trabalho mecânico na sessão principal e cobertura sem enviar prompts, código ou caminhos para fora da máquina. |

### Valor prático nas sessões do dia a dia

Mesmo quando o fluxo já separa planejamento de execução ou usa subagentes, as sessões diárias ainda desperdiçam cota e contexto de forma previsível. O Downshift ataca quatro pontos práticos direto no fluxo do harness:

- **Guardar cota de fronteira para decisões difíceis:** buscas e checagens mecânicas delegadas a subagentes rodam em tiers menores e proporcionais, mantendo intacto o cache de prompt da sessão principal; `downshift stats`, `downshift report` e o painel `downshift-agents` também mostram estimativas relativas em unidades de cota (assumindo tokens iguais, por harness — nunca como fatura).
- **Cortar ruído sem perder o dado bruto:** suítes limpas, listas do `git`, `WebFetch` (> 4 KiB no Claude Code), `mcp__*` (JSON podado a partir de 512 B, resultados de documentação repetidos deduplicados, corte balanceado > 64 KiB) e `Read` grandes (> 64 KiB, ou > 8 KiB em arquivos de lock, gerados ou de log; `Read` repetidos aparados) chegam enxutos para o agente não perder o foco nas regras do sistema, enquanto códigos de saída permanecem intactos e o CCR guarda a saída elegível localmente por 24 h para leitura sob demanda via `downshift retrieve <id>`.
- **Revelar delegação perdida e volume fora da compactação:** o `downshift report` aponta chamadas mecânicas que continuam rodando direto na sessão principal de fronteira, e `downshift discover --dedup` mostra o volume de Bash e não-Bash elegível por harness.
- **Zero latência extra de LLM com skills leves:** roteamento e compactação rodam localmente em código Go determinístico (fail-open, `events.jsonl` sem prompts), enquanto `downshift setup --yes` instala skills concisas como `ponytail` nos harnesses compatíveis (`SkillsDir`) e acompanha a adoção em 30 dias localmente.

### Pilha completa

O Downshift recomenda quatro camadas, e cada uma corta um gasto diferente: o roteamento escolhe modelo e esforço por subagente (cota), o `downshift compact` corta a saída de comandos antes de o modelo vê-la (o original fica guardado para `downshift retrieve`), um indexador de grafo de código como o Graphify responde "onde está X?" pelo grafo, e o proxy Headroom comprime o que ainda chega à API. O Downshift é dono das duas primeiras e nunca instala as outras duas. A economia combinada ainda não foi medida; depende de um benchmark. [A pilha completa (EN)](../guides/companions.md#the-full-stack)

[Quando usar o Downshift](../guides/when-to-use.md) · [Arquitetura](../design/architecture.md)

Selecione um diagrama para vê-lo em tamanho maior. Os rótulos das artes estão em inglês; o texto abaixo explica cada fluxo em português.

## Onde o Downshift atua

[![Um harness de programação acessa o Downshift por caminhos separados de roteamento de subagentes e execução de comandos; as observações dependem do harness](../brand/readme-media/operating-surfaces.svg)](../brand/readme-media/operating-surfaces.png)

O Downshift participa em dois pontos distintos: a criação de um subagente pode ser verificada contra a política e os modelos conhecidos da sessão, e a saída de comandos suportados pode ser compactada antes de chegar ao agente. Integração e observação variam entre harnesses; a execução direta do compactor está disponível quando não há encapsulamento automático.

## Reduza a saída dos comandos e mantenha os detalhes

[![Um comando de desenvolvimento gera uma saída completa; o Downshift mostra uma versão menor ao agente, enquanto a saída bruta elegível pode ser armazenada localmente com CCR e recuperada depois](../brand/readme-media/compaction.svg)](../brand/readme-media/compaction.png)

Um comando suportado é executado normalmente. O Downshift mostra uma versão mais curta ao agente, preservando o código de saída e os detalhes de falhas. Com o **Command Context Recovery (CCR)** ativado, a saída bruta elegível pode ser armazenada localmente e recuperada depois; linhas repetidas podem ser agrupadas no resultado exibido. O encapsulamento depende do harness, e a execução direta do compactor está disponível. A redução da saída varia conforme o comando e o formato.

```bash
downshift compact -- go test ./...
```

A saída limpa é compactada enquanto falhas e códigos de saída são preservados. Em execuções sem TTY na entrada padrão (`stdin`), o encapsulador injeta `GIT_TERMINAL_PROMPT=0` e `GH_PROMPT_DISABLED=1` para que comandos `git`/`gh` em segundo plano falhem rápido em vez de travar esperando senha, e `DOWNSHIFT_EXEC_TIMEOUT` (ex.: `30s`, `2m`) limita a execução do processo filho com código de saída `124` ao expirar.

[![As famílias reconhecidas incluem testes, builds e verificações, Git e infraestrutura; o comportamento depende do comando e do formato de saída](../brand/readme-media/command-families.svg)](../brand/readme-media/command-families.png)

O Downshift reconhece formas específicas de comandos de teste, build, lint, Git e infraestrutura. Formatos reconhecidos podem ser compactados ou repassados conforme a família e a saída. Formatos de saída desconhecidos permanecem brutos; um comando fora da lista permitida é recusado pelo encapsulador e pode ser executado diretamente. Os detalhes de falhas e o código de saída são preservados. Consulte a referência de ferramentas para conhecer as formas exatas.

[Compactação](../features/compaction.md) · [Ferramentas suportadas](../reference/supported-tools.md) · [CCR](../guides/ccr.md)

### Apps do desktop: computer use com menos tokens

Um agente que controla apps do desktop com o `agent-desktop` lê a árvore de acessibilidade do app em JSON depois de cada ação. O Downshift compacta essas leituras também:

- **Primeira leitura de uma janela:** uma linha por elemento, sem perder campo (um teste decodifica de volta para o mesmo JSON).
- **Releitura da mesma janela:** só as linhas que mudaram, com a leitura completa a um `downshift retrieve` de distância.
- **Todo harness:** automático no Claude Code (e em reescritas pré-execução somente leitura onde suportado); nos outros, por `downshift compact -- agent-desktop snapshot ...`.

Em fixtures sintéticos, a primeira leitura teve de 53% a 60% menos bytes, uma releitura depois de uma ação 97% menos, e um ciclo ler, agir, conferir de três leituras 84,9% menos. Ainda não foi medido num desktop real.

```bash
downshift compact -- agent-desktop snapshot --app Files -i
```

[Guia do agent-desktop](guias/agent-desktop.md)

## Roteie subagentes dentro da sua política

[![O orquestrador delega o trabalho; o Downshift verifica a política, os modelos conhecidos da sessão e as capacidades do harness antes de aplicar uma escolha ou manter o modelo solicitado](../brand/readme-media/routing.svg)](../brand/readme-media/routing.png)

O orquestrador escolhe o trabalho a delegar. O Downshift aplica decisões de modelo na criação do subagente, sujeito à sua política e às informações de modelos conhecidas para aquele harness e sessão. Quando não consegue estabelecer uma escolha segura, mantém o modelo solicitado.

A profundidade da integração varia. Uma reescrita emitida pelo Downshift, por si só, não comprova que o harness a aplicou. O código de roteamento do Downshift não faz uma chamada adicional a LLM. A escolha se aplica à criação do subagente; o Downshift não altera o modelo da sessão principal no meio do turno.

[Roteamento de modelos](../features/routing.md) · [Política](../guides/policy.md) · [Modelos da sessão](../reference/session-models.md)

## Veja seus agentes em ação

![Ilustração conceitual inspirada no painel Downshift Agents: um agente líder coordena agentes especialistas](../brand/readme-media/agents.png)

O Downshift inclui perfis de agentes e playbooks de orquestração para pesquisa, implementação, revisão, segurança, documentação e outras atividades. Um líder coordena o trabalho independente e reúne os resultados.

<a id="5-agent-orchestration-context-triggers"></a>
### Orquestração de agentes (gatilhos contextuais)

No chat do seu harness de programação, descreva sua tarefa e digite:
- `downshift full-power` (alias `potencia-total`): ativa os líderes de domínio respeitando o teto de capacidade da sessão.
- `downshift shift <squad>`: ativa um domínio específico (`core`, `quality`, `security`, `leadership`).

<p align="center"><img src="../brand/readme-media/agents-panel-illustration.png" width="420" alt="Ilustração sanitizada baseada em um painel Downshift Agents"></p>

*Ilustração sanitizada baseada em um screenshot de uma sessão Claude Code. Nomes de tarefas, modelos e métricas da sessão foram ocultados. Esta é uma prévia visual editada, não um benchmark ou screenshot sem alterações.*

[Guia de agentes](../guides/agents.md) · [Catálogo de agentes](../agents/README.md) · [Skills](../../skills/README.md)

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

## O que as evidências mostram

| Medição | Resultado | Escopo |
| --- | --- | --- |
| Compactação na sessão inteira | **4,9% [1,6%, 8,3%] menos tokens faturáveis** | Estudo controlado no Claude Code, 90 execuções em três tarefas com muita saída, mesma aceitação (29 de 45 em cada braço). Uma tarefa concentra a maior parte do efeito, e o teste de aceitação dela falhou em todas as execuções; só nas execuções aceitas o resultado é 0,8% [-3,3%, 4,9%], sem economia demonstrada ([estudo](../evidence/compaction-token-study-v2-2026-12-09.md)). |
| Negar ferramentas nativas sem uso | **32,8% [25,8%, 39,3%] menos leituras de cache**; tokens faturáveis sem mudança | Estudo controlado no Claude Code em duas tarefas, com 20 ferramentas negadas e a mesma aceitação (40 de 40 em cada braço). Só conta onde o plano contabiliza leituras de cache ([estudo](../evidence/tools-deny-study-2026-12-09.md)). |
| Effort `low` contra `medium` | **8,2% [3,1%, 12,8%] menos tokens faturáveis** | Estudo controlado no Claude Code em duas tarefas, mesma aceitação (40 de 40). Uma tarefa concentra a maior parte. É evidência para o effort que o usuário ou o orquestrador escolhe; o Downshift não o define ([estudo](../evidence/effort-study-2026-12-10.md)). |
| Compactação de saída sem perda | **57,5% menos bytes** | 131 fixtures sem perda em um corpus sintético. |
| Compactação de saída com CCR | **72,8% menos bytes** | Corpus sintético de 202 fixtures (57,6% com CCR desligado), saída de comandos e leituras do agent-desktop; repetições exibidas podem ser agrupadas e a saída bruta pode ser recuperada, menos a de `curl`, `wget`, `glab`, `ps` e `env`, que nunca é guardada. |
| Compactação balanced, saídas grandes | **80,9% menos bytes** | 4 saídas reais deste repositório acima de 16 KB (`go test -v`, `git show`, `git log -p`, `grep -rn`); 45,2% só com o compressor sem perda. As linhas cortadas voltam com `downshift retrieve`. |
| Roteamento de subagentes | **24,1% menos tokens por execução aceita** | Estudo controlado com 46 execuções no Claude Code para tarefas mecânicas, realizado antes da decisão O8. |

São medições separadas, com unidades e cargas de trabalho diferentes. Os totais do corpus sintético incluem apenas fixtures processadas pelo compactor e excluem fixtures preservadas. O resultado de roteamento é evidência histórica; ele não estabelece o efeito da implementação após O8. A economia no uso cotidiano sem restrições ainda não foi estabelecida. Estimativas de tokens baseadas em bytes não são uma fatura nem uma medida dos limites do plano.

[Benchmark de compactação](../reference/bench.md) · [Estudo de roteamento](../evidence/four-arm-mechanical-2026-10-21.md) · [Guia de evidências](../guides/evidence.md)

### Reproduza você mesmo em 5 segundos

Valide compactação, recuperação sem perdas no CCR, preservação de falhas em testes, bypass automático anti-loop e invariância de cache de prompt direto no binário compilado, sem gastar tokens de API:

```bash
make bench-proof
```

Para rodar testes pareados **Off vs. Downshift** ao vivo no Claude Code ou no Codex (medindo taxa de aceitação objetiva com `go test` oculto além de tokens faturáveis e `cache hit %`), use o kit em [como reproduzir o benchmark](../guides/reproduce-benchmark.md).

O projeto também publica estudos com resultado negativo ao lado dos positivos: dois lotes controlados pré-v0.20 no Claude Code não mostraram queda nos tokens faturáveis quando os comandos já vinham curtos ou encadeados ([estudo de compactação](../evidence/compaction-token-study-2026-11-16.md), [estudo pós-O8](../evidence/post-o8-mechanical-study-2026-11-16.md)) — o que motivou as expansões de corte pós-execução (4 KiB), pipes/cadeias e saída não classificada na `v0.18`–`v0.20`.

## Por que usar Downshift além de `/compact` e roteamento nativo?

- **Cache de prompt preservado por construção:** o Downshift não troca o modelo da sessão principal no meio do turno nem reescreve histórico já enviado. O roteamento atua na fronteira do subagente e a compactação ocorre na entrada da saída de ferramentas, enquanto `downshift stats` e `downshift report` expõem `cache hit %` e `cache write` por harness ([Segurança de prompt cache](../features/prompt-cache-safety.md)).
- **Compactação orientada a sinal com anti-loop ativo:** seis test runners preservam falhas linha a linha; quando uma saída não reconhecida falha duas vezes seguidas na mesma sessão (`anti_loop_bypass`), o corte com perda é desligado automaticamente para entregar o log bruto na terceira tentativa, e o `downshift report` mede o percentual recuperado via `downshift retrieve` (`% of cut`).
- **Independência de fornecedor e multi-harness:** integra Claude Code, Codex, OpenCode, Cursor, Kiro, KiroCrew e Antigravity — além de `downshift compact -- <cmd>` funcionar como CLI pura em qualquer ambiente.
- **FinOps local transparente e política nas suas mãos:** `.downshift/policy.json` garante pisos explícitos para áreas sensíveis (`authz`, pagamentos, criptografia) e mede retrabalho por veredito, cobertura não compactada e saúde do cache sem enviar prompts para fora da máquina.

## A pesquisa por trás do design

O design do Downshift parte dos trabalhos publicados pela Anthropic sobre orquestração. Um líder forte planeja e confere, workers mais baratos fazem trabalho delimitado, e cada agente a mais precisa pagar os tokens que gasta.

- [How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) (2025): um líder Opus com subagentes Sonnet superou um único agente Opus em 90,2% em pesquisa, com cerca de 15× os tokens de um chat. O mesmo texto observa que programação se paraleliza menos que pesquisa.
- [Patterns and problems in emerging multiagent systems](https://www.anthropic.com/research/multiagent-systems) (2026): um enxame coordenado encontrou 266 vulnerabilidades contra 21 dos agentes independentes, em boa parte por cobrir mais terreno; nos mesmos diretórios, os tokens por achado foram comparáveis.
- [Riemann zeta research with 60 subagents](https://www.anthropic.com/research/riemann-zeta) (2026): de 60 subagentes, 2 desenvolveram as ideias centrais, 30 tentaram e falharam, e 13 validaram os argumentos.

Como cada achado vira um princípio de design, e o que ele não mostra: [True north](../true-north.md) · [Reconciliação](../evidence/anthropic-references-benchmark-reconciliation-2026-11-07.md)

## Feito para inspeção e controle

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

- Hooks falham abertos: erros ou timeouts mantêm a criação do subagente solicitada sem alteração.
- O roteamento é local e não faz uma chamada adicional a LLM. A telemetria registra contagens, hashes e tempos, sem registrar prompts.
- O CCR pode armazenar saídas brutas de comandos localmente. A sanitização cobre formatos comuns de credenciais, mas segredos em formatos arbitrários podem permanecer; consulte as [limitações de saída bruta](../reference/known-limitations.md#raw-output-kept-by-ccr) e a configuração antes de usá-lo com saídas sensíveis.
- Workers com escrita exigem ativação explícita e usam worktrees separados. O Downshift não mescla suas branches nem oferece uma etapa de aprovação para deploys e outras ações de risco.

[Segurança](../features/safety.md) · [Telemetria](../features/telemetry.md) · [Limitações conhecidas](../reference/known-limitations.md)

## Perguntas frequentes

**Como reduzir o consumo de tokens no Claude Code, no Codex ou no Cursor?** Instale o Downshift e rode `downshift setup`. A saída dos comandos suportados é compactada antes de entrar na janela de contexto, e cada subagente roda no modelo escolhido para ele, dentro da sua política. No Claude Code a reescrita é automática; nos outros, o agente roda `downshift compact -- <comando>`. Confira seus números com `downshift session` e `downshift report`. [Guia](https://downshift-ai.app/pt-br/guias/economizar-tokens-claude-code/)

**Subagentes do Claude Code gastam meu limite de uso mais rápido?** Podem gastar. Cada subagente começa com um contexto novo e faz as próprias requisições, que contam no mesmo limite da conversa principal, e roda no seu modelo principal, a menos que algo defina outro. Coloque os subagentes de rotina num modelo menor: `downshift policy init` grava um perfil `explore` que manda o Explore para o tier pequeno. [Guia](https://downshift-ai.app/pt-br/guias/subagentes-gastam-limite-claude-code/)

**O Downshift economiza meu limite de uso do Claude Code?** Ainda não foi medido. O Downshift mostra os tokens que rodaram abaixo do modelo da sessão e os bytes que a compactação removeu. Como um plano converte tokens nos limites de 5 horas e semanal não é público, então não afirmamos economia de limite. [Guia](https://downshift-ai.app/pt-br/guias/limite-de-uso-claude-code/)

**O roteamento de subagentes quebra o cache de prompt?** Não. A escolha vale para o subagente inteiro, não para turnos da sessão principal, que mantém um único modelo durante toda a conversa.

**Qual a diferença para o `/compact`?** O `/compact` resume o histórico que já está na janela de contexto. O Downshift encolhe a saída dos comandos antes que ela entre. Os dois se complementam.

**Qual a diferença para o `CLAUDE_CODE_SUBAGENT_MODEL`?** Essa variável define um modelo padrão para todo subagente que nada mais configura. O Downshift aplica o modelo escolhido para cada subagente dentro de uma política declarada, mantém o modelo pedido na dúvida, registra onde os tokens rodaram e também funciona no Codex, no Cursor e no OpenCode.



## Navegação da Documentação

A estrutura abaixo detalha cada etapa do ciclo de vida da requisição, combinando os objetivos de arquitetura de produto com os respectivos pontos de código:

| Documento | Foco | O que cobre |
|---|---|---|
| [01 · Entrada do Fluxo](arquitetura/01-entrada.md) | Ciclo de Vida | O que o Downshift intercepta no stdin, limites de payload e o que é ignorado |
| [02 · Classificador](arquitetura/02-classificador.md) | Decisão | Heurísticas de regex, matriz de sinais ponderados e o limiar de confiança |
| [Visão BDI e fluxo completo (EN)](../../README.md#bdi-agentic-view-beliefs--intentions) | Arquitetura | Primeiro a lente conceitual, depois o caminho executado e os limites de observação |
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


## Documentação e comunidade

[Início rápido](../guides/quickstart.md) · [Referência de CLI](../reference/cli.md) · [Arquitetura](../design/architecture.md) · [English](../../README.md) · [Artigo: como economizar tokens no Claude Code](https://dev.to/tiagovilasboas/como-economizar-tokens-no-claude-code-conheca-o-downshift-4f0m)

Guias no site: [Limite de uso do Claude Code](https://downshift-ai.app/pt-br/guias/limite-de-uso-claude-code/) · [Limite semanal](https://downshift-ai.app/pt-br/guias/limite-semanal-claude-code/) · [Subagentes e o limite de uso](https://downshift-ai.app/pt-br/guias/subagentes-gastam-limite-claude-code/) · [Limite de uso do Codex](https://downshift-ai.app/pt-br/guias/limite-de-uso-codex/) · [Economizar tokens](https://downshift-ai.app/pt-br/guias/economizar-tokens-claude-code/) · [Todos os guias](https://downshift-ai.app/pt-br/guias/)

Encontrou um problema ou quer contribuir? Leia o [guia de contribuição](../../CONTRIBUTING.md) ou [abra uma issue](https://github.com/tiagovilasboas/downshift-ai/issues).

## Licença

[Apache License 2.0](../../LICENSE). Downshift por [Tiago Vilas Boas](https://github.com/tiagovilasboas).
