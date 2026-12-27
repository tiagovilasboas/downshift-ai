# 09 · Decisões Técnicas e Racional de Arquitetura

O design do Downshift é pautado pelo equilíbrio deliberado entre requisitos de produto e restrições de engenharia em ambientes locais de desenvolvimento.

---

## Matriz de Decisões de Arquitetura

| Decisão de Arquitetura | O que o Produto Ganha | Qual é a Contrapartida de Engenharia |
|---|---|---|
| **Binário único em Go puro** | A decisão de roteamento é local, sem rede; depois de responder, o hook pode iniciar em segundo plano um `downshift models discover` destacado (que pode usar a rede) quando o cache de modelos falta ou expirou. Instalação simples sem dependências de runtime. | Não se utiliza o ecossistema padrão de bibliotecas pesadas de ML em Python no caminho crítico. |
| **Heurísticas de Regex como 1ª camada** | Decisões determinísticas, explicáveis e facilmente auditáveis. | O classificador depende de correspondência de vocabulário e padrões explícitos. |
| **Desempate prioriza capacidade superior** | Segurança contra subdimensionamento: tarefas no limiar nunca caem em modelos fracos demais. | Um empate duvidoso pode manter um custo ligeiramente mais alto. |
| **Tarefas `SIMPLE` no tier Small** | Economia máxima: ajustes pontuais e componentes isolados rodam no modelo econômico (Haiku/Luna). | Um ajuste `SIMPLE` incomumente complexo pode exigir que o modelo gaste mais turnos. |
| **Exigência de margem de confiança** | Evita oscilações de roteamento em tarefas ambíguas ou vagas. | Uma tarefa `TRIVIAL` ou `SIMPLE` sem classe decisiva permanece no modelo que o orquestrador pediu. |
| **Boost semântico por hash** | Em processo, sem rede e sem subprocesso. Só sobe classe hesitante. | Não é um modelo de linguagem; vocabulário fora de EN/PT continua no regex e no guarda de idioma. |
| **Sem chamadas a serviços remotos (Jev/APIs)** | Zero latência de rede, custo marginal zero na classificação e privacidade absoluta. | Não se utiliza modelos de raciocínio de ponta apenas para triagem. |
| **Separação entre Catálogo e Permissões** | Impossibilita erros onde o subagente falharia por tentar usar um modelo não contratado pela conta. | Exige manutenção do arquivo de permissões da sessão (`session-models.json`). |
| **Distinção entre Emissão e Aplicação** | Transparência nos relatórios: a telemetria não assume falsamente que o cliente acatou a instrução. | A confirmação final de uso depende do ecossistema do harness. |
| **Honor inferido na mesma sessão** | Codex já conta o follow-up sem reescrever o log. | Claude sem `session_id` não entra nessa conta. |
| **Graphify fora do binário** | A integração interna foi removida em 2026-10-17, o que mantém o hook enxuto. | Quem quiser um indexador instala à parte: é um companion recomendado, que o Downshift nunca instala. |
| **Zero-Leakage no log de eventos** | Logs seguros para compartilhamento público e relatórios de auditoria. | Não é possível recuperar o texto original do prompt a partir dos arquivos de telemetria. |

---

## O Caminho até a Versão 1.0 (Saída do Beta)

Para consolidar a graduação formal para a versão 1.0 (conforme mapeado em [`docs/reference/beta-exit.md`](../../reference/beta-exit.md)), os passos finais são puramente empíricos:
1. **Comparação em tokens (P3):** desde 31/10/2026 o pilar mede só tokens, sem dólar nem fatura. Os eventos de uso vinculados às decisões (P3.4 e P3.5) já foram atingidos; o grupo de controle foi removido em 02/11/2026, então a comparação roteado versus controle desenhada no pilar não pode mais ser medida.
2. **Grok Build (antes Cursor) (P1.6):** confirmar, num plano Pro ou Ultra, que o executor filho aplica a reescrita. Claude Code (P1.3, 2026-10-06) e Codex (P1.5, 2026-10-02, aplicação inferida) já têm evidência.
3. **Evidência de outros operadores (P2.3 e P2.4):** reunir exports anônimos de 2 ou mais desenvolvedores independentes.
4. **Também abertos:** P4 (generalização em tarefas inéditas) e P5.3 e P5.4 (revalidação trimestral de Cursor e Codex).
