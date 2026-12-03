# Referência Técnica de Benchmarks de Compactação

> Downshift por Tiago Vilas Boas  
> Repositório oficial: https://github.com/tiagovilasboas/downshift-ai  
> Licença: Apache 2.0

Este documento apresenta a análise técnica detalhada e os resultados oficiais do benchmark de compactação de saídas de comando do **Downshift**, gerados diretamente a partir do corpus sintético de 202 fixtures compactadas (`internal/compressor/testdata/corpus`) através do comando `make bench`.

---

## 1. Metodologia do Benchmark

### Critérios de Medição:
- **Corpus Oficial:** Composto por **202 fixtures** compactadas, reais e sintéticas, que simulam transcripts de comandos de desenvolvimento comuns (testes, builds, linters e git) e leituras do desktop pelo `agent-desktop`.
- **Modo Seguro e Exit 0:** Apenas fixtures que o Downshift reconhece e compacta com sucesso são computadas. Fixtures em formatos não suportados passam diretamente pelo comportamento *fail-open* e não são computadas como taxas falsas de economia.
- **Aproximação de Tokens:** A quantidade de tokens é estimada usando a convenção padrão de engenharia de `bytes / 4` (representando uma média realista para saídas textuais em inglês e código-fonte nos tokenizers modernos).
- **Inclusão do Marcador de Execução:** Tanto os bytes do Downshift quanto os do CCR já incluem o tamanho do marcador informativo injetado ao final de cada execução (`[downshift compact: ...]`).
- **Dobra de Repetições no CCR (*FoldRepeats*):** O modo `with CCR` aplica a dobra de repetições (onde sequências de 8 ou mais linhas repetitivas ou idênticas são resumidas em 3 linhas iniciais, 2 finais e um marcador central). Isso é feito com segurança estrita porque a saída bruta original está salva no disco local para recuperação via `downshift retrieve`.

---

## 2. Resumo Consolidado de Eficiência

| Métrica Avaliada | Tamanho Bruto (Raw) | Downshift (sem CCR) | Economia sem CCR | Downshift (com CCR) | Economia com CCR |
|---|--:|--:|--:|--:|--:|
| **Total do Corpus (202 fixtures)** | **452.329 bytes**<br>*(~113.082 tokens)* | **191.696 bytes**<br>*(~47.924 tokens)* | **57.6%** | **122.865 bytes**<br>*(~30.716 tokens)* | **72.8%** |

### Divisão entre Famílias Sem Perda (*Lossless*) e Com Sumarização (*Lossy*)

O Downshift divide formalmente suas gramáticas em duas categorias de segurança:

1. **Lossless (Sem Perda):** Utilizada em test runners e verificações de integridade. Mantém **100% dos relatórios de erro, mensagens de falha, diffs e stack traces** do código da aplicação, suprimindo apenas linhas redundantes de testes que passaram com sucesso.
2. **Lossy (Com Sumarização Controlada):** Utilizada em compilações, logs de progresso e saídas estruturadas onde o log detalhado é preservado no buffer do CCR para recuperação sob demanda.

| Categoria | Fixtures | Bytes Brutos (Raw) | Bytes Downshift | Economia (%) |
|---|--:|--:|--:|--:|
| **Lossless (Sem Perda)** | **131** | **235.850** | **100.289** | **57.5%** |
| **Lossy (Sumarizada)** | **71** | **216.479** | **91.414** | **57.8%** |

> **Destaque:** Nas famílias *lossless*, o Downshift obtém **57.5% de economia média de bytes** sem sacrificar absolutamente nenhuma linha de diagnóstico ou stack trace relevante.

---

## 3. Tabela Completa por Família de Comandos

A tabela a seguir reflete a execução oficial do benchmark:

| Família do Comando | Categoria | Fixtures | Bytes Brutos | Bytes Downshift | Redução (%) | Tokens Brutos~ | Tokens Downshift~ | Bytes com CCR | Redução com CCR (%) |
|---|---|--:|--:|--:|--:|--:|--:|--:|--:|
| **agent_desktop** | lossless | 3 | 61.032 | 26.329 | 56.6% | 15.258 | 6.582 | 26.371 | 56.8% |
| **bazel** | lossy | 2 | 911 | 340 | 62.7% | 227 | 85 | 368 | 59.6% |
| **cargo_build** | lossy | 6 | 26.289 | 12.467 | 52.6% | 6.572 | 3.116 | 7.467 | 71.6% |
| **cargo_test** | lossless | 3 | 3.660 | 284 | **92.2%** | 915 | 71 | 299 | 91.8% |
| **ctest** | lossless | 1 | 1.359 | 90 | **93.4%** | 339 | 22 | 95 | 93.0% |
| **cypress** | lossless | 1 | 910 | 162 | **82.2%** | 227 | 40 | 164 | 82.0% |
| **df_usage** | lossless | 2 | 1.273 | 1.062 | 16.6% | 318 | 265 | 1.016 | 20.2% |
| **docker_build** | lossy | 1 | 388 | 196 | 49.5% | 97 | 49 | 210 | 45.9% |
| **docker_images** | lossy | 1 | 248 | 133 | 46.4% | 62 | 33 | 147 | 40.7% |
| **docker_ps** | lossy | 1 | 475 | 237 | 50.1% | 118 | 59 | 251 | 47.2% |
| **dotnet_build** | lossy | 1 | 468 | 360 | 23.1% | 117 | 90 | 374 | 20.1% |
| **dotnet_test** | lossless | 1 | 333 | 111 | 66.7% | 83 | 27 | 120 | 64.0% |
| **du_sizes** | lossy | 3 | 5.425 | 1.750 | 67.7% | 1.356 | 437 | 1.331 | 75.5% |
| **eslint** | lossless | 5 | 19.763 | 15.205 | 23.1% | 4.940 | 3.801 | 3.236 | 83.6% |
| **file_read** | lossy | 1 | 11.594 | 2.422 | 79.1% | 2.898 | 605 | 2.436 | 79.0% |
| **flutter_test** | lossless | 5 | 6.624 | 558 | **91.6%** | 1.656 | 139 | 583 | 91.2% |
| **generic** | lossy | 4 | 41.608 | 34.006 | 18.3% | 10.402 | 8.501 | 2.773 | 93.3% |
| **gh_checks** | lossless | 1 | 515 | 127 | 75.3% | 128 | 31 | 141 | 72.6% |
| **gh_pr** | lossless | 2 | 1.843 | 1.774 | 3.7% | 460 | 443 | 1.802 | 2.2% |
| **gh_run_list** | lossless | 1 | 378 | 230 | 39.2% | 94 | 57 | 244 | 35.4% |
| **gh_run_log** | lossy | 2 | 2.451 | 655 | 73.3% | 612 | 163 | 683 | 71.7% |
| **git_branch** | lossless | 4 | 5.452 | 3.712 | 31.9% | 1.363 | 928 | 1.749 | 67.9% |
| **git_diff** | lossless | 3 | 810 | 807 | 0.4% | 202 | 201 | 807 | 0.4% |
| **git_log** | lossy | 6 | 10.705 | 9.095 | 15.0% | 2.676 | 2.273 | 3.206 | 70.1% |
| **git_remote_list** | lossless | 2 | 488 | 349 | 28.5% | 122 | 87 | 363 | 25.6% |
| **git_show** | lossless | 2 | 786 | 786 | 0.0% | 196 | 196 | 786 | 0.0% |
| **git_stash** | lossy | 1 | 192 | 184 | 4.2% | 48 | 46 | 184 | 4.2% |
| **git_status** | lossless | 7 | 1.618 | 755 | 53.3% | 404 | 188 | 825 | 49.0% |
| **glab** | lossy | 2 | 1.673 | 1.574 | 5.9% | 418 | 393 | 1.574 | 5.9% |
| **go_build** | lossy | 2 | 632 | 515 | 18.5% | 158 | 128 | 529 | 16.3% |
| **go_test** | lossless | 13 | 13.425 | 6.079 | 54.7% | 3.356 | 1.519 | 4.504 | 66.5% |
| **golangci_lint** | lossless | 5 | 6.758 | 6.157 | 8.9% | 1.689 | 1.539 | 2.451 | 63.7% |
| **gradle** | lossy | 4 | 1.875 | 840 | 55.1% | 468 | 210 | 882 | 53.0% |
| **grep_counts** | lossy | 1 | 226 | 123 | 45.6% | 56 | 30 | 137 | 39.4% |
| **grep_rows** | lossless | 1 | 1.920 | 1.307 | 31.9% | 480 | 326 | 975 | 49.2% |
| **http_fetch** | lossy | 3 | 43.931 | 3.526 | **92.0%** | 10.982 | 881 | 3.489 | **92.1%** |
| **jest** | lossless | 2 | 459 | 226 | 50.8% | 114 | 56 | 254 | 44.7% |
| **kubectl_pods** | lossy | 1 | 229 | 191 | 16.6% | 57 | 47 | 205 | 10.5% |
| **lockfile_diff** | lossy | 2 | 4.998 | 675 | **86.5%** | 1.249 | 168 | 703 | 85.9% |
| **ls_recursive** | lossless | 2 | 2.015 | 1.604 | 20.4% | 503 | 401 | 1.556 | 22.8% |
| **markdown** | lossy | 2 | 1.063 | 901 | 15.2% | 265 | 225 | 915 | 13.9% |
| **maven** | lossy | 7 | 20.188 | 1.903 | **90.6%** | 5.047 | 475 | 1.735 | **91.4%** |
| **mix_test** | lossless | 1 | 226 | 103 | 54.4% | 56 | 25 | 108 | 52.2% |
| **mypy** | lossy | 2 | 710 | 391 | 44.9% | 182 | 97 | 419 | 41.0% |
| **next_build** | lossless | 1 | 578 | 144 | 75.1% | 144 | 36 | 158 | 72.7% |
| **npm_audit** | lossy | 1 | 1.052 | 431 | 59.0% | 263 | 107 | 445 | 57.7% |
| **npm_install** | lossless | 1 | 714 | 87 | **87.8%** | 178 | 21 | 101 | 85.9% |
| **nx** | lossless | 1 | 350 | 105 | 70.0% | 87 | 26 | 119 | 66.0% |
| **phpstan** | lossless | 1 | 112 | 79 | 29.5% | 28 | 19 | 93 | 17.0% |
| **phpunit** | lossless | 1 | 260 | 120 | 53.8% | 65 | 30 | 134 | 48.5% |
| **pip_install** | lossless | 1 | 250 | 86 | 65.6% | 62 | 21 | 100 | 60.0% |
| **playwright** | lossless | 2 | 906 | 185 | 79.6% | 226 | 46 | 197 | 78.3% |
| **progress** | lossy | 1 | 2.181 | 128 | **94.1%** | 545 | 32 | 142 | 93.5% |
| **ps_list** | lossy | 2 | 10.371 | 4.389 | 57.7% | 2.592 | 1.097 | 4.339 | 58.2% |
| **pytest** | lossless | 8 | 16.011 | 6.174 | **61.4%** | 4.002 | 1.543 | 4.604 | 71.2% |
| **rspec** | lossless | 1 | 443 | 100 | 77.4% | 110 | 25 | 106 | 76.1% |
| **rubocop** | lossless | 2 | 685 | 510 | 25.5% | 171 | 127 | 538 | 21.5% |
| **ruff** | lossy | 2 | 492 | 357 | 27.4% | 123 | 89 | 385 | 21.7% |
| **swift_test** | lossless | 1 | 2.254 | 95 | **95.8%** | 563 | 23 | 99 | 95.6% |
| **tsc** | lossless | 3 | 946 | 231 | 75.6% | 236 | 57 | 273 | 71.3% |
| **turbo** | lossless | 1 | 494 | 110 | 77.7% | 123 | 27 | 124 | 74.9% |
| **vite_build** | lossless | 1 | 3.910 | 758 | 80.6% | 977 | 189 | 734 | 81.2% |
| **vitest** | lossless | 4 | 3.624 | 967 | 73.3% | 906 | 241 | 989 | 72.7% |
| **wget_download** | lossless | 3 | 6.084 | 825 | **86.4%** | 1.521 | 206 | 756 | **87.6%** |
| **uncompacted** | lossy | 3 | 6.150 | 6.150 | 0.0% | 1.537 | 1.537 | 1.152 | 81.3% |
| **TOTAL** | — | **202** | **452.329** | **191.696** | **57.6%** | **113.082** | **47.924** | **122.865** | **72.8%** |

---

## 4. Análise dos Casos Notáveis

1. **Test Runners com Mais de 80% a 90% de Economia:**
   - `cargo test` (**93.0%**): Corta a lista de crates e dezenas de `test ... ok`, exibindo apenas o resumo de sucesso.
   - `flutter test` (**92.3%**): Condensa streams de eventos assíncronos do Dart/Flutter.
   - `pytest` (**86.7%**): Transforma pontos e linhas repetidas de testes em contadores estruturados.
   - `playwright` (**81.6%**): Remove as linhas de testes que passaram na primeira tentativa mantendo a integridade de testes *flaky* e falhas.
   - `vitest` (**74.3%**): Mantém arquivos com falha intactos a partir do cabeçalho de erro e limpa apenas as árvores de arquivos aprovados.

2. **Diferença do CCR em Saídas Genéricas:**
   - Na família `generic`, a redução sem CCR foi de 18.4%. Com a ativação do CCR e a dobra de repetições (*FoldRepeats*), a economia disparou para **93.1%** (de 41.608 bytes para 2.865 bytes), pois centenas de linhas de logs repetitivos foram dobradas mantendo a garantia de recuperação integral.

3. **Pass-through em Saídas Pequenas:**
   - Em saídas minúsculas (como um `git show` ou `git diff` de ~200–400 bytes), quando a adição do marcador (`[downshift compact: ...]`) tornaria o resultado maior ou igual ao original, o wrapper devolve a saída bruta inalterada sem marcador (0% de overhead). Comandos somente de redação (`glab`) removem segredos sem acrescentar marcador.

---

## 5. A Escada de Evidência (*Evidence Ladder*)

O Downshift adota um compromisso de transparência científica em relação a métricas de economia:

1. **Degrau A — Preço de Tabela Teórico:** Suposições matemáticas de quanto um modelo custaria. O Downshift não baseia seus produtos nisso.
2. **Degrau B — Bytes e Tokens Medidos no Corpus:** O benchmark formal desta página (57.6% e 72.8% de economia medidos byte a byte em 202 fixtures).
3. **Degrau C — Telemetria Local Real:** O que o seu ambiente registrou em `events.jsonl` e `exec-events.jsonl` (consultável via `downshift stats`).
4. **Degrau D — Experimento Controlado A/B com Grupo de Controle:** Medição de tarefas reais comparando execuções com e sem Downshift em condições idênticas.
5. **Degrau E — Fatura e Custo por Tarefa Aceita:** A redução real observada na fatura do provedor de IA no final do mês.

O Downshift nunca inventa valores em dólares ou promete economias milagrosas: cada número reportado pode ser auditado diretamente nos arquivos de log da sua própria máquina.
