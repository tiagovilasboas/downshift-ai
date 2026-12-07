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
| **Lossy (Sumarizada)** | **71** | **216.479** | **91.407** | **57.8%** |

> **Destaque:** Nas famílias *lossless*, o Downshift obtém **57.5% de economia média de bytes** sem sacrificar absolutamente nenhuma linha de diagnóstico ou stack trace relevante.

---

## 3. Tabela Completa por Família de Comandos

A tabela a seguir reflete a execução oficial do benchmark (espelha [bench.md](../../reference/bench.md)). A linha `uncompacted (só CCR)` fica fora do TOTAL:

| Família do Comando | Categoria | Fixtures | Bytes Brutos | Bytes Downshift | Redução (%) | Tokens Brutos~ | Tokens Downshift~ | Bytes com CCR | Redução com CCR (%) |
|---|---|--:|--:|--:|--:|--:|--:|--:|--:|
| **agent_desktop** | lossless | 3 | 61.032 | 26.329 | 56.9% | 15.258 | 6.582 | 26.332 | 56.9% |
| **artisan_migrate** | lossless | 1 | 463 | 252 | 45.6% | 115 | 63 | 229 | 50.5% |
| **artisan_routes** | lossless | 1 | 910 | 160 | 82.4% | 227 | 40 | 137 | 84.9% |
| **az_pipelines** | lossless | 1 | 850 | 622 | 26.8% | 212 | 155 | 599 | 29.5% |
| **bazel** | lossy | 2 | 911 | 340 | 62.7% | 227 | 85 | 294 | 67.7% |
| **brew_outdated** | lossless | 1 | 1.002 | 912 | 9.0% | 250 | 228 | 888 | 11.4% |
| **bun_pm_ls** | lossless | 3 | 9.239 | 5.739 | 37.9% | 2.309 | 1.434 | 5.666 | 38.7% |
| **bundle_install** | lossless | 2 | 3.175 | 425 | 86.6% | 793 | 106 | 378 | 88.1% |
| **cargo_build** | lossy | 6 | 26.289 | 12.467 | 52.6% | 6.572 | 3.116 | 7.467 | 71.6% |
| **cargo_clippy** | lossless | 1 | 261 | 103 | 60.5% | 65 | 25 | 81 | 69.0% |
| **cargo_test** | lossless | 3 | 3.660 | 284 | 92.2% | 915 | 71 | 189 | 94.8% |
| **cargo_tree** | lossless | 2 | 393 | 225 | 42.7% | 98 | 56 | 181 | 53.9% |
| **composer** | lossless | 3 | 6.017 | 1.171 | 80.5% | 1.504 | 292 | 1.101 | 81.7% |
| **ctest** | lossless | 1 | 1.359 | 90 | 93.4% | 339 | 22 | 58 | 95.7% |
| **cypress** | lossless | 1 | 910 | 162 | 82.2% | 227 | 40 | 128 | 85.9% |
| **df_usage** | lossless | 2 | 1.273 | 1.062 | 16.6% | 318 | 265 | 1.016 | 20.2% |
| **docker_build** | lossy | 1 | 388 | 196 | 49.5% | 97 | 49 | 173 | 55.4% |
| **docker_images** | lossy | 1 | 248 | 133 | 46.4% | 62 | 33 | 111 | 55.2% |
| **docker_ps** | lossy | 1 | 475 | 237 | 50.1% | 118 | 59 | 214 | 54.9% |
| **dotnet_build** | lossy | 1 | 468 | 360 | 23.1% | 117 | 90 | 337 | 28.0% |
| **dotnet_test** | lossless | 1 | 333 | 111 | 66.7% | 83 | 27 | 84 | 74.8% |
| **du_sizes** | lossy | 3 | 5.425 | 1.750 | 67.7% | 1.356 | 437 | 1.331 | 75.5% |
| **ecs** | lossless | 1 | 277 | 85 | 69.3% | 69 | 21 | 63 | 77.3% |
| **env_list** | lossy | 1 | 1.249 | 947 | 24.2% | 312 | 236 | 923 | 26.1% |
| **eslint** | lossless | 5 | 19.763 | 15.205 | 23.1% | 4.940 | 3.801 | 3.236 | 83.6% |
| **file_read** | lossy | 1 | 11.594 | 2.422 | 79.1% | 2.898 | 605 | 2.396 | 79.3% |
| **flutter_test** | lossless | 5 | 6.624 | 558 | 91.6% | 1.656 | 139 | 400 | 94.0% |
| **generic** | lossy | 4 | 41.608 | 34.006 | 18.3% | 10.402 | 8.501 | 2.658 | 93.6% |
| **gh_checks** | lossless | 1 | 515 | 127 | 75.3% | 128 | 31 | 105 | 79.6% |
| **gh_issue_list** | lossy | 1 | 1.369 | 1.149 | 16.1% | 342 | 287 | 1.124 | 17.9% |
| **gh_pr** | lossless | 2 | 1.843 | 1.774 | 3.7% | 460 | 443 | 1.727 | 6.3% |
| **gh_pr_list** | lossy | 1 | 3.118 | 2.637 | 15.4% | 779 | 659 | 2.612 | 16.2% |
| **gh_run_list** | lossy | 3 | 6.489 | 4.063 | 37.4% | 1.622 | 1.015 | 3.990 | 38.5% |
| **gh_run_log** | lossy | 2 | 2.451 | 655 | 73.3% | 612 | 163 | 607 | 75.2% |
| **git_branch** | lossless | 4 | 5.452 | 3.712 | 31.9% | 1.363 | 928 | 1.749 | 67.9% |
| **git_diff** | lossless | 3 | 810 | 807 | 0.4% | 202 | 201 | 784 | 3.2% |
| **git_log** | lossy | 6 | 10.705 | 9.095 | 15.0% | 2.676 | 2.273 | 1.220 | 88.6% |
| **git_remote_list** | lossless | 2 | 488 | 349 | 28.5% | 122 | 87 | 326 | 33.2% |
| **git_show** | lossless | 2 | 786 | 786 | 0.0% | 196 | 196 | 786 | 0.0% |
| **git_stash** | lossy | 1 | 192 | 184 | 4.2% | 48 | 46 | 161 | 16.1% |
| **git_status** | lossless | 8 | 1.945 | 832 | 57.2% | 486 | 208 | 677 | 65.2% |
| **glab** | lossy | 2 | 1.673 | 1.574 | 5.9% | 418 | 393 | 1.574 | 5.9% |
| **go_build** | lossy | 2 | 632 | 515 | 18.5% | 158 | 128 | 492 | 22.2% |
| **go_test** | lossless | 13 | 13.425 | 6.079 | 54.7% | 3.356 | 1.519 | 4.099 | 69.5% |
| **golangci_lint** | lossless | 5 | 6.758 | 6.157 | 8.9% | 1.689 | 1.539 | 2.451 | 63.7% |
| **gradle** | lossy | 4 | 1.875 | 840 | 55.2% | 468 | 210 | 771 | 58.9% |
| **grep_counts** | lossy | 1 | 226 | 123 | 45.6% | 56 | 30 | 101 | 55.3% |
| **grep_rows** | lossless | 1 | 1.920 | 1.307 | 31.9% | 480 | 326 | 937 | 51.2% |
| **gt_log** | lossless | 1 | 438 | 430 | 1.8% | 109 | 107 | 407 | 7.1% |
| **http_fetch** | lossy | 3 | 43.931 | 3.357 | 92.4% | 10.982 | 839 | 3.320 | 92.4% |
| **jest** | lossless | 2 | 459 | 226 | 50.8% | 114 | 56 | 182 | 60.3% |
| **json_prune** | lossless | 1 | 17.034 | 6.078 | 64.3% | 4.258 | 1.519 | 6.092 | 64.2% |
| **karma** | lossless | 1 | 905 | 155 | 82.9% | 226 | 38 | 133 | 85.3% |
| **kubectl_pods** | lossy | 1 | 229 | 191 | 16.6% | 57 | 47 | 168 | 26.6% |
| **lockfile_diff** | lossy | 2 | 4.998 | 675 | 86.5% | 1.249 | 168 | 627 | 87.5% |
| **ls_recursive** | lossless | 2 | 2.015 | 1.604 | 20.4% | 503 | 401 | 1.556 | 22.8% |
| **markdown** | lossy | 2 | 1.063 | 901 | 15.2% | 265 | 225 | 878 | 17.4% |
| **maven** | lossy | 7 | 20.188 | 1.903 | 90.6% | 5.047 | 475 | 1.735 | 91.4% |
| **minitest** | lossless | 1 | 287 | 138 | 51.9% | 71 | 34 | 116 | 59.6% |
| **mix_test** | lossless | 1 | 226 | 103 | 54.4% | 56 | 25 | 72 | 68.1% |
| **mypy** | lossy | 2 | 710 | 391 | 44.9% | 177 | 97 | 345 | 51.4% |
| **next_build** | lossless | 1 | 578 | 144 | 75.1% | 144 | 36 | 122 | 78.9% |
| **ng_build** | lossy | 1 | 1.636 | 702 | 57.1% | 409 | 175 | 678 | 58.6% |
| **node_test** | lossless | 1 | 434 | 187 | 56.9% | 108 | 46 | 164 | 62.2% |
| **npm_audit** | lossy | 1 | 1.052 | 431 | 59.0% | 263 | 107 | 407 | 61.3% |
| **npm_install** | lossless | 1 | 714 | 87 | 87.8% | 178 | 21 | 65 | 90.9% |
| **nx** | lossless | 1 | 350 | 105 | 70.0% | 87 | 26 | 83 | 76.3% |
| **phpstan** | lossless | 1 | 112 | 79 | 29.5% | 28 | 19 | 57 | 49.1% |
| **phpunit** | lossless | 2 | 567 | 240 | 57.7% | 141 | 60 | 196 | 65.4% |
| **pip_install** | lossless | 1 | 250 | 86 | 65.6% | 62 | 21 | 64 | 74.4% |
| **pip_list** | lossless | 1 | 825 | 431 | 47.8% | 206 | 107 | 408 | 50.5% |
| **playwright** | lossless | 2 | 906 | 185 | 79.6% | 226 | 46 | 125 | 86.2% |
| **pnpm_audit** | lossless | 1 | 13.677 | 1.359 | 90.1% | 3.419 | 339 | 1.333 | 90.3% |
| **pnpm_list** | lossy | 1 | 1.148 | 339 | 70.5% | 287 | 84 | 315 | 72.6% |
| **pnpm_outdated** | lossless | 2 | 4.919 | 788 | 84.0% | 1.229 | 197 | 740 | 85.0% |
| **pre_commit** | lossless | 1 | 960 | 88 | 90.8% | 240 | 22 | 66 | 93.1% |
| **prettier_check** | lossless | 1 | 326 | 282 | 13.5% | 81 | 70 | 259 | 20.6% |
| **progress** | lossy | 1 | 2.181 | 128 | 94.1% | 545 | 32 | 105 | 95.2% |
| **ps_list** | lossy | 2 | 10.371 | 4.389 | 57.7% | 2.592 | 1.097 | 4.339 | 58.2% |
| **psql_table** | lossy | 2 | 11.095 | 3.950 | 64.4% | 2.773 | 987 | 3.901 | 64.8% |
| **pytest** | lossless | 8 | 16.011 | 6.174 | 61.4% | 4.002 | 1.543 | 5.145 | 67.9% |
| **rspec** | lossless | 1 | 443 | 100 | 77.4% | 110 | 25 | 70 | 84.2% |
| **rubocop** | lossless | 2 | 685 | 510 | 25.5% | 171 | 127 | 465 | 32.1% |
| **ruff** | lossy | 2 | 492 | 357 | 27.4% | 123 | 89 | 311 | 36.8% |
| **shellcheck** | lossless | 1 | 2.666 | 1.268 | 52.4% | 666 | 317 | 1.243 | 53.4% |
| **swift_test** | lossless | 1 | 2.254 | 95 | 95.8% | 563 | 23 | 62 | 97.2% |
| **terraform_plan** | lossless | 1 | 317 | 82 | 74.1% | 79 | 20 | 60 | 81.1% |
| **tsc** | lossless | 3 | 946 | 231 | 75.6% | 236 | 57 | 165 | 82.6% |
| **turbo** | lossless | 1 | 494 | 110 | 77.7% | 123 | 27 | 88 | 82.2% |
| **unified_diff** | lossless | 2 | 951 | 949 | 0.2% | 237 | 237 | 903 | 5.0% |
| **vite_build** | lossless | 1 | 3.910 | 758 | 80.6% | 977 | 189 | 734 | 81.2% |
| **vitest** | lossless | 4 | 3.624 | 967 | 73.3% | 906 | 241 | 842 | 76.8% |
| **wget_download** | lossless | 3 | 6.084 | 825 | 86.4% | 1.521 | 206 | 756 | 87.6% |
| **uncompacted (só CCR)** | lossy | 3 | 6.150 | 6.150 | 0.0% | 1.537 | 1.537 | 1.040 | 83.1% |
| **TOTAL** | — | **202** | **452.329** | **191.696** | **57.6%** | **113.082** | **47.924** | **122.865** | **72.8%** |

---

## 4. Análise dos Casos Notáveis

1. **Test Runners com Mais de 60% de Economia:**
   - `cargo test` (**92.2%**): Corta a lista de crates e dezenas de `test ... ok`, exibindo apenas o resumo de sucesso.
   - `flutter test` (**91.6%**): Condensa streams de eventos assíncronos do Dart/Flutter.
   - `pytest` (**61.4%**): Transforma pontos e linhas repetidas de testes em contadores estruturados.
   - `playwright` (**79.6%**): Remove as linhas de testes que passaram na primeira tentativa mantendo a integridade de testes *flaky* e falhas.
   - `vitest` (**73.3%**): Mantém arquivos com falha intactos a partir do cabeçalho de erro e limpa apenas as árvores de arquivos aprovados.

2. **Diferença do CCR em Saídas Genéricas:**
   - Na família `generic`, a redução sem CCR foi de 18.3%. Com a ativação do CCR e a dobra de repetições (*FoldRepeats*), a economia disparou para **93.6%** (de 41.608 bytes para 2.658 bytes), pois centenas de linhas de logs repetitivos foram dobradas mantendo a garantia de recuperação integral.

3. **Pass-through em Saídas Pequenas:**
   - Em saídas minúsculas (como um `git show` ou `git diff` de ~200–400 bytes), quando a adição do marcador (`[downshift compact: ...]`) tornaria o resultado maior ou igual ao original, o wrapper devolve a saída bruta inalterada sem marcador (0% de overhead). Comandos somente de redação (`glab`) removem segredos sem acrescentar marcador.

---

## 5. Corte balanceado: saídas grandes

O corte balanceado (ligado por padrão) corta uma saída acima de 16 KB depois que o CCR guardou a saída bruta, então toda linha cortada continua recuperável. Estas fixtures são saídas reais deste repositório. `Lossless` é só o compressor; `Balanced` acrescenta o corte. Os bytes incluem a linha do marcador.

| Fixture | Bytes Brutos | Bytes Lossless | Economia Lossless (%) | Bytes Balanced | Economia Balanced (%) |
|---|--:|--:|--:|--:|--:|
| diff_git_log_p | 57.777 | 57.777 | 0.0% | 23.714 | 59.0% |
| diff_git_show | 38.009 | 2.966 | 92.2% | 2.966 | 92.2% |
| log_go_test_v | 130.408 | 18.458 | 85.8% | 9.246 | 92.9% |
| matches_grep_rn | 98.719 | 98.719 | 0.0% | 26.200 | 73.5% |
| **TOTAL** | **324.913** | **177.920** | **45.2%** | **62.126** | **80.9%** |

---

## 6. A Escada de Evidência (*Evidence Ladder*)

O Downshift adota um compromisso de transparência científica em relação a métricas de economia:

1. **Degrau A — Preço de Tabela Teórico:** Suposições matemáticas de quanto um modelo custaria. O Downshift não baseia seus produtos nisso.
2. **Degrau B — Bytes e Tokens Medidos no Corpus:** O benchmark formal desta página (57.6% e 72.8% de economia medidos byte a byte em 202 fixtures).
3. **Degrau C — Telemetria Local Real:** O que o seu ambiente registrou em `events.jsonl` e `exec-events.jsonl` (consultável via `downshift stats`).
4. **Degrau D — Experimento Controlado A/B com Grupo de Controle:** Medição de tarefas reais comparando execuções com e sem Downshift em condições idênticas.
5. **Degrau E — Fatura e Custo por Tarefa Aceita:** A redução real observada na fatura do provedor de IA no final do mês.

O Downshift nunca inventa valores em dólares ou promete economias milagrosas: cada número reportado pode ser auditado diretamente nos arquivos de log da sua própria máquina.
