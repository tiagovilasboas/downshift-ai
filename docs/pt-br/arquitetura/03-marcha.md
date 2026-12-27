# 03 · Gestão de Marchas (Tiers e Roteamento)

Desde a decisão O8, quem escolhe o modelo e o esforço de cada subagente é o orquestrador; o Downshift aplica essa escolha dentro da política declarada e mede o resultado. A política de marcha (*gearbox*) só decide se um spawn pode **descer** de tier. A lógica é a mesma em todos os clientes (Claude Code, Codex, OpenCode, Grok Build (antes Cursor), Antigravity, KiroCrew e Kiro IDE); apenas os identificadores dos modelos variam, e eles vêm do catálogo (`internal/catalog/catalog.json`), nunca do código.

---

## Perspectiva de Produto

| Complexidade | O que o passo de classe faz (`routing.by_class`, ligado por padrão) |
|---|---|
| **TRIVIAL** | Uma classe decisiva, sem categoria de risco, **desce** o spawn para `small` |
| **SIMPLE** | Uma classe decisiva, sem categoria de risco, **desce** o spawn para `small` |
| **MEDIUM** | Nunca move o spawn |
| **COMPLEX** | Nunca move o spawn; com `routing.raise_complex: true` (desligado por padrão), um `COMPLEX` decisivo pedido em `small` sobe para `mid`, e nada acima disso |

As únicas subidas automáticas são o piso de tier do projeto (`min_tier`, `min_tier_by_class` e `min_tier_by_risk` no `policy.json`) e o `raise_complex` opcional. Antes do passo de classe valem, nesta ordem: modelo fixado, perfil declarado, primeira regra declarada que casar e a dica de tier do orquestrador (`[tier=small|mid|frontier]`, por enquanto só para descer). Detalhes em [routing](../../features/routing.md) (em inglês).

### Mapeamento por Ambiente
Os modelos de cada tier (`small`, `mid`, `frontier`) por harness estão no catálogo e nos modelos autorizados da sessão ([session-models](../../reference/session-models.md), em inglês). O Downshift só escolhe entre os modelos que a sessão realmente oferece.

---

## Detalhes de Engenharia

A decisão passa por `core.Route` (`internal/core/decider.go`) e pelo guarda em `internal/routing/guard`:

1. **Dúvida mantém o pedido:** sem catálogo, com uma decisão sem confiança ou com um tier desconhecido, o modelo solicitado fica como está (R7).
2. **Nunca alarga:** um alvo acima do tier solicitado é recusado, e um alvo no mesmo tier não tem o que mover (R8). Só o piso do projeto e o `raise_complex` sobem.
3. **Modelos de Escolha Explícita (`explicit_only`):** modelos marcados como `explicit_only` no catálogo nunca são escolhidos automaticamente pelo Downshift. Se o operador escolheu essa variante manualmente, sua intenção é soberana.
4. **Id desconhecido:** um alvo que o catálogo do harness não conhece é recusado.

---

## Compensações Técnicas (Trade-offs)

* **Vantagem:** como o Downshift só desce, e só com uma classe decisiva, uma tarefa duvidosa fica no modelo que o orquestrador pediu; o roteamento nunca põe um spawn num tier acima do pedido por conta própria.
* **Custo:** se um modelo `small` se mostrar limitado para uma tarefa no limiar entre `SIMPLE` e `MEDIUM`, o projeto pode declarar um piso (`min_tier_by_class`) ou desligar o passo de classe (`routing.by_class: false`).
