# Contributing to Prism

## 设计与实现

- 工程质量优先于实施速度和工作量。不为节省时间或减少改动而牺牲正确性、可维护性或必要的验证。
- 已确立的组件职责、数据访问范围、控制方向、状态归属、契约和凭据模型是设计前提。存在不改变这些边界的可行方案时优先采用。确需改变时，明确受影响的约束及现有边界无法满足需求的原因，作为独立决策提出。
- 仅实现当前需求和已接受约束所必需的功能。保留已确认适用的安全、隐私和运营义务。新增强制要求的适用性由用户确认。
- 默认基于正常使用场景和乐观假设设计，信任已有契约、内部不变量和框架保证。只有明确且高置信度的证据表明存在具体风险时，才增加额外的校验、检查、错误处理、回退、冗余或防御机制。
- 不因业务主题自行增加需求、滥用防护、保守限制或对抗性加固。
- 修复经证实的根本原因，覆盖请求范围内所有受影响位置。避免局部补丁、临时绕行和重复实现。
- 优先复用适用的代码和依赖。仅为解决具体问题引入新的抽象、层次或特例。
- 优先沿用项目中适用的工程约定，参考与项目实际版本相符的官方指导。升级和新项目采用当前指导。
- 按职责组织源文件。项目没有明确大小限制时，不自行设置行数上限，不仅为缩短文件而拆分。
- 设计和审查公共 API 时，从调用方角度评估可发现性、防误用能力、错误处理、配置和演进能力。
- 注释解释不显而易见的理由、不变量、安全约束或外部系统的特殊行为，不复述代码或记录变更历史。公共 API 文档描述其契约。
- 改动不夹带无关清理。任务结束前移除本次创建的临时文件和调试代码。

适用性判断应立足项目的实际使用场景；确认一项义务适用与决定要在哪次改动实现是两个问题。

### Source Code Size and Responsibility Rules

Line count triggers a review; it never delivers the verdict. Whether to split is decided by the responsibility self-check: a long file that passes may stay, and a short file that fails must still be split. Any split must improve responsibility, dependency direction, testability, or change isolation; never break cohesion just to satisfy a number.

Line counts in these rules are physical lines, as reported by ordinary tools such as `wc -l`.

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

#### Responsibility and Splitting Principles

- Split along domain boundaries, module boundaries, state lifecycles, input/output boundaries, or side-effect boundaries.
- Entry points, composition roots, and routing layers stay thin, mainly handling assembly, dispatch, and boundary conversion; do not impose a uniform line limit on them that is detached from project facts.
- New responsibilities belong in the correct existing module, or in a new module with an explicit interface; convenience of access is never a placement reason.

The following mechanical splits are prohibited:

- Cutting by line count into `part1`, `part2`, or sibling files with unclear meaning;
- Adding pass-through wrappers, proxy layers, or interfaces with no business meaning;
- Hiding complexity behind nested callbacks, macros, configuration, or generation steps.

#### Legacy Large Files

- An existing large file does not become a refactoring target for unrelated changes because of its size alone.
- Change history is verifiable evidence when judging whether a natural split boundary exists: if one region of the file has never been modified together with the rest across recent commits, it carries an independent reason to change, and its extent is the split boundary.
- If a safe, natural, verifiable split boundary exists near the current change, extract that boundary first and run the applicable verification.
- If splitting would widen the scope, change behavior, or lack verification conditions, keep the current modification local and explain in the change description why it was not split; never use a sweeping incidental refactor to mask the current requirement.

#### Coding Agent Requirements

Before starting to code:

1. Read `ARCHITECTURE.md`, the [project engineering rules](#project-engineering-rules), and these rules;
2. Confirm the target module, the permitted dependency directions, and the existing implementation; a new file must have an explicit owning module in `ARCHITECTURE.md` — settle that placement before implementing;
3. Check the current size and responsibility of the files you plan to modify or add.

Before finishing:

1. Run the project's applicable tests, static checks, and build verification;
2. Run the responsibility self-check on every ordinary hand-written behavior file this change added or grew past 300 lines, and list the ones that fail; if there are none, say so explicitly;
3. For each listed file, give the split boundary you will apply, or explain why it stays local in this change (see Legacy Large Files);
4. Confirm that these rules were not evaded through mechanical splitting, meaningless abstraction, or hidden complexity.

### Project Engineering Rules

Read the [backend contribution guide](backend/CONTRIBUTING.md) for Go ownership, migrations and validation, or the [frontend contribution guide](frontend/CONTRIBUTING.md) for dashboard work and browser validation. Packaging and deployment changes use the root launcher and the single app image described in [Operations](docs/operations.md).

#### Cross-Cutting Rules

- Check streaming and non-streaming behavior by [registered operation](backend/internal/httpapi/runtime/operations.go), not just provider family.
- Change management route specs, their [generated contract](backend/CONTRIBUTING.md#contract-changes) and the [frontend scope matcher](frontend/src/lib/api/profileScope.ts) together. Pair auth problems with decoding, recovery and locale changes; keep backend and browser credential matchers aligned. Update DTOs, contract tests and wire types together, without browser aliases.
- Preserve both [OpenAI capability dimensions](docs/runtime-api.md): exact text equality and independent image containment. Require at least one.
- Keep launcher, Compose and image changes aligned with [Operations](docs/operations.md) and startup integration assertions for ports, same-origin proxying and persistent bootstrap.
- Do not use `v1`/`v2` generation markers (including `_v2`, `-v2`, or `V2`) in hand-written source-file names or Go/TypeScript symbols as a simple split; keeping `foo_v2` beside `foo` instead of restructuring `foo` is the mechanical split prohibited by [Source Code Size and Responsibility Rules](#source-code-size-and-responsibility-rules).
- When a second implementation is required, refactor the original and new implementation together in one change: settle the final file set and each file's single responsibility, then run the responsibility self-check on that final set; do not leave source-level generation names as the migration's steady state.
- This rule governs hand-written source-file names and Go/TypeScript symbol names, where the compilers verify references after a rename; string literals and wire values are outside this naming rule.
- This rule does not govern database identifiers. Renaming them is a migration that needs explicit authorization and a verified backup per the [retained-data policy](#retained-data-and-compatibility-policy).
- Two source generations may coexist only inside a live migration window, and the owning `AGENTS.md` must record the objective fact that ends that window; unregistered coexistence is a violation, not a pending task.

Prefer the standard library, platform-native features, and fitting existing dependencies in that order before adding a new dependency. For a significant design decision affecting boundaries, data ownership, security or long-lived dependencies, record the rationale, primary trade-offs and verification method. For custom designs, state why existing solutions fail the verified constraints. When evidence is thin and risk high, define observable success, failure and exit conditions, then use the smallest authorized reversible check.

## 设计前提

- 不预设尚未确定的运营主体、运营地点或首发市场。
- 不围绕假想的计费档位或配额设计。默认采用官方支持的限制最少的选项，不例行估算用量或检查配额。实际限制决定需求可行性时，在获授权的目标环境中验证。
- 评估技术可行性时，指出已知的适用法律、合同或标准冲突，给出具体依据、实际影响及不确定性。使需求无法实现的限制视为技术阻塞。仅在事实变化或影响当前决策时重复披露。评估合规性或部署就绪程度时，将适用限制纳入结论。

## 运营背景

- 只有用户要求，或为判断、履行本次工作涉及的强制义务或已接受的约束确有必要时，才分析特定市场或运营安排。

### Product Scope

The target is a single operator managing native LLM traffic and investigating usage and cost on a trusted LAN. No external-user or public service is in scope. Management uses Default profile 1 for scoped operations. Proxy keys are instance-wide, not per model.

#### Non-Functional Requirements

| Requirement | Target |
| --- | --- |
| Deployment | Go's `time.LoadLocation` must be able to resolve configured IANA timezones in the runtime image. An unresolvable timezone excludes the affected scheduled Terminal Target and can produce `terminal_target_schedule_unresolvable`. Recheck timezone availability when changing the base image. |
| Authentication | When auth is enabled, use operator sessions for protected management requests and proxy keys for runtime requests. |
| Latency overhead | Target below 50 ms of added proxy latency |
| Concurrent requests | Target at least 10 simultaneous proxy requests |
| Database | PostgreSQL (Go-managed startup migrations) |
| API standard | [HTTP API references](ARCHITECTURE.md#api-contracts) |
| CORS | Local launcher traffic stays same-origin through the Vite proxy in `full` mode; standalone frontend workflows can still target an explicit backend base URL |

#### Out of Scope (v1)

- Auth-based multi-tenancy, multi-operator RBAC, and per-user data isolation beyond the single-operator auth surface and profile namespace isolation
- Usage-based billing/accounting integrations beyond Prism's built-in telemetry and costing reports
- Global runtime rate limiting outside per-Terminal Target `qps_limit` and in-flight limits
- Routing-schedule extensions beyond recurring weekly windows: calendar date ranges, holiday calendars, and cron expressions; a separate enable switch that keeps the windows while suspending them (clearing the schedule deletes the windows); an audit trail for schedule changes
- External secret-manager integrations beyond Prism's built-in endpoint-secret encryption at rest
- Proxy API key scoping. A key can call every enabled direct-entry model through its registered operations, including entries enabled later. Disclose that scope in the key UI. Introducing narrower scopes requires an explicit migration decision for existing keys.

## 兼容与迁移

- 默认不保留向后兼容性。仅在用户明确要求或经验证仍需支持的调用方、升级、恢复或其他契约确实依赖时，保留兼容层、别名、回退、双路径或格式转换。
- 获准替换实现时，同步更新受影响的调用方、配置、派生契约、测试和文档，在授权范围内移除过时实现，只保留一个当前实现。

A release record also triggers review before rewriting a migration baseline.

### Retained Data and Compatibility Policy

Prism’s running LAN databases and their matching bootstrap files are retained state, listed under 生产标识 in the root `AGENTS.md`. They are not disposable workspaces. Apply direct schema changes to disposable development data only when the migration and restore contracts allow it.

- Recovery requires a PostgreSQL backup and the matching bootstrap file; an inventory listing alone does not verify restorability.
- Startup applies the checked-in migration sequence and its guards. An old database is not assumed compatible merely because the current version starts on a fresh database. In particular, `000023_pricing_template_kind_cards.sql` refuses retained old pricing/currency-migration rows before its destructive shape change; any rebuild requires explicit authorization and a verified backup.
- Preserve existing records when evolving catalog bindings, output-rate evidence, upstream identities, entry qualification and reroute policy. Historical gaps remain explicit rather than being fabricated from current configuration. See the [data model](docs/data-model.md).
- The [direct-entry reclassification runbook](docs/operations.md#direct-request-entry-reclassification), its `scripts/operations/direct-request-entry-reclassification.sql` companion, and the integration acceptance test ship in source. The procedure is operator-invoked only and never runs during startup; its existence or the 000032 migration stamp does not prove that it has been applied to an instance.
- Bootstrap settings are file-backed and restart-applied. Valid existing files are preserved. The full startup contract is in [Startup config file](docs/operations.md#startup-config-file).
- The no-shim convention governs code, API, and schema shape. A shape change that cannot carry existing data forward needs an explicit decision and a verified backup first.
- Evolution of the operation registry, bootstrap schema, DB lanes, retained partitions and durable outboxes stays within their documented owners and requires regression coverage.

### 数据迁移

- 只有非生产数据受影响且没有保留要求时，可直接切换表结构或数据，不为保留可丢弃的数据引入分阶段迁移、回填、双读双写或数据转换。
- 用户或项目明确要求保留的数据，按实际保留和兼容要求设计迁移及验证方式。
- 已确认尚无生产部署，且无升级、恢复或保留义务依赖迁移历史时，可在获准修改迁移的任务中重写、合并或重新生成基线。仅凭未发现生产部署证据不能认定满足这些条件。
- 出现新的生产部署配置、部署作业、生产环境文件或其他实质性证据时，重新核对迁移基线的适用条件。
- 已有生产部署时，不改写或合并已发布的迁移。本地数据可丢弃不构成删除迁移历史的依据。部署事实的更新本身不改变现行迁移政策。

## 验证改动

- 使用能充分覆盖受影响行为的最小范围现有检查。仅在用户或项目要求、较窄检查不足时运行完整套件。
- 仅因相关变更、失败或未解决的重大问题重复或扩大检查。复用结果前确认代码、配置、环境及其他相关前提仍然适用。
- 验证必须直接覆盖所声称的属性。
- 不为通过测试而削弱断言、隐藏真实错误、删除必要行为或针对测试输入特判。预期行为有意改变时，同步更新对应测试。
- 优先在可观察的行为边界上复用已有覆盖，不写只复述实现或仅提高覆盖率的测试。
- 修复可在行为边界上复现的缺陷时，补充或完善能够在修复前失败的回归测试。
- 测试结果应当确定，不依赖执行顺序。除被测对象本身涉及外部集成外，不依赖外部服务。并发测试优先使用确定性的协调机制。
- 一次性编辑、删除和清理通过审查或临时检查验证，不留下专用测试。持久测试应验证可观察契约，包括禁止发生的行为。

### 端到端验收

- 根据验收文档中各场景的有效记录选择重跑范围。优先以“已评估至”的提交为比较基点，没有时使用最近通过的提交。
- 使用 `git diff <比较基点> <受验提交>` 检查相关改动，结合用户流程、契约、部署配置、运行环境和测试夹具判断影响。没有通过记录的场景视为受影响。新增行为缺少覆盖时补充场景。
- 影响范围无法可靠界定，或环境、工具链变化影响整个验收范围时，运行完整验收。
- 未受影响且原有证据仍适用的场景可沿用原结论，将“已评估至”更新为受验提交，保留最近通过的提交及执行证据。
- 场景通过后，记录受验提交的完整 SHA、环境或部署标识、结果及必要证据，移除该场景的“已评估至”。
- 失败、受阻或未验证的场景保留原通过记录和“已评估至”，注明本轮状态及缺少的条件。
- 从未提交的工作区构建得到的结果可以记录，但不更新通过提交和“已评估至”。
- 记录的提交从当前分支不可达时，可改指默认分支上经核实差异不影响该场景的提交，并注明依据。无法确定等价提交时，移除不可达的“已评估至”，不可达的最近通过记录按无有效通过记录处理。
- 每个场景只保留当前有效的验收结论。不得将沿用的结论表述为本轮实际执行的结果。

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

- 对已有内容执行删除测试，对新增内容执行必要性测试。删除或不写这一条后，读者或执行者会具体做错什么，或会失去哪项无法从仓库其他权威来源获得的必要信息？无法回答的内容不新增，已有内容列为删除候选。
- 不复述读者默认就会执行的做法，不记录没有实际诱因的否定声明。存在容易导致错误判断的具体诱因时，在诱因所在位置说明约束及原因。
- 对话中的纠正和一次性说明默认只作用于当前任务。只有会持续影响后续工作的事实或约束通过必要性测试后，才写入文档或 `AGENTS.md`。
- 普通文档描述当前状态，直接更新或删除过时内容，不记录变更经过。CHANGELOG、ADR、约束登记和验收记录按各自的历史记录约定处理。
- 文档保留项目目标、职责与契约边界、决策理由、领域语义、操作及验收方法、故障恢复、已知限制、未决工程事项和必要的演进策略。
- 不复述代码、配置或 schema 已能表达的实施细节。链接权威来源，保留其中无法查到的约束、理由、限制和恢复方法。
- 外部链接限于公开权威资料、项目自有的主机和代码仓库（含私有仓库）及本地开发地址。受限材料、会话、临时分享链接或仓库外本机路径承载的必要事实写入正文。

Keep a single authority per contract. Use [Architecture](ARCHITECTURE.md) for boundaries, [Operations](docs/operations.md) for deployment and recovery, and each unit's architecture for its own topics. Maintained operator SQL belongs in [scripts/operations](scripts/operations), with backend integration acceptance. The [direct-entry runbook](docs/operations.md#direct-request-entry-reclassification) includes text asserted by that acceptance test; preserve its hash, identity set, named edges and path strings.

### 多单元文档

跨单元的职责、契约和流程写在仓库根目录。只涉及一个单元的内容写在该单元目录。跨层通过链接引用，不重复维护正文。

## 界面文案

- 删除一句话若不会让用户做错事，也不会丢失同屏其他位置找不到的必要信息，就不保留。同一事实只说一次，放在最接近相关操作的位置。
- 只有会影响用户理解或行动时才显示提示。空区块和未启用功能仅在需要引导、说明状态或提供操作入口时展示。
- 不向用户解释与其操作无关的数据模型、校验顺序、内部配置、标识或算法。标签足够清楚时不另加控件说明。
- 精简文案时保留必要的操作确认、同屏唯一展示的值及承担实际功能的文字。

The [design system](frontend/docs/design.md) owns required empty, unavailable, and recovery states, including the cues that let operators act.

## 提交约定

- 每个提交围绕一个独立的工程目的，包含相关实现、测试和必要文档，保持可独立审查。不同目的的改动分别提交。
- 使用 [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)，格式为 `<type>: <description>`。类型为 `feat`、`fix`、`chore`、`refactor`、`docs`、`test`、`build`、`ci` 或 `perf`。仅在有助于理解时使用 `<type>(<scope>): <description>`。
- 描述反映实际差异，使用英文小写祈使语气，末尾不加句号。主题尽量不超过 72 个字符。
- 通常只写主题。若从主题和差异中无法直接理解修改原因、设计取舍或影响，补充英文正文，说明问题及其影响、解决思路和必要的兼容或迁移要求。主题与正文之间空一行，不重复罗列文件和代码差异。
- 破坏性变更在类型或作用域后的冒号前添加 `!`，或使用 `BREAKING CHANGE:` 页脚，说明不兼容的行为及必要的迁移步骤。

## 拉取请求（PR）

- 标题沿用项目提交主题格式，类型和描述概括整体变更。
- 正文使用英文，按以下顺序组织，省略没有内容的部分。
  - `Summary` 用一至三句话说明改动及原因。
  - `Changes` 列出主要变更。明确指出数据模式、迁移、配置、环境变量和公共 API 的变化。破坏性变更以 `**Breaking:**` 开头。
  - `Testing` 列出实际运行的命令及结果。未运行检查时写 `Not tested`。与本次改动无关的失败也应说明失败项及现象。
  - `Notes` 仅写审查者需要了解的限制、合并后的手动步骤或需重点审查的事项。
- 根据实际分支差异、提交及验证证据撰写正文。只在分支名、提交或请求提及时引用关联议题。不推断工期、工作量或人员安排。

## Releases

Run the [release helper](release.sh) from the repository root with Git, Go, Node.js, pnpm, and a reachable `origin`. `./release.sh patch --dry-run` previews the file changes and commands. It checks the four current versions, requires a forward version and an unused tag, and queries `origin` for that tag without pushing.

An authorized live release uses `./release.sh patch`, `./release.sh minor`, `./release.sh major`, or `./release.sh X.Y.Z` from a clean `main` that is current with `origin/main`. It updates `VERSION`, `backend/VERSION`, `frontend/VERSION`, and `frontend/package.json` together, runs the backend entrypoint tests, verifies backend version metadata, builds the frontend, and then commits, tags, and pushes. Instance upgrades are a separate operator procedure.

`.github/workflows/docker-images.yml` publishes only `ghcr.io/coachpo/prism` for `linux/arm64`. A `v*` tag requires green CI for its commit and moves `latest`. `.github/workflows/cleanup.yml` only prunes untagged single-image container versions. See [Operations](docs/operations.md) for deployed-instance inspection, backup, upgrades, and recovery.
