# Contributing to Prism

## 设计与实现

- 先守住已确立的边界，再比较实现量。架构文档、契约和已接受的决定所规定的组件职责、数据访问范围、控制方向、状态归属和凭据模型，是方案的前提，不拿来与工作量交换；存在不改变边界的可行做法时，优先采用它。确实需要改变边界时，把它作为显式决策提出，写明受影响的条文，以及不改变边界的做法为何不可行。
- 围绕当前核心业务流程和正确结果设计。不为假设中的需求增加功能；已确认适用于当前工作的强制义务或约束仍须满足。是否适用由用户确认；未确认的义务不产生功能交付项。
- 按正常、正当使用设计。保留安全、隐私和运行方面已接受的要求；额外的限流、防滥用或最坏情况处理应有明确需求或实际证据，而非默认加入。
- 不为不可能发生的情况添加错误处理、兜底或校验。信任内部代码和框架的保证，只在系统边界（如用户输入、外部 API）做校验。
- 复用已有代码和依赖。只为解决具体问题才引入 helper、额外的层、特例或抽象。
- 改动只包含必要的内容，不夹带无关清理；任务结束前移除为它创建的临时文件和调试代码。
- 修复已经核实的根因，不围绕未经验证的假设搭建绕行方案。
- 多个方案都能满足需求时，优先沿用项目中合适的做法；没有先例时，采用与项目所用版本相符的官方文档推荐做法，没有官方指引再参考适用的行业惯例。按职责组织源文件，只有职责难区分、行为难定位或改动难审查时才拆分；遵循项目已有的大小限制，没有限制时不用统一行数代替判断。
- 设计或审查公共 API 时，从调用方的角度评估可发现性、抗误用、错误处理、配置和演进。
- 注释解释当前的、不自明的理由、不变量、安全约束或外部系统的怪癖，不复述代码，也不记录变更历史。公共 API 文档描述契约。
- 不围绕假想套餐或配额预先收紧设计。以官方支持的宽松选项作为工作假设，注明什么观察会触发复核，不把假设写成实测事实；若具体限制决定已接受需求能否实现，在目标环境核实。
- **技术可行性评审。** 按已明确的需求，结合完整业务流程判断方案在技术上能否实现。发现方案与适用法律、合同条款或标准冲突时，简要注明依据和实际影响。只有该限制使所需功能在技术上无法实现时，才将其列为技术阻碍，并指出受阻的具体环节。已说明的冲突仅在事实变化或影响当前决策时重提。评审范围包含合规性或上线条件时，将适用限制纳入最终结论。

适用性判断应立足项目的实际使用场景；确认一项义务适用与决定要在哪次改动实现是两个问题。

### Source Code Size and Responsibility Rules

#### Purpose

These rules constrain the responsibility boundaries and maintainable size of hand-written source code, helping developers and coding agents preserve the existing architecture, avoid responsibility sprawl, and review structure proactively before a file keeps growing.

Line count triggers a review; it never delivers the verdict. Whether to split is decided by the responsibility self-check: a long file that passes may stay, and a short file that fails must still be split. Any split must improve responsibility, dependency direction, testability, or change isolation; never break cohesion just to satisfy a number.

Line counts in these rules are physical lines, as reported by ordinary tools such as `wc -l`. Because line count only decides when a review is triggered, no greater precision is needed.

#### Scope

These rules apply to ordinary hand-written source files that carry business behavior, interaction behavior, state management, orchestration, adaptation, data access, or infrastructure behavior.

The following do not take the ordinary behavior-file size signals and self-check directly, but must still stay clear, reviewable, and compliant with the project architecture:

- Generated code that a deterministic process can regenerate;
- Database migrations and indivisible records of historical evolution;
- Schemas, protocols, catalogs, mapping tables, and other files that are primarily declarative data;
- Third-party or vendored code;
- Test snapshots, fixtures, and large test data;
- Integration tests kept cohesive by a complete narrative or end-to-end flow.

Do not evade these rules by disguising behavioral code as configuration, macros, callbacks, generated code, or data tables.

#### Responsibility Self-Check

The self-check is the gate in these rules. None of the three questions requires understanding the full business logic — each can be answered from the file's header, its exported symbols, and its call relationships — and each one points directly at a split boundary when it fails.

**1. Can the responsibility be stated in a single phrase?**

Can the file's primary responsibility be stated as one noun phrase that uses no conjunction (`and`, `or`) and does not lean on vague words such as `utils`, `helpers`, `common`, `core`, `base`, `manager`, or `misc`?

Split boundary when it fails: if a conjunction is required, each side of it is a separate responsibility — split there. If only a vague word fits, the file has no responsibility yet; move its symbols into the modules that actually own them.

**2. Do the dependencies stay within their permitted layers?**

Do the file's imports cross only the layers permitted by `ARCHITECTURE.md`? A file that directly depends on a transport framework, a persistence implementation, domain models, and an external SDK at once has already crossed layers, however short it is.

Split boundary when it fails: the out-of-layer dependencies and the code that calls them are what must be extracted — into the permitted layer, or into a new module with an explicit interface.

**3. Is the export surface cohesive?**

Do the caller sets of the file's exported symbols overlap? If the callers of symbol A and symbol B are entirely disjoint, the two do not belong to the same responsibility.

Split boundary when it fails: group the exported symbols by caller set; each disjoint group is a split boundary.

If a file cannot pass one of these questions for a verifiable structural reason over the long term, record that exception and its rationale in `ARCHITECTURE.md`; an exception must not rewrite these general rules.

#### Size Review Signals

- When a file reaches about 240 lines, review its primary responsibility, dependency direction, and natural split boundaries early, so it does not swell passively under later requirements.
- When an ordinary hand-written behavior file exceeds 300 lines, run the responsibility self-check. Passing all three questions is enough to continue, with no added justification in the change description; failing any question means splitting along the boundary that question identifies.
- When a function or method reaches about 50 lines, check whether it mixes several phases, abstraction layers, error-handling strategies, or side effects. To keep a longer function, you must be able to explain its continuity and its testable boundary.

These numbers decide only when a review is triggered, never whether to split. The logical density they correspond to varies widely across languages, so they must not be enforced as caps.

#### Responsibility and Splitting Principles

- Every file should have one clearly stateable primary responsibility and one primary reason to change.
- Split along domain boundaries, module boundaries, state lifecycles, input/output boundaries, or side-effect boundaries.
- Entry points, composition roots, and routing layers stay thin, mainly handling assembly, dispatch, and boundary conversion; do not impose a uniform line limit on them that is detached from project facts.
- New responsibilities belong in the correct existing module, or in a new module with an explicit interface; convenience of access is never a placement reason.
- Extraction should reduce cognitive load and preserve or improve dependency direction, naming, tests, and error handling.

The following mechanical splits are prohibited:

- Cutting by line count into `part1`, `part2`, or sibling files with unclear meaning;
- Collecting unrelated logic into a generic `utils`, `helpers`, or "common" module;
- Adding pass-through wrappers, proxy layers, or interfaces with no business meaning;
- Hiding complexity behind nested callbacks, macros, configuration, or generation steps;
- Moving code without forming a new responsibility boundary or test boundary.

#### Legacy Large Files

- An existing large file does not become a refactoring target for unrelated changes because of its size alone.
- When modifying a legacy large file, do not keep adding new independent responsibilities to it.
- Change history is verifiable evidence when judging whether a natural split boundary exists: if one region of the file has never been modified together with the rest across recent commits, it carries an independent reason to change, and its extent is the split boundary.
- If a safe, natural, verifiable split boundary exists near the current change, extract that boundary first and run the applicable verification.
- If splitting would widen the scope, change behavior, or lack verification conditions, keep the current modification local and explain in the change description why it was not split; never use a sweeping incidental refactor to mask the current requirement.

#### Coding Agent Requirements

Before starting to code:

1. Read `ARCHITECTURE.md`, the [project engineering rules](#project-engineering-rules), and these rules;
2. Confirm the target module, the permitted dependency directions, and the existing implementation; a new file must have an explicit owning module in `ARCHITECTURE.md` — settle that placement before implementing;
3. Check the current size and responsibility of the files you plan to modify or add.

While coding:

1. Keep checking whether you have added an independent responsibility, crossed an architectural boundary, or duplicated an existing capability;
2. Split at natural boundaries as they appear, rather than handling it mechanically once the file is finished;
3. Keep entry points and composition code thin, leaving business rules in the modules that own them.

Before finishing:

1. Run the project's applicable tests, static checks, and build verification;
2. Run the responsibility self-check on every ordinary hand-written behavior file this change added or grew past 300 lines, and list the ones that fail; if there are none, say so explicitly;
3. For each listed file, give the split boundary you will apply, or explain why it stays local in this change (see Legacy Large Files);
4. Confirm that these rules were not evaded through mechanical splitting, meaningless abstraction, or hidden complexity.

### Project Engineering Rules

Follow [Architecture](ARCHITECTURE.md) and the [shared design and implementation principles](#设计与实现). [Product Scope](#product-scope) defines the single-operator scope, with its [requirements](#non-functional-requirements) and [v1 exclusions](#out-of-scope-v1).

Read the [backend contribution guide](backend/CONTRIBUTING.md) for Go ownership, migrations and validation, or the [frontend contribution guide](frontend/CONTRIBUTING.md) for dashboard work and browser validation. Packaging and deployment changes use the root launcher and the single app image described in [Operations](docs/operations.md).

#### Cross-Cutting Rules

- LLM upstream changes must evaluate streaming and non-streaming coverage across operation shapes, not just provider families: OpenAI Chat Completions (`/v1/chat/completions`), Responses (`/v1/responses`), and image generations/edits (`/v1/images/generations`, `/v1/images/edits`), Gemini, and Anthropic.
- OpenAI capability authoring has two independent dimensions: `openai_accepted_format`/`openai_text_capability` (text wire protocol, strict equality) and `openai_image_operations`/`openai_image_capability` (image support, containment). Neither dimension may be used to answer for the other, and an OpenAI model or Terminal Target must declare at least one of them.
- When a change touches the launcher or deployment surface, keep `start.sh`, the root Compose bundle, and the container docs aligned (ports, same-origin proxying, bootstrap defaults).
- Do not use `v1`/`v2` generation markers (including `_v2`, `-v2`, or `V2`) in hand-written source-file names or Go/TypeScript symbols as a simple split; keeping `foo_v2` beside `foo` instead of restructuring `foo` is the mechanical split prohibited by [Source Code Size and Responsibility Rules](#source-code-size-and-responsibility-rules).
- When a second implementation is required, refactor the original and new implementation together in one change: settle the final file set and each file's single responsibility, then run the responsibility self-check on that final set; do not leave source-level generation names as the migration's steady state.
- This rule governs hand-written source-file names and Go/TypeScript symbol names, where the compilers verify references after a rename; string literals and wire values are outside this naming rule.
- This rule does not govern database identifiers: tables such as `observability_v2_upgrade_state`, columns such as `v1_accepted_outbox_count`, `CHECK`-constrained values such as `schema_version` 1/2, and persisted state values such as `draining_v1` are data. Renaming them is a migration that needs explicit authorization and a verified backup per the [retained-data policy](#retained-data-and-compatibility-policy).
- Two source generations may coexist only inside a live migration window, and the owning `AGENTS.md` must record the objective fact that ends that window; unregistered coexistence is a violation, not a pending task.

Prefer the standard library, platform-native features, and fitting existing dependencies in that order before adding a new dependency. For a significant design decision affecting boundaries, data ownership, security or long-lived dependencies, record the rationale, primary trade-offs and verification method. For custom designs, state why existing solutions fail the verified constraints. When evidence is thin and risk high, define observable success, failure and exit conditions, then use the smallest authorized reversible check.

## 运营背景

- 不代项目假定经营主体、经营地点或上线市场。信息未定时保持设计与市场无关；已知地点不等于要求本地化或分析该市场的合规问题。

- 只有用户要求，或为判断、履行本次工作涉及的强制义务或已接受的约束确有必要时，才分析特定市场或运营安排。

### Product Scope

Prism is a lightweight, self-hosted application that acts as a unified proxy for multiple LLM API families. It lets a single user configure, route, and load-balance requests through a web-based management UI.

The target is a single operator managing native LLM traffic and investigating usage and cost on a trusted LAN. The running home-LAN instances serve that operator; no external-user or public service is in scope. Current deployment and user-facing limits are in the [README](README.md) and [Operations](docs/operations.md#deployed-instances). Management stays pinned to Default profile id `1`; proxy-key scope is instance-wide and independent of management authentication.

### Non-Functional Requirements

| Requirement | Target |
| --- | --- |
| Deployment | Root Compose runs one Prism app image plus PostgreSQL. The app packages the Go backend behind Nginx. The local launcher runs PostgreSQL, backend, and optional Vite frontend. Go's `time.LoadLocation` must be able to resolve configured IANA timezones in the runtime image. An unresolvable timezone excludes the affected scheduled Terminal Target and can produce `terminal_target_schedule_unresolvable`. Recheck timezone availability when changing the base image. |
| Authentication | Optional operator auth for `/api/*`; optional proxy API keys for `/v1/*` and `/v1beta/*` |
| Latency overhead | Target below 50 ms of added proxy latency |
| Concurrent requests | Target at least 10 simultaneous proxy requests |
| Database | PostgreSQL (Go-managed startup migrations) |
| API standard | [HTTP API references](ARCHITECTURE.md#api-contracts) |
| CORS | Local launcher traffic stays same-origin through the Vite proxy in `full` mode; standalone frontend workflows can still target an explicit backend base URL |

### Out of Scope (v1)

- Auth-based multi-tenancy, multi-operator RBAC, and per-user data isolation beyond the single-operator auth surface and profile namespace isolation
- Usage-based billing/accounting integrations beyond Prism's built-in telemetry and costing reports
- Global runtime rate limiting outside per-Terminal Target `qps_limit` and in-flight limits
- Routing-schedule extensions beyond recurring weekly windows: calendar date ranges, holiday calendars, and cron expressions; a separate enable switch that keeps the windows while suspending them (clearing the schedule deletes the windows); an audit trail for schedule changes
- External secret-manager integrations beyond Prism's built-in endpoint-secret encryption at rest
- Proxy API key scoping. A key is an instance-wide credential: it can call every enabled direct-entry model through that model's accepted registered operations, and direct entries enabled later are automatically in scope. v1 deliberately ships this single scope instead of per-model, per-Endpoint, per-API-family, per-operation, rate, token, or spend limits on an individual key, and the Proxy API Keys page states the limitation in the UI rather than leaving it implicit. Introducing scopes later would touch the key data model and its migration, the runtime authorization path, the management API and its UI, and would require deciding the default scope for keys that already exist.

## 兼容与迁移

- 默认不为假想调用方保留旧实现、别名、回退、双读写或格式转换。明确要求的兼容性，以及仍受支持的调用方、升级或恢复契约必须保留。
- 替换实现时，在授权范围内同步调用方、配置、派生契约、测试和文档，移除已退役路径；不借机扩大清理范围。
- 只有非生产数据受影响时，表结构或数据的改动直接切换，不为保留这些数据写分阶段或可回滚迁移、回填、双读双写或数据转换。
- 已确认尚无生产部署，且无升级、恢复或保留义务依赖历史时，可在获准修改迁移的任务中重写、合并或重新生成基线。出现生产部署配置、部署作业、生产环境文件或用户说明时，重新核对前提。
- 已有生产部署时，保证在生产运行的迁移正确，不改写或合并已发布的迁移。本地库可丢弃不代表可以删除迁移历史。更新部署事实本身不改变现行迁移政策。

A release record also triggers review before rewriting a migration baseline.

### Retained Data and Compatibility Policy

Prism’s running LAN databases and their matching bootstrap files are retained state, listed under 生产标识 in the root `AGENTS.md`. They are not disposable workspaces. Apply direct schema changes to disposable development data only when the migration and restore contracts allow it.

- Recovery requires a PostgreSQL backup and the matching bootstrap file; an inventory listing alone does not verify restorability.
- Startup applies the checked-in migration sequence and its guards. An old database is not assumed compatible merely because the current version starts on a fresh database. In particular, `000023_pricing_template_kind_cards.sql` refuses retained old pricing/currency-migration rows before its destructive shape change; any rebuild requires explicit authorization and a verified backup.
- Later catalog bindings, Pi bind-time identity, output-rate evidence, Terminal Target upstream identity, direct-entry qualification, and request-scoped reroute status codes have data-preserving migration contracts. Historical gaps remain explicit rather than being fabricated from current configuration. Detailed schemas and evidence semantics belong in the [data model](docs/data-model.md).
- The [direct-entry reclassification runbook](docs/operations.md#direct-request-entry-reclassification), its `scripts/operations/direct-request-entry-reclassification.sql` companion, and the integration acceptance test ship in source. The procedure is operator-invoked only and never runs during startup; its existence or the 000032 migration stamp does not prove that it has been applied to an instance.
- Bootstrap settings are file-backed and restart-applied. Valid existing files are preserved. The removed `runtime.transport` block is rejected; mail and exporter telemetry fields are parse-only compatibility inputs. The full startup contract is in [Startup config file](docs/operations.md#startup-config-file).
- The no-shim convention governs code, API, and schema shape. A shape change that cannot carry existing data forward needs an explicit decision and a verified backup first.
- Evolution of the operation registry, bootstrap schema, DB lanes, retained partitions and durable outboxes stays within their documented owners and requires regression coverage.

## 验证改动

- 优先运行能覆盖改动行为的最小范围检查。用户或项目要求全量回归，或更窄的检查不足以验证改动时，再运行全套。通过后，只有后续修改、失败或尚未解决的实质风险才需要重跑或扩大范围。
- 写通用且正确的实现，不写只能让检查通过的实现：不硬编码测试期望值，不为让检查通过而削弱测试、屏蔽真实错误或删除必要行为。测试本身有错，或要求不合理、不可行时，直接指出，不绕过。
- 优先在可观察的行为边界上复用已有覆盖。不写只复述实现或只为提高覆盖率的测试，除非该行为本身是契约。
- 修复缺陷时，若能在可观察的行为边界上复现，补一个修复前失败的回归测试。
- 预期行为有意改变时，同步更新对应测试；这不属于削弱测试。
- 测试结果须确定，不依赖执行顺序，也不依赖外部服务，除非被测对象就是该集成。
- 不添加或保留只为证明某次编辑、删除或清理已完成的测试，例如搜索源码文本，或检查某个路径、字段、符号已不存在；这类工作靠审查或任务结束前删除的临时检查确认。表达持久可观察契约的负向测试要保留，例如鉴权、拒绝非法输入、禁止的副作用和兼容性保证。
- 项目有 e2e 验收文档时，按其当前验收记录选择场景。每个场景以记录中的“已评估至”提交为比较基点，没有时以最近通过的提交为基点。对每个场景运行 `git diff <比较基点> <受验提交>`，按受影响的用户流程、契约、部署配置和运行环境选出要重跑的场景；没有通过记录的场景视为受影响，现有场景未覆盖的新行为补充场景。未选中的场景沿用原结论，前提是其环境、夹具和断言仍适用；它的“已评估至”改为受验提交，最近通过的提交不变。影响范围无法可靠界定，或运行环境、工具链版本的变化波及多个流程时，扩大到全量。运行成本低的自动化用例直接全跑。
- 场景通过后，在记录中写入受验提交的完整 SHA、环境或部署标识和证据，并删去它的“已评估至”。失败、受阻或未验证的场景保留原通过记录和“已评估至”，注明本轮状态。从未提交的工作区构建得到的结果可以记录，但不更新通过提交和“已评估至”。记录的提交从当前分支不可达时（如历史改写或压缩合并之后），改指默认分支上与它的差异不影响该场景的提交，并注明依据；找不到时，不可达的“已评估至”删去，不可达的最近通过的提交按该场景没有通过记录处理。

### Test Ownership

- Keep ownership single-layer: process-local backend unit tests own pricing, planning, and stream classification without a database; DB contract suites own one API surface; frontend Vitest/lib owns pure frontend logic; browser journeys own cross-page interaction. Do not duplicate a behavior across layers or add INSERT-then-SELECT mirror tests.
- Keep setup before the first act within 10 lines; use defaulted builders when it grows. Share PostgreSQL through package `TestMain` and template cloning. Do not run container creation, `go build`, or `go run` inside test functions.
- Use baseline-plus-override helpers or golden files when expectations exceed eight fields. Use golden files for large shapes, assert only the fields relevant to the behavior, and use normalized schema dumps instead of per-column DDL assertions.
- Table-drive three or more cases with the same act/assert shape; keep at most one narrative story per resource.
- Test Prism behavior rather than platform internals or dependency output. Do not grep production Go/TypeScript source, assert chart-library rendering, manually recalculate aggregate internals, or use browser specs for table-cell text and i18n fallback checks.
- Keep the existing Playwright budget near five journeys and replace a journey when adding one. This is a change budget, not a claim about the current spec count; reuse the existing journey and evidence fixtures.
- Removal-only assertions normally expire with the removal; retain them when absence is a shipped contract, such as route parity or the Dockerfile contract.
- Retained tests must run in CI or document why they do not. Use runner globs rather than hand-written file lists. Feature test-line additions must not exceed product-line additions; do not use plan-numbered test names, and remove the duplication a new helper replaces in the same change.

Run the [affected checks](#tests-checks-and-builds) after choosing the regression layer. The [ingress-chain read benchmark](backend/docs/ingress-chain-performance.md) is a separate, manually run performance check with disposable PostgreSQL and a synthetic corpus.

### Tests, Checks, and Builds

Use the smallest affected check from the [backend commands](backend/CONTRIBUTING.md#tests-and-build) and [frontend commands](frontend/CONTRIBUTING.md#tests-checks-and-build). For a launcher or container change, include the integration contract for the shipped startup path. The current [CI workflow](.github/workflows/ci.yml) owns repository-wide command versions, scanner jobs and blocking status; the scanners do not replace behavioral checks.

## 文档

- 说明目标和高层现状、职责与契约边界、必须遵守的规则、决策理由与取舍，以及领域术语的确切含义。
- 一条内容只在删掉后会让读者（包括 Agent）做错事，或会丢失仓库其他地方查不到的信息时才写。不写读者默认就会做对的事。不写两件事“无关”“不需要考虑”之类的否定声明，它们会把本不相关的事物带进每次判断；只有存在会引向错误关联的具体诱因（如命名相近、残留的旧调用路径、反复出现的同类错误）时才写，写在诱因所在的位置并说明原因。
- 对话中的纠正和一次性说明默认只作用于当前任务。只有它陈述的事实或约束会在以后的任务中重复起作用，且符合上一条时，才写入文档或 `AGENTS.md`；用户提过不是写入理由。
- 文档描述当前状态。内容过时后直接改写或删掉，不写变更、完成或删除的经过，这些由 git 历史承担。CHANGELOG、ADR、约束登记（CONSTRAINTS.md）和验收记录本身记录历史，不受此限。
- 保留执行和验收方法、故障恢复与回滚步骤、已知限制和未决的工程事项，以及演进与兼容策略。
- 不规定实施细节。代码、配置或 schema 已能表达的内容，只链接权威文件。逐段提取实现描述中独有的约束、理由、限制或恢复方法。
- 外部链接限于公开权威资料、项目自有的主机和代码仓库（含私有仓库）及本地开发地址。受限材料、会话、临时分享或仓库外本机路径承载的事实写入正文，纯指引整句删除。
- 仓库含多个可独立构建或部署的应用或包时，跨应用或包的内容写在根目录，只涉及其中一个的内容写在它的目录，层与层之间只链接，不复述。
- 有多个 ADR 目录时，编号全仓唯一，新 ADR 取全仓下一个空号。

Keep a single authority per contract. Use [Architecture](ARCHITECTURE.md) for boundaries, [Operations](docs/operations.md) for deployment and recovery, and each unit's architecture for its own topics. Maintained operator SQL belongs in [scripts/operations](scripts/operations), with backend integration acceptance. The [direct-entry runbook](docs/operations.md#direct-request-entry-reclassification) includes text asserted by that acceptance test; preserve its hash, identity set, named edges and path strings.

## 界面文案

- 删掉一句话若不会让用户做错事，也不会丢失同屏其他地方找不到的信息，就不必保留。同一事实只说一次，放在最接近相关操作的位置。
- 只有会改变用户行动时才显示提示。正常状态不挂横幅；空区块和未启用功能的区块不渲染。
- 不在界面解释数据模型、校验顺序、配置名、内部标识或算法；标签足够清楚时，不另加文字解说控件。
- 精简解释，不删保护措施。保留不可逆操作或金融操作的明确确认、同屏唯一展示的值，以及承担实际功能的文字。

The [design system](frontend/DESIGN.md) owns required empty, unavailable, and recovery states, including the cues that let operators act.

## 提交约定

- 每个提交只包含相关改动，保持可独立审查。
- 使用 Conventional Commits：`<type>: <description>`。类型为 `feat`、`fix`、`chore`、`refactor`、`docs`、`test`、`build`、`ci` 或 `perf`。仅在有助于理解时加 scope，写作 `<type>(<scope>): <description>`。
- 描述仅反映实际差异，使用英文小写祈使语气，末尾不加句号。主题尽量不超过 72 个字符；一般只写主题，必要时再加正文。

## 拉取请求（PR）

- 标题沿用项目的提交主题格式；包含多个提交时，选最能概括整体变更的表述。提交格式含类型时，类型以整体变更为准。
- 正文用英文，按以下顺序组织，省略没有内容的部分：
  - `Summary`：一至三句话说明改了什么及原因。
  - `Changes`：列出主要变更，必要时按领域分组。明确指出数据模式、迁移、配置、环境变量和公共 API 的变化；破坏性变更以 `**Breaking:**` 开头。
  - `Testing`：列出实际运行的命令及结果；未运行检查时写 `Not tested`。与本次改动无关的失败，写明失败项与现象。
  - `Notes`：仅写审查者需要了解的限制、合并后的手动步骤或需重点审查的事项。
- 仅依据分支差异和提交撰写正文；只在分支名、提交或请求提及时引用关联议题。不写工期、工作量估算或人员安排。

## Local Development Startup

Start from the [README quick start](README.md#local-development). The root launcher owns the local PostgreSQL and same-origin Vite setup. For separate unit workflows, use [backend](backend/CONTRIBUTING.md) or [frontend](frontend/CONTRIBUTING.md) instructions. Bootstrap ownership, recovery and image defaults are in [Operations](docs/operations.md).

## Releases

Run the [release helper](release.sh) from the repository root with Git, Go, Node.js, pnpm, and a reachable `origin`. `./release.sh patch --dry-run` previews the file changes and commands. It checks the four current versions, requires a forward version and an unused tag, and queries `origin` for that tag without pushing.

An authorized live release uses `./release.sh patch`, `./release.sh minor`, `./release.sh major`, or `./release.sh X.Y.Z` from a clean `main` that is current with `origin/main`. It updates `VERSION`, `backend/VERSION`, `frontend/VERSION`, and `frontend/package.json` together, runs the backend entrypoint tests, verifies backend version metadata, builds the frontend, and then commits, tags, and pushes. Instance upgrades are a separate operator procedure.

`.github/workflows/docker-images.yml` publishes only `ghcr.io/coachpo/prism` for `linux/arm64`. A `v*` tag requires green CI for its commit and moves `latest`; manual workflow dispatch does not move `latest`. `.github/workflows/cleanup.yml` only prunes untagged single-image container versions. See [Operations](docs/operations.md) for deployed-instance inspection, backup, upgrades, and recovery.
